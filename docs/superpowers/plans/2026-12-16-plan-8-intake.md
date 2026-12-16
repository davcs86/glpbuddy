# Plan 8: Intake — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A person types protein, calories and water by hand (no food list), edits and deletes each entry, sets
optional daily targets in Profile, reads an Intake page with today's totals against the targets, quick adds of water,
the last 7 days and today's entries, and sees intakes on the timeline (with each day's total) and in Home's "Today"
block.

**Architecture:** Migration `0006_intake.sql` adds the `intakes` table (water in three columns, as weights) and the
profile's three optional targets (the water one in three columns, as the goal weight). `api/internal/units` gains the
water conversion. Additive methods on `GlpbuddyService`: `LogIntake`, `GetIntake`, `UpdateIntake`, `DeleteIntake`,
`ListIntakes`, `GetDailyIntake`; `GetTimeline` merges intakes and returns each shown day's totals; `GetHome` gains
today's totals and the targets. Daily totals are sums over the person's local day, computed on every read and never
stored. The UI adds the Intake pages, the profile's "Daily targets" group, the timeline rows and day totals, and
Home's "Today" card.

**Tech Stack:** as plan 1 (tenantkit v1.4.1, Go 1.27.4, SvelteKit with the Node adapter, SQLite).

**Spec:** `docs/superpowers/specs/2026-12-09-glpbuddy-design.md` — G10; 6.1 (entries editable and deletable, notes,
bounds in the contract); 6.2 (water `ml` or `floz`, three columns, hundredths of a US fluid ounce at 29.5735 ml;
protein grams and kilocalories with no imperial form); 6.3 (`intakes`; the profile's daily targets); 6.4 (the Intake
group, `GetTimeline` merging intakes, daily summaries in the person's zone, `not_found` for another person's id); 6.5;
7.4 row 5 ("Today") and row 6 (latest entries); 14 (access matrix, other-person ids, erasure, no value in a log
line); 17 (navigation entry "Intake"). Not 12.1's weekly averages or 12.2/12.4's intake sections (plan 10), not 11
(plan 9), not 21 (plan 11: no `mcp_tool` mark, no `source` column). Page specs `docs/plans/ui/pages/intake.md`,
`profile.md` (Daily targets), `home.md` (Today, latest entries), `timeline.md` (Show … Intake, Day total). Design
system `COMPONENTS.md` §1, §15, `PATTERNS.md` P1–P6.

**What this plan stands on:** plans 1 and 3–7 as merged on `claude/plan-8-intake` (`f2a454e`). The signatures quoted
below (`listEntries(ctx, p page, withDoses, withWeights, withSideEffects bool)`, `store.Range`, `store.Cursor`,
`ranged`, `pageOf`, `encodeToken`, `invalid`, `notFound`, `instant`, `timeUnix`, `profileFrom`, `profileMsg`,
`store.Profile`, `store.ZoneOf`, `schedule.ParseDate`, `schedule.DateOf`, `Date.At`, `Date.AddDays`, the UI's
`readKept`, `KeptFields.svelte`, `RecordSheet.svelte`'s `forms`, `savedInSheet`, `inSheet`) are as of that commit. If
one differs when a task starts, stop and report rather than adapt.

## Open questions for the owner

The design and the page specs are silent or disagree on the items below (AGENTS rule 13). The plan follows each
**recommended default** so execution can proceed; a "no" from the owner changes only the named task.

1. **Bounds of an entry and of a target.** The spec gives none. Options: (a) none beyond "more than 0"; (b) bounds
   that refuse a typing slip and never a real value. **Recommended (b), the same for an entry and a target:** protein 1
   to 1000 g, calories 1 to 20000 kcal, water 1 to 10000 ml or 0.04 to 338.14 US fl oz (hundredths 4 to 33814, which
   convert to 1 and 10000 ml). They are request bounds, so they live in the contract's protovalidate rules (spec 6.1,
   AGENTS rule 11), not in `constants.go`; the UI mirrors them in `ui/src/lib/glp.ts` as it does the weight bounds.
   (Tasks 1, 3.)
2. **Precision of protein and calories.** Spec 6.2 says "grams" and "kilocalories" only. Options: whole numbers;
   tenths. **Recommended: whole grams and whole kilocalories**; water whole millilitres or hundredths of a fl oz, as 6.2
   fixes. (Tasks 1, 3.)
3. **How a water total is summed.** Spec 6.2 converts at save only and has charts read the metric column; a total is
   neither. Options: (a) sum each stored column on its own, so two entries typed as 8 fl oz read "16 fl oz" (and 474 ml);
   (b) sum millilitres and convert, so they read "16.03 fl oz". **Recommended (a).** (Task 2.)
4. **Which days "Last 7 days" covers.** **Recommended: today and the six days before, newest first**, as the
   timeline's "Last 7 days" range is; the alternative is the seven days before today. (Task 3.)
5. **Where the fixed sentence goes.** "Type the numbers from wherever you track food. glpbuddy has no food list." is
   listed with the form. **Recommended: at the top of the add and edit form**, above Amount; the alternative is under
   the Intake page's heading. (Task 3.)
6. **An intake's row on the timeline and Home.** `timeline.md` shows no intake row, yet spec 6.4 merges intakes into
   `GetTimeline` and every timeline row "is a link to its edit form"; `intake.md` writes its own list "{time} Protein
   30 g". **Recommended: rows "{time} Protein · 30 g"** (the timeline's "{kind} · {value}" shape of "Weight · {value}"),
   each opening its edit sheet; on the Intake page "Protein 30 g" as written. The "Day total" line shows only under a day
   that has an intake on the page, and only while Intake is among the kinds shown. (Tasks 2, 4.)
7. **Words the page specs do not give.** **Recommended, modelled on the weight page's words:** the [ + ] buttons are
   outline icon buttons named "Add protein", "Add calories", "Add water" (`aria-label` and `title`); sheet and page
   titles "Add protein" / "Edit protein" (and calories, water); the amount field "Protein (g)", "Calories (kcal)", "Water
   (ml)" or "Water (US fl oz)"; toasts "Protein added", "Protein saved", "Protein deleted" (likewise per kind) and
   "Water added" for a quick add; delete "Delete this entry" with "The entry is removed from your record." [Yes, delete
   this entry] (`intake.md` lists no Delete, but spec 6.1 makes every entry deletable); no entry today: "Nothing logged
   today."; refusals "Enter an amount from 1 to 1000 g" (and 20000 kcal, 10000 ml, "from 0.04 to 338.14 US fl oz"), and
   for a target "Enter a target from 1 to 1000 g" and so on; the target fields "Protein (g)", "Calories (kcal)", "Water
   (ml)" / "Water (US fl oz)", each with the hint "Optional". The Intake page has no primary button (the page spec marks
   none); Home's stays "Log dose". (Tasks 3, 4.)
8. **Water's unit in Home's "Today".** `home.md` writes "Water {n} of {target}" without a unit, `intake.md` "Water {n} of
   {target} {ml|fl oz}". **Recommended: the unit on both.** (Task 4.)

## Global Constraints

- Everything in plans 1 and 3–7's Global Constraints. The contract is additive (no field renamed or renumbered);
  migrations 0001–0005 are not edited; derived values are computed on read (AGENTS rule 9): a day's totals are never
  stored.
- **Units** (spec 6.2): 1 US fl oz = 29.5735 ml, so hundredths = round(ml × 10^6 / 295735) and ml = round(hundredths ×
  295735 / 10^6), integer arithmetic, half away from zero (the `round` of `units.go`). A water amount, an entry's or a
  target's, is stored as millilitres, hundredths of a US fl oz and the typed unit (`ml` or `floz`); the typed column is
  exact, the other derived by `api/internal/units` at save and edit only. Protein is whole grams, calories whole
  kilocalories, one column each (open question 2).
- **Bounds** (contract; open question 1): protein 1..1000 g, calories 1..20000 kcal, water 1..10000 ml or 4..33814
  hundredths of a fl oz, for an entry and for a target alike; an entry's time from 2000-01-01, at most a day ahead (as
  a weight's); a note at most 500 characters. A target of 0 (protein, calories) or unset (water) is none.
- **A day** is a calendar date in the profile's time zone (UTC without a profile): `[d.At(0, loc), d.AddDays(1).At(0,
  loc))`, so a daylight-saving day is 23 or 25 hours. A day's totals are the sums of its entries per kind; water sums
  each of its two columns on its own (open question 3).
- **Constants** (`api/internal/constants/constants.go`): `MaxDailyIntakeDays = 31` (Task 2; the longest
  `GetDailyIntake` range, spec 6.5's cap on a computation). UI: `INTAKE_LAST_DAYS = 7` in
  `ui/src/lib/server/constants.ts`; the contract's bounds mirrored in `ui/src/lib/glp.ts` (`MAX_PROTEIN_GRAMS = 1000`,
  `MAX_CALORIES_KCAL = 20000`, `MIN_WATER_ML = 1`, `MAX_WATER_ML = 10000`, `MIN_WATER_CENTI_FLOZ = 4`,
  `MAX_WATER_CENTI_FLOZ = 33814`).
- **Words, unchanged** from the page specs: "Intake", "Today", "Protein {n} of {target} g", "Calories {n} of {target}
  kcal", "Water {n} of {target} {ml|fl oz}" (without a target: "Protein {n} g", and so on), "+250 ml", "+500 ml" (in US
  fl oz: "+8 fl oz", "+16 fl oz"), "Last 7 days", "Entries today", "{time} Protein 30 g", "Set daily targets", "Amount",
  "When", "Note", "Daily targets", "Protein", "Calories", "Water", "Show … Intake", "Day total: protein {n} g · calories
  {n} kcal · water {n}" (water with its unit), and exactly: "Type the numbers from wherever you track food. glpbuddy
  has no food list." Words the page specs lack are open question 7's.
- **Nothing grades** (AGENTS rule 6): a total against its target is the text "{n} of {target}" and nothing else: no
  colour, bar, tick, "reached", "enough" or "left". G10: no food list, search or suggestion.
- **No value in a log line** (AGENTS rule 4): never an amount, a target or a note; ids and enumerated facts only.
- **Wire shapes the UI reads** (Task 1 produces, Tasks 2–4 consume): an `Intake`'s kind is the case of its `amount`
  oneof (`proteinGrams`, `caloriesKcal`, `water`); a `Volume` is `{millilitres, centiFluidOunces}` (bigint in TS).

## Review Focus

- A day is the person's: an intake at 23:30 in Madrid and one at 00:30 the next morning are two days, and on the
  23-hour day of the spring change (29 March 2026) an entry at 23:59 local is still that day. Test
  `TestDailyIntakeUsesTheProfileZone` in Task 2.
- Two waters typed as 8 fl oz read "16 fl oz" for the day, not "16.03 fl oz", and the same day reads "474 ml" after the
  profile switches to ml; nothing stored moves when the unit changes. Test `TestWaterTotalsSumEachColumn` in Task 2 and
  e2e `water in US fl oz` in Task 3.
- Saving the profile form for any other reason (a new time zone, a new water unit) keeps the targets exactly: a water
  target typed as 2000 ml, shown as 67.63 fl oz after the switch and saved untouched, is still 2000 ml. `UpdateProfile`
  replaces every setting, so the form must re-send them as kept values. E2e `saving the profile keeps the daily
  targets` in Task 3; `TestProfileTargets` pins that an update without targets clears them in Task 1.
- Another person's intake id in `GetIntake`, `UpdateIntake` or `DeleteIntake` is `not_found`, byte-identical to an
  unknown id, and changes nothing. `TestOtherPersonsIdsAreNotFound` gains them in Task 1.
- A `GetDailyIntake` range that runs backwards, is longer than 31 days, or names a date that does not exist
  ("2026-02-30") is refused `invalid_argument` (`intake_range`), never `internal`; a person with no profile yet gets
  today in UTC and no targets. Test `TestDailyIntakeRangeRules` in Task 2.

---

### Task 1: Intakes and targets in the API

**Files:**
- Create: `api/internal/store/migrations/0006_intake.sql`, `api/internal/store/intakes.go`,
  `api/internal/service/intakes.go`, `api/internal/service/intakes_test.go`
- Modify: `proto/glpbuddy/v1/glpbuddy.proto`, `api/internal/units/units.go`, `units_test.go`,
  `api/internal/store/store.go` (`RecordTables`), `api/internal/store/profiles.go`, `api/internal/service/profile.go`,
  `api/internal/service/timeline.go`, `api/internal/service/home.go`, `api/internal/service/service_test.go`
  (`recordCalls`, `populate`), `api/internal/service/medications_test.go` (`TestOtherPersonsIdsAreNotFound`), `gen/` and
  `ui/src/lib/gen/` (regenerated)

**Migration** `0006_intake.sql` (STRICT, as 0004):
- `intakes (id PK, user_id → users ON DELETE CASCADE, at INTEGER NOT NULL, kind TEXT NOT NULL CHECK (kind IN
  ('protein','calories','water')), amount INTEGER NOT NULL CHECK (amount > 0), centi_floz INTEGER CHECK (centi_floz >
  0), typed_unit TEXT CHECK (typed_unit IN ('ml','floz')), note TEXT, created_at, updated_at, CHECK ((kind = 'water') =
  (centi_floz IS NOT NULL) AND (kind = 'water') = (typed_unit IS NOT NULL)))` — `amount` is grams, kilocalories or
  millilitres; index `intakes_user_at (user_id, at)`.
- `profiles` gains `protein_target_g INTEGER CHECK (> 0)`, `calories_target_kcal INTEGER CHECK (> 0)`,
  `water_target_ml`, `water_target_centi_floz` (each `> 0`), `water_target_typed TEXT` checked as `goal_typed` is (in
  `('ml','floz')`, NULL exactly when the two values are). All NULL when unset.
- `store.RecordTables` becomes `occurrences, schedule_steps, schedules, side_effects, side_effect_types, intakes,
  doses, weights, site_settings, medications, profiles`.

**Interfaces — Consumes:** `units.round`; `store.Range`, `store.Cursor`, `ranged`, `affectedOne`, `nullable`,
`positive`, `newID`; service `pageOf`, `encodeToken`, `notFound`, `instant`, `profileFrom`, `profileMsg`,
`listEntries`.

**Interfaces — Produces** (contract; reads `record:read`, writes `record:write`; numbers are the next free in the
current file):
- `units.Volume struct{ Millilitres, CentiFluidOunces int64 }`; `units.FromMillilitres(ml int64) Volume`;
  `units.FromCentiFluidOunces(c int64) Volume`.
- `message Volume { int64 millilitres = 1; int64 centi_fluid_ounces = 2; }`; `message VolumeInput { oneof value
  { option (buf.validate.oneof).required = true; int64 millilitres = 1 [1..10000]; int64 centi_fluid_ounces = 2
  [4..33814]; } }`.
- `message IntakeFields { oneof amount { option (buf.validate.oneof).required = true; int64 protein_grams = 1
  [1..1000]; int64 calories_kcal = 2 [1..20000]; VolumeInput water = 3; } google.protobuf.Timestamp at = 4 [required,
  gte 946684800, cel "at.not_ahead" this <= now + 86400s]; string note = 5 [max_len 500]; }` — the kind is the oneof's
  case; there is no kind field to disagree with the amount.
- `message Intake { string id = 1; google.protobuf.Timestamp at = 2; oneof amount { int64 protein_grams = 3; int64
  calories_kcal = 4; Volume water = 5; } WaterUnit water_typed_unit = 6; string note = 7; }` — `water_typed_unit`
  unspecified unless water.
- `LogIntake({IntakeFields intake = 1 [required]}) → {Intake intake = 1}`; `GetIntake({string id = 1 [1..64]}) →
  {Intake intake = 1}`; `UpdateIntake({string id = 1 [1..64]; IntakeFields intake = 2 [required]}) → {Intake intake =
  1}` (it may change the kind; the water columns are cleared or written with it); `DeleteIntake({string id = 1
  [1..64]}) → {}`; `ListIntakes({Timestamp from = 1; Timestamp to = 2; string page_token = 3 [≤ 128]; int32 page_size
  = 4 [0..200]}) → {repeated Intake intakes = 1; string next_page_token = 2}` — newest first, the page token of
  `ListDoses`. Each with a one-line comment saying what it returns or changes on the caller's own record, after
  `PutSideEffectTypes`.
- `message IntakeTargets { int64 protein_grams = 1; int64 calories_kcal = 2; Volume water = 3; WaterUnit
  water_typed_unit = 4; }` (0 or unset: none); `message IntakeTargetsInput { int64 protein_grams = 1 [0..1000];
  int64 calories_kcal = 2 [0..20000]; VolumeInput water = 3; }` (0 or unset: none).
- `ProfileSettings` gains `IntakeTargetsInput targets = 8` (unset: none at all); `Profile` gains `IntakeTargets targets
  = 10` (always set). `UpdateProfile` replaces them with the rest; `CreateProfile` stores them when given.
- `EntryType` gains `ENTRY_TYPE_INTAKE = 4`; `TimelineEntry` gains `Intake intake = 5`.
- Store (`intakes.go`): `Intake{ID string; At int64; Kind string; Amount, CentiFloz int64; TypedUnit, Note string}`
  (`Kind` protein, calories or water; `Amount` grams, kcal or ml; `CentiFloz` and `TypedUnit` water only);
  `LogIntake(ctx, db, userID string, in Intake, now time.Time) (string, error)`; `GetIntake(ctx, db, userID, id
  string) (Intake, error)`; `UpdateIntake(ctx, db, userID string, in Intake, now time.Time) error`;
  `DeleteIntake(ctx, db, userID, id string) error`; `ListIntakes(ctx, db, userID string, r Range, limit int) ([]Intake,
  error)` (newest first, ties by id descending, `ranged(..., "at", "id", "<")`). Missing or another person's row:
  `sql.ErrNoRows`.
- `store.Profile` gains `ProteinTargetGrams, CaloriesTargetKcal, WaterTargetML, WaterTargetCentiFloz int64;
  WaterTargetTyped string` ("" for none), read and written by `GetProfile`, `CreateProfile`, `UpdateProfile`.
- Service (`intakes.go`): `intakeMsg(store.Intake) *apiv1.Intake`; `intakeFrom(*apiv1.IntakeFields) store.Intake`;
  `volumeFrom(*apiv1.VolumeInput) (units.Volume, string)` (typed `ml` or `floz`); `volumeMsg(units.Volume)
  *apiv1.Volume`; `typedWaterUnit(string) apiv1.WaterUnit`; `targetsMsg(store.Profile) *apiv1.IntakeTargets`.
  `listEntries` becomes `listEntries(ctx, p page, withDoses, withWeights, withSideEffects, withIntakes bool)`;
  `GetTimeline` maps `ENTRY_TYPE_INTAKE`, `GetHome`'s latest passes all four.

- [ ] **Step 1: write the failing tests.** In `units_test.go`, `TestVolumeConversions`: 250 ml = 845 hundredths; 500
  ml = 1691; 1 ml = 3; 10000 ml = 33814; 800 hundredths = 237 ml; 1600 = 473 ml; 4 = 1 ml; 33814 = 10000 ml. In
  `api/internal/service/intakes_test.go`, with `WithClock` fixed (`weightEnv`) and helpers `logIntake(t, e, tk, f
  *apiv1.IntakeFields) *apiv1.Intake`, `protein(at time.Time, g int64)`, `calories(at, kcal)`, `water(at, v
  *apiv1.VolumeInput)` returning `*apiv1.IntakeFields`, `ml(v)`, `floz(c)` returning `*apiv1.VolumeInput`:
  - `TestIntakeRoundTrip`: protein 30 with note "after lunch", calories 450, water 250 ml, water 800 hundredths: get
    returns each with its case, `at` and note; water 250 ml is `{250, 845}` typed `ML`, 800 is `{237, 800}` typed
    `FLOZ`; update the protein to 35 at another time; update the 250 ml water to calories 120 (its water columns
    cleared: get reads `calories_kcal` 120, `water_typed_unit` unspecified); delete; get after delete is `not_found`.
  - `TestIntakeRules`: `invalid_argument` for no amount, protein 0, protein 1001, calories 20001, water 0 ml, 10001 ml,
    3 hundredths, 33815 hundredths, a time two days ahead, 1999-12-31, a note of 501 characters.
  - `TestListIntakesPages`: five entries, `page_size` 2: three pages newest first, each entry once; `from`/`to` bound
    the list.
  - `TestProfileTargets`: create a profile with targets 120 g, 1800 kcal, water 2000 ml → `targets` `{120, 1800,
    {2000, 6763}, ML}`; update with water 6400 hundredths → `{1893, 6400}` `FLOZ`; update without `targets` → all
    none; protein 1001 and water 10001 ml refused `invalid_argument`; a profile created without targets has none.
  - `TestTimelineMergesIntakes`: a dose, a weight, a side effect and an intake newest first; `types: [INTAKE]` alone
    gives the intake; `GetHome`'s `latest` includes it.
  - `TestIntakeLogsCarryNoValue`: after logging, updating and deleting an intake with note "private words" and a
    refused log, `e.log.String()` does not contain "private words".
  - `recordCalls` gains the five methods (calls on unknown ids where an id is needed) so `TestAccessMatrix` covers them;
    `populate` sets targets on the profile (an `UpdateProfile` with `settings("UTC")` plus targets) and logs a water
    intake, so `TestEraseLeavesNoRow` covers `intakes`; `TestRecordTablesAreEveryTenantTable` passes with the new
    `RecordTables`; `TestNoRequestNamesAPerson` passes unchanged.
  - `TestOtherPersonsIdsAreNotFound` gains `GetIntake`, `UpdateIntake` and `DeleteIntake` on ana's intake by ben, each
    `not_found` equal to the unknown id's error; ana's intake unchanged afterwards and ben's `ListIntakes` empty.
- [ ] **Step 2: run them** — `go test ./api/internal/...`; expected FAIL (no `units.Volume`, no `LogIntake`).
- [ ] **Step 3: add the contract** to `proto/glpbuddy/v1/glpbuddy.proto` and run `go tool tenantkit gen`.
- [ ] **Step 4: implement** the migration, `RecordTables`, `units.Volume`, `store/intakes.go`, the profile's targets in
  `store/profiles.go` and `service/profile.go`, `service/intakes.go`, and the timeline and Home merge.
- [ ] **Step 5: run** (after `. /opt/tkcodegen/env.sh` and `export
  GOPATH=/tmp/claude-0/s/371016738060/scratchpad/kit-dl/gopath PW_CHROMIUM=/opt/pw-browsers/chromium`):
  `go tool tenantkit gen` (no diff), `gofmt -l api` (empty), `go vet ./...`, `GOTOOLCHAIN=$(go env GOVERSION) go run
  honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...`, `go test -race -count=1 ./...`, `go tool tenantkit check`; all
  pass. Commit "Intakes and daily targets in the API" with `gen/` and `ui/src/lib/gen/`.

### Task 2: Daily totals in the API

**Files:**
- Modify: `proto/glpbuddy/v1/glpbuddy.proto`, `api/internal/store/intakes.go`, `api/internal/service/intakes.go`,
  `api/internal/service/timeline.go`, `api/internal/service/home.go`, `api/internal/constants/constants.go`,
  `api/internal/service/intakes_test.go`, `api/internal/service/service_test.go` (`recordCalls`), `gen/`,
  `ui/src/lib/gen/`

**Interfaces — Consumes:** Task 1's store and service functions; `store.ZoneOf`, `store.GetProfile`,
`schedule.ParseDate`, `schedule.DateOf`, `Date.At`, `Date.AddDays`.

**Interfaces — Produces:**
- `message DailyIntake { string date = 1; int64 protein_grams = 2; int64 calories_kcal = 3; Volume water = 4; }` —
  `date` "YYYY-MM-DD" in the person's zone; `water` always set (zeros for none).
- `GetDailyIntake({string from_date = 1; string to_date = 2;})`, each `[pattern "^([0-9]{4}-[0-9]{2}-[0-9]{2})?$",
  cel "date.range" this == '' || (this >= '2000-01-01' && this <= '2100-12-31')]` → `{repeated DailyIntake days = 1;
  IntakeTargets targets = 2;}` — every date from `from_date` to `to_date` inclusive, newest first, zero days included;
  empty `to_date` is today in the person's zone, empty `from_date` is `to_date`. A date that does not parse, `from`
  after `to`, or more than `constants.MaxDailyIntakeDays = 31` days is `invalid("intake_range")`. `targets` are the
  profile's (none without a profile). Access `record:read`.
- `GetTimelineResponse` gains `repeated DailyIntake day_totals = 3;` — one per local date holding an intake entry on
  this page, newest first, each the totals of every intake that day (not only those on the page); empty when intakes
  are not among the kinds asked.
- `GetHomeResponse` gains `HomeIntake intake = 9;` with `message HomeIntake { DailyIntake today = 1; IntakeTargets
  targets = 2; }`, always set.
- `store.IntakeTotals struct{ ProteinGrams, CaloriesKcal, WaterML, WaterCentiFloz int64 }`;
  `store.SumIntakes(ctx, db, userID string, from, to int64) (IntakeTotals, error)` — sums per kind over `at` in
  `[from, to)`, `coalesce(sum(...), 0)`, water summing `amount` and `centi_floz` each on its own.
- `s.dailyIntake(ctx context.Context, loc *time.Location, dates []schedule.Date) ([]*apiv1.DailyIntake, error)` — one
  `SumIntakes` per date over `[d.At(0, loc), d.AddDays(1).At(0, loc))`, in the order given.
- `s.intakeTargets(ctx context.Context) (*apiv1.IntakeTargets, error)` — `targetsMsg` of the profile, or an empty
  message when there is none.

- [ ] **Step 1: write the failing tests** in `api/internal/service/intakes_test.go` (helper `daily(t, e, tk, from, to
  string) *apiv1.GetDailyIntakeResponse`):
  - `TestDailyIntakeTotals`: today protein 30 and 25, calories 450, water 250 ml and 800 hundredths; yesterday protein
    10; `daily(yesterday, today)` → two days newest first: today `{55, 450, {487, 1645}}`, yesterday `{10, 0, {0, 0}}`;
    `targets` equal the profile's.
  - `TestWaterTotalsSumEachColumn`: two waters of 800 hundredths → the day's water `{474, 1600}`.
  - `TestDailyIntakeUsesTheProfileZone`: profile `Europe/Madrid`, clock `2026-03-30T10:00:00Z`; protein 1 at
    `2026-03-28T22:30Z` (23:30 on the 28th), 2 at `2026-03-29T21:59Z` (23:59 on the 29th, the 23-hour day), 4 at
    `2026-03-29T22:30Z` (00:30 on the 30th): `daily("2026-03-28", "2026-03-30")` reads 4, 2, 1; `daily("", "")` is the
    30th alone.
  - `TestDailyIntakeRangeRules`: `from` after `to`, 32 days, "2026-02-30" → each `intake_range`; 31 days → 31 days;
    "1999-12-31" → `invalid_argument` (the contract); a member with no profile gets today in UTC and a `targets` with
    no value set.
  - `TestHomeIntake`: with no intake, `intake.today` is today with zeros; after logging, today's totals and the
    profile's targets; an intake yesterday is not in today.
  - `TestTimelineDayTotals`: intakes on two days and a dose on a third; `day_totals` holds the two intake days newest
    first; with `page_size` cutting one day's intakes in half, that day's total on the first page is still its whole
    sum; `types: [DOSE]` → no `day_totals`; `types: [INTAKE]` → the same two.
  - `recordCalls` gains `GetDailyIntake` (empty request).
- [ ] **Step 2: run them** — `go test ./api/internal/service/...`; expected FAIL (no `GetDailyIntake`).
- [ ] **Step 3: add the contract** (the method after `ListIntakes`, its one-line comment saying it returns each day's
  totals and the targets, computed now) and run `go tool tenantkit gen`.
- [ ] **Step 4: implement** `SumIntakes`, the constant, `dailyIntake`, `intakeTargets`, `GetDailyIntake`, the
  timeline's `day_totals` (after `listEntries`, from the dates of the page's intake entries) and Home's `intake`.
- [ ] **Step 5: run** Task 1's Step 5 commands; all pass. Commit "Daily intake totals in the API" with `gen/` and
  `ui/src/lib/gen/`.

### Task 3: Intake screens and daily targets

**Files:**
- Create: `ui/src/lib/intake.ts`, `ui/src/lib/server/intakes.ts`, `ui/src/lib/components/IntakeForm.svelte`,
  `ui/src/lib/components/TargetFields.svelte`, `ui/src/routes/(app)/intake/+page.server.ts`, `+page.svelte`,
  `intake/new/+page.server.ts`, `+page.svelte`, `intake/[entry]/+page.server.ts`, `+page.svelte`,
  `ui/e2e/intake.spec.ts`
- Modify: `ui/src/lib/nav.ts`, `ui/src/lib/glp.ts`, `ui/src/lib/server/constants.ts`, `ui/src/lib/server/glp.ts`
  (`ProfileView`, `profileView`, `readProfileForm`), `ui/src/lib/server/weights.ts` (`readKept` accepts `ml` and
  `floz`; export `hundredths`), `ui/src/routes/(app)/profile/+page.svelte`, `ui/src/lib/components/RecordSheet.svelte`,
  `ui/e2e/pages.a11y.spec.ts`

**Interfaces — Consumes:** Tasks 1–2's methods and messages; `KeptFields.svelte`, `readKept`, `localFields`,
`zonedToMs`, `formatDay`, `msOf`, `FUTURE_TOLERANCE_MS`, `savedInSheet`, `inSheet`.

**Interfaces — Produces:**
- `ui/src/lib/intake.ts` (client-safe): `type IntakeKind = 'protein' | 'calories' | 'water'`; `INTAKE_KINDS: readonly
  { value: IntakeKind; label: 'Protein' | 'Calories' | 'Water' }[]`; `type WaterUnitName = 'ml' | 'floz'`; `type
  VolumeView = { millilitres: number; centiFluidOunces: number }`; `formatWater(v: VolumeView, unit: WaterUnitName):
  string` ("250 ml", "8 fl oz", "8.45 fl oz": hundredths with trailing zeros dropped); `unitWord(kind: IntakeKind,
  water: WaterUnitName): 'g' | 'kcal' | 'ml' | 'fl oz'`; `againstTarget(n: string, target: string | null, unit:
  string): string` ("30 of 120 g", or "30 g" without a target); `QUICK_ADDS: Record<WaterUnitName, readonly { label:
  string; value: number }[]>` (`ml`: "+250 ml" 250, "+500 ml" 500; `floz`: "+8 fl oz" 800, "+16 fl oz" 1600);
  `INTAKE_SENTENCE` (the fixed sentence).
- `ui/src/lib/server/intakes.ts`: `volumeView(v: Volume | undefined): VolumeView | undefined`; `kindOf(value: string
  | null): IntakeKind | null`; `intakeView(i: Intake, water: WaterUnitName, zone: string)` → `{ id, kind, label,
  amount, text, time, day, dayLabel, when }` (`text` "Protein 30 g"); `dayTotalsView(d: DailyIntake, t:
  IntakeTargets | undefined, water: WaterUnitName)` → `{ date, protein, calories, water }` (each `againstTarget`);
  `IntakeValues = { amount: string; date: string; time: string; note: string; kept: Kept | null }`;
  `newIntakeValues(zone)`; `intakeValues(i: Intake, water, zone)`; `readIntakeForm(form: FormData, kind: IntakeKind,
  water: WaterUnitName, zone: string)` → `{ values, errors, ok, fields }` (`fields` an `IntakeFields` init; the water
  field read in the unit it was drawn in, `amount_shown`, and its kept value, as the weight form); `refusedIntake(values,
  errors)`; `readTargets(form: FormData)` → `{ values: TargetValues; errors; input }` where `TargetValues = { protein:
  string; calories: string; water: string; waterShown: WaterUnitName; waterKept: Kept | null }` and `input` an
  `IntakeTargetsInput` init (blank fields are none); `targetValues(t: IntakeTargets | undefined, water: WaterUnitName):
  TargetValues`.
- `ProfileView` gains `targets: TargetValues`; `readProfileForm` reads them (absent fields on the welcome form are none)
  and sends `settings.targets`.
- `ui/src/lib/server/constants.ts`: `INTAKE_LAST_DAYS = 7`.

- Intake page (`/intake`, the page spec's order; one `GetDailyIntake` over the last `INTAKE_LAST_DAYS` days feeds both
  "Today", its first day, and "Last 7 days"): `PageHeader` "Intake" (no action, no primary button); "Today" a card
  with one row per kind, "Protein {n} of {target} g" (or without "of"), and an outline icon button [+] (`size="icon"`,
  `aria-label`/`title` "Add protein", a link to `/intake/new?kind=protein` with `data-drawer="Add protein"` and
  `inSheet`); the water row then the quick adds, each a POST form to `?/quick` with a hidden `amount` and an outline
  button "+250 ml" / "+500 ml" (in fl oz "+8 fl oz" / "+16 fl oz"), logging water now in the profile's unit, toast
  "Water added", 303 back to `/intake`; "Last 7 days" a `Table` (`label` "Last 7 days") with columns Day, Protein,
  Calories, Water, one row per day newest first (today included), cells
  `againstTarget`; "Entries today" rows "{time} Protein 30 g" linking to `/intake/{id}` (`data-drawer` "Edit
  protein"), `ListIntakes` over today newest first, [Older] when there is a next page; none: "Nothing logged today.";
  then [Set daily targets] (outline, `href="/profile"`).
- Add form (`/intake/new?kind=protein|calories|water`, P1; an unknown or missing kind is the kit's 404): title "Add
  {kind}"; the fixed sentence first; Amount as one field labelled "Protein (g)", "Calories (kcal)", "Water (ml)" or
  "Water (US fl oz)" (`inputmode` numeric, decimal for fl oz); "When" date and time, now by default in the profile's
  zone; "Note"; [Save]. Refusals: the amount as open question 7; the date as the weight form. Toast "{Kind} added";
  redirect `/intake`.
- Edit form (`/intake/[entry]`, `?/save` and `?/delete`): title "Edit {kind}", the kind fixed by the entry; the same
  fields, the water value kept as typed while untouched; "Delete this entry" as the weight form's delete ("The entry is
  removed from your record." [Yes, delete this entry]); toasts "{Kind} saved", "{Kind} deleted". Another person's entry,
  or none, is the kit's 404.
- Profile: a "Daily targets" fieldset after "Body" (`TargetFields.svelte`): "Protein (g)", "Calories (kcal)", "Water
  (ml)" / "Water (US fl oz)", each hint "Optional"; a hidden `water_target_shown` and `KeptFields name="water_target"`,
  so a water unit switched in the same save reads the field in the unit it was drawn in and an untouched value is
  re-sent exactly. The welcome form is unchanged.
- `nav.ts`: "Intake" after "Side effects". `RecordSheet`: `/^\/intake\/new$/` before `/^\/intake\/[^/]+$/` (the query
  is not part of the matched path).

- [ ] **Step 1: write the failing end-to-end tests** in `ui/e2e/intake.spec.ts` (helpers `freshMember`, `hydrated`):
  - `the Today block adds each kind and shows totals without targets`: `/intake` reads "Protein 0 g", "Calories 0
    kcal", "Water 0 ml" and "Nothing logged today."; [Add protein] opens the sheet "Add protein" showing the fixed
    sentence; Amount 30, Save; toast "Protein added"; Today reads "Protein 30 g"; "Entries today" has "Protein 30 g".
  - `targets set in Profile read "of" on the Intake page`: Profile, Daily targets 120, 1800, 2000, Save; `/intake`
    reads "Protein 0 of 120 g", "Calories 0 of 1800 kcal", "Water 0 of 2000 ml"; "Last 7 days" has seven rows, today's
    first.
  - `quick adds log water now`: "+250 ml" then "+500 ml"; toast "Water added"; Today reads "Water 750 ml".
  - `water in US fl oz`: log 250 ml; Profile water unit US fl oz, Save; `/intake` shows "+8 fl oz" and "+16 fl oz";
    the entry reads "Water 8.45 fl oz"; two "+8 fl oz" → Today "Water 24.45 fl oz"; back to ml → "Water 724 ml".
  - `edit and delete an entry`: edit the protein to 35 and another time; toast "Protein saved"; delete it; toast
    "Protein deleted"; the row is gone.
  - `saving the profile keeps the daily targets`: water target 2000 ml; switch water to US fl oz and save; the field
    reads 67.63; save again untouched; switch back to ml; the field reads 2000; protein and calories targets unchanged.
  - `an unknown kind is not found`: `/intake/new?kind=sugar` answers 404.
  - without JavaScript: `the add form is its own page and refuses an empty amount` ("Enter an amount from 1 to 1000
    g"), and a quick add posts and lands back on `/intake` with the new total.
  - `pages.a11y.spec.ts` gains `/intake` empty and with entries and targets, `/intake/new?kind=water`, an edit page, and
    `/profile` with targets.
- [ ] **Step 2: run them** — `cd ui && pnpm test:e2e --grep -i intake`; expected FAIL (no `/intake`).
- [ ] **Step 3: implement** the files above.
- [ ] **Step 4: run** `pnpm check` and `pnpm test:e2e` (with `PW_CHROMIUM` exported as in Task 1); expected PASS, axe
  clean in both themes at 390, 980 and 1280 px and the 390 px floor kept.
- [ ] **Step 5: commit** "Intake screens and daily targets".

### Task 4: Intake on the timeline and Home

**Files:**
- Modify: `ui/src/routes/(app)/timeline/+page.server.ts`, `+page.svelte`, `ui/src/routes/(app)/+page.server.ts`,
  `ui/src/routes/(app)/+page.svelte`, `ui/e2e/intake.spec.ts`, `ui/e2e/pages.a11y.spec.ts`

**Interfaces — Consumes:** Task 2's `day_totals` and `GetHomeResponse.intake`; Task 3's `intakeView`,
`dayTotalsView`, `againstTarget`, `unitWord`, `INTAKE_KINDS`.

**Interfaces — Produces:** nothing later tasks read.

- Timeline: `KINDS` gains `{ value: 'intake', label: 'Intake', type: EntryType.INTAKE }` (Show … Intake); intake rows
  "{time} Protein · 30 g" linking to `/intake/{id}` (`data-drawer` "Edit protein" and so on); under each day with a
  `day_totals` entry, after its rows, "Day total: protein {n} g · calories {n} kcal · water {n} {ml|fl oz}" (no "of":
  the timeline shows no targets).
- Home: a "Today" card after Weight and before Latest entries: "Protein {n} of {target} g", "Calories {n} of {target}
  kcal", "Water {n} of {target} {ml|fl oz}" (without "of" when no target), each with the outline icon [+] of Task 3
  (`data-drawer`, `inSheet`); Home's "Log dose" stays its one primary action. Latest entries: an intake row "{when}
  Protein · 30 g" linking to its edit sheet.

- [ ] **Step 1: write the failing end-to-end tests** in `ui/e2e/intake.spec.ts`:
  - `the timeline shows intake rows and the day total`: protein 30 and water 250 ml today; `/timeline` has "Protein · 30
    g", which opens the sheet "Edit protein"; under today "Day total: protein 30 g · calories 0 kcal · water 250 ml";
    unticking "Intake" in Show hides the row and the day total.
  - `Home's Today block`: after logging protein 30, Home's Today reads "Protein 30 g", "Calories 0 kcal", "Water 0 ml";
    [Add water] opens "Add water", Amount 500, Save; Today reads "Water 500 ml"; with targets set, "Protein 30 of 120 g";
    Latest entries lists "Protein · 30 g".
  - `pages.a11y.spec.ts`: `/` with the Today card and `/timeline` with intake rows and a day total.
- [ ] **Step 2: run them** — `cd ui && pnpm test:e2e --grep -i intake`; expected FAIL (no intake row on the timeline).
- [ ] **Step 3: implement** the files above.
- [ ] **Step 4: run** `pnpm check` and `pnpm test:e2e`; expected PASS (plans 3–7's timeline and Home tests included).
- [ ] **Step 5: commit** "Intake on the timeline and Home".

### Task 5: Verify

- [ ] On the branch: `. /opt/tkcodegen/env.sh`, `export GOPATH=/tmp/claude-0/s/371016738060/scratchpad/kit-dl/gopath
  PW_CHROMIUM=/opt/pw-browsers/chromium`; `gofmt -l api` (empty), `go vet ./...`, staticcheck as above,
  `go test -race -count=1 ./...`, `go tool tenantkit gen` (no diff), `go tool tenantkit check`,
  `scripts/platform-manifest-test.sh`, `cd ui && pnpm check && pnpm test:e2e`. No push, pull request or merge (the
  coordinator's). The pull request's **Deviations from the design** section lists the open questions above with the
  defaults taken, until the owner answers them. `platform-tenant.yml` needs no change: no port, secret, route or setting
  is added. Image content changed: `api/` and `ui/` sources (and the generated code); no Dockerfile or dependency change.
