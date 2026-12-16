// Package reminders runs the worker that opens, sends and settles dose reminders, and its health checks.
package reminders

import (
	"crypto/ecdsa"
	"errors"
	"net/url"

	"github.com/davcs86/glpbuddy/api/internal/constants"
	"github.com/davcs86/glpbuddy/api/internal/webpush"
)

// Config is what the environment sets: Web Push is on with VAPIDKey, ntfy with NtfyURL.
type Config struct {
	VAPIDKey                                      *ecdsa.PrivateKey
	Subject                                       string
	FakePush                                      bool
	NtfyURL, NtfyToken, NtfyPrefix, NtfyPublicURL string
}

// LoadConfig reads design spec 13.3's variables; a refusal names the variable and never holds its value.
func LoadConfig(getenv func(string) string) (Config, error) {
	var c Config
	key, subject := getenv("VAPID_PRIVATE_KEY"), getenv("VAPID_SUBJECT")
	switch {
	case key != "" && subject == "":
		return Config{}, errors.New("config: VAPID_SUBJECT is required with VAPID_PRIVATE_KEY")
	case key == "" && subject != "":
		return Config{}, errors.New("config: VAPID_PRIVATE_KEY is required with VAPID_SUBJECT")
	case key != "":
		k, err := webpush.ParsePrivateKey(key)
		if err != nil {
			return Config{}, errors.New("config: VAPID_PRIVATE_KEY must be a P-256 private key in 43 base64url characters")
		}
		if !webpush.ValidSubject(subject) {
			return Config{}, errors.New("config: VAPID_SUBJECT must be an https: URL with a host, no user info, query or fragment")
		}
		c.VAPIDKey, c.Subject = k, subject
	}
	switch fake := getenv("GLPB_ALLOW_FAKE_PUSH"); {
	case fake == "":
	case fake != "1":
		return Config{}, errors.New("config: GLPB_ALLOW_FAKE_PUSH must be unset or 1")
	case c.VAPIDKey == nil:
		return Config{}, errors.New("config: GLPB_ALLOW_FAKE_PUSH needs VAPID_PRIVATE_KEY and VAPID_SUBJECT")
	default:
		c.FakePush = true
	}
	c.NtfyURL = getenv("NTFY_URL")
	if c.NtfyURL == "" {
		for _, name := range []string{"NTFY_TOKEN", "NTFY_TOPIC_PREFIX", "NTFY_PUBLIC_URL"} {
			if getenv(name) != "" {
				return Config{}, errors.New("config: " + name + " is set but NTFY_URL is not")
			}
		}
		return c, nil
	}
	if !webURL(c.NtfyURL) {
		return Config{}, errors.New("config: NTFY_URL must be an http: or https: URL with a host and no user info")
	}
	c.NtfyToken, c.NtfyPrefix, c.NtfyPublicURL = getenv("NTFY_TOKEN"), getenv("NTFY_TOPIC_PREFIX"), getenv("NTFY_PUBLIC_URL")
	if !validPrefix(c.NtfyPrefix) {
		return Config{}, errors.New("config: NTFY_TOPIC_PREFIX is required with NTFY_URL: lowercase letters, digits and hyphens")
	}
	if c.NtfyPublicURL != "" && !webURL(c.NtfyPublicURL) {
		return Config{}, errors.New("config: NTFY_PUBLIC_URL must be an http: or https: URL with a host and no user info")
	}
	return c, nil
}

func webURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Opaque == "" && u.User == nil && u.Hostname() != ""
}

// validPrefix: 1 to MaxNtfyTopicPrefixLen of a-z, 0-9 and -.
func validPrefix(s string) bool {
	if s == "" || len(s) > constants.MaxNtfyTopicPrefixLen {
		return false
	}
	for _, r := range s {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' {
			return false
		}
	}
	return true
}
