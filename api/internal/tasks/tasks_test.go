package tasks_test

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/davcs86/homelab-tenant-kit/go/acl"
	"github.com/davcs86/homelab-tenant-kit/go/app"
	kitstore "github.com/davcs86/homelab-tenant-kit/go/store"

	aclfiles "github.com/davcs86/glpbuddy/api/acl"
	"github.com/davcs86/glpbuddy/api/internal/service"
	"github.com/davcs86/glpbuddy/api/internal/store/migrations"
	"github.com/davcs86/glpbuddy/api/internal/tasks"
)

func list(t *testing.T, vars map[string]string) ([]app.Task, []string, error) {
	t.Helper()
	ctx := context.Background()
	roles, err := acl.LoadRoles(aclfiles.FS, "roles.yaml")
	if err != nil {
		t.Fatal(err)
	}
	db, err := kitstore.Open(ctx, kitstore.Config{Driver: "sqlite", DataDir: t.TempDir(), Name: "test"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := migrations.Run(ctx, db, roles); err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	jobs, checks, err := tasks.List(service.New(db, log), app.Deps{DB: db, Log: log, Getenv: func(name string) string { return vars[name] }})
	var names []string
	for _, c := range checks {
		names = append(names, c.Name)
	}
	return jobs, names, err
}

func TestListStartsOneTaskAndTwoChecks(t *testing.T) {
	jobs, checks, err := list(t, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 1 || jobs[0].Name != "reminders" || jobs[0].Run == nil {
		t.Fatalf("tasks %v, want the one reminders task", jobs)
	}
	if strings.Join(checks, ",") != "reminder_worker,reminder_delivery" {
		t.Fatalf("checks %v, want reminder_worker and reminder_delivery", checks)
	}
}

func TestListRefusesBadSettings(t *testing.T) {
	_, _, err := list(t, map[string]string{"NTFY_TOKEN": "tk_secret0123"})
	if err == nil || !strings.Contains(err.Error(), "NTFY_TOKEN") || strings.Contains(err.Error(), "tk_secret0123") {
		t.Fatalf("NTFY_TOKEN without NTFY_URL: %v, want a refusal naming the variable only", err)
	}
}
