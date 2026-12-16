// Package tasks holds glpbuddy's background tasks and health checks, which serve starts after migrations.
package tasks

import (
	"cmp"
	"net/url"
	"time"

	"github.com/davcs86/homelab-tenant-kit/go/app"
	"github.com/davcs86/homelab-tenant-kit/go/health"

	"github.com/davcs86/glpbuddy/api/internal/ntfy"
	"github.com/davcs86/glpbuddy/api/internal/reminders"
	"github.com/davcs86/glpbuddy/api/internal/service"
	"github.com/davcs86/glpbuddy/api/internal/webpush"
)

// List returns the tasks serve runs until shutdown and the checks /healthz adds after the store's. A task that
// returns or panics before shutdown stops serve.
func List(svc *service.Service, d app.Deps) ([]app.Task, []health.Check, error) {
	cfg, err := reminders.LoadConfig(d.Getenv)
	if err != nil {
		return nil, nil, err
	}
	var n service.Notifications
	deps := reminders.Deps{DB: d.DB, Now: time.Now, Log: d.Log}
	click := ""
	if cfg.VAPIDKey != nil {
		n.VAPIDPublicKey, click = webpush.PublicKey(cfg.VAPIDKey), home(cfg.Subject)
		if cfg.FakePush {
			deps.Push = &webpush.Recorder{}
		} else {
			sig, err := webpush.NewSigner(cfg.VAPIDKey, cfg.Subject)
			if err != nil {
				return nil, nil, err
			}
			deps.Push = webpush.NewSender(sig, time.Now)
		}
	}
	if cfg.NtfyURL != "" {
		n.NtfyServer, n.NtfyTopicPrefix = cmp.Or(cfg.NtfyPublicURL, cfg.NtfyURL), cfg.NtfyPrefix
		deps.Ntfy = ntfy.New(cfg.NtfyURL, cfg.NtfyToken, click)
	}
	svc.SetNotifications(n)
	w := reminders.New(deps)
	return []app.Task{{Name: "reminders", Run: w.Run}}, w.Checks(), nil
}

// home is the subject's origin and "/": the page a notification opens.
func home(subject string) string {
	u, _ := url.Parse(subject) // webpush.ValidSubject has checked it
	return u.Scheme + "://" + u.Host + "/"
}
