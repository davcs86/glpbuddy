package service_test

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"

	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

const submissionKey = "0123456789abcdef0123456789abcdef"

func keyed[T any](token, key string, msg *T) *connect.Request[T] {
	req := as(token, msg)
	req.Header().Set("Idempotency-Key", key)
	return req
}

func rowCount(t *testing.T, e env, table string) int {
	t.Helper()
	var n int
	if err := e.db.Reader().QueryRow(`SELECT count(*) FROM ` + table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// submission is one of the four Log methods: log sends it, as it is or changed, and returns the ids of its answer.
type submission struct {
	table string
	log   func(tk, key string, changed bool) ([]string, error)
}

func submissions(t *testing.T, e env, tk string, at time.Time) map[string]submission {
	t.Helper()
	ctx := context.Background()
	med := addMed(t, e, tk, customMed("Shot", apiv1.Route_ROUTE_INJECTION, "mg"))
	own := putTypes(t, e, tk, "Brain fog")[0]
	note := func(changed bool) string {
		if changed {
			return "changed"
		}
		return "as sent"
	}
	return map[string]submission{
		"dose": {"doses", func(tk, key string, changed bool) ([]string, error) {
			d := doseAt(med.GetId(), at, 250, apiv1.Site_SITE_THIGH_LEFT)
			d.Note = note(changed)
			res, err := e.client.LogDose(ctx, keyed(tk, key, &apiv1.LogDoseRequest{Dose: d}))
			if err != nil {
				return nil, err
			}
			return []string{res.Msg.GetDose().GetId()}, nil
		}},
		"weight": {"weights", func(tk, key string, changed bool) ([]string, error) {
			w := weighed(at, centiPounds(17640))
			w.Note = note(changed)
			res, err := e.client.LogWeight(ctx, keyed(tk, key, &apiv1.LogWeightRequest{Weight: w}))
			if err != nil {
				return nil, err
			}
			return []string{res.Msg.GetWeight().GetId()}, nil
		}},
		"side effects": {"side_effects", func(tk, key string, changed bool) ([]string, error) {
			req := effectAt(at, apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA, apiv1.BuiltinEffect_BUILTIN_EFFECT_FATIGUE)
			req.TypeIds = []string{own.GetId()}
			if changed {
				req.Builtin = req.Builtin[:1]
			}
			res, err := e.client.LogSideEffects(ctx, keyed(tk, key, req))
			if err != nil {
				return nil, err
			}
			var ids []string
			for _, s := range res.Msg.GetSideEffects() {
				ids = append(ids, s.GetId())
			}
			return ids, nil
		}},
		"intake": {"intakes", func(tk, key string, changed bool) ([]string, error) {
			in := water(at, ml(250))
			if changed {
				in = water(at, ml(500))
			}
			res, err := e.client.LogIntake(ctx, keyed(tk, key, &apiv1.LogIntakeRequest{Intake: in}))
			if err != nil {
				return nil, err
			}
			return []string{res.Msg.GetIntake().GetId()}, nil
		}},
	}
}

func TestASubmissionIsStoredOnce(t *testing.T) {
	now := utc("2026-03-16 12:00")
	e, _, tk := weightEnv(t, now, "UTC")
	for name, s := range submissions(t, e, tk, now.Add(-time.Hour)) {
		t.Run(name, func(t *testing.T) {
			first, err := s.log(tk, submissionKey, false)
			if err != nil {
				t.Fatal(err)
			}
			stored := rowCount(t, e, s.table)
			again, err := s.log(tk, submissionKey, false)
			if err != nil {
				t.Fatalf("the same submission again: %v", err)
			}
			if strings.Join(again, " ") != strings.Join(first, " ") {
				t.Errorf("the same submission answers %v, then %v", first, again)
			}
			_, err = s.log(tk, submissionKey, true)
			wantExportRefusal(t, "the key with other values", err, connect.CodeFailedPrecondition, "entry_already_saved")
			if n := rowCount(t, e, s.table); n != stored {
				t.Errorf("%d rows after the repeats, want %d", n, stored)
			}
			other, err := s.log(tk, "another-key-of-the-same-person", false)
			if err != nil {
				t.Fatal(err)
			}
			if n := rowCount(t, e, s.table); n != stored+len(other) {
				t.Errorf("%d rows after another key, want %d", n, stored+len(other))
			}
		})
	}
}

func TestASubmissionKeyIsThePersonsOwn(t *testing.T) {
	now := utc("2026-03-16 12:00")
	e, _, tk := weightEnv(t, now, "UTC")
	_, other := e.signIn(t, "oli", "member")
	mine, err := e.client.LogWeight(context.Background(), keyed(tk, submissionKey, &apiv1.LogWeightRequest{Weight: weighed(now, grams(80000))}))
	if err != nil {
		t.Fatal(err)
	}
	theirs, err := e.client.LogWeight(context.Background(), keyed(other, submissionKey, &apiv1.LogWeightRequest{Weight: weighed(now, grams(60000))}))
	if err != nil {
		t.Fatalf("the same key of another person: %v", err)
	}
	if mine.Msg.GetWeight().GetId() == theirs.Msg.GetWeight().GetId() {
		t.Fatal("another person's key answers with this person's entry")
	}
}

func TestAnEntryChangedOrDeletedSinceItsSubmission(t *testing.T) {
	now := utc("2026-03-16 12:00")
	e, _, tk := weightEnv(t, now, "UTC")
	ctx := context.Background()
	log := func() (*connect.Response[apiv1.LogWeightResponse], error) {
		return e.client.LogWeight(ctx, keyed(tk, submissionKey, &apiv1.LogWeightRequest{Weight: weighed(now, grams(80000))}))
	}
	res, err := log()
	if err != nil {
		t.Fatal(err)
	}
	id := res.Msg.GetWeight().GetId()
	if _, err := e.client.UpdateWeight(ctx, as(tk, &apiv1.UpdateWeightRequest{Id: id, Weight: weighed(now, grams(81000))})); err != nil {
		t.Fatal(err)
	}
	_, err = log()
	wantExportRefusal(t, "an entry changed since", err, connect.CodeFailedPrecondition, "entry_already_saved")
	if _, err := e.client.DeleteWeight(ctx, as(tk, &apiv1.DeleteWeightRequest{Id: id})); err != nil {
		t.Fatal(err)
	}
	if _, err := log(); err != nil {
		t.Fatalf("an entry deleted since: %v, want it stored", err)
	}
}

func TestASubmissionKeyHasItsForm(t *testing.T) {
	now := utc("2026-03-16 12:00")
	e, _, tk := weightEnv(t, now, "UTC")
	for name, s := range submissions(t, e, tk, now.Add(-time.Hour)) {
		for _, key := range []string{"short", strings.Repeat("a", 65), "0123456789abcdef 123456789abcdef", "0123456789abcdef/123456789abcdef"} {
			_, err := s.log(tk, key, false)
			if connect.CodeOf(err) != connect.CodeInvalidArgument || !strings.Contains(err.Error(), "idempotency_key") {
				t.Errorf("%s with the key %q: %v, want invalid_argument idempotency_key", name, key, err)
			}
		}
		if n := rowCount(t, e, s.table); n != 0 {
			t.Errorf("%s: %d rows after refused keys", name, n)
		}
	}
}

func TestTheExportLeavesTheSubmissionKeyOut(t *testing.T) {
	now := utc("2026-03-16 12:00")
	e, _, tk := weightEnv(t, now, "UTC")
	for name, s := range submissions(t, e, tk, now.Add(-time.Hour)) {
		if _, err := s.log(tk, submissionKey, false); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	_, raw := exportJSON(t, e, tk)
	if bytes.Contains(raw, []byte("submission_key")) || bytes.Contains(raw, []byte(submissionKey)) {
		t.Error("the JSON export holds a submission key")
	}
	if all := zipText(t, exportRecord(t, e, tk, apiv1.RecordFormat_RECORD_FORMAT_CSV_ZIP)); strings.Contains(all, "submission_key") || strings.Contains(all, submissionKey) {
		t.Error("the CSV export holds a submission key")
	}
}
