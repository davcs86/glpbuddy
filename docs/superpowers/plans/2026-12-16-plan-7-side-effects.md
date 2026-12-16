# Plan 7: Side effects — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A person logs side effects (several built-in or own-named effects at one moment, with an optional severity
and note), keeps up to 30 names of their own, edits and deletes entries, sees each entry with the dose it came
"after" when that dose was within 7 days, reads them on the timeline and Home, and on the level page turns on "Show
side effects" to see them marked on the curve of that dose's medication, listed, and counted by third of the dosing
interval.

**Architecture:** Migration `0005_side_effects.sql` adds `side_effect_types` and `side_effects` (built-in effect id
**or** own type, composite `(type_id, user_id)` foreign key as `doses` has to `medications`). Additive methods on
`GlpbuddyService`: `LogSideEffects`, `GetSideEffect`, `UpdateSideEffect`, `DeleteSideEffect`, `ListSideEffects`,
`ListSideEffectTypes`, `PutSideEffectTypes`; `GetTimeline` and `GetHome` merge side effects. Attribution (10.2) is
never stored: every query that returns a side effect joins the most recent dose of any medication taken strictly
before it and at most `constants.SideEffectAttributionWindow` earlier. The overlay (10.3) is `GetLevels` with
`side_effects: true`: the entries in the window, the curve each sits on with the model's estimate at its instant,
and per curve the counts by third of its interval. The UI adds the side-effect pages, the timeline and Home rows,
and the switch, markers, list and table on the level page.

**Tech Stack:** as plan 1 (tenantkit v1.4.1, Go 1.27.4, SvelteKit with the Node adapter, SQLite).

**Spec:** `docs/superpowers/specs/2026-12-09-glpbuddy-design.md` — 10 in full (10.1 logging, 10.2 attribution, 10.3
against the level), 6.3 (`side_effect_types`, `side_effects`), 6.4 (the Side effects group, `GetTimeline` side
effects, `invalid_argument` for a name still in use), 6.5, 7.4 row 6 (Home's latest entries), 14 (attribution at the
7-day edge and with two medications; the access matrix, other-person ids, erasure; no side-effect name in a log
line), 17 (navigation entry "Side effects"). Not 9.3 or 12 (plan 10: insights, by site, export), not 21 (plan 11:
no `mcp_tool` mark). Page specs `docs/plans/ui/pages/side-effects.md`, `level.md` (its "Show side effects" parts),
`timeline.md` (side-effect rows, Show), `home.md` (latest entries). Design system `COMPONENTS.md` §3, §12,
`PATTERNS.md` P1–P6.

**Parallel work this plan stands on:** plan 6's level fixes land before Task 2. This plan uses them as stated:
`LevelCurve.colour_slot` is the curve's drawing slot in its series; `LevelChart.svelte`'s `ChartCurve` carries
`key: string` and its `#each` blocks are keyed by `c.key`; the low tick is clamped at 0; peaks and troughs come from
`level.Extremes(doses, halfLife, tmax, from, to)` (a fine scan); `levels.go` has `levelCurves`, `levelInterval`,
`levelDoses(ctx, userID, c, from, to) ([]level.Dose, []*apiv1.LevelDose, error)` and `levelSeries`. If any of these
differ when a task starts, stop and report rather than adapt.

## Global Constraints

- Everything in plans 1 and 3–6's Global Constraints. The contract is additive (no field renamed or renumbered);
  migrations 0001–0004 are not edited; derived values are computed on read (rule 9).
- **Built-in effects**, in this order, with stable ids (stored text, proto `BuiltinEffect` value) and display words
  (UI only, `ui/src/lib/sideEffects.ts`): `nausea` 1 "Nausea", `vomiting` 2 "Vomiting", `diarrhoea` 3 "Diarrhoea",
  `constipation` 4 "Constipation", `heartburn_or_reflux` 5 "Heartburn or reflux", `stomach_pain` 6 "Stomach pain",
  `bloating` 7 "Bloating", `burping` 8 "Burping", `reduced_appetite` 9 "Reduced appetite", `fatigue` 10 "Fatigue",
  `headache` 11 "Headache", `dizziness` 12 "Dizziness", `injection_site_reaction` 13 "Injection-site reaction",
  `hair_thinning` 14 "Hair thinning".
- **Own names:** 1–40 characters with at least one that is not a space; at most 30 per person; unique per person
  case-insensitively, compared on `strings.ToLower(strings.TrimSpace(name))` (Unicode, not SQLite's ASCII `NOCASE`),
  stored trimmed. A name with entries cannot be removed (`invalid_argument`, `side_effect_name_in_use`). A custom
  name is health data: never in a log line, an error string or telemetry.
- **An entry:** one effect (built-in or own type), `occurred_at` (from 2000-01-01, at most a day ahead, as a dose's
  time), severity `mild` / `moderate` / `severe` or none, note ≤ 500 characters. One `LogSideEffects` saves one entry
  per effect picked, all at one instant, severity and note — in one transaction.
- **Attribution** (10.2): the most recent dose of any medication (archived included) with `taken_at < occurred_at`
  and `occurred_at − taken_at ≤ 7 days` (`constants.SideEffectAttributionWindow = 7 * 24 * time.Hour`); ties by
  dose id, highest. Otherwise none. Never stored.
- **Thirds** (10.3): for an entry attributed to a dose on curve `c`, `elapsed = occurred_at − taken_at` and `I = c`'s
  interval: the longest schedule interval among `c`'s medication rows, paused or not; else, for a catalogue curve,
  its catalogue entry's `usual_interval_days`; a custom curve with no schedule has no thirds. Early `[0, I/3)`, middle
  `[I/3, 2I/3)`, late `[2I/3, I]`; `elapsed > I` counts in no third.
- **Constants** (`api/internal/constants/constants.go`): `SideEffectAttributionWindow` (Task 1),
  `MaxLevelSideEffects = 2000` (Task 2; the newest are kept). Contract bounds in protovalidate; the UI mirrors them
  in `ui/src/lib/glp.ts` (`MAX_SIDE_EFFECT_NAME = 40`, `MAX_SIDE_EFFECT_TYPES = 30`).
- **Words, unchanged** from the page specs: "Side effects", "Log side effect", "Range", "Last 30 days", "Last 3
  months", "All", "By effect", "Entries", "See them on the estimated level", "What did you feel?", "Edit your own
  names", "How strong?", "Mild", "Moderate", "Severe", "When", "Note", "Save", "Your own names", "You have entries
  with this name.", "Show side effects", "Side effects in this range", "When in the dosing interval", "{date}
  {effect} · {severity} · {n} days after a dose of {medication}", "{effect}  early {n} · middle {n} · late {n}",
  "Side effect · {effect} · {severity}" (timeline), "Show … Side effects"; and under the side-effect list, exactly:
  "glpbuddy records what you felt and when. It cannot tell what caused it. If something worries you, contact your
  care team."
- **Never "caused by"** (AGENTS rule 7): an attributed entry says "after"; nothing computes or shows a correlation.
  Nothing grades (rule 6): no colour per severity; the marker is a shape, doubled by the list.

## Review Focus

- The 7-day edge: an effect exactly 7 days after a dose is attributed to it, one a second later is not, and a dose
  logged at the very second of the effect is not "before" it. Test `TestAttributionAtTheSevenDayEdge` in Task 1.
- "Brain fog", "brain FOG " and "Übelkeit" / "übelkeit" are each one name: the second is refused, not a second row,
  whatever SQLite's `NOCASE` thinks. Test `TestSideEffectTypeNamesAreCaseInsensitive` in Task 1.
- A save of the names that renames one and removes another that has entries is refused as a whole: nothing renamed,
  nothing removed. Test `TestPutSideEffectTypesIsAllOrNothing` in Task 1.
- Another person's own-name id inside `LogSideEffects` or `UpdateSideEffect` is `not_found` byte-identical to an
  unknown id and writes nothing — not a foreign-key failure answered `internal`. `TestOtherPersonsIdsAreNotFound`
  gains them in Task 1.
- An effect attributed to a daily pill two days after its last dose, or to a custom medication with no schedule,
  sits on its own curve but is counted in no third; an unattributed effect has no curve and no marker. Test
  `TestLevelsSideEffectThirds` and `TestLevelsSideEffectMarkersOnTheAttributedCurve` in Task 2.

---

### Task 1: Side effects, own names and attribution in the API

**Files:**
- Create: `api/internal/store/migrations/0005_side_effects.sql`, `api/internal/store/sideeffects.go`,
  `api/internal/service/sideeffects.go`, `api/internal/service/sideeffects_test.go`
- Modify: `proto/glpbuddy/v1/glpbuddy.proto`, `api/internal/store/store.go` (`RecordTables`),
  `api/internal/constants/constants.go`, `api/internal/service/timeline.go`, `api/internal/service/home.go`,
  `api/internal/service/service_test.go` (`recordCalls`, `populate`), `api/internal/service/medications_test.go`
  (`TestOtherPersonsIdsAreNotFound`), `gen/` and `ui/src/lib/gen/` (regenerated)

**Migration** `0005_side_effects.sql` (STRICT, as 0002):
- `side_effect_types (id PK, user_id → users ON DELETE CASCADE, name TEXT NOT NULL CHECK (length(name) BETWEEN 1
  AND 40), name_key TEXT NOT NULL, created_at, updated_at, UNIQUE (user_id, name_key), UNIQUE (id, user_id))`.
- `side_effects (id PK, user_id → users ON DELETE CASCADE, occurred_at INTEGER NOT NULL, effect TEXT CHECK (effect IN
  (<the 14 ids>)), type_id TEXT, severity TEXT CHECK (severity IN ('mild','moderate','severe')), note TEXT,
  created_at, updated_at, CHECK ((effect IS NULL) <> (type_id IS NULL)), FOREIGN KEY (type_id, user_id) REFERENCES
  side_effect_types (id, user_id) ON DELETE RESTRICT)`; indexes `(user_id, occurred_at)` and `(type_id, user_id)`.
- `store.RecordTables` becomes `occurrences, schedule_steps, schedules, side_effects, side_effect_types, doses,
  weights, site_settings, medications, profiles` (entries before the names they reference).

**Interfaces — Produces** (contract; reads `record:read`, writes `record:write`; next free numbers taken from the
current file: `EntryType` 3, `TimelineEntry` 4):
- `enum BuiltinEffect { BUILTIN_EFFECT_UNSPECIFIED = 0; BUILTIN_EFFECT_NAUSEA = 1; … BUILTIN_EFFECT_HAIR_THINNING =
  14; }` in Global Constraints' order; `enum Severity { SEVERITY_UNSPECIFIED = 0; SEVERITY_MILD = 1;
  SEVERITY_MODERATE = 2; SEVERITY_SEVERE = 3; }`.
- `message EffectRef { oneof effect { option (buf.validate.oneof).required = true; BuiltinEffect builtin = 1
  [enum: defined_only, not_in 0]; string type_id = 2 [string: 1..64]; } }`
- `message Attribution { string dose_id = 1; string medication_id = 2; google.protobuf.Timestamp taken_at = 3; }`
- `message SideEffect { string id = 1; google.protobuf.Timestamp occurred_at = 2; EffectRef effect = 3; string name
  = 4; Severity severity = 5; string note = 6; Attribution attributed = 7; }` — `name` is the own name, empty for a
  built-in; `attributed` unset when none.
- `message SideEffectFields { EffectRef effect = 1 [required]; google.protobuf.Timestamp occurred_at = 2 [required,
  gte 946684800, cel "occurred_at.not_ahead" this <= now + 86400s]; Severity severity = 3 [defined_only]; string
  note = 4 [max_len 500]; }`
- `LogSideEffects(LogSideEffectsRequest{ repeated BuiltinEffect builtin = 1 [repeated: max 14, unique, items
  defined_only not_in 0]; repeated string type_ids = 2 [repeated: max 30, unique, items 1..64];
  google.protobuf.Timestamp occurred_at = 3 [as above]; Severity severity = 4; string note = 5 [≤ 500]; }` with
  message CEL `id "effects.required"`, `size(this.builtin) + size(this.type_ids) > 0`) →
  `LogSideEffectsResponse{ repeated SideEffect side_effects = 1; }` (built-ins in enum order, then own types in
  request order).
- `GetSideEffect({string id = 1 [1..64]}) → {SideEffect side_effect = 1}`; `UpdateSideEffect({string id = 1;
  SideEffectFields side_effect = 2 [required]}) → {SideEffect side_effect = 1}`; `DeleteSideEffect({string id = 1})
  → {}`.
- `ListSideEffects({Timestamp from = 1; Timestamp to = 2; string page_token = 3 [≤ 128]; int32 page_size = 4 [0..200]})
  → {repeated SideEffect side_effects = 1; string next_page_token = 2; repeated EffectCount counts = 3}` — newest
  first, the page token of `ListDoses`; `counts` covers every entry in `[from, to)` whatever the page.
- `message EffectCount { EffectRef effect = 1; string name = 2; int32 count = 3; }` — most first; ties built-ins in
  enum order, then own names by `name_key`.
- `message SideEffectType { string id = 1; string name = 2; }`; `message SideEffectTypeInput { string id = 1
  [max_len 64]; string name = 2 [min_len 1, max_len 40, pattern "\\S"]; }` (empty `id`: a new name).
- `ListSideEffectTypes({}) → {repeated SideEffectType types = 1}` ordered by `name_key`;
  `PutSideEffectTypes({repeated SideEffectTypeInput types = 1 [max_items 30]}) → {repeated SideEffectType types = 1}`
  — the list becomes exactly this: ids kept are renamed, new ones added, the rest removed.
- `EntryType` gains `ENTRY_TYPE_SIDE_EFFECT = 3`; `TimelineEntry` gains `SideEffect side_effect = 4`.
- Refusals (`rpc.Refuse`, `invalid_argument`): `side_effect_name_taken`, `side_effect_name_in_use`,
  `side_effect_type_twice` (an id given twice). An id that is not the caller's (in `PutSideEffectTypes`,
  `type_ids`, `EffectRef.type_id`) is `notFound()`.
- Store (`sideeffects.go`): `SideEffect{ID string; OccurredAt int64; Effect, TypeID, TypeName, Severity, Note string;
  Dose *AttributedDose}`, `AttributedDose{ID, MedicationID string; TakenAt int64}`, `SideEffectType{ID, Name
  string}`, `EffectCount{Effect, TypeID, TypeName string; Count int}`; errors `ErrNameTaken`, `ErrNameInUse`,
  `ErrTypeTwice`; `LogSideEffects(ctx, db, userID string, entries []SideEffect, now time.Time) ([]string, error)`,
  `GetSideEffect(ctx, db, userID, id string) (SideEffect, error)`, `UpdateSideEffect(ctx, db, userID string, e
  SideEffect, now time.Time) error`, `DeleteSideEffect(ctx, db, userID, id string) error`, `ListSideEffects(ctx, db,
  userID string, r Range, limit int) ([]SideEffect, error)`, `CountSideEffects(ctx, db, userID string, r Range)
  ([]EffectCount, error)`, `ListSideEffectTypes(ctx, db, userID string) ([]SideEffectType, error)`,
  `PutSideEffectTypes(ctx, db, userID string, types []SideEffectType, now time.Time) error`. Every read of a side
  effect fills `Dose` in the same query (a left join on the subquery of Global Constraints' rule, the window passed
  as a parameter). A `type_id` not userID's is `sql.ErrNoRows` and writes nothing (check it in the transaction, as
  `LogDose` inserts through `SELECT … FROM medications m WHERE m.user_id = ?`).
- `PutSideEffectTypes` in one transaction: refuse an unknown id (`sql.ErrNoRows`), an id twice, two names with one
  key (`ErrNameTaken`), a removed type with an entry (`ErrNameInUse`); then delete the removed, move every kept row's
  `name_key` to its own id (so a swap of two names in one save never trips the unique index), write the final names
  and keys, insert the new.
- Service: `builtinIDs map[apiv1.BuiltinEffect]string`, `severityNames map[apiv1.Severity]string`,
  `sideEffectMsg(store.SideEffect) *apiv1.SideEffect`; `listEntries(ctx, p page, withDoses, withWeights,
  withSideEffects bool)` — `GetTimeline` maps `ENTRY_TYPE_SIDE_EFFECT`, `GetHome`'s latest passes all three.

- [ ] **Step 1: write the failing tests** in `api/internal/service/sideeffects_test.go`, with `WithClock` fixed
  (`scheduleEnv`), helpers `logEffects(t, e, tk, req) []*apiv1.SideEffect`, `putTypes(t, e, tk, names...)`:
  - `TestLogSideEffectsSavesOneEntryEach`: Nausea, Fatigue and an own "Brain fog" at one instant, `MODERATE`, note
    "after dinner": three entries, each with that instant, severity and note; the own one has `name` "Brain fog";
    `ListSideEffects` returns the three newest first.
  - `TestSideEffectRoundTrip`: update the effect (built-in → own type), time, severity (→ unspecified) and note; get
    returns them; delete; get after delete is `not_found`.
  - `TestSideEffectRules`: `invalid_argument` for no effect, an unspecified built-in, a time two days ahead, a note
    of 501, a name of 41 characters, a name of three spaces, 31 names, `type_ids` with one id twice.
  - `TestSideEffectTypes`: put "Brain fog", "Tingling" → listed by name; put with "Brain fog" renamed "Foggy" (same
    id) and "Tingling" left out → one type, and an entry logged on it before the rename now reads `name` "Foggy";
    a name with spaces around it is stored trimmed.
  - `TestSideEffectTypeNamesAreCaseInsensitive`: "Brain fog" + "brain FOG " in one put, then "Übelkeit" +
    "übelkeit" → each `side_effect_name_taken`; swapping two names in one put succeeds.
  - `TestPutSideEffectTypesIsAllOrNothing`: with "A" (has an entry) and "B": a put renaming "B" to "C" and leaving
    out "A" is `side_effect_name_in_use`, and the list is still "A", "B".
  - `TestAttributionAtTheSevenDayEdge`: one dose at `T`; effects at `T+7d` (attributed: dose id, medication id,
    `taken_at` T), `T+7d+1s` (unset), `T` (unset), `T+1s` (attributed); then a second dose at `T+1s` and the effect
    at `T+1s` is still the first's (strictly before).
  - `TestAttributionWithTwoMedications`: Ozempic dose at `T`, a custom pill's dose at `T+2d`; effect at `T+1d` →
    Ozempic's dose; at `T+3d` → the pill's; after archiving the pill, still the pill's.
  - `TestAttributionFollowsDoseEdits`: effect at `T+3d` after a dose at `T`; moving the dose to `T−5d` unattributes
    it; deleting the dose leaves it unattributed, and it is still listed.
  - `TestListSideEffectsCountsAndPages`: Nausea ×3, an own type ×2, Headache ×2 in range and one Nausea before it;
    counts are Nausea 3, Headache 2, the own type 2 (tie: built-in first); with `page_size` 2 the pages hold every
    entry once and each page carries the same counts.
  - `TestTimelineMergesSideEffects`: a dose, a weight and a side effect newest first; `types: [SIDE_EFFECT]` alone
    gives the side effect; `GetHome`'s `latest` includes it.
  - `TestSideEffectLogsCarryNoName`: after logging and renaming an own name "Brain fog" with note "private words",
    and a refused put, `e.log.String()` contains neither.
  - `recordCalls` gains the seven methods (calls on unknown ids where an id is needed), so `TestAccessMatrix` covers
    them; `populate` puts an own name and logs one entry on it and one built-in, so `TestEraseLeavesNoRow` covers both
    tables; `TestRecordTablesAreEveryTenantTable` passes with the new `RecordTables`; `TestNoRequestNamesAPerson`
    passes unchanged.
  - `TestOtherPersonsIdsAreNotFound` gains: `GetSideEffect`, `UpdateSideEffect` and `DeleteSideEffect` on ana's
    entry; `UpdateSideEffect` of ben's own entry onto ana's type; `LogSideEffects` with ana's type id;
    `PutSideEffectTypes` naming ana's type id — each `not_found` equal to the unknown id's error; ana's entry and
    names unchanged afterwards and ben's list holds his own only.
- [ ] **Step 2: run them** — `go test ./api/internal/service/...`; expected FAIL (no `LogSideEffects`).
- [ ] **Step 3: add the contract** to `proto/glpbuddy/v1/glpbuddy.proto` (methods after `GetLevels`, each with a
  one-line comment saying what it returns or changes, on the caller's own record) and run `go tool tenantkit gen`.
- [ ] **Step 4: implement** the migration, `RecordTables`, the constant, `store/sideeffects.go`,
  `service/sideeffects.go`, and the timeline and Home merge.
- [ ] **Step 5: run** (after `. /opt/tkcodegen/env.sh` and `export
  GOPATH=/tmp/claude-0/s/371016738060/scratchpad/kit-dl/gopath PW_CHROMIUM=/opt/pw-browsers/chromium`):
  `go tool tenantkit gen` (no diff), `gofmt -l api` (empty), `go vet ./...`, `GOTOOLCHAIN=$(go env GOVERSION) go run
  honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...`, `go test -race -count=1 ./...`, `go tool tenantkit check`; all
  pass. Commit "Side effects, own names and attribution in the API" with `gen/` and `ui/src/lib/gen/`.

### Task 2: Side effects against the level in the API

**Files:**
- Modify: `proto/glpbuddy/v1/glpbuddy.proto`, `api/internal/service/levels.go`, `api/internal/service/levels_test.go`,
  `api/internal/store/sideeffects.go`, `api/internal/constants/constants.go`, `gen/`, `ui/src/lib/gen/`

**Interfaces — Consumes:** Task 1's `store.SideEffect` and `sideEffectMsg`; plan 6's `levelCurves`, `levelDoses`,
`level.SolveKa`, `level.Ke`, `level.Amount`.

**Interfaces — Produces:**
- `GetLevelsRequest` gains `bool side_effects = 2;` `GetLevelsResponse` gains `LevelSideEffects side_effects = 2;`
  (unset unless asked; `GetHome`'s level never carries it).
- `message LevelSideEffects { repeated LevelSideEffect entries = 1; repeated IntervalThirds thirds = 2; }` —
  `entries`: every side effect with `occurred_at` in `[from, to]`, oldest first; `thirds`: one per curve of the
  series that has a thirds interval and at least one counted entry, in the curves' order.
- `message LevelSideEffect { SideEffect side_effect = 1; string curve_key = 2; double level_minor = 3; }` —
  `curve_key` is the key of the series curve whose `medication_ids` hold the attributed dose's medication, empty
  when unattributed or that curve is not drawn; `level_minor` is `level.Amount` of that curve's recorded doses at
  `occurred_at`, 0 without a curve.
- `message IntervalThirds { string curve_key = 1; int32 interval_days = 2; repeated EffectThirds effects = 3; }`;
  `message EffectThirds { EffectRef effect = 1; string name = 2; int32 early = 3; int32 middle = 4; int32 late = 5; }`
  — rows ordered by `early + middle + late` descending, ties as `EffectCount`.
- `store.SideEffectsBetween(ctx, db, userID string, from, to int64, limit int) ([]SideEffect, error)` — `occurred_at`
  in `[from, to]`, oldest first, the newest `limit` kept (`constants.MaxLevelSideEffects = 2000`).
- `levelCurve` gains `scheduledDays int` (the longest schedule interval among its rows, paused included; 0 with
  none); `levelInterval` becomes `(running, scheduled int, err error)`. `thirdsInterval(c levelCurve) int` —
  `scheduledDays`, else `usualIntervalDay` for a catalogue curve, else 0.
- `third(elapsed time.Duration, intervalDays int) (int, bool)` — 0, 1, 2 by Global Constraints' rule; false past the
  interval or with interval 0.
- `s.levelSideEffects(ctx, curves []levelCurve, series *apiv1.LevelSeries, from, to time.Time)
  (*apiv1.LevelSideEffects, error)` — called by `GetLevels` when asked, after `levelSeries`.

- [ ] **Step 1: write the failing tests** in `api/internal/service/levels_test.go`:
  - `TestLevelsSideEffectsOnlyWhenAsked`: with an entry in range, `side_effects` is unset without the flag and set
    with it; `GetHome` is unchanged.
  - `TestLevelsSideEffectMarkersOnTheAttributedCurve`: Ozempic and a custom pill with values, doses of each; an effect
    a day after the pill's dose has the pill curve's key and `level_minor` within `1e-6` of `level.Amount` over the
    pill's doses at its instant; one 8 days after any dose has an empty key and 0; one before `from` is absent.
  - `TestLevelsSideEffectThirds`: a weekly Ozempic schedule, a dose at `T`; effects at `T+1d`, `T+56h` (exactly a
    third: middle), `T+3d`, `T+5d`, `T+7d` → Nausea early 1, middle 2, late 2, `interval_days` 7, and the same after
    `PauseSchedule` (a paused schedule's interval counts); Mounjaro with no schedule and an effect a day after its
    dose → `interval_days` 7 (the catalogue's usual interval), early 1; oral semaglutide (usual 1 day) with an effect 2 days after its last dose: on its curve,
    in no third; a custom medication with values and no schedule: no `IntervalThirds` for its key, its entries still
    marked.
  - `TestLevelsSideEffectsKeepOwnNames`: an own-type entry carries its `name` in `entries` and in its thirds row.
- [ ] **Step 2: run them** — `go test ./api/internal/service/...`; expected FAIL (no `side_effects` field).
- [ ] **Step 3: add the contract** and run `go tool tenantkit gen`.
- [ ] **Step 4: implement** `SideEffectsBetween`, the constant, `scheduledDays`, `third`, `thirdsInterval` and
  `levelSideEffects`; `levelSeries` and `homeLevel` keep their behaviour (plan 6's tests pass unchanged).
- [ ] **Step 5: run** Task 1's Step 5 commands; all pass. Commit "Side effects against the level in the API" with
  `gen/` and `ui/src/lib/gen/`.

### Task 3: Side-effect screens, the timeline and Home

**Files:**
- Create: `ui/src/lib/sideEffects.ts`, `ui/src/lib/server/sideEffects.ts`,
  `ui/src/lib/components/SideEffectForm.svelte`, `ui/src/routes/(app)/side-effects/+page.server.ts`, `+page.svelte`,
  `side-effects/new/+page.server.ts`, `+page.svelte`, `side-effects/[entry]/+page.server.ts`, `+page.svelte`,
  `side-effects/names/+page.server.ts`, `+page.svelte`, `ui/e2e/side-effects.spec.ts`
- Modify: `ui/src/lib/nav.ts`, `ui/src/lib/glp.ts`, `ui/src/lib/server/constants.ts`,
  `ui/src/lib/components/RecordSheet.svelte`, `ui/src/routes/(app)/timeline/+page.server.ts`, `+page.svelte`,
  `ui/src/routes/(app)/+page.server.ts`, `ui/src/routes/(app)/+page.svelte`, `ui/e2e/pages.a11y.spec.ts`

**Interfaces — Consumes:** Task 1's methods and messages.

**Interfaces — Produces:**
- `ui/src/lib/sideEffects.ts` (client-safe; the display words): `EFFECTS: readonly { id: string; builtin:
  BuiltinEffect; label: string }[]` (Global Constraints' order and words); `SEVERITIES: readonly { value: 'mild' |
  'moderate' | 'severe'; severity: Severity; label: 'Mild' | 'Moderate' | 'Severe' }[]`; `effectLabel(effect:
  EffectRef | undefined, name: string): string`; `daysAfter(elapsedMs: number): string` ("1 day after", "{n} days
  after", n = whole 24-hour periods, 0 included); `SIDE_EFFECTS_SENTENCE` (the fixed sentence).
- `ui/src/lib/server/sideEffects.ts`: `sideEffectView(s: SideEffect, names: Map<string, string>, zone: string)` →
  `{ id, day, dayLabel, time, when, effect, severity, text }` where `text` is "{effect} · {severity} · {n} days after
  a dose of {medication}" (each part only when present); `readSideEffectForm(form: FormData, zone: string, mode:
  'log' | 'edit')`; `refusedSideEffect(values, errors)`; `newSideEffectValues(zone)`; `sideEffectValues(s, zone)`.
  Form field `effect` holds a built-in id or `type:<id>` (repeated in the log form, one in the edit form).
- `ui/src/lib/server/constants.ts`: `SIDE_EFFECT_RANGE_DAYS = { '30d': 30, '3m': 91 }` (days ending today, local).

- Side effects page (`/side-effects?range=30d|3m|all`, default `30d`; the page spec's order): `PageHeader` "Side
  effects" with [Log side effect] (`data-drawer`, opens `/side-effects/new` in `RecordSheet`); "Range" links styled
  as the segmented control; "By effect" "Nausea 6 · Fatigue 3 · Headache 1" from `counts`; "Entries" rows "{date}
  {time} · {text}" linking to `/side-effects/{id}` (`data-drawer` "Edit side effect"), [Older] paging; [See them on
  the estimated level] → `/level?range=1m&effects=1` (`3m` → `range=3m`, `all` → `range=all`); then the fixed
  sentence. Empty: "No side effects logged yet." and [Log side effect]; a range with none: "No side effects in this
  range."
- Log form (`/side-effects/new`, P1): "What did you feel?" a fieldset of `Checkbox` rows, the 14 built-ins then the
  person's names, then the link [Edit your own names] (`/side-effects/names`, a plain link); "How strong?" a
  `RadioGroup` Mild / Moderate / Severe, none picked by default (optional); "When" date and time, now by default in
  the profile's zone; "Note"; [Save]. Refusals: nothing ticked "Choose what you felt"; the date as the dose form;
  an own name removed meanwhile (`not_found`) re-renders with "Choose what you felt". Toast "Side effect saved" for
  one, "Side effects saved" for several; redirect `/side-effects`.
- Edit form (`/side-effects/[entry]`, P1, `?/save` and `?/delete`): the same fields with "What did you feel?" a
  `Select` of the built-ins and the person's names; "Delete this side effect" as the weight form's delete ("The side
  effect is removed from your record." [Yes, delete this side effect]); toasts "Side effect saved", "Side effect
  deleted". Another person's entry, or none, is the kit's 404.
- Your own names (`/side-effects/names`, a page; back link "Side effects"): one row per name with an `Input` (its
  accessible name "Name: {name}"), [Rename] and the text button [Remove]; then "New name" and [Add]. Actions `?/add`,
  `?/rename`, `?/remove` read `ListSideEffectTypes`, change one name and call `PutSideEffectTypes`. Refusals: "Enter
  a name", "Use at most 40 characters", `side_effect_name_taken` "You already have this name.",
  `side_effect_name_in_use` "You have entries with this name." With 30 names [Add] is disabled and the field's hint
  says "You can have up to 30 names of your own." Toasts "Name added", "Name renamed", "Name removed".
- Timeline: rows "{time} Side effect · {effect} · {severity}" linking to the edit sheet; Show gains "Side effects"
  (`types=side_effect`). Home's latest entries: the same row.
- `nav.ts`: "Side effects" after "Level". `RecordSheet`: `/side-effects/new` before `/side-effects/[^/]+`.

- [ ] **Step 1: write the failing end-to-end tests** in `ui/e2e/side-effects.spec.ts` (helpers `freshMember`,
  `addMedication`, a `doseOn` as `level.spec.ts` has):
  - `several effects saved at once are one entry each`: Ozempic, a dose three days ago at 09:00; from
    `/side-effects` the sheet "Log side effect", tick Nausea and Fatigue, Mild, When the day before yesterday at
    10:00 (2 days 1 hour after the dose, whatever the hour the test runs), Save; toast "Side effects saved"; two entries reading "Nausea ·
    mild · 2 days after a dose of Ozempic" and "Fatigue · mild · 2 days after a dose of Ozempic"; "By effect" reads
    "Nausea 1 · Fatigue 1"; the fixed sentence is visible.
  - `an entry with no dose in the 7 days before has no dose part`: no medication; log Headache; its row is "Headache"
    with no "after".
  - `own names: add, rename, log, and a name with entries cannot be removed`: add "Brain fog", rename "Foggy",
    log it; Remove shows "You have entries with this name."; after deleting the entry, Remove succeeds; adding
    "foggy" twice shows "You already have this name."
  - `thirty own names disable Add with the reason`: after 30 adds, [Add] is disabled and the hint is visible.
  - `edit and delete a side effect`: change severity to Severe and the effect to Bloating; delete it; toasts.
  - `the timeline and Home show side effects`: the timeline row "Side effect · Nausea · mild" opens the edit sheet;
    unticking "Side effects" in Show hides it; Home's latest entries list it.
  - without JavaScript: `the log form is its own page and refuses nothing ticked` ("Choose what you felt").
  - `pages.a11y.spec.ts` gains `/side-effects` empty and with entries, `/side-effects/new`, an edit page,
    `/side-effects/names` empty and with names, and `/timeline` with a side effect.
- [ ] **Step 2: run them** — `cd ui && pnpm test:e2e --grep "side effect"`; expected FAIL (no `/side-effects`).
- [ ] **Step 3: implement** the files above.
- [ ] **Step 4: run** `pnpm check` and `pnpm test:e2e` (with `PW_CHROMIUM` exported as in Task 1); expected PASS,
  axe clean in both themes at 390, 980 and 1280 px and the 390 px floor kept.
- [ ] **Step 5: commit** "Side-effect screens, the timeline and Home".

### Task 4: "Show side effects" on the level page

**Files:**
- Modify: `ui/src/routes/(app)/level/+page.server.ts`, `ui/src/routes/(app)/level/+page.svelte`,
  `ui/src/lib/server/levels.ts`, `ui/src/lib/components/LevelChart.svelte`, `ui/e2e/level.spec.ts`,
  `ui/e2e/pages.a11y.spec.ts`

**Interfaces — Consumes:** Task 2's `GetLevels({range, sideEffects})`; Task 3's `effectLabel`, `daysAfter`,
`SEVERITIES`; plan 6's `CurveView` and `ChartCurve` (with `key`).

**Interfaces — Produces:**
- `ChartCurve` and `CurveView` gain `markers: { at: number; value: number }[]` (value in minor units, plotted as the
  curve's points are, so the percentage mode places them too); `LevelChart` draws each as a 4 px-radius ring
  (`--foreground` stroke, `--card` fill, `data-marker`) on its curve, and the legend gains "Side effect" with that
  ring when any is drawn.
- `levels.ts`: `sideEffectsView(s: LevelSideEffects | undefined, curves: CurveView[], names: Map<string, string>,
  zone: string)` → `{ list: { id: string; text: string }[]; thirds: { curve: string; rows: { effect: string; text:
  string }[] }[] }` — `text` "{date} {effect} · {severity} · {n} days after a dose of {medication}"; a row's thirds
  text "early {n} · middle {n} · late {n}"; and it fills each curve's `markers` from the entries with its key.

- Level page (`/level?range=…&effects=1`): under "Range", a GET form holding the range, a `Checkbox` "Show side
  effects" (`effects=1`, checked while on) and [Show] (P4, as the timeline's Show); the range links keep `effects=1`
  while on. On: the markers; after "Peaks and troughs in this range", "Side effects in this range" (one line per
  entry, oldest first) and "When in the dosing interval" (rows "{effect}  early {n} · middle {n} · late {n}", under
  the curve's name only when there are two or more blocks; absent with no block); none in range: "No side effects in
  this range." The switch is not shown without a curve.

- [ ] **Step 1: write the failing end-to-end tests** in `ui/e2e/level.spec.ts`:
  - `Show side effects marks them on the curve and counts them by third`: Ozempic, a dose 3 days ago at 09:00,
    Nausea logged 2 days ago at 10:00; `/level`, tick "Show side effects", Show; the URL holds `effects=1`; one `[data-marker]` in the chart;
    "Side effects in this range" lists "… Nausea · 1 day after a dose of Ozempic"; "When in the dosing interval"
    reads "Nausea" and "early 1 · middle 0 · late 0"; the "3 months" link keeps `effects=1`.
  - `side effects on with none in range`: a dose only; "No side effects in this range." and no table.
  - `a custom medication without a schedule has no interval table`: custom with values, a dose, an effect a day
    later; the marker and the list line, and no "When in the dosing interval".
  - `See them on the estimated level` from `/side-effects` lands on `/level` with the switch on.
  - `pages.a11y.spec.ts`: `/level?effects=1` with a marker and the table.
- [ ] **Step 2: run them** — `cd ui && pnpm test:e2e --grep level`; expected FAIL (no switch).
- [ ] **Step 3: implement** the files above.
- [ ] **Step 4: run** `pnpm check` and `pnpm test:e2e`; expected PASS (plan 6's level tests included).
- [ ] **Step 5: commit** "Side effects on the estimated level".

### Task 5: Verify

- [ ] On the branch: `. /opt/tkcodegen/env.sh`, `export GOPATH=/tmp/claude-0/s/371016738060/scratchpad/kit-dl/gopath
  PW_CHROMIUM=/opt/pw-browsers/chromium`; `gofmt -l api` (empty), `go vet ./...`, staticcheck as above,
  `go test -race -count=1 ./...`, `go tool tenantkit gen` (no diff), `go tool tenantkit check`,
  `scripts/platform-manifest-test.sh`, `cd ui && pnpm check && pnpm test:e2e`. No push, pull request or merge (the
  coordinator's). `platform-tenant.yml` needs no change: no port, secret, route or setting is added. Image content
  changed: `api/` and `ui/` sources (and the generated code); no Dockerfile or dependency change.
