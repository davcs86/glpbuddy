package ntfy

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type seen struct {
	method, path, body string
	header             http.Header
}

func TestPublish(t *testing.T) {
	var got []seen
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = append(got, seen{r.Method, r.URL.Path, string(b), r.Header.Clone()})
	}))
	defer srv.Close()

	r := New(srv.URL, "tk", "https://glpbuddy.example/", WithHTTPClient(srv.Client())).Publish(context.Background(), "glpb-abc")
	if r != (Result{Outcome: Sent, Status: 200}) {
		t.Fatalf("%+v", r)
	}
	r = New(srv.URL+"/", "", "", WithHTTPClient(srv.Client())).Publish(context.Background(), "glpb-abc")
	if r.Outcome != Sent {
		t.Fatalf("%+v", r)
	}
	if len(got) != 2 {
		t.Fatalf("%d requests", len(got))
	}
	for i, g := range got {
		if g.method != http.MethodPost || g.path != "/glpb-abc" || g.body != "Dose due" {
			t.Errorf("request %d: %s %s %q", i, g.method, g.path, g.body)
		}
		if title := g.header.Get("Title"); title != "Dose due" {
			t.Errorf("request %d: Title %q, want Dose due", i, title)
		}
	}
	if a, c := got[0].header.Get("Authorization"), got[0].header.Get("Click"); a != "Bearer tk" || c != "https://glpbuddy.example/" {
		t.Errorf("with token and click: Authorization %q, Click %q", a, c)
	}
	if _, ok := got[1].header["Authorization"]; ok {
		t.Error("Authorization sent without a token")
	}
	if _, ok := got[1].header["Click"]; ok {
		t.Error("Click sent without a click address")
	}
}

func TestPublishClassifies(t *testing.T) {
	for name, c := range map[string]struct {
		code int
		hdr  string
		want Result
	}{
		"200": {200, "", Result{Outcome: Sent, Status: 200}},
		"429": {429, "60", Result{Outcome: Retry, Status: 429, RetryAfter: time.Minute}},
		"503": {503, "", Result{Outcome: Retry, Status: 503}},
		"401": {401, "", Result{Outcome: Failed, Status: 401, ConfigFault: true}},
		"403": {403, "", Result{Outcome: Failed, Status: 403, ConfigFault: true}},
		"404": {404, "", Result{Outcome: Failed, Status: 404}},
		"302": {302, "", Result{Outcome: Failed, Status: 302}},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			if c.hdr != "" {
				w.Header().Set("Retry-After", c.hdr)
			}
			if c.code == 302 {
				w.Header().Set("Location", "/elsewhere")
			}
			w.WriteHeader(c.code)
		}))
		got := New(srv.URL, "", "", WithHTTPClient(srv.Client())).Publish(context.Background(), "glpb-abc")
		srv.Close()
		if got != c.want {
			t.Errorf("%s: %+v, want %+v", name, got, c.want)
		}
	}

	srv := httptest.NewServer(http.NotFoundHandler())
	p := New(srv.URL, "", "", WithHTTPClient(srv.Client()))
	srv.Close()
	if got := p.Publish(context.Background(), "glpb-abc"); got != (Result{Outcome: Retry}) {
		t.Fatalf("closed server: %+v", got)
	}
}
