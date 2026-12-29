package reminders

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/davcs86/homelab-tenant-kit/go/health"
	kitstore "github.com/davcs86/homelab-tenant-kit/go/store"

	"github.com/davcs86/glpbuddy/api/internal/constants"
	"github.com/davcs86/glpbuddy/api/internal/ntfy"
	"github.com/davcs86/glpbuddy/api/internal/store"
	"github.com/davcs86/glpbuddy/api/internal/webpush"
)

// payload is a reminder's whole Web Push payload (design spec 11).
var payload = []byte("Dose due")

// Deps are what the worker runs on; a nil Push or Ntfy turns that channel off.
type Deps struct {
	DB   *kitstore.DB
	Push webpush.Sender
	Ntfy *ntfy.Publisher
	Now  func() time.Time
	Log  *slog.Logger
}

// Worker opens, sends and settles reminders, one tick at a time.
type Worker struct {
	d    Deps
	last atomic.Int64 // the clock at the last tick, or at New before the first, in unix nanoseconds
}

func New(d Deps) *Worker {
	w := &Worker{d: d}
	w.last.Store(d.Now().UnixNano())
	return w
}

// Run marks the deliveries a stopped process left sending unconfirmed, then ticks at once and every ReminderTick
// until ctx ends, and returns nil.
func (w *Worker) Run(ctx context.Context) error {
	if n, err := store.MarkUnconfirmed(ctx, w.d.DB, w.d.Now()); err != nil {
		w.d.Log.WarnContext(ctx, "reminder step failed", slog.String("step", "mark_unconfirmed"),
			slog.String("error", kitstore.ErrorClass(err)))
	} else if n > 0 {
		w.d.Log.InfoContext(ctx, "reminder deliveries unconfirmed", slog.Int("count", n))
	}
	t := time.NewTicker(constants.ReminderTick)
	defer t.Stop()
	for {
		_ = w.Tick(ctx)
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}

// tick is one pass's state: each step's failure and the ntfy refusals are logged once.
type tick struct {
	ctx         context.Context
	log         *slog.Logger
	mu          sync.Mutex
	errs        []error
	failed      map[string]bool
	ntfyRefused int
	ntfyStatus  int
}

func (t *tick) fail(step string, err error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.errs = append(t.errs, err)
	if t.failed[step] || t.ctx.Err() != nil {
		return
	}
	t.failed[step] = true
	t.log.WarnContext(t.ctx, "reminder step failed", slog.String("step", step), slog.String("error", kitstore.ErrorClass(err)))
}

// Tick syncs every schedule, opens due deliveries, expires stale ones, sends what is claimable and records the tick;
// a step failing never skips the next. It returns every failure.
func (w *Worker) Tick(ctx context.Context) error {
	t := &tick{ctx: ctx, log: w.d.Log, failed: map[string]bool{}}
	now := w.d.Now()
	owners, err := store.ScheduleOwners(ctx, w.d.DB)
	if err != nil {
		t.fail("sync", err)
	}
	for _, id := range owners {
		if err := store.SyncAll(ctx, w.d.DB, id, now); err != nil {
			t.fail("sync", err)
		}
	}
	if _, err := store.OpenDue(ctx, w.d.DB, now, w.d.Push != nil, w.d.Ntfy != nil); err != nil {
		t.fail("open", err)
	}
	if _, err := store.ExpireDeliveries(ctx, w.d.DB, now, w.d.Push != nil, w.d.Ntfy != nil); err != nil {
		t.fail("expire", err)
	}
	w.deliver(t)
	if t.ntfyRefused > 0 {
		w.d.Log.WarnContext(ctx, "ntfy refused", slog.Int("status", t.ntfyStatus), slog.Int("count", t.ntfyRefused))
	}
	w.last.Store(now.UnixNano())
	return errors.Join(t.errs...)
}

// deliver runs ReminderSendConcurrency slots, each claiming one delivery at a time at the clock's reading: a hanging
// target holds one slot.
func (w *Worker) deliver(t *tick) {
	var wg sync.WaitGroup
	for range constants.ReminderSendConcurrency {
		wg.Go(func() {
			for t.ctx.Err() == nil {
				d, tg, ok, err := store.ClaimDelivery(t.ctx, w.d.DB, w.d.Now(), w.d.Push != nil, w.d.Ntfy != nil)
				if err != nil {
					t.fail("claim", err)
					return
				}
				if !ok {
					return
				}
				w.send(t, d, tg)
			}
		})
	}
	wg.Wait()
}

func (w *Worker) send(t *tick, d store.Delivery, tg store.Target) {
	started := time.Now()
	end := time.Unix(d.RemindAt, 0).Add(constants.ReminderWindow)
	state, status, retryAfter, quiet := "failed", 0, time.Duration(0), false
	switch d.Channel {
	case store.ChannelPush:
		r := w.d.Push.Send(t.ctx, webpush.Subscription{Endpoint: tg.Endpoint, P256dh: tg.P256dh, Auth: tg.Auth}, payload,
			end.Sub(w.d.Now()))
		status, retryAfter = r.Status, r.RetryAfter
		switch r.Outcome {
		case webpush.Sent:
			state = "sent"
		case webpush.Gone:
			state = "gone"
		case webpush.Retry:
			state = "retry"
		}
	case store.ChannelNtfy:
		r := w.d.Ntfy.Publish(t.ctx, tg.Topic)
		status, retryAfter = r.Status, r.RetryAfter
		switch r.Outcome {
		case ntfy.Sent:
			state = "sent"
		case ntfy.Retry:
			state = "retry"
		}
		if r.ConfigFault {
			t.mu.Lock()
			t.ntfyRefused++
			t.ntfyStatus = r.Status
			t.mu.Unlock()
			quiet = true
		}
	}
	// Cut off by shutdown with no answer, the service may hold the message: left sending, the next start marks it
	// unconfirmed.
	if t.ctx.Err() != nil && state == "retry" && status == 0 {
		return
	}
	now := w.d.Now()
	next := int64(0)
	if state == "retry" {
		switch {
		case d.Attempts > len(constants.ReminderRetryDelays):
			state = "failed"
		case max(retryAfter, constants.ReminderRetryDelays[d.Attempts-1]) >= end.Sub(now):
			state = "expired"
		default:
			state, next = "pending", now.Add(max(retryAfter, constants.ReminderRetryDelays[d.Attempts-1])).Unix()
		}
	}
	settle := func() error {
		ctx, cancel := context.WithCancel(context.WithoutCancel(t.ctx))
		defer cancel()
		defer context.AfterFunc(t.ctx, func() { time.AfterFunc(constants.ReminderSettleTimeout, cancel) })()
		return store.SettleDelivery(ctx, w.d.DB, d.ID, state, next, now)
	}
	// Retried once outside shutdown: a row left sending is only freed, as unconfirmed, by the next start.
	err := settle()
	if err != nil && !errors.Is(err, sql.ErrNoRows) && t.ctx.Err() == nil {
		err = settle()
	}
	if errors.Is(err, sql.ErrNoRows) {
		return
	}
	if err != nil {
		t.fail("settle", err)
		return
	}
	if quiet {
		return
	}
	w.d.Log.InfoContext(t.ctx, "reminder delivery", slog.String("delivery_id", d.ID),
		slog.String("occurrence_id", d.OccurrenceID), slog.String("user_id", d.UserID), slog.String("channel", d.Channel),
		slog.String("outcome", state), slog.Int("status", status), slog.Int("attempt", d.Attempts),
		slog.Int64("duration_ms", time.Since(started).Milliseconds()))
}

// Checks are reminder_worker (a tick within ReminderTickStale) and reminder_delivery (store.DeliveryHealthy).
func (w *Worker) Checks() []health.Check {
	return []health.Check{
		{Name: "reminder_worker", Func: func(context.Context) error {
			if w.d.Now().Sub(time.Unix(0, w.last.Load())) > constants.ReminderTickStale {
				return errors.New("reminders: no tick within the last minute")
			}
			return nil
		}},
		{Name: "reminder_delivery", Func: func(ctx context.Context) error {
			ok, err := store.DeliveryHealthy(ctx, w.d.DB, w.d.Now())
			if err != nil {
				return err
			}
			if !ok {
				return errors.New("reminders: a delivery is unsent or failed")
			}
			return nil
		}},
	}
}
