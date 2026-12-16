package webpush

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"io"
	"math"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/davcs86/glpbuddy/api/internal/constants"
	"github.com/davcs86/glpbuddy/api/internal/webpush/webpushtest"
)

var testNow = time.Unix(1_900_000_000, 0)

func clock() time.Time { return testNow }

type device struct {
	ua   *ecdh.PrivateKey
	auth []byte
}

func newDevice(t *testing.T, endpoint string) (Subscription, device) {
	t.Helper()
	ua, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	auth := make([]byte, 16)
	rand.Read(auth)
	enc := base64.RawURLEncoding.EncodeToString
	return Subscription{Endpoint: endpoint, P256dh: enc(ua.PublicKey().Bytes()), Auth: enc(auth)}, device{ua, auth}
}

func newTestSigner(t *testing.T) *Signer {
	t.Helper()
	k, _ := newKey(t)
	s, err := NewSigner(k, "https://glpbuddy.example")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

type request struct {
	method string
	path   string
	header http.Header
	body   []byte
}

type recorded struct {
	mu   sync.Mutex
	reqs []request
}

func (r *recorded) add(req *http.Request) {
	b, _ := io.ReadAll(req.Body)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.reqs = append(r.reqs, request{req.Method, req.URL.Path, req.Header.Clone(), b})
}

func (r *recorded) all() []request {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]request(nil), r.reqs...)
}

func TestSendHeadersAndBody(t *testing.T) {
	var got recorded
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.add(r)
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()
	sig := newTestSigner(t)
	s := NewSender(sig, clock, WithHTTPClient(srv.Client()))
	sub, dev := newDevice(t, srv.URL+"/send/x")

	for ttl, want := range map[time.Duration]string{30 * time.Minute: "1800", 10 * time.Millisecond: "1"} {
		if r := s.Send(context.Background(), sub, []byte("Dose due"), ttl); r.Outcome != Sent || r.Status != 201 {
			t.Fatalf("ttl %v: %+v", ttl, r)
		}
		reqs := got.all()
		req := reqs[len(reqs)-1]
		if req.method != http.MethodPost || req.path != "/send/x" {
			t.Fatalf("%s %s", req.method, req.path)
		}
		for k, v := range map[string]string{
			"Content-Encoding": "aes128gcm",
			"Content-Type":     "application/octet-stream",
			"Ttl":              want,
			"Urgency":          "high",
		} {
			if g := req.header.Get(k); g != v {
				t.Errorf("ttl %v: %s = %q, want %q", ttl, k, g, v)
			}
		}
		authz := req.header.Get("Authorization")
		if !strings.HasPrefix(authz, "vapid t=") || !strings.HasSuffix(authz, ", k="+sig.pub) {
			t.Errorf("Authorization %q", authz)
		}
		pt, err := webpushtest.Decrypt(req.body, dev.ua, dev.auth)
		if err != nil || string(pt) != "Dose due" {
			t.Fatalf("body decrypts to %q, %v", pt, err)
		}
	}
	reqs := got.all()
	if len(reqs) != 2 || string(reqs[0].body[:16]) == string(reqs[1].body[:16]) {
		t.Fatal("two sends must use two salts")
	}
}

func reply(code int, hdr ...string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		for i := 0; i+1 < len(hdr); i += 2 {
			w.Header().Set(hdr[i], hdr[i+1])
		}
		w.WriteHeader(code)
	}
}

func TestSendClassifies(t *testing.T) {
	sig := newTestSigner(t)
	date := testNow.Add(90 * time.Second).UTC().Format(http.TimeFormat)
	for name, c := range map[string]struct {
		h    http.HandlerFunc
		want Result
	}{
		"201":              {reply(201), Result{Outcome: Sent, Status: 201}},
		"404":              {reply(404), Result{Outcome: Gone, Status: 404}},
		"410":              {reply(410), Result{Outcome: Gone, Status: 410}},
		"429 seconds":      {reply(429, "Retry-After", "120"), Result{Outcome: Retry, Status: 429, RetryAfter: 2 * time.Minute}},
		"503 date":         {reply(503, "Retry-After", date), Result{Outcome: Retry, Status: 503, RetryAfter: 90 * time.Second}},
		"500 no header":    {reply(500), Result{Outcome: Retry, Status: 500}},
		"400":              {reply(400), Result{Outcome: Failed, Status: 400}},
		"403":              {reply(403), Result{Outcome: Failed, Status: 403}},
		"429 past date":    {reply(429, "Retry-After", testNow.Add(-time.Hour).UTC().Format(http.TimeFormat)), Result{Outcome: Retry, Status: 429}},
		"429 unparseable":  {reply(429, "Retry-After", "soon"), Result{Outcome: Retry, Status: 429}},
		"429 huge seconds": {reply(429, "Retry-After", "99999999999999999999"), Result{Outcome: Retry, Status: 429, RetryAfter: math.MaxInt64}},
	} {
		srv := httptest.NewTLSServer(c.h)
		sub, _ := newDevice(t, srv.URL+"/x")
		got := NewSender(sig, clock, WithHTTPClient(srv.Client())).Send(context.Background(), sub, []byte("Dose due"), time.Minute)
		srv.Close()
		if got != c.want {
			t.Errorf("%s: %+v, want %+v", name, got, c.want)
		}
	}

	t.Run("closed server", func(t *testing.T) {
		srv := httptest.NewTLSServer(reply(201))
		sub, _ := newDevice(t, srv.URL+"/x")
		s := NewSender(sig, clock, WithHTTPClient(srv.Client()))
		srv.Close()
		if got := s.Send(context.Background(), sub, []byte("Dose due"), time.Minute); got != (Result{Outcome: Retry}) {
			t.Fatalf("%+v", got)
		}
	})

	t.Run("302 not followed", func(t *testing.T) {
		var followed atomic.Int32
		mux := http.NewServeMux()
		mux.HandleFunc("/x", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/y", http.StatusFound) })
		mux.HandleFunc("/y", func(w http.ResponseWriter, _ *http.Request) { followed.Add(1); w.WriteHeader(201) })
		srv := httptest.NewTLSServer(mux)
		defer srv.Close()
		sub, _ := newDevice(t, srv.URL+"/x")
		got := NewSender(sig, clock, WithHTTPClient(srv.Client())).Send(context.Background(), sub, []byte("Dose due"), time.Minute)
		if got != (Result{Outcome: Failed, Status: 302}) || followed.Load() != 0 {
			t.Fatalf("%+v, followed %d", got, followed.Load())
		}
	})

	t.Run("bad keys", func(t *testing.T) {
		srv := httptest.NewTLSServer(reply(201))
		defer srv.Close()
		sub, _ := newDevice(t, srv.URL+"/x")
		sub.Auth = sub.Auth[:10]
		if got := NewSender(sig, clock, WithHTTPClient(srv.Client())).Send(context.Background(), sub, []byte("Dose due"), time.Minute); got != (Result{Outcome: Failed}) {
			t.Fatalf("%+v", got)
		}
	})
}

type fakeResolver struct {
	addrs []netip.Addr
	calls atomic.Int32
}

func (f *fakeResolver) LookupNetIP(_ context.Context, _, host string) ([]netip.Addr, error) {
	f.calls.Add(1)
	if host != "push.example" {
		return nil, &net.DNSError{Err: "no such host", IsNotFound: true}
	}
	return f.addrs, nil
}

func TestSendRefusesNonPublicAddresses(t *testing.T) {
	var conns atomic.Int32
	srv := httptest.NewUnstartedServer(reply(201))
	srv.Config.ConnState = func(_ net.Conn, st http.ConnState) {
		if st == http.StateNew {
			conns.Add(1)
		}
	}
	srv.StartTLS()
	defer srv.Close()
	port := strconv.Itoa(srv.Listener.Addr().(*net.TCPAddr).Port)
	sig := newTestSigner(t)
	for _, a := range []string{"127.0.0.1", "10.0.0.1", "100.64.0.1", "169.254.1.1", "::1", "fd00::1", "::ffff:127.0.0.1",
		"64:ff9b::a00:1", "64:ff9b:1::a00:1", "2002:a00:1::1", "2001:0:a00:1::", "::7f00:1", "0.1.2.3", "198.18.0.1",
		"240.0.0.1", "255.255.255.255", "192.0.0.170", "8.8.8.8,127.0.0.1", "2606:4700::1111,fd00::1"} {
		r := &fakeResolver{}
		for _, s := range strings.Split(a, ",") {
			r.addrs = append(r.addrs, netip.MustParseAddr(s))
		}
		sub, _ := newDevice(t, "https://push.example:"+port+"/x")
		got := NewSender(sig, clock, WithResolver(r)).Send(context.Background(), sub, []byte("Dose due"), time.Minute)
		if got != (Result{Outcome: Failed}) || r.calls.Load() == 0 {
			t.Errorf("%s: %+v after %d lookups", a, got, r.calls.Load())
		}
	}
	if n := conns.Load(); n != 0 {
		t.Fatalf("the server on 127.0.0.1 saw %d connections", n)
	}
}

func TestSendHonoursTheContext(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewTLSServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	defer srv.Close()
	defer close(release)
	sub, _ := newDevice(t, srv.URL+"/x")
	s := NewSender(newTestSigner(t), clock, WithHTTPClient(srv.Client()))
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	got := s.Send(ctx, sub, []byte("Dose due"), time.Minute)
	if el := time.Since(start); got.Outcome != Retry || el > time.Second {
		t.Fatalf("%+v after %v", got, el)
	}
}

func TestSendTransportBounds(t *testing.T) {
	tr := NewSender(newTestSigner(t), clock).(*sender).client.Transport.(*http.Transport)
	if tr.Proxy != nil || tr.IdleConnTimeout != constants.OutboundIdleConnTimeout ||
		tr.MaxIdleConnsPerHost != constants.OutboundMaxIdleConnsPerHost ||
		tr.MaxConnsPerHost != constants.OutboundMaxConnsPerHost ||
		tr.MaxResponseHeaderBytes != constants.OutboundMaxResponseHeaderBytes {
		t.Fatalf("transport %+v", tr)
	}
}
