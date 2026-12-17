# Plan 10: Insights and exports — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** An Insights page shows, for a range, progress by dose and by injection site, side effects by month and the
weekly intake averages; an Export page downloads a clinician PDF of a range (at most 366 days, chosen sections, notes
only when asked) and the person's whole record as one JSON file or a ZIP of one CSV per table, one export at a time.

**Architecture:** Three additive read methods on `GlpbuddyService`. `GetInsights` derives everything on read through a
pure package `api/internal/insights`. `ExportRecord` reads every exported record table in one read transaction and
encodes it in `api/internal/recordfile` (JSON, or CSV in a ZIP, standard library only). `ExportPdf` assembles the
sections from the store, the weight and level code of plans 5–6 and `insights`, and draws them with a new package
`api/internal/pdf`, the only importer of `codeberg.org/go-pdf/fpdf` (HBT's library and version), with HBT's embedded
Noto Sans fonts. The kit serves unary methods only, so each file travels as one `bytes` field under a size cap; a
per-person guard in the service refuses a second export while one runs. The UI adds `/insights`, `/export` and two GET
endpoints, `/export/pdf` and `/export/data`, that call the RPC and answer the bytes as an attachment, never cached. No
migration.

**Tech Stack:** as plan 1 (tenantkit v1.4.1, Go 1.27.4, SvelteKit with the Node adapter, SQLite), plus
`codeberg.org/go-pdf/fpdf v0.12.0` (open question 1). ZIP, CSV and JSON from the Go standard library. No new npm package.

**Spec:** `docs/superpowers/specs/2026-12-09-glpbuddy-design.md` — G8, G12, G13; 6.3 (the tables); 6.4 (`GetInsights`,
`ExportPdf`, `ExportRecord`; `resource_exhausted` for a second export; form actions map codes to their own words);
6.5 (progress derived on read, caps in the constants file); 8.4 (the level sentence in the PDF); 9.1 ("the start"),
9.2 (dose in effect), 9.3 (progress by dose and by site); 10.2 (attribution); 12.1, 12.2, 12.4; 13.4 (logs, URL
parameters); 14 (an export containing every table, erasure, the access matrix, end to end downloads); 17 (navigation);
18 (downloads: `Content-Disposition: attachment`, `no-store`; residual 6); 20 (bytes in one response within a cap in
the constants file; dependency versions); 21 (`GetInsights` becomes a read tool in plan 11: no `mcp_tool` mark here;
the documents are never tools). Page specs `docs/plans/ui/pages/insights.md`, `export.md`, `profile.md` ("Your data
[ Export ]"), `level.md` (the words reused in the PDF). Not 12.3 (the recap, plan 12) and not 9.4 (maintenance, plan 12).

**What this plan stands on:** plans 1 and 3–9 as merged on `main` (`f3947b8`). The names quoted below (`caller`,
`invalid`, `notFound`, `instant`, `timeUnix`, `before`, `massMsg`, `volumeMsg`, `targetsMsg`, `effectRefMsg`,
`compareEffects`, `siteNames`, `siteOrder`, `builtinIDs`, `s.start`, `s.chartMedication`, `s.levelCurves`,
`s.levelSeries`, `s.sync`, `rpc.Refuse`; `store.ListDoses`, `store.ListIntakes`, `store.SideEffectsBetween`,
`store.CountSideEffects`, `store.WeightsBetween`, `store.DoseAmounts`, `store.ListMedications`, `store.GetSchedule`,
`store.GetProfile`, `store.ZoneOf`, `store.RecordTables`, `store.Range`; `weight.Series`, `weight.Changes`,
`weight.Start`, `weight.Midnight`; `schedule.Date`, `ParseDate`, `DateOf`; tests' `newEnv`, `serve`, `signIn`, `as`,
`weightEnv`, `clock`, `addMed`, `catalogMed`, `customMed`, `logDose`, `doseAt`, `logWeight`, `weighed`, `grams`,
`logEffects`, `effectAt`, `ownAt`, `putTypes`, `logIntake`, `protein`, `water`, `ml`, `populate`, `recordCalls`,
`rowsOf`, `tenantTables`; the UI's `glp`, `codeOf`, `noStore`, `profileOrRedirect`, `formatDate`, `localFields`,
`zonedToMs`, `msOf`, `formatAmount`, `formatMass`, `formatChange`, `massView`, `effectLabel`, `SITES`,
`againstTarget`, `formatWater`, `freshMember`, `addMedication`, `hydrated`) are as of that commit. If one differs when a
task starts, stop and report rather than adapt.

## Open questions for the owner

The design and the page specs are silent or disagree on the items below (AGENTS rule 13). The plan follows each
**recommended default** so execution can proceed; a "no" changes only the named task.

1. **The PDF library and its fonts.** Spec 12.2 names `codeberg.org/go-pdf/fpdf`, "as HBT". HBT pins **v0.12.0**
   (`api/go.mod` at `eed1177`; module sum `h1:g8E/1VqGqB2lZUUaqQrrTnA0IEJLPTTX1DZ0qS/ZmhU=`, go.mod sum
   `h1:WJNJ2bvCj81rZBdhOf7lKOGoSl+OKMXcIcXqDcP8r5Y=`); it is also the newest release on the Go proxy, published
   2026-05-18, so spec 20's "newest stable, at least two weeks old" agrees. fpdf's core fonts print only Windows-1252,
   and a display name, a custom medication or side-effect name or a note can be in any script. Options: (a) embed HBT's
   Noto Sans Regular and Bold (OFL 1.1), copied byte for byte with HBT's `LICENSE` and `NOTICE` (SHA-256 as its
   NOTICE lists), and port HBT's `fonts` coverage check so a character the fonts lack prints `?` (about 860 KB more in
   the API binary); (b) core Helvetica, everything outside Windows-1252 printed `?`. **Recommended (a).** (Task 4.)
2. **Which tables the data export holds** (spec 12.4: "every table of 6.3 that belongs to the person (push endpoints
   excluded …)"). **Recommended, exported:** `profiles`, `medications`, `schedules`, `schedule_steps`, `occurrences`
   (skipped and expired doses are part of the record), `doses`, `site_settings`, `weights`, `side_effect_types`,
   `side_effects`, `intakes`. **Not exported:** `push_subscriptions` (endpoints and keys, as the spec says),
   `ntfy_topics` (a delivery address that lets anyone holding it read the reminders, not something recorded) and
   `reminder_deliveries` (a delivery log; plan 9's recommendation). Every column but `user_id` (the same account key on
   every row). (Task 3.)
3. **The data export's shape.** **Recommended:** JSON `{"format": "glpbuddy-record", "schema_version": 1,
   "exported_at": "<RFC 3339 UTC>", "tables": {"<table>": [ {<column>: <value>, …}, … ]}}`, every exported table present
   (empty `[]` when it has no row), rows in insertion order (`rowid`), `null` for SQL NULL, integers and reals as JSON
   numbers, instant columns (`at`, `*_at`, `late_until`) as RFC 3339 UTC strings, calendar dates and everything else as
   stored. The ZIP holds `<table>.csv` per exported table (`encoding/csv`, a header row of column names, NULL as an empty
   field, reals in Go's shortest form), each entry's modified time the export's instant, and the ZIP comment
   `glpbuddy record, schema version 1`. Values are written as stored, so a note starting with `=` is not altered for
   spreadsheets. (Task 3.)
4. **One export at a time** (12.2 and 12.4 each say it). **Recommended:** one guard per person over both methods (and
   plan 12's recap PDF later), held in the API process; a second call answers `resource_exhausted` `export_running`
   whatever its kind; the guard is released on every return, a failure included. (Task 3.)
5. **Caps** (spec 20: "within a size cap in the constants file"). The kit's UI client speaks Connect JSON, so `bytes`
   travel base64 (4/3 larger) inside the UI's 128 MB and the API's 96 MB. **Recommended:** `MaxExportBytes = 8 << 20`
   for any one file; `MaxExportRows = 100_000` rows read for the data export; `MaxPdfRowsPerSection = 3000` (the dose,
   weight and side-effect tables); `MaxInsightsDays = 3660` (as `MaxWeightSeriesDays`) and `MaxInsightsEntries =
   100_000` read per kind (doses, side effects, intakes); a range holding more is refused `invalid_argument`
   `insights_too_large`, never cut short, so no total is understated. Past a file or row cap
   the export is refused `failed_precondition` `export_too_large`, never truncated. The UI waits `EXPORT_TIMEOUT_MS =
   30_000` for an export call instead of the kit's 5 s default. (Tasks 1, 3, 5, 6.)
6. **Reading progress by dose** (9.3). **Recommended:** periods come from the dose in effect of 9.2 for the chosen
   medication: a period starts on the local day of the first dose of a new amount and ends the day before the next
   period starts; the last one ends on the range's end, or on the day of the medication's last dose when it is
   archived. Rows are the periods overlapping the range, clipped to it: dates, doses, days and weights count what lies
   in the range (a period carried in from before the range starts on its first day, possibly with 0 doses). Weight at
   start and end are the 7-day trend on the period's first and last day with a weight; the change and per week as
   `weight.Changes` over those days (unset with fewer than two). The medication offered by default is the active one
   with the earliest first dose, else any with a dose; the selector lists every medication with a dose, earliest
   first. A dose taken on the day a different amount starts counts in that amount's period (the one in effect at the
   end of that day), so the Doses column totals every dose in the range. (Task 1.)
7. **Reading progress by site** (9.3). **Recommended:** a row per site with at least one injection in the range, in
   the sites' fixed order; injections and the last one's date in the range; the side effects in the range whose
   attributed dose (10.2) has that site, counted by effect, most first with `compareEffects`'s ties. A side effect
   whose most recent earlier dose is a pill is attributed to no site even after an injection days before. No block at
   all when the person has no injection medication, archived included. (Task 1.)
8. **Weekly intake averages** (12.1). **Recommended:** weeks run Monday to Sunday in the profile's zone; a week's
   average of a kind is the sum of its daily totals inside the range divided by the days of that week that have an
   entry of that kind (a day with nothing logged is unknown, not zero), whole numbers rounded half away from zero, water
   averaging each stored column on its own; a week without any entry is not listed. (Tasks 1, 5.)
9. **The bars** ("tables with a bar per row", 9.3; "neither ranks doses or sites"). **Recommended:** By dose draws the
   weeks the amount was in effect, By site the number of injections: a duration and a count, never an outcome. The bar
   is decorative (`aria-hidden`), its number is in the same row. (Task 2.)
10. **Ranges and URLs.** The insights page spec's route lists `from`, `to`, `medication`; spec 13.4 allows `range`.
    **Recommended:** `/insights?range=3m|6m|start|custom&from=&to=&medication=`, `from` and `to` only with `custom`;
    "3 months" is 91 days ending today, "6 months" 182 (the weight page's), "Since the start" from 9.1's start (at most
    3660 days). `/export?pdf=<reason>` and `?data=<reason>` carry a refusal back to the page with the kept values
    (`from`, `to`, `sections`, `notes`, `format`): enumerated words only. (Tasks 2, 6.)
11. **The PDF's content where 12.2 lists only section names.** **Recommended:** the medications shown are every active
    one and every archived one with a dose in the range; the dose history and the side-effect list oldest first; the
    weight chart coloured by the default medication of the weight page (`chartMedication("")`), its table one row per
    day with a weight (the day's last value), the 7-day trend and the dose in effect; the level chart over the range up
    to now, recorded samples only (no planned part: it is a record of what was logged), one curve in its unit or several
    as a percentage of each one's peak (8.3); the default range on the page the last 90 days ending today, all six
    sections ticked, notes not; the PDF is refused `failed_precondition` `no_profile` without a profile (the UI never
    sends one). (Tasks 5, 6.)
12. **Words the page specs lack.** **Recommended:** Insights — custom range fields "From", "To" and an outline [Show];
    its refusals "Choose a start on or before the end, at most 10 years apart." and (`insights_too_large`) "This range holds too many entries to summarise. Choose a shorter range."; dates "3 Sep – 24 Sep" and "1 Oct – …"
    for a period still in effect today; weeks to one decimal without a trailing ".0"; empty states "No doses in this
    range.", "No injections in this range.", "No side effects in this range.", "No intake in this range."; a month
    "September 2026"; a week "Week of 1 Sep"; a kind not logged that week left out of its line; navigation "Insights"
    a primary entry after Timeline (spec 17). Export — the PDF block's [Download PDF] is the page's one primary button,
    [Download my data] outline; JSON preselected; refusals "Enter a date" (missing or not a date), "Choose an end on or
    after the start.", "Choose a range of at most 366 days.", "Choose at least one section.", "This PDF is too large.
    Choose a shorter range or fewer sections.", "Your record is too large to put in one file.", "Couldn't make the
    export. Try again in a moment."; files `glpbuddy-<from>-<to>.pdf`, `glpbuddy-record-<today>.json` and `.zip`; Profile's
    "Your data" gains [Export] (outline, before Erase); navigation "Export" after "Sites". The PDF — title metadata
    "glpbuddy record" (no name); the header's lines "{display name}", "{from} to {to}", "Made {date}" (dates "3 Sep
    2026"); section titles the page's tick labels; "Nothing recorded"; the footer sentence then " · Page {n} of {N}";
    medications "{name}, injection|pill, in {unit}" with "Archived", "Every {n} days at {HH:MM}" ("Every day at …" for
    1), the plan as spec 7.3 words it ("0.25 mg for 4 doses, then 0.5 mg for 4 doses, then 1 mg"), "Now on step {n}
    of {m}", "Paused", "No schedule"; columns "Date", "Time", "Medication", "Amount", "Site", "Note"; weight "Date",
    "Weight", "7-day trend", "Dose in effect", "Note"; side effects "Date", "Time", "Effect", "Severity", "After", "Note"
    with "{n} days after a dose of {medication}" (`level.md`) and "By effect: Nausea 4 · Headache 1"; intake "Week of",
    "Protein", "Calories", "Water" under "Average per day with an entry." and "Daily targets: …" when set; level "Peak
    {amount} on {date} · Lowest {amount} on {date}" per curve (`level.md`), the 8.4 sentences and "Catalogue version
    {v}". (Tasks 2, 5, 6.)

## Global Constraints

- Everything in plans 1 and 3–9's Global Constraints. The contract is additive; migrations 0001–0008 are not edited
  and none is added; derived values are computed on read and never stored (AGENTS rule 9).
- **New dependency:** `codeberg.org/go-pdf/fpdf v0.12.0` only, added by `go get codeberg.org/go-pdf/fpdf@v0.12.0` then
  `go mod tidy`; `go.mod` changes by that one require line and `go.sum` by its two lines (open question 1). Imported by
  `api/internal/pdf` and nothing else. `ui/package.json` unchanged.
- **Spec values:** a PDF range is at most 366 days, both ends included (`MaxPdfRangeDays = 366`); the PDF is made when
  downloaded and never stored; its header carries the display name and the range; notes appear only with "Include my
  notes"; the level section carries the 8.4 sentence (the custom one too when a custom curve is drawn) and the catalogue
  version; one export at a time per person, a second `resource_exhausted`; the data export holds both unit columns and
  the typed unit as stored and instants as RFC 3339 UTC; it is not an import format.
- **Constants** (`api/internal/constants/constants.go`): `MaxPdfRangeDays = 366`, `MaxInsightsDays = 3660`,
  `InsightsThreeMonthsDays = 91`, `InsightsSixMonthsDays = 182`, `MaxInsightsEntries = 100_000`, `MaxExportBytes = 8 <<
  20`, `MaxExportRows = 100_000`, `MaxPdfRowsPerSection = 3000`, `ExportSchemaVersion = 1`. UI
  (`ui/src/lib/server/constants.ts`): `EXPORT_TIMEOUT_MS = 30_000`, `PDF_DEFAULT_DAYS = 90`; `ui/src/lib/glp.ts` mirrors
  `MAX_PDF_RANGE_DAYS = 366` (as plan 8 mirrors bounds).
- **Refusal names** (`rpc.Refuse`): `insights_range` (`invalid_argument`), `export_range` (`invalid_argument`),
  `export_running` (`resource_exhausted`), `export_too_large` and `no_profile` (`failed_precondition`).
- **Access:** all three methods `record:read` (they only read), no `mcp_tool` mark (spec 21: `GetInsights` is plan 11's;
  documents are never tools).
- **No value in a log or an error** (AGENTS rule 4): an export logs one line "export" with `user_id`, `kind` (`pdf`,
  `json`, `csv`), `outcome` (`made`, `running`, `too_large`, `failed`), `bytes` and `duration_ms`; never a date of the
  range, a section's content, a name, a note or a value.
- **Downloads** (spec 18): `Content-Type` `application/pdf`, `application/json` or `application/zip`;
  `Content-Disposition: attachment; filename="…"` (no name in the file name); `Cache-Control: no-store`;
  `Content-Length`. The pages `/insights` and `/export` are `no-store` too.
- **Nothing grades** (AGENTS rule 6, spec 9.3): counts and differences only, no colour that marks a change as good or
  bad, no ordering by an outcome; the fixed sentence above the insights tables.
- **Words, unchanged** from `insights.md`: "Insights", "Range", "3 months", "6 months", "Since the start", "Custom",
  "Medication", "By dose", "Amount", "Dates", "Doses", "Weeks", "Weight at start → end", "Change", "Per week", "By
  injection site", "Site", "Injections", "Last used", "Side effects within 7 days after", "none logged", "Side effects
  by month", "Intake, weekly averages", and exactly "These are counts and differences from what you logged. They do not
  show that one dose or site works better than another." From `export.md`: "Export", "A PDF for your care team",
  "From", "To", "(at most 366 days)", "Include", "Medications and schedules", "Dose history", "Weight", "Side
  effects", "Intake", "Estimated level", "Include my notes", "Download PDF", "All your data", "Everything you
  recorded, as files you can keep.", "JSON, one file", "CSV, one file per table in a ZIP", "Download my data", "This is
  your own copy. glpbuddy cannot load it back in.", "Another export is being made. Try again in a moment.", "Nothing
  recorded", and the PDF footer "Recorded by the person named above in glpbuddy. Not a medical record." Words the page
  specs lack are open question 12's.

## Review Focus

- **Text the PDF fonts cannot print**: a display name "Zoë 王 😀", a side-effect name in Cyrillic and a note holding a
  control character still give a PDF; Latin, Cyrillic and Greek print as typed and anything the fonts lack prints `?`,
  never a failure or an empty page. Test `TestPdfPrintsAnyText` in Task 4.
- **Two downloads at once** (a double click, or the PDF while the JSON is being made): the second answers
  `resource_exhausted` `export_running` and the first completes; another person exports meanwhile; a refused
  too-large export also releases the guard. Test `TestOneExportAtATime` in Task 3, and `TestPdfSharesTheExportGuard`
  in Task 5.
- **Local days, not UTC days**: for a person in `Pacific/Auckland`, a dose at 23:30 local on a Sunday belongs to that
  week and that day's period, and a range crossing a daylight-saving change counts each local day once. Test
  `TestInsightsUseTheProfileZone` in Task 1.
- **A note or a name that breaks a naive CSV** (a comma, a double quote, a line break, a leading `=`): the CSV
  round-trips through `encoding/csv` to exactly the stored text and the JSON to the same. Test
  `TestRecordFilesKeepAwkwardText` in Task 3.
- **Another person's rows in my file**: with two populated people, ana's JSON, ZIP and PDF contain none of ben's ids,
  notes or names. Tests `TestExportHoldsOnlyTheCallersRows` in Task 3 and `TestPdfHoldsOnlyTheCallersRecord` in Task 5.

---

### Task 1: Insights in the API

**Files:**
- Create: `api/internal/insights/insights.go`, `insights_test.go`, `api/internal/service/insights.go`,
  `api/internal/service/insights_test.go`
- Modify: `proto/glpbuddy/v1/glpbuddy.proto`, `api/internal/store/sideeffects.go` (`AttributedDose.Site`),
  `api/internal/constants/constants.go`, `api/internal/service/service_test.go` (`recordCalls`),
  `api/internal/service/medications_test.go` (`TestOtherPersonsIdsAreNotFound`), `gen/`, `ui/src/lib/gen/`

**Interfaces — Consumes:** `weight.Series`, `weight.Changes`, `weight.Dose`, `weight.Day`; `s.start`; `store.ListDoses`,
`store.ListIntakes`, `store.SideEffectsBetween`, `store.WeightsBetween`, `store.DoseAmounts`, `store.ListMedications`;
`compareEffects`, `effectRefMsg`, `massMsg`, `volumeMsg`, `targetsMsg`, `siteNames`, `siteOrder`.

**Interfaces — Produces:**
- Contract, after `DisableNtfy`, its one-line comment "Returns progress by dose and by site, side effects by month and
  weekly intake averages over a range; computed now, never stored.", `record:read`:
  - `enum InsightsRange { INSIGHTS_RANGE_UNSPECIFIED = 0; _THREE_MONTHS = 1; _SIX_MONTHS = 2; _SINCE_START = 3; _CUSTOM = 4; }`
  - `GetInsightsRequest { InsightsRange range = 1 [defined_only, not_in 0]; string from_date = 2; string to_date = 3;
    string medication_id = 4 [max_len 64]; }` — the two dates with `GetDailyIntakeRequest`'s pattern and `date.range`
    rule, used only with `CUSTOM`.
  - `DosePeriod { int64 amount_minor = 1; string from_date = 2; string to_date = 3; int32 doses = 4; int32 days = 5;
    Mass weight_start = 6; Mass weight_end = 7; Mass change = 8; Mass change_per_week = 9; }` (inclusive dates; weights
    unset without a weight day, change unset with fewer than two).
  - `SiteProgress { Site site = 1; int32 injections = 2; string last_date = 3; repeated EffectCount side_effects = 4; }`
  - `MonthEffects { string month = 1; repeated EffectCount counts = 2; }` (`"2006-01"`).
  - `WeekIntake { string week_start = 1; int64 protein_grams = 2; int64 calories_kcal = 3; Volume water = 4; }` (a
    Monday; 0 for a kind not logged that week; `water` always set).
  - `GetInsightsResponse { string from_date = 1; string to_date = 2; string medication_id = 3; string unit = 4;
    repeated DosePeriod by_dose = 5; bool has_injections = 6; repeated SiteProgress by_site = 7; repeated MonthEffects
    side_effects_by_month = 8; repeated WeekIntake intake_by_week = 9; IntakeTargets targets = 10; }` — every list
    oldest first (sites in `siteOrder`).
  - Refusals: `CUSTOM` without both dates, a date that does not parse, `from` after `to`, or more than `MaxInsightsDays`
    days → `invalid("insights_range")`; a `medication_id` not the caller's → `notFound()`.
- `store.AttributedDose` gains `Site string` ("" for none), read by `sideEffectSelect` (`coalesce(d.site, '')`).
- Package `insights` (pure, reads and writes nothing; dates are `schedule.Date` in the caller's `loc`):
  - `type Period struct{ AmountMinor int64; From, To schedule.Date; Doses, Days int }`;
    `DosePeriods(doses []weight.Dose, loc *time.Location, from, to schedule.Date) []Period` — open question 6 (the
    caller passes `to` already moved back to the last dose day for an archived medication).
  - `type PeriodWeight struct{ Start, End, Change, PerWeek int64; Days int }` (grams);
    `Weights(days []weight.Day, p Period) PeriodWeight`.
  - `type EffectKey struct{ Effect, TypeID, Name string }`; `type Injection struct{ At time.Time; Site string }`;
    `type Felt struct{ At time.Time; Key EffectKey; DoseSite string }`;
    `type SiteRow struct{ Site string; Injections int; Last schedule.Date; Effects map[EffectKey]int }`;
    `Sites(injections []Injection, felt []Felt, loc *time.Location) map[string]SiteRow`.
  - `type Month struct{ Month string; Counts map[EffectKey]int }`; `Monthly(felt []Felt, loc *time.Location) []Month`.
  - `type IntakeEntry struct{ At time.Time; Kind string; Amount, CentiFloz int64 }`;
    `type Week struct{ Start schedule.Date; ProteinGrams, CaloriesKcal, WaterML, WaterCentiFloz int64 }`;
    `Weekly(entries []IntakeEntry, loc *time.Location, from, to schedule.Date) []Week` — open question 8.
- Service: `(*Service) insightsRange(ctx context.Context, req *apiv1.GetInsightsRequest, loc *time.Location) (from, to
  schedule.Date, err error)`; `(*Service) insightsMedication(ctx context.Context, id string) (store.Medication, error)`
  (open question 6's default); `effectCounts(map[insights.EffectKey]int) []*apiv1.EffectCount` (sorted, most first,
  `compareEffects` ties); `weeklyMsg(insights.Week) *apiv1.WeekIntake`.

- [ ] **Step 1: write the failing tests.**
  - `insights_test.go` (zone `Europe/Madrid`, doses built with `weight.Dose`):
    - `TestDosePeriods`: 0.25 mg on 3, 10, 17, 24 Sep 2026, 0.5 mg on 1, 8, 15 Oct, 0.25 mg on 22 Oct; range 1 Sep–31
      Oct → three periods: {250, 3 Sep, 30 Sep, 4 doses, 28 days}, {500, 1 Oct, 21 Oct, 3, 21}, {250, 22 Oct, 31 Oct, 1,
      10}; range 15 Sep–5 Oct → {250, 15 Sep, 30 Sep, 2, 16}, {500, 1 Oct, 5 Oct, 1, 5}; range 1–2 Sep (before any dose)
      → none; a dose of 0.25 mg on 20 Aug and range 1–10 Sep → {250, 1 Sep, 10 Sep, 2, 10}.
    - `TestPeriodWeights`: trend days on 4, 11 and 25 Sep inside the first period → Start the 4 Sep trend, End the 25
      Sep trend, Change their difference, PerWeek as `weight.Changes`, Days 3; one weight day → Start = End, Change 0,
      Days 1; none → Days 0.
    - `TestSites`: injections thigh_left on 1 and 8 Sep, abdomen_upper_left on 15 Sep; nausea with DoseSite thigh_left
      twice, fatigue once, a headache with DoseSite "" → thigh_left {2, 8 Sep, nausea 2, fatigue 1}, abdomen_upper_left
      {1, 15 Sep, none}; no other key.
    - `TestMonthly`: entries on 30 Sep 23:30 Madrid (21:30Z) and 1 Oct 00:30 Madrid (30 Sep 22:30Z) → months
      "2026-09" and "2026-10", oldest first.
    - `TestWeekly`: Monday 7 Sep protein 100 and 50 that day, 120 on Wednesday, nothing else that week → protein average
      135 ((150 + 120) / 2), calories 0; water 250 ml (845) Monday and 500 ml (1691) Tuesday → {375, 1268}; a week with
      no entry absent; a range starting on a Wednesday counts only that week's days from Wednesday; 1 g, 2 g → average 2
      on two days (1.5 rounds half away from zero).
  - `api/internal/service/insights_test.go` (`weightEnv` at `2026-11-02T10:00:00Z`, `Europe/Madrid`):
    - `TestGetInsights`: Ozempic doses as `TestDosePeriods` at site thigh_left, weights on several days, a nausea entry
      two days after the 10 Sep dose, protein entries, targets set; `CUSTOM` 1 Sep–31 Oct → `by_dose` the three periods
      with weights, `has_injections`, `by_site` thigh_left with 8 injections, last date "2026-10-22" and nausea 1,
      `side_effects_by_month` "2026-09" nausea 1, `intake_by_week` rows, `targets` equal to the profile's, `unit` "mg".
    - `TestGetInsightsRanges`: `THREE_MONTHS` → `from_date` 2026-08-04, `to_date` 2026-11-02; `SIX_MONTHS` → 2026-05-05;
      `SINCE_START` → the first dose's local day; a person with neither dose nor weight → today alone; refused
      `insights_range`: `CUSTOM` with one date, "2026-02-30", from after to, 3661 days; 3660 days accepted.
    - `TestInsightsMedicationChoice`: two medications, the earlier first dose is the default; asking the other gives its
      periods; an archived one with doses is accepted and its last period ends on its last dose day; ben asking with ana's
      medication id → `not_found`, equal to an unknown id's error.
    - `TestInsightsWithoutInjections`: only a pill → `has_injections` false, `by_site` empty, `by_dose` filled.
    - `TestInsightsUseTheProfileZone` (Review Focus): profile `Pacific/Auckland`; a dose at 23:30 local on Sunday 27
      Sep 2026 (10:30Z) and an intake at the same instant; the period starts "2026-09-27", the intake falls in the week
      of 21 Sep; a `CUSTOM` range 2026-09-26–2026-09-28 across the 27 Sep daylight-saving change counts 3 days.
    - `recordCalls` gains `GetInsights` (`THREE_MONTHS`), so `TestAccessMatrix` covers it; `TestOtherPersonsIdsAreNotFound`
      gains the medication case above; `TestNoRequestNamesAPerson` passes.
- [ ] **Step 2: run them** — `go test ./api/internal/insights/... ./api/internal/service/...`; expected FAIL (no package,
  no `GetInsights`).
- [ ] **Step 3: add the contract** and run `go tool tenantkit gen`.
- [ ] **Step 4: implement** the constants (`MaxInsightsDays`, `InsightsThreeMonthsDays`, `InsightsSixMonthsDays`,
  `MaxInsightsEntries`), `AttributedDose.Site`, the `insights` package and `GetInsights`: weights from
  `WeightsBetween` from 6 days before `from` into `weight.Series`; doses of the medication from `DoseAmounts` before the
  range's end; injections from `ListDoses` over the range (limit `MaxInsightsEntries` + 1, sites only; each kind read the same way, and more than `MaxInsightsEntries` rows of any kind refuses the call `insights_too_large`); `Felt` from
  `SideEffectsBetween`; intakes from `ListIntakes` over the range.
- [ ] **Step 5: run** (after `. /opt/tkcodegen/env.sh` and `export
  GOPATH=/tmp/claude-0/s/371016738060/scratchpad/kit-dl/gopath PW_CHROMIUM=/opt/pw-browsers/chromium`):
  `go tool tenantkit gen` (no diff), `gofmt -l api` (empty), `go vet ./...`, `GOTOOLCHAIN=$(go env GOVERSION) go run
  honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...`, `go test -race -count=1 ./...`, `go tool tenantkit check`; all
  pass. Commit "Insights in the API" with `gen/` and `ui/src/lib/gen/`.

### Task 2: The Insights page

**Files:**
- Create: `ui/src/lib/server/insights.ts`, `ui/src/routes/(app)/insights/+page.server.ts`, `+page.svelte`,
  `ui/e2e/insights.spec.ts`
- Modify: `ui/src/lib/nav.ts`, `ui/e2e/pages.a11y.spec.ts`

**Interfaces — Consumes:** Task 1's `GetInsights`; `formatAmount`, `formatMass`, `formatChange`, `massView`,
`effectLabel`, `SITES`, `againstTarget`, `formatWater`, `formatDate`, `localFields`, `profileOrRedirect`, `noStore`.

**Interfaces — Produces:**
- `ui/src/lib/server/insights.ts`: `INSIGHTS_RANGES` (`3m`, the default, `6m`, `start`, `custom` with their labels and
  `InsightsRange`); `INSIGHTS_SENTENCE` (the fixed sentence); `insightsView(res: GetInsightsResponse, o: { weightUnit:
  WeightUnitName; water: WaterUnitName; today: string })` → `{ byDose: { amount; dates;
  doses; weeks; weights: string | null; change: string | null; perWeek: string | null; bar: number }[]; showWeights:
  boolean; sites: { label; injections; last; effects; bar: number }[] | null; months: { label; text }[]; weeks: { label;
  text }[] }` (`dates` "3 Sep – 24 Sep", or "1 Oct – …" when the period reaches `to_date` and that is today; `weeks`
  `days / 7` to one decimal without ".0"; `weights` "{start} → {end}"; `bar` 0–1 of the block's largest weeks or
  injections; `sites` null without `has_injections`; `effects` "Nausea 2 · Fatigue 1" or "none logged"; a month
  "September 2026: Nausea 4 · Headache 1"; a week "Week of 7 Sep: protein 135 of 120 g · calories 1800 kcal · water
  375 ml" with `againstTarget` and kinds not logged left out).
- Page `/insights` (`noStore`, `profileOrRedirect`), in `insights.md`'s order: `PageHeader` "Insights" (no primary
  button); a `nav aria-label="Range"` of the four links as the side-effects page draws its ranges; with Custom, a GET
  form "From" / "To" (date inputs) and [Show], refusing with open question 12's sentence; a Medication GET form as the
  weight page's (shown with more than one medication with a dose); the fixed sentence; "By dose" a `Table` with the
  columns of the page spec (weight columns left out when `showWeights` is false) and a last cell holding an
  `aria-hidden` SVG bar; "By injection site" likewise (absent without injections); "Side effects by month" and
  "Intake, weekly averages" as lists; each block's empty sentence. The URL holds `range`, `from`, `to`, `medication`
  only.
- `nav.ts`: `{ href: '/insights', label: 'Insights', primary: true }` after Timeline.

- [ ] **Step 1: write the failing end-to-end tests** in `ui/e2e/insights.spec.ts` (helpers `freshMember`,
  `addMedication`, and local `doseOn`, `weightOn`, `effectOn` as `weight.spec.ts` and `level.spec.ts` write them):
  - `progress by dose and by site`: Ozempic 0.25 mg on days −63, −56, −49, −42 at Left thigh, 0.5 mg on −35, −28, −21,
    −14 at Abdomen, upper left; weights on −62, −43, −34, −15; nausea on day −54 → `/insights` (3 months): the fixed
    sentence; By dose rows "0.25 mg" with Doses 4 and Weeks 4, and "0.5 mg … – …" with Doses 4; each row has a weight
    "→" and a Change; By injection site "Left thigh" 4 injections "Nausea 1", "Abdomen, upper left" 4 "none logged";
    "Side effects by month" lists the month with "Nausea 1".
  - `ranges`: [6 months] and [Since the start] keep the rows; [Custom] with To before From shows "Choose a start on or
    before the end, at most 10 years apart."; a valid custom range shows only its periods.
  - `two medications offer a choice`: a pill added and dosed; the Medication form lists both; choosing the pill shows
    its amounts; there is still no site row for it.
  - `empty states`: a fresh member's `/insights` reads "No doses in this range.", "No side effects in this range.",
    "No intake in this range." and has no By injection site block; with doses and no weight, By dose has no "Weight at
    start → end" column.
  - `navigation`: the phone tab bar shows Insights as a primary entry.
  - without JavaScript: `the range links and forms work`: [Since the start], a custom range and the medication form
    each load the page.
  - `pages.a11y.spec.ts` gains `/insights` empty and filled.
- [ ] **Step 2: run them** — `cd ui && pnpm test:e2e --grep -i insights`; expected FAIL (no `/insights`).
- [ ] **Step 3: implement** the files above.
- [ ] **Step 4: run** `pnpm check` and `pnpm test:e2e`; expected PASS, axe clean in both themes at 390, 980 and 1280
  px, the 390 px floor kept (the tables scroll inside their card), the no-JS project included.
- [ ] **Step 5: commit** "The Insights page".

### Task 3: The record export and one export at a time

**Files:**
- Create: `api/internal/store/export.go`, `api/internal/recordfile/recordfile.go`, `recordfile_test.go`,
  `api/internal/service/exports.go`, `api/internal/service/exports_test.go`
- Modify: `proto/glpbuddy/v1/glpbuddy.proto`, `api/internal/constants/constants.go`, `api/internal/service/service.go`
  (the guard and two options), `api/internal/service/service_test.go` (`recordCalls`), `gen/`, `ui/src/lib/gen/`

**Interfaces — Consumes:** `store.RecordTables`; `populate`, `rowsOf`.

**Interfaces — Produces:**
- Contract, after `GetInsights`, `record:read`, comment "Returns the caller's whole record as one JSON document or a
  ZIP of one CSV per table; made now, never stored; resource_exhausted export_running while another export of the
  caller's is being made.": `enum RecordFormat { RECORD_FORMAT_UNSPECIFIED = 0; RECORD_FORMAT_JSON = 1;
  RECORD_FORMAT_CSV_ZIP = 2; }`; `ExportRecordRequest { RecordFormat format = 1 [defined_only, not_in 0]; }`;
  `ExportRecordResponse { bytes content = 1; }`.
- Store (`export.go`): `type ExportTable struct{ Name string; Instants []string }`; `var ExportTables []ExportTable`
  (open question 2's eleven, in that order, each with its instant columns); `var NotExported = map[string]string`
  (`push_subscriptions`, `ntfy_topics`, `reminder_deliveries`, each with a one-line reason); `type TableRows struct{
  Name string; Columns []string; Rows [][]any }` (values `int64`, `float64`, `string` or `nil`; instants already RFC
  3339 UTC strings); `ReadRecord(ctx context.Context, db *kitstore.DB, userID string, maxRows int) ([]TableRows, error)`
  — one read transaction, columns from `pragma_table_info` in table order without `user_id`, `ORDER BY rowid`;
  `ErrTooManyRows` past `maxRows`.
- `recordfile`: `JSON(w io.Writer, tables []store.TableRows, exportedAt time.Time) error`; `CSVZip(w io.Writer, tables
  []store.TableRows, exportedAt time.Time) error` (open question 3's shapes; deterministic for the same input).
- Service: `type exportGuard struct{ mu sync.Mutex; busy map[string]bool }`; `(*Service) beginExport(ctx
  context.Context, userID string) (release func(), err error)` (`rpc.Refuse(connect.CodeResourceExhausted,
  "export_running")` when busy); `limitWriter` (fails with `errExportTooLarge` past its cap); `(*Service)
  exportDone(ctx, kind, outcome string, bytes int, start time.Time)` (the one log line); `service.WithExportMaxBytes(n
  int) Option` and `service.WithExportHook(f func(ctx context.Context)) Option` (tests only: the hook runs while the
  guard is held, before any read).
- Constants: `MaxExportBytes`, `MaxExportRows`, `ExportSchemaVersion`.

- [ ] **Step 1: write the failing tests.**
  - `recordfile_test.go`: `TestJSONShape` (two tables, one empty: the document decodes to `format`, `schema_version`
    1, `exported_at`, both tables present, `null`, a number and a string as given); `TestCSVZip` (`archive/zip` reads
    one `<table>.csv` per table and the comment; `encoding/csv` reads a header equal to `Columns` and one record per
    row; NULL is an empty field; 1.5 is "1.5"); `TestRecordFilesKeepAwkwardText` (Review Focus: `a,b`, `say "hi"`,
    `line1\nline2`, `=SUM(A1)` and `Zoë 王` round-trip exactly through both formats); `TestDeterministic` (same input,
    same bytes).
  - `exports_test.go`:
    - `TestExportRecordJSONHasEveryTable`: `populate` → JSON; `tables` keys are exactly `ExportTables`' names; every one
      holds at least one row; none of `NotExported` appears; no row has `user_id`; every instant column is a string
      ending in "Z" that `time.RFC3339` parses; the weight row has `grams`, `centi_pounds` and `typed_unit`; the water
      intake has `amount`, `centi_floz` and `typed_unit`; `schema_version` is 1.
    - `TestExportRecordCSVMatchesJSON`: the ZIP of the same person holds one CSV per exported table whose header equals
      the JSON rows' keys and whose row counts equal the JSON's.
    - `TestExportCoversEveryRecordTable`: `ExportTables` and `NotExported` are disjoint and together equal
      `store.RecordTables`; in each exported table every column named `at`, ending `_at` or `late_until` is in
      `Instants` and every `Instants` name is a column.
    - `TestExportAfterErasure`: after `EraseMyRecord`, every table of the JSON is `[]`.
    - `TestExportHoldsOnlyTheCallersRows` (Review Focus): ana and ben each `populate`d with a note "ben's words" on ben's
      dose; ana's JSON and ZIP contain none of ben's row ids (read from his own export) and not "ben's words".
    - `TestOneExportAtATime` (Review Focus): `WithExportHook` blocks ana's first JSON export on a channel; her CSV export
      meanwhile → `resource_exhausted` with message `export_running`; ben's export meanwhile succeeds; released, the
      first returns a valid document and a new one succeeds; in an env with `WithExportMaxBytes(64)` two calls in a row
      each answer `failed_precondition` `export_too_large`, never `export_running`.
    - `TestExportLogsCarryNoValue`: after a made, a refused and a too-large export, `e.log` holds "export" lines with
      `kind` and `outcome` and none of the display name, a note, "Brain fog" or "Ozempic".
    - `recordCalls` gains `ExportRecord` (JSON).
- [ ] **Step 2: run them** — `go test ./api/internal/recordfile/... ./api/internal/service/...`; expected FAIL.
- [ ] **Step 3: add the contract** and run `go tool tenantkit gen`.
- [ ] **Step 4: implement** the constants, `store/export.go`, `recordfile`, the guard and `ExportRecord` (begin the
  guard, run the hook, `ReadRecord` with `MaxExportRows`, encode into a `limitWriter` of `MaxExportBytes`, release on
  every return; `ErrTooManyRows` and `errExportTooLarge` → `export_too_large`).
- [ ] **Step 5: run** Task 1's Step 5 commands; all pass. Commit "The record export and one export at a time" with
  `gen/` and `ui/src/lib/gen/`.

### Task 4: The PDF writer and its fonts

**Files:**
- Create: `api/internal/pdf/doc.go`, `chart.go`, `doc_test.go`, `chart_test.go`; `api/internal/pdf/fonts/fonts.go`,
  `coverage.go`, `fonts_test.go`, `NotoSans-Regular.ttf`, `NotoSans-Bold.ttf`, `LICENSE`, `NOTICE` (copied from HBT,
  open question 1); `api/internal/pdf/pdftest/text.go` (imported by tests only); `api/internal/words/words.go`,
  `words_test.go`
- Modify: `go.mod`, `go.sum`

**Interfaces — Consumes:** nothing from earlier tasks.

**Interfaces — Produces:**
- `fonts` (ported from HBT `api/internal/export/fonts` at `eed1177`; the font files byte for byte, their SHA-256 equal to
  the NOTICE's): `Regular() []byte`, `Bold() []byte`, `Load() error`, `Covers(r rune) bool`, `Encode(s string) (string,
  bool)` (each rune both fonts do not print, a control character and each invalid byte → `?`).
- `pdf`: A4 portrait, millimetres, everything inside the top 279.4 mm so it prints on US Letter, uncompressed streams
  (`SetCompression(false)`), catalogue sorted, creation and modification dates the given instant, every string drawn
  with `Text` through `fonts.Encode`:
  - `New(made time.Time, title, footer string) *Doc` — title is the document metadata; each page's footer is `footer +
    " · Page {n} of {N}"`.
  - `(*Doc) Header(lines ...string)` (first bold and larger), `Heading(text string)` (kept with one body line),
    `Paragraph(text string)` (wrapped), `Table(cols []Col, rows [][]string)` (cells wrapped, the header row repeated on
    each new page), `Chart(c Chart)`; `(*Doc) Bytes(max int) ([]byte, error)` — `ErrTooLarge` past `max`; a failure in
    any call is kept and returned here.
  - `type Col struct{ Title string; Width float64 }`; `type Chart struct{ Title, YLabel string; XMin, XMax, YMin, YMax
    float64; XTicks, YTicks []Tick; Series []Series; Marks []Mark }`; `type Tick struct{ At float64; Label string }`;
    `type Series struct{ Label string; Slot int; Dashed bool; Points []Point }` (`Slot` 0–7 a series colour, −1 the
    neutral; series sharing a label are one legend entry); `type Point struct{ X, Y float64 }`; `type Mark struct{ X
    float64; Label string }` (a short tick on the time axis, with its label when not empty). Colours are RGB constants in
    `chart.go`; every series is named in the legend, so colour is never the only signal.
- `pdftest.PageTexts(t testing.TB, pdf []byte) [][]string` — each page's `BT x y Td (…) Tj ET` strings decoded from
  UTF-16BE, in drawing order (HBT's `exporttest` reader, ported).
- `words` (the UI's words, copied verbatim; the PDF's only source of them): `Effect(id string) string` (`sideEffects.ts`'s
  labels), `Site(name string) string` (`dose.ts`'s `SITES`), `Severity(name string) string`, `Route(route string)
  string` ("injection", "pill"), `Amount(minor int64, unit string) string` (`formatAmount`), `Mass(m units.Mass, unit
  string, exact bool) string` and `Change(m units.Mass, unit string) string` (`formatMass`, `formatChange`), `Water(v
  units.Volume, unit string) string` (`formatWater`), `Level(minor float64, unit string) string` (`formatLevel`),
  `Date(d schedule.Date) string` ("3 Sep 2026").

- [ ] **Step 1: add the dependency** — `go get codeberg.org/go-pdf/fpdf@v0.12.0`, then `go mod tidy`; `git diff go.mod
  go.sum` shows only the require line `codeberg.org/go-pdf/fpdf v0.12.0` and the two sums of open question 1; anything
  else, stop and report.
- [ ] **Step 2: write the failing tests.**
  - `fonts_test.go`: `TestFontFilesAreHBTs` (SHA-256 of the two files as the NOTICE); `TestEncode` ("Zoë Ольга Ελένη"
    unchanged; "王" and "😀" → "?" with `substituted`; "a\x00b" and an invalid byte → "a?b", "?").
  - `doc_test.go`: `TestTextsInOrder` (header, heading, a paragraph, a two-row table and the footer read back in order
    through `pdftest.PageTexts`); `TestTableRepeatsItsHeaderOnNewPages` (300 rows → more than one page, each page
    starting with the header row, every row once); `TestFooterOnEveryPage` ("… · Page 2 of 3"); `TestPdfStructure`
    (starts `%PDF-1.`, ends `%%EOF`; `startxref` points at `xref`; each in-use xref offset starts `<n> 0 obj`; `/Count`
    equals the pages read); `TestDeterministic` (same instant and calls, same bytes; another instant changes only the
    dates); `TestBytesCap` (`Bytes(1000)` on a long document → `ErrTooLarge`); `TestPdfPrintsAnyText` (Review Focus: a
    header "Zoë 王 😀", a table cell "Тошнота" and a paragraph with "\x07" → a PDF whose texts read "Zoë ? ?",
    "Тошнота" and "?" in place of the control character).
  - `chart_test.go`: `TestChartLabels` (title, the Y label, every tick label, each legend label once though two series
    share it, each mark's label); `TestChartClipsToItsRange` (a point outside X or Y draws no text outside the plot and
    does not fail).
  - `words_test.go`: `TestWordsMatchTheUI` — "0.25 mg" (250, mg), "2.5 mg", "100 mcg"; "80.37 kg", "176.4 lb", "12 st
    8.37 lb"; changes "−1.2 kg", "+0.4 kg", "0 kg"; "250 ml", "8.45 fl oz"; "1.42 mg"; "Heartburn or reflux",
    "Injection-site reaction", "Back of left upper arm", "Moderate", "pill"; "3 Sep 2026".
- [ ] **Step 3: run them** — `go test ./api/internal/pdf/... ./api/internal/words/...`; expected FAIL.
- [ ] **Step 4: implement** the packages; copy the four font files from `/home/user/happybabytracker/api/internal/export/fonts/`
  (read only) and check their sums.
- [ ] **Step 5: run** Task 1's Step 5 commands; all pass; `go.mod` and `go.sum` as Step 1. Commit "The PDF writer and its
  fonts".

### Task 5: The clinician PDF

**Files:**
- Create: `api/internal/service/clinician.go`, `api/internal/service/clinician_test.go`
- Modify: `proto/glpbuddy/v1/glpbuddy.proto`, `api/internal/constants/constants.go`, `api/internal/service/exports.go`,
  `api/internal/service/service_test.go` (`recordCalls`), `gen/`, `ui/src/lib/gen/`

**Interfaces — Consumes:** Task 1's `insights.Weekly`; Task 3's `beginExport`, `limitWriter`, `exportDone`, hook and cap
options; Task 4's `pdf`, `words`, `pdftest`; `s.levelCurves`, `s.levelSeries`, `s.chartMedication`, `weight.Series`,
`store.ListDoses`, `store.SideEffectsBetween`, `store.CountSideEffects`, `store.GetSchedule`, `store.ListMedications`.

**Interfaces — Produces:**
- Contract, after `ExportRecord`, `record:read`, comment "Makes the clinician PDF of a range of the caller's record;
  made now, never stored; resource_exhausted export_running while another export of the caller's is being made.":
  `enum PdfSection { PDF_SECTION_UNSPECIFIED = 0; _MEDICATIONS = 1; _DOSES = 2; _WEIGHT = 3; _SIDE_EFFECTS = 4; _INTAKE
  = 5; _LEVEL = 6; }`; `ExportPdfRequest { string from_date = 1; string to_date = 2; repeated PdfSection sections = 3;
  bool include_notes = 4; }` — each date required, pattern `^[0-9]{4}-[0-9]{2}-[0-9]{2}$` and the `date.range` rule;
  `sections` `min_items 1, max_items 6, unique`, items `defined_only, not_in [0]`; `ExportPdfResponse { bytes pdf = 1; }`.
- Refusals: a date that does not parse, `from` after `to`, more than `MaxPdfRangeDays` days → `invalid("export_range")`;
  no profile → `failed_precondition` `no_profile`; another export → `export_running`; a section past
  `MaxPdfRowsPerSection` rows or a file past `MaxExportBytes` → `export_too_large`.
- `(*Service) clinicianPdf(ctx context.Context, from, to schedule.Date, sections []apiv1.PdfSection, notes bool)
  (*pdf.Doc, error)` — the header (display name, range, "Made {today}"), then the sections asked in the page's order
  whatever the request's order, each "Nothing recorded" when empty, with open questions 11 and 12's content; notes in a
  "Note" column only when `notes`. One method per section: `pdfMedications`, `pdfDoses`, `pdfWeight`, `pdfSideEffects`,
  `pdfIntake`, `pdfLevel`, each `(ctx context.Context, d *pdf.Doc, r pdfRange, notes bool) error` with `type pdfRange
  struct{ loc *time.Location; from, to schedule.Date; start, end time.Time }`.

- [ ] **Step 1: write the failing tests** in `clinician_test.go` (`weightEnv` at `2026-11-02T10:00:00Z`, display name
  "Sam Lee"; helper `pdfOf(t, e, tk, req) [][]string` via `pdftest.PageTexts`, failing on an error):
  - `TestPdfSections`: a populated range (Ozempic on a weekly schedule with two amounts and sites, notes "felt fine" on
    a dose, weights, a side effect with note, intakes, targets) 2026-08-04 to 2026-11-02, all sections → the first
    texts are "Sam Lee", "4 Aug 2026 to 2 Nov 2026", "Made 2 Nov 2026"; the six headings in the page's order; the
    medication line with "Every 7 days at 09:00" and the plan sentence; each dose's "Date", "Time", "Ozempic",
    "0.25 mg", "Left thigh"; the weight chart's legend amounts and the table's values in kg; "Nausea", "Moderate", "2
    days after a dose of Ozempic" and "By effect: Nausea 1"; "Week of …" rows; the 8.4 sentence and "Catalogue version
    1"; "Peak … on …"; every page's last text "Recorded by the person named above in glpbuddy. Not a medical record. ·
    Page n of N"; no text holds "felt fine".
  - `TestPdfNotesOnlyWhenAsked`: the same with `include_notes` → "felt fine" and the side effect's note appear, under a
    "Note" column.
  - `TestPdfOnlyTheSectionsAsked`: `[LEVEL, DOSES]` → the headings "Dose history" then "Estimated level" only.
  - `TestPdfEmptyRange`: a member with a profile and nothing recorded → six headings each followed by "Nothing recorded".
  - `TestPdfRangeRules`: 2027-03-01 to 2028-02-29 (366 days, across 29 February) accepted; 367 days, from after to and
    "2026-02-30" → `export_range`; a missing date and an empty `sections` → `invalid_argument`; no profile →
    `no_profile`.
  - `TestPdfCustomLevelSentence`: a custom medication with both values dosed in range → the custom 8.4 sentence too.
  - `TestPdfTooManyRows`: 3001 side effects in range → `export_too_large`; 3000 → a PDF.
  - `TestPdfSharesTheExportGuard` (Review Focus): the hook holds an `ExportRecord`; `ExportPdf` → `export_running`;
    released → a PDF.
  - `TestPdfHoldsOnlyTheCallersRecord` (Review Focus): ana and ben populated, ben's display name "Ben Other" and dose
    note "ben's words" → ana's PDF with notes holds neither.
  - `TestPdfLogsCarryNoValue`: after made and refused PDFs, `e.log` holds no display name, note, effect name, medication
    name or range date.
  - `recordCalls` gains `ExportPdf` (today, `[DOSES]`).
- [ ] **Step 2: run them** — `go test ./api/internal/service/...`; expected FAIL (no `ExportPdf`).
- [ ] **Step 3: add the contract** and run `go tool tenantkit gen`.
- [ ] **Step 4: implement** `MaxPdfRangeDays`, `MaxPdfRowsPerSection`, `ExportPdf` and `clinician.go`: the level from
  `levelCurves` and `levelSeries(from start to min(end, now), constants.MaxLevelSamples)` with recorded samples only;
  the weight chart from `weight.Series` and `chartMedication("")`, segments coloured by the rank of the dose in effect
  and a mark at each change ("0.5 mg from 1 Oct 2026"); intake from `ListIntakes` through `insights.Weekly`; the
  document's `Bytes(constants.MaxExportBytes)`; the guard and log line as Task 3.
- [ ] **Step 5: run** Task 1's Step 5 commands; all pass. Commit "The clinician PDF" with `gen/` and `ui/src/lib/gen/`.

### Task 6: The Export page and its downloads

**Files:**
- Create: `ui/src/lib/exports.ts`, `ui/src/lib/server/exports.ts`, `ui/src/routes/(app)/export/+page.server.ts`,
  `+page.svelte`, `ui/src/routes/(app)/export/pdf/+server.ts`, `ui/src/routes/(app)/export/data/+server.ts`,
  `ui/e2e/export.spec.ts`
- Modify: `ui/src/lib/nav.ts`, `ui/src/lib/glp.ts`, `ui/src/lib/server/constants.ts`,
  `ui/src/routes/(app)/profile/+page.svelte`, `ui/e2e/pages.a11y.spec.ts`

**Interfaces — Consumes:** Tasks 3 and 5's methods; `glp`, `codeOf`, `noStore`, `profileOrRedirect`, `localFields`;
`refusalOf` from `@hom3lab/tenant-kit-server`.

**Interfaces — Produces:**
- `ui/src/lib/exports.ts` (client-safe): `PDF_SECTIONS: readonly { value: 'medications' | 'doses' | 'weight' |
  'side_effects' | 'intake' | 'level'; label: string; section: PdfSection }[]` (the page's labels and order);
  `PDF_REFUSALS` and `DATA_REFUSALS`: `Record<reason, sentence>` with reasons `dates`, `order`, `too_long`,
  `no_sections`, `running`, `too_large`, `failed` (open question 12's sentences; `running` the page spec's).
- `ui/src/lib/server/exports.ts`: `type PdfValues = { from: string; to: string; sections: string[]; notes: boolean }`;
  `pdfDefaults(today: string): PdfValues` (`PDF_DEFAULT_DAYS` ending today, every section, no notes);
  `readPdfQuery(q: URLSearchParams, today: string): { values: PdfValues; reason: string | null }` (`dates`, `order`,
  `too_long` past `MAX_PDF_RANGE_DAYS` counting both ends, `no_sections`); `backTo(values: PdfValues | null, format:
  string, key: 'pdf' | 'data', reason: string): string` (the `/export?…` URL keeping the values);
  `attachment(bytes: Uint8Array, type: string, filename: string): Response` (the Global Constraints' headers);
  `reasonOf(err: unknown): string` (`resource_exhausted` → `running`, `failed_precondition` named `export_too_large` →
  `too_large`, `invalid_argument` named `export_range` → `too_long`, anything else `failed`; `unauthenticated` and
  `permission_denied` rethrown through `toHttpError`).
- `GET /export/pdf?from=&to=&sections=doses&sections=weight&notes=1` (`+server.ts`, one `sections` per ticked box): `profileOrRedirect`; a refused query → 303 to
  `backTo(…, 'pdf', reason)`; else `exportPdf({…}, { timeoutMs: EXPORT_TIMEOUT_MS })` → `attachment(pdf,
  'application/pdf', 'glpbuddy-<from>-<to>.pdf')`, a refusal → 303 back with its reason.
- `GET /export/data?format=json|csv` (`+server.ts`): likewise with `exportRecord`, `application/json` and
  `glpbuddy-record-<today>.json`, or `application/zip` and `.zip`; an unknown format → 303 back with `failed`.
- Page `/export` (`noStore`, `profileOrRedirect`; `?pdf=` or `?data=` shows that block's sentence in an `Alert`, or a
  field's under it, and restores the kept values): `PageHeader` "Export"; a card "A PDF for your care team": a GET form
  to `/export/pdf` with `data-sveltekit-reload` (the browser downloads; SvelteKit never routes it), "From" / "To" date
  inputs with "(at most 366 days)", "Include" checkboxes named `sections` in the page's order, "Include my notes" (`notes=1`), [Download PDF] (primary); a card
  "All your data": "Everything you recorded, as files you can keep.", a `RadioGroup` `format` ("JSON, one file"
  checked, "CSV, one file per table in a ZIP"), [Download my data] (outline), "This is your own copy. glpbuddy cannot
  load it back in."
- `glp.ts`: `MAX_PDF_RANGE_DAYS = 366`; `constants.ts`: `EXPORT_TIMEOUT_MS`, `PDF_DEFAULT_DAYS`; `nav.ts`: `{ href:
  '/export', label: 'Export' }` after Sites; Profile's "Your data" gains [Export] (`href="/export"`, outline) before
  Erase.

- [ ] **Step 1: write the failing end-to-end tests** in `ui/e2e/export.spec.ts` (helpers `freshMember`, `addMedication`,
  a local `doseOn`):
  - `the page and its defaults`: "Export", both cards, From 89 days before today and To today, every section ticked,
    "Include my notes" not, "JSON, one file" checked, the two fixed sentences.
  - `Download PDF`: after a dose, [Download PDF] → a download named `glpbuddy-<from>-<to>.pdf` whose bytes start
    `%PDF-`; `page.request.get` of the same URL answers `application/pdf`, `attachment; filename=…`, `no-store`.
  - `Download my data as JSON and as CSV`: JSON → `glpbuddy-record-<today>.json` parsing to `schema_version` 1 with
    `doses` holding one row; CSV → `.zip` starting `PK\x03\x04` and naming `doses.csv`; both `no-store`.
  - `refusals keep the values`: To before From → "Choose an end on or after the start." and the dates kept; 367 days →
    "Choose a range of at most 366 days."; no section ticked → "Choose at least one section."; `/export?pdf=running` →
    "Another export is being made. Try again in a moment."
  - `Profile links here`: Profile's [Export] opens `/export`; the navigation lists Export after Sites.
  - without JavaScript: `downloads work as plain forms`: [Download PDF] and [Download my data] each download.
  - `pages.a11y.spec.ts` gains `/export` with and without a refusal.
- [ ] **Step 2: run them** — `cd ui && pnpm test:e2e --grep -i export`; expected FAIL (no `/export`).
- [ ] **Step 3: implement** the files above.
- [ ] **Step 4: run** `pnpm check` and `pnpm test:e2e`; expected PASS, axe clean in both themes at 390, 980 and 1280
  px, the 390 px floor kept, the no-JS project included.
- [ ] **Step 5: commit** "The Export page and its downloads".

### Task 7: Verify

- [ ] On the branch: `. /opt/tkcodegen/env.sh`, `export GOPATH=/tmp/claude-0/s/371016738060/scratchpad/kit-dl/gopath
  PW_CHROMIUM=/opt/pw-browsers/chromium`; `gofmt -l api` (empty), `go vet ./...`, staticcheck as above,
  `go test -race -count=1 ./...`, `go tool tenantkit gen` (no diff), `go tool tenantkit check`,
  `scripts/platform-manifest-test.sh`, `cd ui && pnpm check && pnpm test:e2e`. `git diff main -- go.mod go.sum` shows only
  `codeberg.org/go-pdf/fpdf v0.12.0` and its two sums; `ui/package.json` unchanged. No push, pull request or merge (the
  coordinator's). The pull request records the new dependency (fpdf v0.12.0, HBT's pin, newest on the proxy) and the
  OFL fonts copied from HBT, and its **Deviations from the design** section lists the open questions above with the
  defaults taken, until the owner answers them. Release note: image content changed in `api/` and `ui/` sources (and the
  generated code), a new Go dependency and two embedded font files in the API image; no Dockerfile change;
  `platform-tenant.yml` unchanged (no port, secret, route or setting); the platform still needs its pins bumped and a
  deploy.
