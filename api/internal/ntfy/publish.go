// Package ntfy publishes a reminder to an ntfy topic.
package ntfy

import (
	"context"
	"errors"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/davcs86/glpbuddy/api/internal/constants"
)

// message is the whole body: a reminder says "Dose due" and nothing else.
const message = "Dose due"

// Outcome starts at 1 so a zero Result never reads as Sent.
type Outcome int

const (
	Sent Outcome = iota + 1
	Retry
	Failed
)

// Result carries no text, so no topic or token can leave through it; ConfigFault marks a 401 or 403.
type Result struct {
	Outcome     Outcome
	Status      int
	RetryAfter  time.Duration
	ConfigFault bool
}

type Publisher struct {
	base, token, click string
	client             *http.Client
}

type Option func(*Publisher)

// WithHTTPClient replaces the client: tests only.
func WithHTTPClient(c *http.Client) Option { return func(p *Publisher) { p.client = c } }

func New(baseURL, token, click string, opts ...Option) *Publisher {
	p := &Publisher{base: strings.TrimRight(baseURL, "/"), token: token, click: click}
	for _, o := range opts {
		o(p)
	}
	c := &http.Client{}
	if p.client != nil {
		cp := *p.client
		c = &cp
	}
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	p.client = c
	return p
}

func (p *Publisher) Publish(ctx context.Context, topic string) Result {
	ctx, cancel := context.WithTimeout(ctx, constants.NtfySendTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.base+"/"+url.PathEscape(topic), strings.NewReader(message))
	if err != nil {
		return Result{Outcome: Failed}
	}
	req.Header.Set("Title", message)
	if p.token != "" {
		req.Header.Set("Authorization", "Bearer "+p.token)
	}
	if p.click != "" {
		req.Header.Set("Click", p.click)
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return Result{Outcome: Retry}
	}
	defer resp.Body.Close()
	_, _ = io.CopyN(io.Discard, resp.Body, constants.OutboundResponseMaxBytes)
	r := Result{Status: resp.StatusCode}
	switch c := resp.StatusCode; {
	case c >= 200 && c < 300:
		r.Outcome = Sent
	case c == http.StatusTooManyRequests || c >= 500:
		r.Outcome = Retry
		r.RetryAfter = retryAfter(resp.Header.Get("Retry-After"), time.Now())
	case c == http.StatusUnauthorized || c == http.StatusForbidden:
		r.Outcome, r.ConfigFault = Failed, true
	default:
		r.Outcome = Failed
	}
	return r
}

// retryAfter reads delta-seconds or an HTTP date; 0 when absent, unreadable or past.
func retryAfter(v string, now time.Time) time.Duration {
	if n, err := strconv.ParseUint(v, 10, 64); err == nil {
		if n > math.MaxInt64/uint64(time.Second) {
			return math.MaxInt64
		}
		return time.Duration(n) * time.Second
	} else if errors.Is(err, strconv.ErrRange) {
		return math.MaxInt64
	}
	if t, err := http.ParseTime(v); err == nil {
		return max(0, t.Sub(now))
	}
	return 0
}
