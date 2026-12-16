package webpush

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"errors"
	"io"
	"math"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"time"

	"github.com/davcs86/glpbuddy/api/internal/constants"
)

type Subscription struct{ Endpoint, P256dh, Auth string }

// Outcome starts at 1 so a zero Result never reads as Sent.
type Outcome int

const (
	Sent Outcome = iota + 1
	Gone
	Retry
	Failed
)

// Result carries no text, so no endpoint, key or payload can leave through it.
type Result struct {
	Outcome    Outcome
	Status     int
	RetryAfter time.Duration
}

type Sender interface {
	Send(ctx context.Context, sub Subscription, payload []byte, ttl time.Duration) Result
}

// Resolver is satisfied by *net.Resolver.
type Resolver interface {
	LookupNetIP(ctx context.Context, network, host string) ([]netip.Addr, error)
}

type Option func(*sender)

// WithHTTPClient replaces the client and with it the dialer's address check: tests only.
func WithHTTPClient(c *http.Client) Option { return func(s *sender) { s.client = c } }

func WithResolver(r Resolver) Option { return func(s *sender) { s.resolver = r } }

var (
	errBlocked   = errors.New("webpush: refused a non-public address")
	errNoAddress = errors.New("webpush: the host has no address")
)

type sender struct {
	sig      *Signer
	now      func() time.Time
	resolver Resolver
	client   *http.Client
}

func NewSender(sig *Signer, now func() time.Time, opts ...Option) Sender {
	s := &sender{sig: sig, now: now, resolver: net.DefaultResolver}
	for _, o := range opts {
		o(s)
	}
	c := &http.Client{Transport: &http.Transport{
		DialContext:            (&publicDialer{resolver: s.resolver}).DialContext,
		ForceAttemptHTTP2:      true,
		TLSHandshakeTimeout:    constants.PushSendTimeout,
		IdleConnTimeout:        constants.OutboundIdleConnTimeout,
		MaxIdleConnsPerHost:    constants.OutboundMaxIdleConnsPerHost,
		MaxConnsPerHost:        constants.OutboundMaxConnsPerHost,
		MaxResponseHeaderBytes: constants.OutboundMaxResponseHeaderBytes,
	}}
	if s.client != nil {
		cp := *s.client
		c = &cp
	}
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	s.client = c
	return s
}

func (s *sender) Send(ctx context.Context, sub Subscription, payload []byte, ttl time.Duration) Result {
	ua, auth, err := ParseKeys(sub.P256dh, sub.Auth)
	if err != nil {
		return Result{Outcome: Failed}
	}
	as, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return Result{Outcome: Failed}
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return Result{Outcome: Failed}
	}
	body, err := encrypt(payload, ua, auth, as, salt)
	if err != nil {
		return Result{Outcome: Failed}
	}
	authz, err := s.sig.Authorization(sub.Endpoint, s.now())
	if err != nil {
		return Result{Outcome: Failed}
	}
	ctx, cancel := context.WithTimeout(ctx, constants.PushSendTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, sub.Endpoint, bytes.NewReader(body))
	if err != nil {
		return Result{Outcome: Failed}
	}
	req.Header.Set("Content-Encoding", "aes128gcm")
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("TTL", strconv.FormatInt(int64(max(ttl, time.Second)/time.Second), 10))
	req.Header.Set("Urgency", "high")
	req.Header.Set("Authorization", authz)
	resp, err := s.client.Do(req)
	if err != nil {
		if errors.Is(err, errBlocked) {
			return Result{Outcome: Failed}
		}
		return Result{Outcome: Retry}
	}
	defer resp.Body.Close()
	_, _ = io.CopyN(io.Discard, resp.Body, constants.OutboundResponseMaxBytes)
	r := Result{Status: resp.StatusCode}
	switch c := resp.StatusCode; {
	case c >= 200 && c < 300:
		r.Outcome = Sent
	case c == http.StatusNotFound || c == http.StatusGone:
		r.Outcome = Gone
	case c == http.StatusTooManyRequests || c >= 500:
		r.Outcome = Retry
		r.RetryAfter = retryAfter(resp.Header.Get("Retry-After"), s.now())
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

// publicDialer dials only addresses that are global unicast, checked after resolving and before connecting.
type publicDialer struct{ resolver Resolver }

// DialContext sets its own timeout: the transport detaches a dial from the request's context.
func (p *publicDialer) DialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	ctx, cancel := context.WithTimeout(ctx, constants.PushSendTimeout)
	defer cancel()
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, errBlocked
	}
	var addrs []netip.Addr
	if a, err := netip.ParseAddr(host); err == nil {
		addrs = []netip.Addr{a}
	} else if addrs, err = p.resolver.LookupNetIP(ctx, "ip", host); err != nil {
		return nil, err
	}
	if len(addrs) == 0 {
		return nil, errNoAddress
	}
	for _, a := range addrs {
		if !public(a) {
			return nil, errBlocked
		}
	}
	var d net.Dialer
	err = errBlocked
	for _, a := range addrs {
		var c net.Conn
		if c, err = d.DialContext(ctx, network, net.JoinHostPort(a.Unmap().String(), port)); err == nil {
			return c, nil
		}
	}
	return nil, err
}

// nonGlobal is the special-use space IsGlobalUnicast and IsPrivate miss, including forms that embed an IPv4 address.
var nonGlobal = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("::/96"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("2001::/32"),
	netip.MustParsePrefix("2002::/16"),
}

// public refuses loopback, private, link-local, unique-local, multicast, unspecified and nonGlobal.
func public(a netip.Addr) bool {
	a = a.Unmap()
	if !a.IsGlobalUnicast() || a.IsPrivate() {
		return false
	}
	for _, p := range nonGlobal {
		if p.Contains(a) {
			return false
		}
	}
	return true
}
