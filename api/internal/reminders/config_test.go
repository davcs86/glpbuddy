package reminders_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/davcs86/glpbuddy/api/internal/reminders"
)

// vapidKey is a fresh P-256 scalar, 43 base64url characters.
func vapidKey(t *testing.T) string {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return raw(t, k)
}

func raw(t *testing.T, k *ecdsa.PrivateKey) string {
	t.Helper()
	b, err := k.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

func getenv(vars map[string]string) func(string) string {
	return func(name string) string { return vars[name] }
}

const subject = "https://glpbuddy.example"

func TestLoadConfigRefusals(t *testing.T) {
	key := vapidKey(t)
	cases := []struct {
		name  string
		vars  map[string]string
		names string // the variable the error names
		value string // the value it must not contain
	}{
		{"key alone", map[string]string{"VAPID_PRIVATE_KEY": key}, "VAPID_SUBJECT", key},
		{"subject alone", map[string]string{"VAPID_SUBJECT": subject}, "VAPID_PRIVATE_KEY", subject},
		{"a 42-character key", map[string]string{"VAPID_PRIVATE_KEY": key[:42], "VAPID_SUBJECT": subject}, "VAPID_PRIVATE_KEY", key[:42]},
		{"an http subject", map[string]string{"VAPID_PRIVATE_KEY": key, "VAPID_SUBJECT": "http://glpbuddy.example"}, "VAPID_SUBJECT", "http://glpbuddy.example"},
		{"fake push yes", map[string]string{"VAPID_PRIVATE_KEY": key, "VAPID_SUBJECT": subject, "GLPB_ALLOW_FAKE_PUSH": "yes"}, "GLPB_ALLOW_FAKE_PUSH", "yes"},
		{"fake push without the pair", map[string]string{"GLPB_ALLOW_FAKE_PUSH": "1"}, "GLPB_ALLOW_FAKE_PUSH", "1"},
		{"ntfy without a prefix", map[string]string{"NTFY_URL": "https://ntfy.example"}, "NTFY_TOPIC_PREFIX", "https://ntfy.example"},
		{"prefix Glp_b", map[string]string{"NTFY_URL": "https://ntfy.example", "NTFY_TOPIC_PREFIX": "Glp_b"}, "NTFY_TOPIC_PREFIX", "Glp_b"},
		{"a 33-character prefix", map[string]string{"NTFY_URL": "https://ntfy.example", "NTFY_TOPIC_PREFIX": strings.Repeat("g", 33)}, "NTFY_TOPIC_PREFIX", strings.Repeat("g", 33)},
		{"an ftp ntfy URL", map[string]string{"NTFY_URL": "ftp://ntfy.example", "NTFY_TOPIC_PREFIX": "glpbuddy"}, "NTFY_URL", "ftp://ntfy.example"},
		{"user info in NTFY_URL", map[string]string{"NTFY_URL": "https://ana:hunter2@ntfy.example", "NTFY_TOPIC_PREFIX": "glpbuddy"}, "NTFY_URL", "hunter2"},
		{"a user in NTFY_URL", map[string]string{"NTFY_URL": "https://anauser@ntfy.example", "NTFY_TOPIC_PREFIX": "glpbuddy"}, "NTFY_URL", "anauser"},
		{"user info in NTFY_PUBLIC_URL", map[string]string{"NTFY_URL": "https://ntfy.example", "NTFY_TOPIC_PREFIX": "glpbuddy", "NTFY_PUBLIC_URL": "https://ana:hunter2@ntfy.example"}, "NTFY_PUBLIC_URL", "hunter2"},
		{"a user in NTFY_PUBLIC_URL", map[string]string{"NTFY_URL": "https://ntfy.example", "NTFY_TOPIC_PREFIX": "glpbuddy", "NTFY_PUBLIC_URL": "https://anauser@ntfy.example"}, "NTFY_PUBLIC_URL", "anauser"},
		{"a token without ntfy", map[string]string{"NTFY_TOKEN": "tk_secret0123"}, "NTFY_TOKEN", "tk_secret0123"},
		{"a prefix without ntfy", map[string]string{"NTFY_TOPIC_PREFIX": "glpbuddy"}, "NTFY_TOPIC_PREFIX", "glpbuddy"},
		{"a public URL without ntfy", map[string]string{"NTFY_PUBLIC_URL": "https://ntfy.example"}, "NTFY_PUBLIC_URL", "https://ntfy.example"},
	}
	for _, c := range cases {
		_, err := reminders.LoadConfig(getenv(c.vars))
		switch {
		case err == nil:
			t.Errorf("%s: accepted", c.name)
		case !strings.Contains(err.Error(), c.names):
			t.Errorf("%s: %q does not name %s", c.name, err, c.names)
		case strings.Contains(err.Error(), c.value):
			t.Errorf("%s: %q holds the value", c.name, err)
		}
	}
}

func TestLoadConfigAccepts(t *testing.T) {
	key := vapidKey(t)
	cfg, err := reminders.LoadConfig(getenv(nil))
	if err != nil || cfg.VAPIDKey != nil || cfg.FakePush || cfg.NtfyURL != "" {
		t.Fatalf("nothing set: %+v, %v; want both channels off", cfg, err)
	}
	cfg, err = reminders.LoadConfig(getenv(map[string]string{"VAPID_PRIVATE_KEY": key, "VAPID_SUBJECT": subject}))
	if err != nil || cfg.VAPIDKey == nil || cfg.Subject != subject || cfg.FakePush {
		t.Fatalf("the pair: %+v, %v", cfg, err)
	}
	if raw(t, cfg.VAPIDKey) != key {
		t.Fatal("the pair: the key read is not the key set")
	}
	cfg, err = reminders.LoadConfig(getenv(map[string]string{"VAPID_PRIVATE_KEY": key, "VAPID_SUBJECT": subject, "GLPB_ALLOW_FAKE_PUSH": "1"}))
	if err != nil || cfg.VAPIDKey == nil || !cfg.FakePush {
		t.Fatalf("the pair with fake push: %+v, %v", cfg, err)
	}
	cfg, err = reminders.LoadConfig(getenv(map[string]string{"NTFY_URL": "http://ntfy.example", "NTFY_TOPIC_PREFIX": "glpbuddy"}))
	if err != nil || cfg.NtfyURL != "http://ntfy.example" || cfg.NtfyPrefix != "glpbuddy" || cfg.NtfyToken != "" ||
		cfg.NtfyPublicURL != "" || cfg.VAPIDKey != nil {
		t.Fatalf("ntfy alone: %+v, %v", cfg, err)
	}
	cfg, err = reminders.LoadConfig(getenv(map[string]string{"NTFY_URL": "https://ntfy.example", "NTFY_TOPIC_PREFIX": "glp-9",
		"NTFY_TOKEN": "tk_secret0123", "NTFY_PUBLIC_URL": "https://ntfy.public.example"}))
	if err != nil || cfg.NtfyToken != "tk_secret0123" || cfg.NtfyPublicURL != "https://ntfy.public.example" || cfg.NtfyPrefix != "glp-9" {
		t.Fatalf("ntfy with token and public URL: %+v, %v", cfg, err)
	}
}
