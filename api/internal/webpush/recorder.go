package webpush

import (
	"context"
	"net/http"
	"sync"
	"time"
)

// Recorder is the GLPB_ALLOW_FAKE_PUSH sender: it counts each send, answers Sent and calls nothing.
type Recorder struct {
	mu sync.Mutex
	n  int
}

var _ Sender = (*Recorder)(nil)

func (r *Recorder) Send(context.Context, Subscription, []byte, time.Duration) Result {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.n++
	return Result{Outcome: Sent, Status: http.StatusCreated}
}

func (r *Recorder) Count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.n
}
