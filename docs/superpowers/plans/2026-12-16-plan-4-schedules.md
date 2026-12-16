# Plan 4: Schedules — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A person gives a medication a schedule (interval, day, clock time, titration plan, where they are in it),
sees the next dose with a countdown on Home, logs a dose that settles its scheduled occurrence, answers the
late-or-early question, skips a dose, and pauses and resumes a schedule.

**Architecture:** Additive contract methods on `GlpbuddyService`; migration `0003_schedules.sql`; a pure package
`api/internal/schedule` (the series of due times, expiry, the desired pending set, the plan position, matching)
and one store function, `store.SyncSchedule`, that every write which can change occurrences calls in its own
transaction (spec 6.5). Until plan 9's worker exists, the reads that show occurrences (`GetHome`, `GetSchedule`,
`ListUpcoming`, `MatchDose`) call it first, in a write transaction. UI forms are pages opened in the app's
`RecordSheet` (plan 3).

**Tech Stack:** as plan 1.

**Spec:** `docs/superpowers/specs/2026-12-09-glpbuddy-design.md` — 6.1 (time-zone change), 6.3 (`schedules`,
`schedule_steps`, `occurrences`, the dose's link and late-dose question), 6.4 (Schedules group, `LogDose`,
`AnswerLateDose`), 6.5, 7.3, 7.4 row 1 and the question row, 11 (per-schedule reminder settings only), 14
(schedule tests); page specs `docs/plans/ui/pages/schedule.md`, `dose.md`, `home.md`, `medications.md`,
`timeline.md` (skipped rows).

## Global Constraints

- Everything in plan 1's and plan 3's Global Constraints; the contract is additive; migrations 0001 and 0002 are
  not edited.
- Interval: whole days, 1 to 60. Horizon: `constants.OccurrenceHorizon = 60 * 24 * time.Hour`. Late threshold:
  `constants.LateDoseThreshold = 12 * time.Hour` (strictly more than 12 hours asks).
- Due times are the anchor date plus k·interval days (k ≥ 0) at the clock time in the profile's IANA zone (UTC
  when there is no profile): a daylight-saving change keeps the clock time; a time-zone change re-derives pending
  occurrences at the same clock time in the new zone.
- Half an interval is `interval × 12 h`; "within" is `≤`.
- Expiry of an occurrence due at `d`: the earlier of `d` plus interval days (local calendar) and the next due time
  of the series after `d`.
- Occurrence states: `pending`, `done`, `skipped`, `expired`; unique on (schedule, due at).
- Plan position: (step, taken), 1-based step; the planned amount of the j-th pending occurrence (0-based, by due
  time) is the step reached by advancing the saved position by (done occurrences now − done occurrences at save
  + j); a negative advance steps back, never before (1, 0).
- Words from the page specs, unchanged: "glpbuddy follows the plan you enter. It does not suggest doses."; "Set
  this if you started before using glpbuddy or changed the plan."; "Skip the dose due {date}? It stays in your
  timeline as skipped and your plan does not move on."; "Due since"; "Keep my usual day"; "Count from this dose";
  "Decide later"; "Skipped · {medication} {amount}"; "No schedule"; "Paused".
- Logs carry ids and enumerated facts only; no due time, amount or medication name.

## Review Focus

- A schedule saved with a start date weeks in the past: only the occurrence whose window holds now and later
  ones are materialised; no backlog of expired rows appears. Test `TestScheduleStartingInThePast` in Task 2.
- Changing the clock time (or answering "count from this dose" early) on the day a dose was already settled: no
  second pending occurrence for that day. Test `TestEditDoesNotDuplicateATakenDay` in Task 2.
- A dose logged after its occurrence expired still settles it and advances the plan; deleting that dose returns
  the row to `expired`, not `pending`. Test `TestExpiredOccurrenceSettledLate` in Task 2.
- Another person's medication, occurrence or dose id in every new method: `not_found`, byte-identical to an
  unknown id. Test: `TestOtherPersonsIdsAreNotFound` gains the new methods in Task 2.
- Reading Home twice, and through a second service over the same database (a restart): the same occurrence ids
  and no duplicate. Test `TestNoDuplicateOccurrenceAfterRestart` in Task 2.

---

### Task 1: Schedule arithmetic

**Files:** create `api/internal/schedule/schedule.go`, `schedule_test.go`; `api/internal/constants/constants.go`
gains `OccurrenceHorizon`, `LateDoseThreshold`.

**Interfaces — Produces:**
- `type Date struct{ Y int; M time.Month; D int }`, `ParseDate(s string) (Date, bool)` ("2006-01-02", a real
  date), `(Date) String() string`, `DateOf(t time.Time, loc *time.Location) Date`.
- `type Series struct{ IntervalDays int; Anchor Date; ClockMinutes int; Zone *time.Location; From *Date }` with
  `Due(k int) time.Time`, `Next(after time.Time) (time.Time, bool)` (first element strictly after; From filters),
  `Expiry(due time.Time) time.Time`, `Half() time.Duration`.
- `Desired(s Series, now time.Time, horizon time.Duration, near []time.Time) []time.Time`: elements e with
  `Expiry(e) > now`, `e ≤ now+horizon`, `e` not within `Half()` of any instant in `near`, ascending.
- `FirstAfter(s Series, t time.Time, near []time.Time) (time.Time, bool)`: the first element after `t` not within
  `Half()` of `near` (the "next dose" of each late-question answer).
- `type Step struct{ AmountMinor int64; Doses int }` (Doses 0: from then on), `type Position struct{ Step, Taken
  int }`, `Advance(steps []Step, p Position, n int) Position` (clamps into the plan first; n < 0 steps back to (1,0)
  at most).
- `Nearest(candidates []time.Time, at time.Time, half time.Duration) int`: index of the nearest within half, the
  earlier on a tie, −1 when none.

- [ ] **Step 1: failing tests** `TestSeriesKeepsClockTimeAcrossDaylightSaving` (daily 09:00 Europe/Madrid from
  2026-03-27: the 28th is 08:00Z, the 30th 07:00Z); `TestExpiryIsTheNextDueOrOneInterval`; `TestDesiredSkipsNear`
  (weekly, a history instant three days before an element excludes it, four days does not);
  `TestAdvanceAcrossSteps` (steps 4, 4, open: (1,0)+5 = (2,1); (2,1)−2 = (1,3); (1,0)−1 = (1,0); (3,0)+9 = (3,9);
  (9,9) clamps to (3,9); (1,7) clamps to (1,3)); `TestNearest` (ties to the earlier; outside half is −1).
- [ ] Steps 2–5: run (fail), implement, run (pass; gofmt, vet, staticcheck), commit "Schedule arithmetic".

### Task 2: Schedules and occurrences in the API

**Files:** `api/internal/store/migrations/0003_schedules.sql`; `api/internal/store/schedules.go`; `doses.go`,
`medications.go`, `profiles.go`, `store.go` changed; `api/internal/service/schedules.go`; `doses.go`, `home.go`,
`timeline.go`, `medications.go`, `profile.go`, `service.go` (option `WithClock(func() time.Time)`) changed; proto
additions; tests in `api/internal/service/schedules_test.go`, `service_test.go` (`recordCalls`, `populate`).

Tables (`STRICT`, `user_id → users(id) ON DELETE CASCADE`, `created_at`, `updated_at`):
- `schedules(id PK, user_id, medication_id, interval_days 1..60, anchor_on TEXT, clock_minutes 0..1439,
  from_on TEXT NULL (resume date), paused 0|1, remind 0|1, second_reminder_hours NULL 1..48, position_step ≥ 1,
  position_taken ≥ 0, position_base ≥ 0, UNIQUE(medication_id), UNIQUE(id, user_id), FK (medication_id, user_id)
  → medications ON DELETE CASCADE)`.
- `schedule_steps(user_id, schedule_id, seq ≥ 1, amount_minor > 0, doses NULL or ≥ 1, PK(schedule_id, seq), FK
  (schedule_id, user_id) → schedules ON DELETE CASCADE)`.
- `occurrences(id PK, user_id, schedule_id, due_at, planned_amount_minor > 0, state IN ('pending','done',
  'skipped','expired'), dose_id NULL, UNIQUE(schedule_id, due_at), FK (schedule_id, user_id) → schedules ON
  DELETE CASCADE, FK (dose_id, user_id) → doses(id, user_id))`; unique index on `dose_id` where not null; index
  `(user_id, due_at)`; `CREATE UNIQUE INDEX doses_id_user ON doses (id, user_id)` for that key.
- `doses` gains `unlinked INTEGER NOT NULL DEFAULT 0` ("Don't link"), `late_question TEXT NULL IN ('pending',
  'keep','count')`, `late_until INTEGER NULL`.
- `store.RecordTables`: `occurrences, schedule_steps, schedules, doses, site_settings, medications, profiles`.

**Interfaces — Consumes:** Task 1. **Produces** (reads `record:read`, writes `record:write`):
- `enum OccurrenceState {UNSPECIFIED, PENDING, DONE, SKIPPED, EXPIRED}`; `Occurrence{id, medication_id, due_at,
  planned_amount_minor, unit, state}`.
- `ScheduleStep{int64 amount_minor > 0; int32 doses 0..1000 (0: from then on)}`; `SchedulePosition{int32 step
  1..20; int32 taken 0..1000}`; `Schedule{id, medication_id, interval_days, anchor_date "YYYY-MM-DD", clock_time
  "HH:MM", repeated steps, SchedulePosition position (current), paused, remind, second_reminder_hours (0 off)}`.
- `GetSchedule({medication_id}) → {Schedule}` (`not_found` when none); `PutSchedule({medication_id, interval_days
  1..60, anchor_date (2000-01-01..2100-12-31), clock_time, steps 1..20 (exactly one with doses 0, the last),
  optional position, remind, second_reminder_hours 0..48 and < interval_days × 24}) → {Schedule}` (creates or
  replaces; an unset position is (1,0) on create and the current position on replace; position clamped;
  archived medication → `failed_precondition medication_archived`); `PauseSchedule({medication_id})`;
  `ResumeSchedule({medication_id})` (archived → `failed_precondition`); `SkipOccurrence({id}) → {Occurrence}`
  (not pending → `failed_precondition occurrence_not_pending`); `ListUpcoming({medication_id (empty: all), from,
  to, page_token, page_size}) → {repeated Occurrence, next_page_token}` (pending, soonest first);
  `MatchDose({medication_id, taken_at, dose_id}) → {Occurrence occurrence}` (what a dose would settle, the given
  dose's own link counted free; unset when none).
- `enum LateState {UNSPECIFIED, PENDING, KEEP, COUNT}`; `LateQuestion{state, keep_next_at, count_next_at}`;
  `Dose` gains `Occurrence settles = 8`, `LateQuestion late_question = 9` (unset when not more than 12 h from due),
  `bool unlinked = 10`; `DoseFields` gains `bool unlinked = 6`; a pending question whose `late_until` has passed
  reads as `KEEP`. `AnswerLateDose({dose_id, state in [KEEP, COUNT]}) → {Dose}` (no pending question →
  `failed_precondition no_pending_question`; COUNT moves the anchor to the dose's local date).
- `GetHome` gains `repeated NextDose next_doses = 5` (`NextDose{medication_id, bool scheduled, bool paused, int32
  interval_days, int64 amount_minor (current step), Occurrence next (earliest pending; unset when none)}`, one per
  active medication: pending soonest first, then paused, then unscheduled) and `repeated Dose late_questions = 6`.
- `TimelineEntry` gains `Occurrence skipped = 2`; `GetTimeline` and Home's latest entries merge skipped
  occurrences (at their due time) with doses under `ENTRY_TYPE_DOSE`, one page token over both.
- `store.SyncSchedule(ctx, tx, userID, scheduleID string, now time.Time) error`, in this order: unlink links that
  are no longer valid (dose gone, detached, another medication, beyond half) back to `pending`; expire `pending`
  rows past expiry; make the pending rows equal `schedule.Desired` (keep matching due times, delete the rest,
  insert the missing; `near` = due times of non-pending rows and taken times of linked doses; none when paused);
  link each free, not-detached dose (oldest first) to the nearest free `pending`/`expired` row within half;
  set each linked dose's question (late and none → pending until `Next(due)`; not late → none; an answer is
  kept); write planned amounts. Every write that can change occurrences calls it in its own transaction:
  `PutSchedule`, `Pause`, `Resume`, `SkipOccurrence`, `AnswerLateDose`, `LogDose`, `UpdateDose` (both
  medications), `DeleteDose` (after freeing its row), `ArchiveMedication` (pauses), `UpdateProfile` (every
  schedule).

- [ ] **Step 1: failing tests** in `schedules_test.go`, with `WithClock` set to a fixed instant:
  `TestPutAndGetSchedule` (round trip; interval 0 and 61, a dose count on the last step, second reminder of 24 h on
  a daily schedule, a 2026-02-30 date refused `invalid_argument`); `TestNoDuplicateOccurrenceAfterRestart`;
  `TestTitrationCountsDosesTaken` (steps 250 ×2, 500 ×2, 1000; logging each due dose moves the planned amounts
  250, 250, 500, 500, 1000; deleting one steps back); `TestSkipDoesNotAdvance` (skipped stays on the timeline as
  skipped; the next planned amount is unchanged; skipping again `failed_precondition`);
  `TestLateDoseKeepUsualDay` and `TestLateDoseCountFromThisDose` (a dose 3 days late settles the occurrence and
  asks; keep: next due unchanged; count: next due is the dose's day plus the interval; a dose 11 h late asks
  nothing; answering twice `failed_precondition`; the question lapses at the next due time);
  `TestEarlyDoseSettlesTheNextOccurrence`; `TestDontLinkSettlesNothing`; `TestPauseAndResume` (pause deletes
  pending, history stays; resume materialises from the resume date; archiving pauses; restoring leaves it
  paused); `TestTimeZoneChangeKeepsClockTime`; `TestDaylightSavingKeepsClockTime`; `TestHomeNextDoses`; and the
  five Review Focus tests. `TestAccessMatrix` rows and `TestOtherPersonsIdsAreNotFound` for every new method;
  `TestRecordTablesAreEveryTenantTable` and `TestEraseLeavesNoRow` with a schedule, a skipped occurrence and a
  settled dose in `populate`.
- [ ] Steps 2–5: run (fail), implement, run (pass; gofmt, vet, staticcheck, `tenantkit gen` clean), commit
  "Schedules, occurrences and the late-dose question".

### Task 3: Screens

**Files:** `ui/src/routes/(app)/medications/[medication]/schedule/` (form, `?/save`, `?/pause`, `?/resume`;
"Add a step" posts `intent=add_step`, which answers the values with one more step, so it works without
JavaScript), `…/schedule/occurrences/[occurrence]/skip/` (the confirm as a page, in the sheet from Home),
`ui/src/routes/(app)/doses/[dose]/question/` (the late-or-early question); `ui/src/lib/server/schedules.ts`;
`DoseForm.svelte` (Counts as, "Don't link"), `lib/server/doses.ts` (amount prefilled from the matched
occurrence's planned amount, else the last dose), `lib/sheet.ts` (a save that answers with the question opens it
in the same sheet), `RecordSheet.svelte`, Home, Medications, Timeline; e2e `schedules.spec.ts`, `pages.a11y.spec.ts`.

- Home: the question row above Next dose ("Your dose on {date} was {n} days later|earlier than planned. Keep your
  usual day, or count from that dose?" [Answer]); a Next dose card per active medication ("{medication} ·
  {planned amount}", "Due {weekday} {time} · in {d} days {h} hours" or "Due since {weekday} {time}", or "Paused",
  or "No schedule" with [Set a schedule]); the first card's Log dose is the page's primary action; [Skip this dose]
  opens the confirm.
- Medications: "{name} · {route} · {amount} every {n} days" and "Next dose {date}" with [Schedule], or "no schedule"
  with [Set a schedule].
- Timeline: "Skipped · {medication} {amount}", not a link (nothing edits a skip).
- e2e: set a titrated schedule from Medications; Home shows the next dose with its countdown; log it from Home
  (Counts as, amount prefilled from the plan); skip one behind its confirm and see it on the timeline; a dose 3
  days late asks the question and "Count from this dose" moves the next dose; pause and resume; the schedule form
  without JavaScript (Add a step, Save); axe and the 390 px floor on the schedule, skip and question pages.

- [ ] Steps: write e2e (fail), implement, `pnpm check`, `pnpm test:e2e` (all pass), commit "Schedule, next dose,
  skip and late-dose screens".

### Task 4: Verify

- [ ] Plan 1's Task 6 checks; no push, PR or merge here (the coordinator's).
