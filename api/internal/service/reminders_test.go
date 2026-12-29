package service_test

import (
	"context"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"database/sql"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/davcs86/homelab-tenant-kit/go/health"

	"github.com/davcs86/glpbuddy/api/internal/constants"
	"github.com/davcs86/glpbuddy/api/internal/ntfy"
	"github.com/davcs86/glpbuddy/api/internal/reminders"
	"github.com/davcs86/glpbuddy/api/internal/webpush"
	"github.com/davcs86/glpbuddy/api/internal/webpush/webpushtest"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

// reply is one answer of a fake server: a status with an optional Retry-After, given once the gate opens when held,
// or none until the request ends when hang.
type reply struct {
	status     int
	retryAfter string
	hang, held bool
}

var hang = reply{hang: true}

type request struct {
	path, ttl, click string
	body             []byte
}

// fakeServer answers each path from its queue, then with fallback, and records every request.
type fakeServer struct {
	srv      *httptest.Server
	mu       sync.Mutex
	queue    map[string][]reply
	fallback reply
	got      []request
	arrived  chan string
	release  chan struct{}
	gate     chan struct{}
}

func newFakeServer(t *testing.T, tls bool, ok int) *fakeServer {
	t.Helper()
	f := &fakeServer{queue: map[string][]reply{}, fallback: reply{status: ok}, arrived: make(chan string, 64),
		release: make(chan struct{}), gate: make(chan struct{})}
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		f.got = append(f.got, request{path: r.URL.Path, ttl: r.Header.Get("TTL"), click: r.Header.Get("Click"), body: body})
		a := f.fallback
		if q := f.queue[r.URL.Path]; len(q) > 0 {
			a, f.queue[r.URL.Path] = q[0], q[1:]
		}
		f.mu.Unlock()
		select {
		case f.arrived <- r.URL.Path:
		default:
		}
		if a.hang {
			select {
			case <-r.Context().Done():
			case <-f.release:
			}
			return
		}
		if a.held {
			select {
			case <-r.Context().Done():
				return
			case <-f.gate:
			}
		}
		if a.retryAfter != "" {
			w.Header().Set("Retry-After", a.retryAfter)
		}
		w.WriteHeader(a.status)
	})
	if tls {
		f.srv = httptest.NewTLSServer(h)
	} else {
		f.srv = httptest.NewServer(h)
	}
	t.Cleanup(func() {
		close(f.release)
		f.srv.Close()
	})
	return f
}

func (f *fakeServer) answer(path string, a ...reply) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.queue[path] = append(f.queue[path], a...)
}

// open lets every held request answer.
func (f *fakeServer) open() { close(f.gate) }

func (f *fakeServer) setFallback(a reply) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.fallback = a
}

func (f *fakeServer) requests(path string) []request {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []request
	for _, r := range f.got {
		if r.path == path {
			out = append(out, r)
		}
	}
	return out
}

// waitFor waits for a request to path.
func (f *fakeServer) waitFor(t *testing.T, path string, within time.Duration) {
	t.Helper()
	deadline := time.After(within)
	for {
		select {
		case p := <-f.arrived:
			if p == path {
				return
			}
		case <-deadline:
			t.Fatalf("no request to %s within %s", path, within)
		}
	}
}

// waitAny waits for n requests to any path.
func (f *fakeServer) waitAny(t *testing.T, n int, within time.Duration) {
	t.Helper()
	deadline := time.After(within)
	for range n {
		select {
		case <-f.arrived:
		case <-deadline:
			t.Fatalf("fewer than %d requests within %s", n, within)
		}
	}
}

// dialing is a client that reaches the TLS server whatever the URL's host, as push.example's push service.
func (f *fakeServer) dialing() *http.Client {
	tr := f.srv.Client().Transport.(*http.Transport).Clone()
	addr := f.srv.Listener.Addr().String()
	tr.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, network, addr)
	}
	tr.TLSClientConfig.ServerName = "example.com"
	return &http.Client{Transport: tr}
}

const vapidSubject = "https://glpbuddy.example"

// reminderEnv is a member with a daily 09:00 UTC schedule from 2026-03-16, set up at 08:00, with remind on, one device
// (https://push.example/s/1) and an ntfy topic.
type reminderEnv struct {
	env
	c                 *clock
	tk, userID, med   string
	push, ntfy        *fakeServer
	device            *apiv1.PushDevice
	key               *ecdh.PrivateKey
	auth              []byte
	topic, devicePath string
	vapid             *ecdsa.PrivateKey
	wlog              *syncBuffer
}

func at16(h, m, s int) time.Time { return time.Date(2026, 3, 16, h, m, s, 0, time.UTC) }

func newReminderEnv(t *testing.T, edit func(*apiv1.PutScheduleRequest)) *reminderEnv {
	t.Helper()
	e, c, tk := scheduleEnv(t, at16(8, 0, 0))
	r := &reminderEnv{env: e, c: c, tk: tk, userID: userNamed(t, e, "pat"), push: newFakeServer(t, true, http.StatusCreated),
		ntfy: newFakeServer(t, false, http.StatusOK), devicePath: "/s/1", wlog: &syncBuffer{}}
	r.med = addMed(t, e, tk, catalogMed("semaglutide-oral", "Rybelsus")).GetId()
	req := putReq(r.med, 1, "2026-03-16", "09:00", step(3000, 0))
	if edit != nil {
		edit(req)
	}
	put(t, e, tk, req)
	r.device, r.key, r.auth = registerDevice(t, e, tk, 1)
	on, err := e.client.EnableNtfy(context.Background(), as(tk, &apiv1.EnableNtfyRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	r.topic = on.Msg.GetTopic()
	if r.vapid, err = ecdsa.GenerateKey(elliptic.P256(), rand.Reader); err != nil {
		t.Fatal(err)
	}
	return r
}

// worker is a worker on r's database and clock; a channel argument false leaves that channel off.
func (r *reminderEnv) worker(t *testing.T, withPush, withNtfy bool) *reminders.Worker {
	t.Helper()
	d := reminders.Deps{DB: r.db, Now: r.c.now, Log: slog.New(slog.NewJSONHandler(r.wlog, nil))}
	if withPush {
		sig, err := webpush.NewSigner(r.vapid, vapidSubject)
		if err != nil {
			t.Fatal(err)
		}
		d.Push = webpush.NewSender(sig, r.c.now, webpush.WithHTTPClient(r.push.dialing()))
	}
	if withNtfy {
		d.Ntfy = ntfy.New(r.ntfy.srv.URL, "", vapidSubject+"/", ntfy.WithHTTPClient(r.ntfy.srv.Client()))
	}
	return reminders.New(d)
}

// remindTick sets the clock to at and runs one tick.
func (r *reminderEnv) remindTick(t *testing.T, w *reminders.Worker, at time.Time) {
	t.Helper()
	r.c.set(at)
	if err := w.Tick(context.Background()); err != nil {
		t.Fatalf("tick at %s: %v", at.Format(time.TimeOnly), err)
	}
}

func (r *reminderEnv) pushes() int    { return len(r.push.requests(r.devicePath)) }
func (r *reminderEnv) publishes() int { return len(r.ntfy.requests("/" + r.topic)) }

// states are the states of channel's deliveries, oldest reminder time first.
func (r *reminderEnv) states(t *testing.T, channel string) string {
	t.Helper()
	rows, err := r.db.Reader().Query(`SELECT state FROM reminder_deliveries WHERE channel = ? ORDER BY remind_at, created_at, id`, channel)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		out = append(out, s)
	}
	return strings.Join(out, ",")
}

func (r *reminderEnv) want(t *testing.T, what string, pushes, publishes int) {
	t.Helper()
	if got, gotN := r.pushes(), r.publishes(); got != pushes || gotN != publishes {
		t.Fatalf("%s: %d pushes and %d ntfy publishes, want %d and %d", what, got, gotN, pushes, publishes)
	}
}

func TestReminderSentOnceAtItsTime(t *testing.T) {
	r := newReminderEnv(t, nil)
	w := r.worker(t, true, true)
	r.remindTick(t, w, at16(8, 59, 0))
	r.want(t, "at 08:59", 0, 0)
	r.remindTick(t, w, at16(9, 0, 0))
	r.want(t, "at 09:00", 1, 1)
	got := r.push.requests(r.devicePath)[0]
	plain, err := webpushtest.Decrypt(got.body, r.key, r.auth)
	if err != nil || string(plain) != "Dose due" || got.ttl != "1800" {
		t.Fatalf("push body %q (%v), TTL %q; want Dose due with TTL 1800", plain, err, got.ttl)
	}
	if pub := r.ntfy.requests("/" + r.topic)[0]; string(pub.body) != "Dose due" || pub.click != vapidSubject+"/" {
		t.Fatalf("ntfy body %q, click %q", pub.body, pub.click)
	}
	r.remindTick(t, w, at16(9, 0, 30))
	r.remindTick(t, w, at16(9, 5, 0))
	r.want(t, "after 09:05", 1, 1)
	if r.states(t, "push") != "sent" || r.states(t, "ntfy") != "sent" {
		t.Fatalf("states %s and %s, want sent", r.states(t, "push"), r.states(t, "ntfy"))
	}
}

func TestNoSendAfterThirtyMinutes(t *testing.T) {
	late := newReminderEnv(t, nil)
	late.remindTick(t, late.worker(t, true, true), at16(9, 30, 0))
	late.want(t, "a first tick at 09:30", 0, 0)
	var n int
	if err := late.db.Reader().QueryRow(`SELECT count(*) FROM reminder_deliveries`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("%d delivery rows (%v), want none", n, err)
	}

	r := newReminderEnv(t, nil)
	r.push.setFallback(reply{status: http.StatusServiceUnavailable})
	w := r.worker(t, true, true)
	for i, step := range []struct {
		at     time.Time
		pushes int
	}{
		{at16(9, 0, 0), 1}, {at16(9, 0, 29), 1}, {at16(9, 0, 30), 2}, {at16(9, 2, 29), 2}, {at16(9, 2, 30), 3},
		{at16(9, 12, 29), 3}, {at16(9, 12, 30), 4}, {at16(9, 20, 0), 4},
	} {
		r.remindTick(t, w, step.at)
		if got := r.pushes(); got != step.pushes {
			t.Fatalf("step %d at %s: %d pushes, want %d", i, step.at.Format(time.TimeOnly), got, step.pushes)
		}
	}
	if got := r.states(t, "push"); got != "failed" {
		t.Fatalf("push state %s after four 503s, want failed", got)
	}

	ra := newReminderEnv(t, nil)
	ra.push.answer(ra.devicePath, reply{status: http.StatusServiceUnavailable, retryAfter: "1800"})
	w = ra.worker(t, true, true)
	for _, at := range []time.Time{at16(9, 0, 0), at16(9, 0, 30), at16(9, 15, 0), at16(9, 29, 59), at16(9, 30, 0)} {
		ra.remindTick(t, w, at)
	}
	if ra.pushes() != 1 || ra.states(t, "push") != "expired" {
		t.Fatalf("Retry-After past the window: %d pushes, state %s; want 1 and expired", ra.pushes(), ra.states(t, "push"))
	}
}

func TestCancelledBeatsExpiredWhileWaitingOnRetryAfter(t *testing.T) {
	r := newReminderEnv(t, nil)
	r.push.answer(r.devicePath, reply{status: http.StatusServiceUnavailable, retryAfter: "1799"})
	w := r.worker(t, true, true)
	checks := w.Checks()
	r.remindTick(t, w, at16(9, 0, 0))
	r.c.set(at16(9, 5, 0))
	logDose(t, r.env, r.tk, doseAt(r.med, at16(9, 5, 0), 3000, apiv1.Site_SITE_UNSPECIFIED))
	r.remindTick(t, w, at16(9, 30, 0))
	if r.pushes() != 1 || r.states(t, "push") != "cancelled" {
		t.Fatalf("dose logged while waiting: %d pushes, state %s; want 1 and cancelled", r.pushes(), r.states(t, "push"))
	}
	if err := checkAt(r, checks, "reminder_delivery", at16(9, 31, 0)); err != nil {
		t.Fatalf("a cancelled reminder fails reminder_delivery: %v", err)
	}
}

func TestGoneRemovesTheDevice(t *testing.T) {
	for _, status := range []int{http.StatusGone, http.StatusNotFound} {
		r := newReminderEnv(t, nil)
		r.push.answer(r.devicePath, reply{status: status})
		r.remindTick(t, r.worker(t, true, true), at16(9, 0, 0))
		if got := notificationSettings(t, r.env, r.tk).GetDevices(); len(got) != 0 {
			t.Fatalf("%d: devices %v, want none", status, got)
		}
		if got := r.states(t, "push"); got != "gone" {
			t.Fatalf("%d: push state %s, want gone", status, got)
		}
	}
}

func TestSettledOccurrenceCancels(t *testing.T) {
	r := newReminderEnv(t, nil)
	w := r.worker(t, true, true)
	r.c.set(at16(8, 50, 0))
	logDose(t, r.env, r.tk, doseAt(r.med, at16(8, 50, 0), 3000, apiv1.Site_SITE_UNSPECIFIED))
	r.remindTick(t, w, at16(9, 0, 0))
	r.want(t, "a dose at 08:50", 0, 0)

	settle := map[string]func(r *reminderEnv){
		"a dose": func(r *reminderEnv) {
			logDose(t, r.env, r.tk, doseAt(r.med, at16(9, 0, 10), 3000, apiv1.Site_SITE_UNSPECIFIED))
		},
		"a skip": func(r *reminderEnv) {
			id := upcoming(t, r.env, r.tk, r.med)[0].GetId()
			if _, err := r.client.SkipOccurrence(context.Background(), as(r.tk, &apiv1.SkipOccurrenceRequest{Id: id})); err != nil {
				t.Fatal(err)
			}
		},
	}
	for name, f := range settle {
		r := newReminderEnv(t, nil)
		r.push.answer(r.devicePath, reply{status: http.StatusServiceUnavailable})
		w := r.worker(t, true, true)
		r.remindTick(t, w, at16(9, 0, 0))
		r.c.set(at16(9, 0, 10))
		f(r)
		r.remindTick(t, w, at16(9, 0, 30))
		if r.pushes() != 1 || r.states(t, "push") != "cancelled" {
			t.Fatalf("%s at 09:00:10: %d pushes, state %s; want 1 and cancelled", name, r.pushes(), r.states(t, "push"))
		}
	}
}

func TestDisabledPersonGetsNone(t *testing.T) {
	r := newReminderEnv(t, nil)
	r.push.answer(r.devicePath, reply{status: http.StatusServiceUnavailable})
	w := r.worker(t, true, true)
	r.remindTick(t, w, at16(9, 0, 0))
	if _, err := r.db.Writer().Exec(`UPDATE users SET disabled = 1 WHERE id = ?`, r.userID); err != nil {
		t.Fatal(err)
	}
	r.remindTick(t, w, at16(9, 0, 30))
	r.want(t, "after disabling", 1, 1)
	if got := r.states(t, "push"); got != "cancelled" {
		t.Fatalf("push state %s, want cancelled", got)
	}
	tomorrow := at16(9, 0, 0).AddDate(0, 0, 1)
	r.remindTick(t, w, tomorrow)
	r.want(t, "tomorrow", 1, 1)
	var n int
	if err := r.db.Reader().QueryRow(`SELECT count(*) FROM reminder_deliveries WHERE due_at = ?`, tomorrow.Unix()).Scan(&n); err != nil || n != 0 {
		t.Fatalf("%d deliveries opened tomorrow (%v), want none", n, err)
	}
}

func TestRemindOffAndPausedSendNothing(t *testing.T) {
	off := newReminderEnv(t, func(req *apiv1.PutScheduleRequest) { req.Remind = false })
	off.remindTick(t, off.worker(t, true, true), at16(9, 0, 0))
	off.want(t, "remind off", 0, 0)

	paused := newReminderEnv(t, nil)
	if _, err := paused.client.PauseSchedule(context.Background(), as(paused.tk, &apiv1.PauseScheduleRequest{MedicationId: paused.med})); err != nil {
		t.Fatal(err)
	}
	paused.remindTick(t, paused.worker(t, true, true), at16(9, 0, 0))
	paused.want(t, "paused", 0, 0)
}

func TestSecondReminder(t *testing.T) {
	three := func(req *apiv1.PutScheduleRequest) { req.SecondReminderHours = 3 }
	r := newReminderEnv(t, three)
	w := r.worker(t, true, false)
	for _, at := range []time.Time{at16(9, 0, 0), at16(11, 59, 0), at16(12, 0, 0), at16(12, 0, 30)} {
		r.remindTick(t, w, at)
	}
	if r.pushes() != 2 || r.states(t, "push") != "sent,sent" {
		t.Fatalf("second reminder after 3 hours: %d pushes, %s; want 09:00 and 12:00", r.pushes(), r.states(t, "push"))
	}

	dosed := newReminderEnv(t, three)
	w = dosed.worker(t, true, false)
	dosed.remindTick(t, w, at16(9, 0, 0))
	dosed.c.set(at16(10, 0, 0))
	logDose(t, dosed.env, dosed.tk, doseAt(dosed.med, at16(10, 0, 0), 3000, apiv1.Site_SITE_UNSPECIFIED))
	dosed.remindTick(t, w, at16(12, 0, 0))
	if dosed.pushes() != 1 {
		t.Fatalf("a dose at 10:00: %d pushes, want only 09:00's", dosed.pushes())
	}

	moved := newReminderEnv(t, three)
	w = moved.worker(t, true, false)
	moved.remindTick(t, w, at16(9, 0, 0))
	moved.c.set(at16(10, 0, 0))
	four := putReq(moved.med, 1, "2026-03-16", "09:00", step(3000, 0))
	four.SecondReminderHours = 4
	put(t, moved.env, moved.tk, four)
	moved.remindTick(t, w, at16(12, 0, 0))
	if moved.pushes() != 1 {
		t.Fatalf("changed to 4 hours: %d pushes at 12:00, want none then", moved.pushes()-1)
	}
	moved.remindTick(t, w, at16(13, 0, 0))
	if moved.pushes() != 2 {
		t.Fatalf("changed to 4 hours: %d pushes by 13:00, want 09:00's and 13:00's", moved.pushes())
	}
}

func TestMovedOccurrenceRemindsAtItsNewTime(t *testing.T) {
	r := newReminderEnv(t, nil)
	w := r.worker(t, true, false)
	r.remindTick(t, w, at16(9, 0, 0))
	r.c.set(at16(10, 0, 0))
	put(t, r.env, r.tk, putReq(r.med, 1, "2026-03-16", "18:00", step(3000, 0)))
	if due := dueAt(upcoming(t, r.env, r.tk, r.med)[0]); !due.Equal(at16(18, 0, 0)) {
		t.Fatalf("today's dose is due at %s, want 18:00", due)
	}
	r.remindTick(t, w, at16(17, 59, 0))
	if r.pushes() != 1 {
		t.Fatalf("%d pushes before 18:00, want 09:00's only", r.pushes())
	}
	r.remindTick(t, w, at16(18, 0, 0))
	r.remindTick(t, w, at16(18, 0, 30))
	if r.pushes() != 2 || r.states(t, "push") != "sent,sent" {
		t.Fatalf("%d pushes, %s; want 09:00's and one at 18:00", r.pushes(), r.states(t, "push"))
	}
}

func TestChannelsAreIndependent(t *testing.T) {
	r := newReminderEnv(t, nil)
	r.push.setFallback(hang)
	w := r.worker(t, true, true)
	r.c.set(at16(9, 0, 0))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- w.Tick(ctx) }()
	r.ntfy.waitFor(t, "/"+r.topic, constants.NtfySendTimeout)
	r.push.waitFor(t, r.devicePath, constants.PushSendTimeout)
	for deadline := time.Now().Add(constants.NtfySendTimeout); r.states(t, "ntfy") != "sent" && time.Now().Before(deadline); {
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	<-done
	if r.states(t, "ntfy") != "sent" {
		t.Fatalf("ntfy state %s beside a hanging push, want sent", r.states(t, "ntfy"))
	}

	r = newReminderEnv(t, nil)
	r.ntfy.answer("/"+r.topic, reply{status: http.StatusInternalServerError})
	w = r.worker(t, true, true)
	r.remindTick(t, w, at16(9, 0, 0))
	r.want(t, "ntfy answering 500", 1, 1)
	r.remindTick(t, w, at16(9, 0, 30))
	r.want(t, "ntfy retried", 1, 2)
	if r.states(t, "push") != "sent" || r.states(t, "ntfy") != "sent" {
		t.Fatalf("states %s and %s, want sent", r.states(t, "push"), r.states(t, "ntfy"))
	}

	r = newReminderEnv(t, nil)
	r.ntfy.answer("/"+r.topic, reply{status: http.StatusUnauthorized})
	w = r.worker(t, true, true)
	r.remindTick(t, w, at16(9, 0, 0))
	r.remindTick(t, w, at16(9, 0, 30))
	r.want(t, "ntfy answering 401", 1, 1)
	if r.states(t, "ntfy") != "failed" {
		t.Fatalf("ntfy state %s after a 401, want failed", r.states(t, "ntfy"))
	}
	var refused []string
	for _, line := range strings.Split(r.wlog.String(), "\n") {
		if strings.Contains(line, "ntfy refused") {
			refused = append(refused, line)
		}
	}
	if len(refused) != 1 || !strings.Contains(refused[0], `"status":401`) || strings.Contains(refused[0], r.topic) {
		t.Fatalf("ntfy refused lines %q, want one with status 401 and no topic", refused)
	}
}

func TestNoDuplicateAfterRestartMidSend(t *testing.T) {
	r := newReminderEnv(t, nil)
	r.push.setFallback(hang)
	w := r.worker(t, true, false)
	r.c.set(at16(9, 0, 0))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- w.Tick(ctx) }()
	r.push.waitFor(t, r.devicePath, constants.PushSendTimeout)
	cancel()
	<-done
	if got := r.states(t, "push"); got != "sending" {
		t.Fatalf("state %s after a send cut off, want sending", got)
	}

	r.push.setFallback(reply{status: http.StatusCreated})
	r.c.set(at16(9, 0, 30))
	again := r.worker(t, true, false)
	r.c.set(at16(9, 1, 31))
	ctx, cancel = context.WithCancel(context.Background())
	done = make(chan error, 1)
	go func() { done <- again.Run(ctx) }()
	workerCheck := again.Checks()[0]
	for deadline := time.Now().Add(5 * time.Second); workerCheck.Func(context.Background()) != nil; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the restarted worker never ticked")
		}
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := r.states(t, "push"); got != "unconfirmed" {
		t.Fatalf("state %s after the restart, want unconfirmed", got)
	}
	var settled, updated int64
	if err := r.db.Reader().QueryRow(`SELECT coalesce(settled_at, 0), updated_at FROM reminder_deliveries`).Scan(&settled, &updated); err != nil ||
		settled != at16(9, 1, 31).Unix() || updated != settled {
		t.Fatalf("settled_at %d, updated_at %d (%v); want both the restart's 09:01:31", settled, updated, err)
	}
	r.remindTick(t, again, at16(9, 2, 0))
	r.remindTick(t, again, at16(9, 5, 0))
	if r.pushes() != 1 || r.states(t, "push") != "unconfirmed" {
		t.Fatalf("%d pushes, state %s; want the cut-off one only", r.pushes(), r.states(t, "push"))
	}
}

func TestRunStopsPromptlyWithAHangingPushService(t *testing.T) {
	r := newReminderEnv(t, nil)
	r.push.setFallback(hang)
	w := r.worker(t, true, true)
	r.c.set(at16(9, 0, 0))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- w.Run(ctx) }()
	r.push.waitFor(t, r.devicePath, constants.PushSendTimeout)
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run: %v, want nil", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run still running 3 s after cancellation")
	}
}

func TestOnlyConfiguredChannelsOpen(t *testing.T) {
	r := newReminderEnv(t, nil)
	r.remindTick(t, r.worker(t, false, true), at16(9, 0, 0))
	if r.states(t, "push") != "" || r.states(t, "ntfy") != "sent" {
		t.Fatalf("push off: push %q, ntfy %q; want no push row", r.states(t, "push"), r.states(t, "ntfy"))
	}
	r = newReminderEnv(t, nil)
	r.remindTick(t, r.worker(t, true, false), at16(9, 0, 0))
	if r.states(t, "push") != "sent" || r.states(t, "ntfy") != "" {
		t.Fatalf("ntfy off: push %q, ntfy %q; want no ntfy row", r.states(t, "push"), r.states(t, "ntfy"))
	}
}

func checkAt(r *reminderEnv, checks []health.Check, name string, at time.Time) error {
	r.c.set(at)
	for _, c := range checks {
		if c.Name == name {
			return c.Func(context.Background())
		}
	}
	return nil
}

func TestReminderChecks(t *testing.T) {
	r := newReminderEnv(t, nil)
	r.push.answer(r.devicePath, reply{status: http.StatusServiceUnavailable, retryAfter: "1200"})
	r.c.set(at16(8, 59, 0))
	w := r.worker(t, true, true)
	checks := w.Checks()
	if checkAt(r, checks, "reminder_worker", at16(8, 59, 59)) != nil || checkAt(r, checks, "reminder_worker", at16(9, 0, 1)) == nil {
		t.Fatal("before the first tick, reminder_worker reads the worker's creation")
	}
	r.remindTick(t, w, at16(9, 0, 0))
	if checkAt(r, checks, "reminder_worker", at16(9, 1, 0)) != nil || checkAt(r, checks, "reminder_worker", at16(9, 1, 1)) == nil {
		t.Fatal("reminder_worker passes 60 s after a tick and fails at 61 s")
	}
	if checkAt(r, checks, "reminder_delivery", at16(9, 14, 59)) != nil || checkAt(r, checks, "reminder_delivery", at16(9, 15, 0)) == nil {
		t.Fatal("reminder_delivery fails at 09:15 while a delivery waits on Retry-After, not before")
	}

	failed := newReminderEnv(t, nil)
	failed.push.setFallback(reply{status: http.StatusServiceUnavailable})
	w = failed.worker(t, true, true)
	checks = w.Checks()
	for _, at := range []time.Time{at16(9, 0, 0), at16(9, 0, 30), at16(9, 2, 30), at16(9, 12, 30)} {
		failed.remindTick(t, w, at)
	}
	if failed.states(t, "push") != "failed" {
		t.Fatalf("push state %s, want failed", failed.states(t, "push"))
	}
	if checkAt(failed, checks, "reminder_delivery", at16(9, 27, 30)) == nil || checkAt(failed, checks, "reminder_delivery", at16(9, 28, 0)) != nil {
		t.Fatal("reminder_delivery fails until 15 minutes after the failure and passes after")
	}

	gone := newReminderEnv(t, nil)
	gone.push.answer(gone.devicePath, reply{status: http.StatusGone})
	w = gone.worker(t, true, true)
	checks = w.Checks()
	gone.remindTick(t, w, at16(9, 0, 0))
	for _, at := range []time.Time{at16(9, 0, 30), at16(9, 16, 0)} {
		if err := checkAt(gone, checks, "reminder_delivery", at); err != nil {
			t.Fatalf("a gone delivery fails reminder_delivery at %s", at.Format(time.TimeOnly))
		}
	}
}

func TestFailedReminderStepLogsItsClass(t *testing.T) {
	r := newReminderEnv(t, nil)
	if _, err := r.db.Writer().Exec(`DROP TABLE reminder_deliveries`); err != nil {
		t.Fatal(err)
	}
	w := r.worker(t, true, false)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- w.Run(ctx) }()
	steps := []string{"mark_unconfirmed", "expire", "claim"}
	last := `"step":"` + steps[len(steps)-1] + `"`
	for deadline := time.Now().Add(5 * time.Second); !strings.Contains(r.wlog.String(), last) && time.Now().Before(deadline); {
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("Run: %v", err)
	}
	logged := r.wlog.String()
	for _, step := range steps {
		if !strings.Contains(logged, `"step":"`+step+`","error":"sqlite_1"`) {
			t.Errorf("step %s: its error's class is not logged: %s", step, logged)
		}
	}
	if strings.Contains(logged, "no such table") {
		t.Errorf("the worker log holds an error's own text: %s", logged)
	}
}

func TestReminderLogsCarryNoSecrets(t *testing.T) {
	r := newReminderEnv(t, nil)
	_, _, _ = registerDevice(t, r.env, r.tk, 2)
	r.push.answer(r.devicePath, reply{status: http.StatusServiceUnavailable}, reply{status: http.StatusCreated})
	r.push.answer("/s/2", reply{status: http.StatusGone})
	r.ntfy.answer("/"+r.topic, reply{status: http.StatusUnauthorized})
	w := r.worker(t, true, true)
	r.remindTick(t, w, at16(9, 0, 0))
	r.remindTick(t, w, at16(9, 0, 30))
	if r.states(t, "push") != "gone,sent" && r.states(t, "push") != "sent,gone" {
		t.Fatalf("push states %s, want one sent and one gone", r.states(t, "push"))
	}
	if !strings.Contains(r.wlog.String(), `"outcome":"sent"`) {
		t.Fatalf("the worker logged no outcome: %s", r.wlog.String())
	}
	vapidRaw, err := r.vapid.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	secrets := []string{"push.example", "/s/1", "/s/2", b64url.EncodeToString(r.key.PublicKey().Bytes()), b64url.EncodeToString(r.auth),
		r.topic, webpush.PublicKey(r.vapid), b64url.EncodeToString(vapidRaw), "Dose due"}
	for name, logs := range map[string]string{"service": r.log.String(), "worker": r.wlog.String()} {
		for _, secret := range secrets {
			if strings.Contains(logs, secret) {
				t.Errorf("the %s log holds %q: %s", name, secret, logs)
			}
		}
	}
}

func TestChangedSecondReminderWhileRetryingRemindsAtItsNewTime(t *testing.T) {
	r := newReminderEnv(t, func(req *apiv1.PutScheduleRequest) { req.SecondReminderHours = 3 })
	r.push.answer(r.devicePath, reply{status: http.StatusCreated}, reply{status: http.StatusServiceUnavailable})
	w := r.worker(t, true, false)
	r.remindTick(t, w, at16(9, 0, 0))
	r.remindTick(t, w, at16(12, 0, 0))
	r.c.set(at16(12, 0, 10))
	four := putReq(r.med, 1, "2026-03-16", "09:00", step(3000, 0))
	four.SecondReminderHours = 4
	put(t, r.env, r.tk, four)
	for _, at := range []time.Time{at16(12, 0, 30), at16(12, 59, 0), at16(13, 0, 0), at16(13, 0, 30)} {
		r.remindTick(t, w, at)
	}
	if r.pushes() != 3 || r.states(t, "push") != "sent,sent" {
		t.Fatalf("%d push requests, states %s; want 09:00's, 12:00's 503 and 13:00's, the last two one row sent at 13:00",
			r.pushes(), r.states(t, "push"))
	}
}

func TestUndoneDoseReopensTheReminder(t *testing.T) {
	r := newReminderEnv(t, nil)
	r.push.answer(r.devicePath, reply{status: http.StatusServiceUnavailable})
	w := r.worker(t, true, false)
	r.remindTick(t, w, at16(9, 0, 0))
	r.c.set(at16(9, 0, 10))
	dose := logDose(t, r.env, r.tk, doseAt(r.med, at16(9, 0, 10), 3000, apiv1.Site_SITE_UNSPECIFIED))
	r.remindTick(t, w, at16(9, 0, 30))
	if r.states(t, "push") != "cancelled" {
		t.Fatalf("state %s after the dose, want cancelled", r.states(t, "push"))
	}
	r.c.set(at16(9, 1, 0))
	if _, err := r.client.DeleteDose(context.Background(), as(r.tk, &apiv1.DeleteDoseRequest{Id: dose.GetId()})); err != nil {
		t.Fatal(err)
	}
	r.remindTick(t, w, at16(9, 1, 30))
	r.remindTick(t, w, at16(9, 3, 0))
	if r.pushes() != 2 || r.states(t, "push") != "sent" {
		t.Fatalf("%d push requests, state %s; want the 503 and one sent after the dose was deleted", r.pushes(), r.states(t, "push"))
	}
}

func TestSentSecondReminderIsNotSentAgainAfterAChange(t *testing.T) {
	r := newReminderEnv(t, func(req *apiv1.PutScheduleRequest) { req.SecondReminderHours = 3 })
	w := r.worker(t, true, false)
	r.remindTick(t, w, at16(9, 0, 0))
	r.remindTick(t, w, at16(12, 0, 0))
	r.c.set(at16(12, 30, 0))
	four := putReq(r.med, 1, "2026-03-16", "09:00", step(3000, 0))
	four.SecondReminderHours = 4
	put(t, r.env, r.tk, four)
	r.remindTick(t, w, at16(13, 0, 0))
	r.remindTick(t, w, at16(13, 0, 30))
	if r.pushes() != 2 || r.states(t, "push") != "sent,sent" {
		t.Fatalf("%d pushes, states %s; want 09:00's and 12:00's only", r.pushes(), r.states(t, "push"))
	}
}

func TestPauseAndResumeDoNotRemindTwice(t *testing.T) {
	r := newReminderEnv(t, nil)
	w := r.worker(t, true, false)
	r.remindTick(t, w, at16(9, 0, 0))
	ctx := context.Background()
	r.c.set(at16(9, 5, 0))
	if _, err := r.client.PauseSchedule(ctx, as(r.tk, &apiv1.PauseScheduleRequest{MedicationId: r.med})); err != nil {
		t.Fatal(err)
	}
	r.c.set(at16(9, 10, 0))
	if _, err := r.client.ResumeSchedule(ctx, as(r.tk, &apiv1.ResumeScheduleRequest{MedicationId: r.med})); err != nil {
		t.Fatal(err)
	}
	if due := dueAt(upcoming(t, r.env, r.tk, r.med)[0]); !due.Equal(at16(9, 0, 0)) {
		t.Fatalf("after resuming, the next dose is due at %s, want today's 09:00 again", due)
	}
	r.remindTick(t, w, at16(9, 10, 0))
	r.remindTick(t, w, at16(9, 10, 30))
	if r.pushes() != 1 || r.states(t, "push") != "sent" {
		t.Fatalf("%d pushes, states %s; want 09:00's once, its row kept", r.pushes(), r.states(t, "push"))
	}
}

func TestClaimReadsTheClock(t *testing.T) {
	r := newReminderEnv(t, nil)
	for n := 2; n <= constants.ReminderSendConcurrency+1; n++ {
		registerDevice(t, r.env, r.tk, n)
	}
	r.push.setFallback(reply{status: http.StatusCreated, held: true})
	w := r.worker(t, true, false)
	r.c.set(at16(9, 0, 0))
	done := make(chan error, 1)
	go func() { done <- w.Tick(context.Background()) }()
	r.push.waitAny(t, constants.ReminderSendConcurrency, constants.PushSendTimeout)
	r.c.set(at16(9, 30, 0))
	r.push.open()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	states := r.states(t, "push")
	if n := len(r.push.requests(r.devicePath)); strings.Count(states, "sent") != constants.ReminderSendConcurrency ||
		strings.Count(states, "expired") != 1 {
		t.Fatalf("states %s (device 1 got %d), want the slots' sends sent and the one claimed at 09:30 expired", states, n)
	}
	var total int
	for n := 1; n <= constants.ReminderSendConcurrency+1; n++ {
		total += len(r.push.requests(fmt.Sprintf("/s/%d", n)))
	}
	if total != constants.ReminderSendConcurrency {
		t.Fatalf("%d pushes, want %d: none once the window ended", total, constants.ReminderSendConcurrency)
	}
}

func TestSettleIsRetriedOnce(t *testing.T) {
	r := newReminderEnv(t, nil)
	r.push.setFallback(reply{status: http.StatusCreated, held: true})
	w := r.worker(t, true, false)
	r.c.set(at16(9, 0, 0))
	// A second connection holds the write lock past the store's busy timeout, so the first settle fails with
	// SQLITE_BUSY; it is released while the retry waits.
	var file string
	if err := r.db.Reader().QueryRow(`SELECT file FROM pragma_database_list WHERE name = 'main'`).Scan(&file); err != nil {
		t.Fatal(err)
	}
	var busyMS int
	if err := r.db.Writer().QueryRow(`PRAGMA busy_timeout`).Scan(&busyMS); err != nil || busyMS <= 0 {
		t.Fatalf("writer busy_timeout %d, %v", busyMS, err)
	}
	busy := time.Duration(busyMS) * time.Millisecond
	other, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=busy_timeout(%d)", file, busyMS))
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	conn, err := other.Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	done := make(chan error, 1)
	go func() { done <- w.Tick(context.Background()) }()
	r.push.waitFor(t, r.devicePath, constants.PushSendTimeout)
	if _, err := conn.ExecContext(context.Background(), "BEGIN IMMEDIATE"); err != nil {
		t.Fatal(err)
	}
	r.push.open()
	time.Sleep(busy + time.Second)
	if _, err := conn.ExecContext(context.Background(), "ROLLBACK"); err != nil {
		t.Fatal(err)
	}
	<-done
	if got := r.states(t, "push"); got != "sent" {
		t.Fatalf("state %s after one failed settle, want sent", got)
	}
}

func TestSettleWaitsForABusyWriterOutsideShutdown(t *testing.T) {
	r := newReminderEnv(t, nil)
	r.push.setFallback(reply{status: http.StatusCreated, held: true})
	w := r.worker(t, true, false)
	r.c.set(at16(9, 0, 0))
	done := make(chan error, 1)
	go func() { done <- w.Tick(context.Background()) }()
	r.push.waitFor(t, r.devicePath, constants.PushSendTimeout)
	tx, err := r.db.Writer().BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	r.push.open()
	time.Sleep(2*constants.ReminderSettleTimeout + time.Second)
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	<-done
	if got := r.states(t, "push"); got != "sent" {
		t.Fatalf("state %s after a writer busy past two settle timeouts, want sent", got)
	}
}

func TestSettleGivesUpWithinTheCapOnceShutdownBegan(t *testing.T) {
	r := newReminderEnv(t, nil)
	r.push.setFallback(reply{status: http.StatusCreated, held: true})
	w := r.worker(t, true, false)
	r.c.set(at16(9, 0, 0))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- w.Run(ctx) }()
	r.push.waitFor(t, r.devicePath, constants.PushSendTimeout)
	tx, err := r.db.Writer().BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	released := false
	release := func() {
		if !released {
			released = true
			if err := tx.Rollback(); err != nil {
				t.Error(err)
			}
		}
	}
	defer release()
	r.push.open()
	time.Sleep(500 * time.Millisecond)
	started := time.Now()
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run: %v, want nil", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run still running 5 s after cancellation with the writer held")
	}
	if took := time.Since(started); took > constants.ReminderSettleTimeout+time.Second {
		t.Fatalf("Run took %s after cancellation, want within the settle cap %s plus a second", took, constants.ReminderSettleTimeout)
	}
	release()
	if got := r.states(t, "push"); got != "sending" {
		t.Fatalf("state %s after a settle abandoned at shutdown, want sending", got)
	}
}
