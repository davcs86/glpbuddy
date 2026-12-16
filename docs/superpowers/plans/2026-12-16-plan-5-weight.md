# Plan 5: Weight — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A person logs, edits and deletes weights; sets an optional height and goal weight in Profile; reads a
weight page with ranges, the daily points, the 7-day trend, segments coloured by the dose in effect, the goal line
and distance, BMI; sees the Weight row on Home and weight entries on the timeline.

**Architecture:** Additive contract methods on `GlpbuddyService`; migration `0004_weight.sql` (the `weights` table
and the profile's height and goal through `ALTER TABLE`); a pure package `api/internal/units` that converts a typed
weight or height into its other column at save and edit; a pure package `api/internal/weight` for the derived values
(daily values, trend, dose in effect, changes, the start, BMI), computed on every read and never stored. The UI
draws the chart as a server-rendered SVG from `GetWeightSeries` and opens the weight form in the app's
`RecordSheet` (plan 3).

**Tech Stack:** as plan 1.

**Spec:** `docs/superpowers/specs/2026-12-09-glpbuddy-design.md` — 6.2 (three columns, one converting package),
6.3 (`weights`, the profile's height and goal, BMI never stored, the starting weight), 6.4 (Weight group,
`GetTimeline` types), 6.5, 7.4 row 4, 9.1, 9.2; not 9.3 (plan 10), 9.4 (plan 12) or 21 (plan 11: no `mcp_tool`
mark now). Page specs `docs/plans/ui/pages/weight.md` (without its maintenance parts), `profile.md` (Height and Goal
weight), `home.md` (Weight row), `timeline.md` (weight rows, Show). Design system `COMPONENTS.md` §12, `PATTERNS.md`
P1, P4, P11.

## Global Constraints

- Everything in plans 1, 3 and 4's Global Constraints; the contract is additive; migrations 0001 to 0003 are not
  edited.
- Units: 1 lb = 453.59237 g; 1 in = 25.4 mm; integer arithmetic, rounding half away from zero. A weight is stored as
  grams, hundredths of a pound and the typed unit (`kg` or `lb`; stones are typed and shown as pounds); a height as
  millimetres, hundredths of an inch and the typed unit (`cm` or `in`). The typed column is stored exactly, the other
  derived by `api/internal/units` at save and edit only. Charts, trends and BMI read grams and millimetres.
- Bounds (contract): a weight or goal 20 to 500 kg — `grams` 20000..500000 or `centi_pounds` 4410..110231; a height
  50 to 272 cm — `millimetres` 500..2720 or `centi_inches` 1969..10709; a weight's time from 2000-01-01, at most a day
  ahead; a note at most 500 characters.
- Constants: `WeightTrendDays = 7`; ranges `WeightWeekDays = 7`, `WeightMonthDays = 30`, `WeightThreeMonthsDays =
  91`, `WeightSixMonthsDays = 182` (N days ending today, in the person's zone); `MaxWeightSeriesDays = 3660` (a
  longer "since the start" shows its last 3660 days); `HomeWeightChangeDays = 30`.
- A day is a calendar date in the profile's time zone (UTC without one). A day's value is its last entry by time
  (ties by id). The trend on a day is the mean, in whole grams, of the daily values in the 7 days ending on it, the
  days before the range included. The range's change and average change per week come from the trend of its first
  and last days with a value (per week = change × 7 / days between them); none with fewer than two such days.
- The start: the local day of the first dose of any medication (archived ones included), else of the first weight.
  The starting weight: the last weight on or before the start's day, else the earliest. Home's change since the
  start is the latest weight minus the starting weight; its change in the last 30 days is the latest minus the last
  weight on or before the day 30 days before today, else the earliest; each is absent when its reference is the
  latest weight itself.
- The dose in effect on a day: the amount of the most recent dose of the chart's medication taken on or before that
  day (local); none before its first dose. The chart's medication: the one asked for (any of the caller's), else the
  active medication with a dose whose first dose is earliest; none when no active medication has a dose.
- The distance to the goal and BMI read the latest weight: distance = |latest − goal|; BMI = kg / m², one decimal,
  only with a height.
- Words from the page specs, unchanged: "Weight", "Add weight", "Range", "1 week", "1 month", "3 months", "6 months",
  "Since the start", "Colour by dose of", "In this range", "{change} · {average change} per week", "Goal",
  "{distance} to your goal of {goal}", "BMI", "Entries", "No weight yet", "{change} since you started · {change} in
  the last 30 days", "Weight · {value}", "Show", "Doses", "Height", "Goal weight", "Body".
- Nothing grades (AGENTS rule 6): no green or red, no "great", "on track", "behind", no projected date; a change is a
  signed number ("−1.2 kg", "+0.4 kg"). Every chart has its numbers as text on the page; colour is doubled by labels.
- Logs carry ids and enumerated facts only: never a weight, height or goal.

## Review Focus

- A weight logged at 23:30 in Madrid (22:30 UTC) and one at 00:30 the next morning are two days, and two entries on
  one local day give the later one: the day is the person's, not UTC's. Test `TestDailyValueIsTheLastOfTheLocalDay`
  in Task 1 and `TestWeightSeriesUsesTheProfileZone` in Task 2.
- An entry typed in pounds is shown exactly as typed after the profile switches kg → lb → kg, and stones typed are
  stored as the same pounds; nothing stored moves when the unit preference changes. Test
  `TestWeightKeepsTheTypedValue` in Task 2.
- The first days of a range: their trend reads the daily values up to six days before the range, and the dose in
  effect on them comes from a dose before the range. Test `TestTrendAndDoseLookBackBeforeTheRange` in Task 1.
- Another person's weight id in `GetWeight`, `UpdateWeight`, `DeleteWeight`, and their medication id in
  `GetWeightSeries`: `not_found`, byte-identical to an unknown id. Test `TestOtherPersonsIdsAreNotFound` gains them in
  Task 2.
- Switching the height or weight unit on the profile form in the same save as a height and a goal are entered: the
  values are read in the unit they were drawn in, then shown in the new one. E2e `changing units keeps height and
  goal` in Task 3.

---

### Task 1: Units and weight arithmetic

**Files:** create `api/internal/units/units.go`, `units_test.go`, `api/internal/weight/weight.go`, `weight_test.go`;
`api/internal/constants/constants.go` gains the constants above.

**Interfaces — Produces:**
- `units.Mass struct{ Grams, CentiPounds int64 }`, `units.FromGrams(g int64) Mass`, `units.FromCentiPounds(c int64)
  Mass`; `units.Length struct{ Millimetres, CentiInches int64 }`, `units.FromMillimetres(mm int64) Length`,
  `units.FromCentiInches(ci int64) Length`. Negative inputs convert symmetrically (changes are signed).
- `weight.Entry struct{ ID string; At time.Time; Grams int64 }`; `weight.Dose struct{ At time.Time; AmountMinor
  int64 }`; `weight.Day struct{ Date schedule.Date; Entry Entry; TrendGrams, DoseMinor int64 }`;
  `weight.Change struct{ Date schedule.Date; AmountMinor int64 }`.
- `weight.Series(entries []Entry, doses []Dose, loc *time.Location, from, to schedule.Date) []Day`: one Day per date
  in [from, to] with an entry, oldest first; `entries` may start before `from`.
- `weight.DoseChanges(doses []Dose, loc *time.Location, from, to schedule.Date) []Change`: each date in [from, to]
  whose amount in effect differs from the day before's (the first dose included).
- `weight.Changes(days []Day) (change, perWeek int64, ok bool)`.
- `weight.Start(firstDose, firstWeight *time.Time, loc *time.Location) (schedule.Date, bool)`.
- `weight.BMI(grams, millimetres int64) float64` (one decimal).
- `weight.Midnight(d schedule.Date, loc *time.Location) time.Time` (the day's first instant in loc).

- [ ] **Step 1: failing tests** `TestConversionsRound` (80000 g = 17637 hundredths of a lb; 17640 = 80014 g; 1705 mm
  = 6713 hundredths of an inch; 7000 = 1778 mm; −1000 g = −220); `TestDailyValueIsTheLastOfTheLocalDay` (Madrid,
  UTC+1 in March: 21:30Z and 22:10Z on 2 March are the 2nd at 22:30 and 23:10 local, the later wins; 23:30Z is the
  3rd); `TestTrendAndDoseLookBackBeforeTheRange` (daily 80.0, 79.0, …
  from six days before `from`: the first day's trend is the mean of seven; a dose of 250 two weeks before and 500 on
  the range's third day at 23:00 local: days 1–2 carry 250, day 3 carries 500; DoseChanges gives day 3 only, and the
  first dose's day when it is in range); `TestChanges` (one day: not ok; trend 80000 → 78600 over 14 days: change
  −1400, per week −700); `TestStart` (dose first; weight when no dose; neither: not ok); `TestBMI` (80000 g, 1750 mm =
  26.1).
- [ ] Steps 2–5: run (fail), implement, run (pass; gofmt, vet, staticcheck), commit "Units and weight arithmetic".

### Task 2: Weights and the profile's body in the API

**Files:** `api/internal/store/migrations/0004_weight.sql`; `api/internal/store/weights.go`; `profiles.go`,
`store.go` changed; `api/internal/service/weights.go`; `profile.go`, `service.go`, `home.go`, `timeline.go` changed;
proto additions; tests in `api/internal/service/weights_test.go`, `service_test.go` (`recordCalls`, `populate`),
`medications_test.go` (`TestOtherPersonsIdsAreNotFound`).

Migration: `weights(id PK, user_id → users ON DELETE CASCADE, measured_at INTEGER, grams > 0, centi_pounds > 0,
typed_unit IN ('kg','lb'), note NULL, created_at, updated_at) STRICT`, index `(user_id, measured_at)`; `profiles`
gains `height_mm`, `height_centi_inches`, `height_typed IN ('cm','in')`, `goal_grams`, `goal_centi_pounds`,
`goal_typed IN ('kg','lb')`, all NULL when unset (the typed column's check requires its two values with it).
`store.RecordTables`: `occurrences, schedule_steps, schedules, doses, weights, site_settings, medications, profiles`.

**Interfaces — Consumes:** Task 1. **Produces** (reads `record:read`, writes `record:write`):
- `Mass{int64 grams; int64 centi_pounds}`, `Length{int64 millimetres; int64 centi_inches}`; `MassInput{oneof value
  (required) {grams; centi_pounds}}`, `LengthInput{oneof value (required) {millimetres; centi_inches}}` with the
  bounds above.
- `ProfileSettings` gains `LengthInput height = 6`, `MassInput goal_weight = 7` (unset: none); `Profile` gains
  `Length height = 6`, `Mass goal_weight = 7`. `UpdateProfile` replaces them with the rest.
- `Weight{id, measured_at, Mass weight, note}`; `WeightFields{measured_at (required, ≥ 2000, ≤ now + 1 day),
  MassInput weight (required), note ≤ 500}`. `LogWeight({weight}) → {Weight}`; `GetWeight({id}) → {Weight}`;
  `UpdateWeight({id, weight}) → {Weight}`; `DeleteWeight({id}) → {}`; `ListWeights({from, to, page_token,
  page_size}) → {weights, next_page_token}` (newest first; the page token of `ListDoses`).
- `enum WeightRange {UNSPECIFIED, WEEK, MONTH, THREE_MONTHS, SIX_MONTHS, SINCE_START}`;
  `GetWeightSeries({range (defined, not 0), medication_id ≤ 64 (empty: the default)}) → {from_date, to_date ("YYYY-
  MM-DD"), repeated WeightDay days {date, Mass weight (the day's entry as stored), Mass trend, int64
  dose_amount_minor (0: none)}, medication_id (empty: none), unit, repeated DoseChange dose_changes {date,
  amount_minor}, Mass change, Mass change_per_week (unset with fewer than two days), Mass goal, Mass goal_distance
  (unset without a goal or a weight), float bmi (0 without a height or a weight)}`. "Since the start" with no start
  is today alone. An unknown or another person's medication id is `not_found`.
- `GetHome` gains `HomeWeight weight = 7` (`{Weight latest, Mass change_since_start, Mass change_last_30_days}`;
  unset with no weight).
- `EntryType` gains `ENTRY_TYPE_WEIGHT = 2`; `TimelineEntry` gains `Weight weight = 3`; `GetTimeline` and Home's
  latest entries merge weights with doses and skipped doses under one page token; types filter: `DOSE` brings doses
  and skipped doses, `WEIGHT` weights, empty both.

- [ ] **Step 1: failing tests** in `weights_test.go`, with `WithClock` fixed: `TestWeightRoundTrip` (log in kg and
  in lb, get, update, delete, list newest first with paging; 19.99 kg, 500.01 kg, a time two days ahead refused
  `invalid_argument`); `TestProfileBody` (height in cm and in inches, goal in kg and lb round trip both columns;
  update without them clears them; 2.73 m refused); `TestWeightSeries` (week range of daily entries: days, trends,
  change, per week; goal distance and BMI from the latest weight; no goal or no height: unset and 0; one entry: one
  day, no change); `TestWeightSeriesColoursByDose` (two active medications: the earlier first dose colours by
  default, the other when asked; dose changes listed; no medication: empty id and doses 0);
  `TestWeightSeriesSinceTheStart` (from the first dose's day; with no dose, the first weight's; with neither, today);
  `TestHomeWeight` (none: unset; one: latest, no changes; changes since the start and over 30 days as defined);
  `TestTimelineMergesWeights` (doses and weights newest first across pages; `WEIGHT` alone; `DOSE` alone);
  `TestWeightSeriesUsesTheProfileZone`; `TestWeightKeepsTheTypedValue`. `TestAccessMatrix` rows and
  `TestOtherPersonsIdsAreNotFound` for every new method; `populate` logs a weight and sets a height and a goal, so
  `TestRecordTablesAreEveryTenantTable` and `TestEraseLeavesNoRow` cover `weights`; `TestNoRequestNamesAPerson`
  passes unchanged.
- [ ] Steps 2–5: run (fail), implement, run (pass; gofmt, vet, staticcheck, `tenantkit gen` clean), commit "Weights,
  height and goal in the API".

### Task 3: Screens

**Files:** `ui/src/routes/(app)/weight/` (`+page.server.ts`, `+page.svelte`), `weight/new/`, `weight/[entry]/`
(`?/save`, `?/delete`); `ui/src/lib/weight.ts` (formatting in the person's unit; client-safe), `ui/src/lib/server/
weights.ts` (form reading, views), `ui/src/lib/components/WeightChart.svelte`, `WeightForm.svelte`; `glp.ts`
(bounds), `nav.ts` (Weight after Medications), `RecordSheet.svelte`, a new `BodyFields.svelte` on the profile page only
(the welcome form keeps `ProfileFields.svelte` as it is), `lib/server/glp.ts` (profile body read and write), Home, Timeline; e2e `weight.spec.ts`,
`pages.a11y.spec.ts`.

- Weight page: header with [Add weight] (the page's primary action, a sheet); "Range" as links styled as the
  segmented control (`?range=week|month|3m|6m|start`, default `month`); "Colour by dose of" as a GET form with a
  select and [Show], only with two or more active medications with a dose; the chart; "In this range {change} ·
  {average change} per week"; "Goal {distance} to your goal of {goal}" with a goal; "BMI {value}" with a height;
  "Entries" (the range's weights, newest first, each opening its edit sheet; [Older] pages).
- Chart (`COMPONENTS.md` §12): an SVG with `role="img"` and an `aria-label` naming the range, its summary rows as the
  text summary, and a "Chart data" `Collapsible` holding a table (Date, Weight, 7-day trend, Dose in effect). Daily
  points joined by a line in segments, each coloured by the dose in effect at its end point; the colour steps are
  mixes of `--muted-foreground` and `--foreground` by the amount's rank (no new token; no green or red); a legend
  names each amount and "Before the first dose" when shown; a dashed vertical marker labelled with the amount at each
  dose change; the trend a thicker line in `--primary` (legend "7-day trend"), drawn with two days or more; the goal a
  dotted line in `--muted-foreground` labelled "Goal {goal}". Ticks 11 px; everything else ≥ 12 px. No points:
  "No weights in this range."; one point: "Only one weight in this range, so there is no line to draw." No entries at
  all: "No weight yet" and [Add weight].
- Weight form (add and edit, P1): Weight in the profile's unit (one field "Weight (kg)" or "Weight (lb)", two for
  st_lb "Weight (st)" and "Weight (lb)"), When [date][time] (now by default; not in the future, not before 2000),
  Note; edit adds "Delete this weight" ("The weight is removed from your record." [Yes, delete this weight]). Toasts
  "Weight added", "Weight saved", "Weight deleted".
- Profile: a "Body" group: Height (cm: "Height (cm)"; ft_in: "Height (ft)", "Height (in)"; hint "Optional; used only
  to show BMI.") and Goal weight (as the weight form's fields, hint "Optional"); hidden fields name the units the
  inputs were drawn in, so a unit switch in the same save reads them correctly. The welcome form is unchanged.
- Home: the Weight row after Suggested site: "{latest} · {date}", "{change} since you started · {change} in the last
  30 days" (each part only when present), [Add weight]; or "No weight yet" and [Add weight].
- Timeline: "{time} Weight · {value}" rows linking to the edit sheet; "Show [x] Doses [x] Weight" as checkbox rows in
  the GET form with [Show] (P4 without JavaScript, the same with it); the range links and Older keep the filter.
- e2e: add three weights on three days from the Weight page's sheet; the chart, its table and "In this range" show;
  edit one and delete one; a goal and a height set in Profile give the Goal and BMI rows; st and lb display; the
  chart coloured by two dose amounts with their legend and marker; the selector with two medications; Home's Weight
  row; the timeline's weight rows and Show filter; the weight form without JavaScript refuses an empty weight; and
  the Review Focus e2e. Axe and the 390 px floor on `/weight` (empty, one entry, several), `/weight/new`, the edit
  page, `/profile` and `/timeline` with weights.

- [ ] Steps: write e2e (fail), implement, `pnpm check`, `pnpm test:e2e` (all pass), commit "Weight, height and goal
  screens".

### Task 4: Verify

- [ ] Plan 1's Task 6 checks; no push, PR or merge here (the coordinator's).
