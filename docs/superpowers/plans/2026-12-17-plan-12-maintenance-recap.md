# Plan 12: Maintenance mode and the recap — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A person can turn maintenance mode on or off in Profile, with a band stored on the profile; while it is on
the weight chart draws the band, the weight page and Home say where the latest weight stands against it and the
weight page's change per week counts from the maintenance date; the weight page offers maintenance once, when the
trend first reaches the goal; a Recap page states the treatment's facts in a fixed order and downloads them as a
one-page PDF.

**Architecture:** Migration `0010_maintenance.sql` adds the maintenance date, the band (centre and half-width, each
stored both ways with its typed unit) and the offer's dismissal to `profiles`. They travel on the existing
`ProfileSettings`/`Profile`, so `UpdateProfile` stays the one profile write and every save re-sends them. A pure
package `api/internal/maintenance` holds the band arithmetic and the "trend reached the goal" rule; a pure package
`api/internal/recap` the recap's small arithmetic. `GetWeightSeries` and `GetHome` gain additive band fields;
`GetRecap` derives the recap on read; `ExportRecapPdf` draws it with plan 10's `pdf` writer under plan 10's
one-export-at-a-time guard. The UI adds the profile's Maintenance group and two sheets, the band on the weight chart,
the offer card, Home's maintenance line, `/recap` and `GET /recap/pdf`.

**Tech Stack:** as plan 1 (tenantkit v1.4.1, Go 1.27.4, SvelteKit with the Node adapter, SQLite), and plan 10's
`codeberg.org/go-pdf/fpdf v0.12.0` through `api/internal/pdf`. No new Go module and no new npm package.

**Spec:** `docs/superpowers/specs/2026-12-09-glpbuddy-design.md` — G8, G18; 6.1 (dates stored as dates, derived on
read); 6.2 (both columns, typed unit, charts read metric); 6.3 (`profiles`: "maintenance (on since, band, offer
dismissed at; 9.4)"; the starting weight); 6.4 (`UpdateProfile` replaces the settings; `GetRecap`, `ExportRecapPdf`;
`resource_exhausted` for a second export; codes mapped to the page's own words); 6.5 (the recap computed on read);
7.4 row 4; 9.1 (the start, the trend, the goal); 9.2; 9.4 (all); 12.2 (one export at a time, made when downloaded,
never stored); 12.3 (all); 13.4 (logs, URL parameters); 14 (the access matrix, admin sees nothing, erasure, end to
end); 17 (navigation, server-rendered charts, "Chart data"); 18 (downloads: attachment, `no-store`; no share link);
19 item 10 (maintenance mode is the designer's reading); 21 (`GetRecap` and the documents are not tools). Page specs
`docs/plans/ui/pages/recap.md`, and the maintenance parts of `weight.md`, `profile.md`, `home.md`.

**What this plan stands on:** plans 1 and 3–11 as on branch `claude/plan-11-mcp` (`e9ba26a`), which this branch
stacks on. The names quoted below (`caller`, `invalid`, `notFound`, `instant`, `timeUnix`, `before`, `massMsg`,
`massFrom`, `typedWeightUnit`, `profileFrom`, `profileMsg`, `targetsMsg`, `effectRefMsg`, `compareEffects`,
`medicationName`, `siteOrder`, `s.start`, `s.weightSeries`, `s.homeWeight`, `s.beginExport`, `s.exportDone`,
`s.exportHook`, `pdfFooter`, `flat`, `rpc.Refuse`; `store.Profile`, `store.GetProfile`, `CreateProfile`,
`UpdateProfile`, `LatestWeight`, `EarliestWeight`, `LastWeightBefore`, `WeightsBetween`, `DoseAmounts`,
`ListMedications`, `SiteUses`, `DisabledSites`, `CountSideEffects`, `ZoneOf`, `ExportTables`; `weight.Series`,
`weight.Changes`, `weight.Midnight`; `units.Mass`, `FromGrams`, `FromCentiPounds`; `schedule.Date`, `DateOf`;
`words.Mass`, `Change`, `Amount`, `Date`, `Effect`; `pdf.New`, `Header`, `Heading`, `Paragraph`, `Bytes`,
`ErrTooLarge`; `pdftest.PageTexts`; tests' `newEnv`, `scheduleEnv`, `weightEnv`, `clock`, `settings`, `grams`,
`centiPounds`, `weighed`, `logWeight`, `series`, `mass`, `addMed`, `catalogMed`, `customMed`, `logDose`, `doseAt`,
`logEffects`, `effectAt`, `putTypes`, `ownAt`, `populate`, `recordCalls`, `pdfOf`, `TestExportCoversEveryRecordTable`,
`TestToolDescriptions`; the UI's `glp`, `codeOf`, `noStore`, `profileOrRedirect`, `profileOf`, `profileView`,
`readProfileForm`, `refused`, `ProfileView`, `massView`, `keptMass`, `readKept`, `readMass`, `pairOf`, `hundredths`,
`formatMass`, `formatChange`, `plotValue`, `weightUnitName`, `formatAmount`, `effectLabel`, `formatDate`,
`localFields`, `attachment`, `reasonOf`, `refusalFor`, `inSheet`, `savedInSheet`, `RecordSheet`, `MassFields`,
`KeptFields`, `WeightChart`, `EXPORT_TIMEOUT_MS`; e2e `freshMember`, `welcome`, `addMedication`, `hydrated`) are as of
that commit. If one differs when a task starts, stop and report rather than adapt.

## Open questions for the owner

The design and the page specs are silent or disagree on the items below (AGENTS rule 13). The plan follows each
**recommended default** so execution can proceed; a "no" changes only the named task.

1. **How maintenance is written.** Spec 6.4's Profile group has `GetProfile`, `CreateProfile`, `UpdateProfile` only,
   and `UpdateProfile` replaces every setting. Options: (a) the band and the dismissal ride on `ProfileSettings`;
   every write of the profile (the profile form, the maintenance sheets, the offer's "Not now") reads the profile
   fresh with `GetProfile` and re-sends what it does not edit, exactly as typed; (b) new methods `PutMaintenance` and
   `DismissMaintenanceOffer`, outside the spec's list. **Recommended (a):** no method beyond the spec's list. The
   profile form has no maintenance field, so its re-send comes from the fresh read, not from hidden fields drawn at
   page load (a second tab could otherwise turn maintenance off); the height, goal and targets keep plan 5's and 8's
   kept fields. (Tasks 1, 3.)
2. **The maintenance date.** **Recommended:** the person's local day (the zone being saved) on which an update
   turns maintenance on; kept by every later update that leaves it on, whatever the band; cleared when it is turned
   off, so turning it on again starts a new date. Not a form field ("Turning it on stores the date", 9.4). The
   dismissal is kept likewise: the first instant it was dismissed, until an update sends it false. (Task 1.)
3. **The band.** **Recommended:** centre 20 to 500 kg (the goal's bounds); half-width 0.1 to 20 kg, `grams`
   100..20000 or `centi_pounds` 22..4409; defaults on the sheet: centre the goal weight as typed (blank without a
   goal, and then required), half-width 2 kg for a `kg` profile and 5 lb for `lb` and `st_lb` (typed in pounds:
   stones are a display of pounds); low and high computed on read column by column (centre − half, centre + half),
   so a band typed in pounds reads exactly in pounds; both edges count as inside, compared in the centre's typed unit
   (hundredths of a pound or grams); where a weight stands reads the latest weight, as the distance to the goal does
   (plan 5). (Tasks 1, 2.)
4. **When the offer shows** ("when the trend first reaches the goal weight"). **Recommended:** on read, the weight
   page shows the card when a goal is set, maintenance is off, the offer was never dismissed, and on some day from the
   start (9.1) to today the 7-day trend is on the goal's side of the starting weight: at or below the goal when the
   starting weight is above it, at or above when it is below, any day when they are equal. Once reached it stays
   offered, even if the trend moves back, until dismissed or maintenance is turned on. A dismissal is permanent; a new
   goal does not offer it again; Profile can always turn it on. (Task 3.)
5. **Change per week in maintenance** (9.4: "computed since the maintenance date"; `weight.md`: "In this range
   {change} · {average change} per week"). **Recommended:** a new field holds the change per week from the trend of
   the first day with a weight on or after the maintenance date to the latest day with a weight (unset with fewer
   than two); `change_per_week` keeps its meaning for MCP clients. In maintenance the line reads "In this range
   {change} · {per week} per week since {maintenance date}", or "{change}" alone without the new field. (Task 2.)
6. **Reading the recap** (12.3). **Recommended:** computed on read, all time. Too little to recap = no dose (a
   recap is of a treatment), so the start is always the first dose's local day; weeks are whole weeks
   (`floor(days / 7)`). Weight (raw entries, as Home): starting weight as 6.3, current the latest, lowest the least
   grams at or after the starting weight's instant (ties the earliest), change current − starting column by column.
   Medications: every medication with a dose, archived included, in first-dose order; first dose local date, number
   of doses, "now" the amount of its last dose, or "archived" for an archived one. Dose steps: per medication, the
   amounts of its doses in time order with consecutive repeats merged, so an amount that recurs is a new step (as
   9.3's periods). Sites: only when the person has an injection medication (archived included); used = distinct sites
   of any dose; "your sites" = the enabled sites plus any used site since disabled, so used ≤ total. Side effects: the
   five with the most entries, ties as `compareEffects`. Maintenance: whole weeks since the date; the share is the
   local days from the date to today that have a weight whose last entry is inside the current band, over the days
   that have a weight, rounded half away from zero; a day without a weight counts neither way. (Task 4.)
7. **One page** (12.3: "a one-page PDF"). **Recommended:** at most `MaxRecapMedications = 3` medications (beyond
   that, those whose last dose is most recent, in first-dose order, and "and {n} more") and `MaxRecapSteps = 12`
   steps per medication (the last twelve, after "… →"); a test pins one page at those caps with 60-character names
   and the widest valid amounts. The PDF alone shortens a person-typed name with "…" where its line would wrap (the
   page shows it whole), and every PDF text is composed (NFC) with the characters the fonts give no width dropped, so
   no name breaks a line; with those, 3 is what guarantees one page for any valid record (measured in Task 4).
   (Tasks 4, 5.)
8. **Where the recap is reached.** Spec 17's navigation lists no Recap entry. **Recommended:** a non-primary entry
   "Recap" after "Export". `/recap?pdf=<reason>` carries a refused download back (plan 10's pattern); no other
   parameter. (Task 5.)
9. **Words the specs lack.** **Recommended, exactly:** Profile — the Maintenance group's heading "Maintenance"; sheet
   titles "Turn on maintenance", "Edit maintenance", "Turn off maintenance"; fields "Centre" and "Half-width" through
   `MassFields` ("Centre (kg)", "Half-width (lb)"), the half-width's hint "The band runs this far above and below the
   centre."; buttons [Turn on], [Save], [Turn off]; the off sheet's sentence "The weight chart will show the distance
   to your goal again. The band is not kept."; refusals "Enter a centre from 20 to 500 kg" (plan 5's rule words per
   unit) and "Enter a half-width from 0.1 to 20 kg" / "from 0.22 to 44.09 lb"; toasts "Maintenance on", "Maintenance
   saved", "Maintenance off". Weight — the row's label "Maintenance" in place of "Goal"; the chart's band label "Band
   {low} to {high}". Home — lower case after " · ": "{latest} · inside the band {low} to {high}", "{latest} · above
   the band by {n}", "{latest} · below the band by {n}", with no date and no change line (as `home.md`'s
   alternative). The offer — [Set up maintenance] outline, [Not now] ghost ([Add weight] stays the one primary).
   Recap — "1 week", "1 dose" in the singular; "· archived"; "and {n} more"; with two or more medications each steps
   line starts "{name}: "; "None logged" with no side effect; "No weight yet" with no weight; the maintenance line
   "{n} weeks" alone with no weighed day; refusals "Another export is being made. Try again in a moment." (plan 10's)
   and "Couldn't make the PDF. Try again in a moment."; file `glpbuddy-recap-<today>.pdf`. The PDF — title metadata
   "glpbuddy recap"; header "{display name}", "Recap", "Made {date}"; then "Since {date} · {n} weeks" and each fact
   as a heading (the page's labels) over its lines in the page's words; plan 10's footer. (Tasks 1–5.)
10. **What maintenance leaves alone.** **Recommended:** the clinician PDF, Insights, the level and the MCP tool list
    are unchanged; `GetRecap` and `ExportRecapPdf` are not tools (spec 21); the `get_home` and `get_weight_series`
    descriptions gain the band, since spec 21 says a description says what the tool returns. (Tasks 2, 3.)

## Global Constraints

- Everything in plans 1 and 3–11's Global Constraints. The contract is additive (new messages, enum, fields, two
  methods, comments and two tool descriptions); migrations 0001–0009 are not edited; one migration is added,
  `0010_maintenance.sql`. No kit-owned file is edited (`go tool tenantkit check`).
- **Maintenance is never automatic** (9.4): only an `UpdateProfile` or `CreateProfile` the person sends turns it on or
  off; nothing derived turns it on. It changes nothing about medications, schedules or reminders: no file under
  `api/internal/reminders/`, `store/schedules.go` or `service/schedules.go` changes.
- **Every profile write re-sends what it does not edit** (open question 1): the band, the date (kept by the API) and
  the dismissal survive a save of the profile form; height, goal and targets survive the maintenance sheets and
  "Not now", each as typed.
- **Derived on read, never stored** (AGENTS rule 9): low, high, where the latest weight stands, the maintenance per
  week, the offer, and every recap fact. Stored: the date, the band as typed, the dismissal instant.
- **Constants** (`api/internal/constants/constants.go`): `MaxRecapMedications = 3`, `MaxRecapSteps = 12`,
  `RecapTopEffects = 5`. UI (`ui/src/lib/server/constants.ts`): `BAND_HALF_DEFAULT = { kg: '2', lb: '5' }`;
  `ui/src/lib/glp.ts` mirrors `MIN_BAND_HALF_GRAMS = 100`, `MAX_BAND_HALF_GRAMS = 20_000`,
  `MIN_BAND_HALF_CENTI_POUNDS = 22`, `MAX_BAND_HALF_CENTI_POUNDS = 4409` (the contract's rules).
- **Access:** `GetRecap` and `ExportRecapPdf` `record:read`, no `mcp_tool` mark; `grep -c mcp_tool` on the contract
  stays 17. No request gains a field that names a person.
- **Refusal names** (`rpc.Refuse`): `no_profile` and `no_recap` (`failed_precondition`), `export_running`
  (`resource_exhausted`), `export_too_large` (`failed_precondition`).
- **No value in a log or an error** (AGENTS rule 4): the recap PDF logs plan 10's one "export" line with `kind`
  `recap`; no other new log line; no band, weight, date or name in a log or an error.
- **Downloads** (spec 18): `GET /recap/pdf` answers `application/pdf`, `Content-Disposition: attachment;
  filename="glpbuddy-recap-<today>.pdf"`, `Cache-Control: no-store`, `Content-Length` through plan 10's `attachment`;
  without a session it never answers the PDF. `/recap` and the maintenance sheets are `no-store`.
- **Nothing grades** (AGENTS rule 6, `recap.md`, `weight.md`): no praise, no "great", "on track", "behind",
  "journey", no comparison with anyone; the band is not green and a position is never coloured as good or bad; the
  band's colour is doubled by its label.
- **Words, unchanged** from the page specs: `profile.md` "Maintenance", "Off", "Turn on…", "On since {date}. Band
  {low} to {high}.", "Edit", "Turn off", and exactly "The weight chart will show a band instead of the distance to
  your goal. Nothing about your medications or reminders changes."; `weight.md` "Inside the band {low} to {high}",
  "Above the band by {n}", "Below the band by {n}", and exactly "Your trend has reached your goal weight. You can
  switch the chart to a maintenance band.", "Set up maintenance", "Not now"; `home.md` "inside the band {low} to
  {high}"; `recap.md` "Your recap", "Since {start date} · {n} weeks", "Weight", "Started at {n} · now {n} · lowest
  {n} · change {n}", "Medications", "{name}: first dose {date} · {n} doses · now {amount}", "Dose steps", "0.25 mg →
  0.5 mg → 1 mg", "Sites", "{n} of your {m} sites used", "Side effects", "Most logged: Nausea {n} · Fatigue {n}",
  "Maintenance", "{n} weeks · inside the band on {n}% of days", "Download as a one-page PDF", and exactly "Log a dose
  and a weight to see your recap." Words the page specs lack are open question 9's.

## Review Focus

- **Saving the profile for another reason** (a new time zone, a switch from kg to lb and back) keeps maintenance on
  with its date, and the band reads exactly as typed; the dismissal survives too. Tests `TestMaintenanceKeptOnEdit`
  in Task 1 and e2e `saving the profile keeps maintenance` in Task 1.
- **A weight exactly on the band's edge, typed in pounds** (band 150 ± 5 lb, weight 145 lb) reads inside, not "below
  the band by 0 lb", though its grams are rounded. Test `TestBandEdgeInTypedUnit` in Task 2.
- **A person gaining towards their goal** (starting 60 kg, goal 65 kg) is not offered maintenance on day one and is
  offered it once the trend reaches 65 kg. Test `TestOfferFollowsTheDirection` in Task 3.
- **A long record still prints on one page**: five medications (three shown) with 60-character names of wide glyphs,
  1095 doses each over 156 weeks at the widest amounts (twelve steps shown), five 40-character side-effect names and
  maintenance on give one page. Test `TestRecapPdfIsOnePage` in Task 4.
- **Turning maintenance on just after local midnight** in `Pacific/Auckland` (still the day before in UTC) stores
  the local date, and the recap's maintenance days are local days. Tests `TestMaintenanceSinceIsTheLocalDay` in
  Task 1 and `TestRecapMaintenanceDays` in Task 4.

---

### Task 1: Maintenance on the profile

**Files:**
- Create: `api/internal/store/migrations/0010_maintenance.sql`, `api/internal/maintenance/maintenance.go`,
  `maintenance_test.go`, `api/internal/service/maintenance_test.go`, `ui/src/lib/server/maintenance.ts`,
  `ui/src/routes/(app)/profile/maintenance/+page.server.ts`, `+page.svelte`,
  `ui/src/routes/(app)/profile/maintenance/off/+page.server.ts`, `+page.svelte`, `ui/e2e/maintenance.spec.ts`
- Modify: `proto/glpbuddy/v1/glpbuddy.proto`, `api/internal/store/profiles.go`, `api/internal/store/export.go`,
  `api/internal/service/profile.go`, `api/internal/service/service.go`, `api/internal/service/service_test.go`
  (`populate`), `ui/src/lib/server/glp.ts`, `ui/src/lib/weight.ts`, `ui/src/lib/glp.ts`,
  `ui/src/lib/server/constants.ts`, `ui/src/routes/(app)/profile/+page.server.ts`, `+page.svelte`,
  `ui/e2e/pages.a11y.spec.ts`, `gen/`, `ui/src/lib/gen/`

**Interfaces — Consumes:** `profileFrom`, `profileMsg`, `massFrom`, `typedWeightUnit`, `massMsg`; `store.GetProfile`,
`CreateProfile`, `UpdateProfile`; `units.FromGrams`, `FromCentiPounds`; `schedule.DateOf`; UI `readProfileForm`,
`profileView`, `readMass`, `pairOf`, `readKept`, `keptMass`, `MassFields`, `KeptFields`, `savedInSheet`, `inSheet`.

**Interfaces — Produces:**
- Migration: on `profiles`, `maintenance_since TEXT` (a `YYYY-MM-DD` GLOB check), `maintenance_centre_grams`,
  `maintenance_centre_centi_pounds`, `maintenance_half_grams`, `maintenance_half_centi_pounds` (INTEGER, each `> 0`),
  `maintenance_centre_typed`, `maintenance_half_typed` (TEXT `IN ('kg', 'lb')`, each check also requiring its two
  values and `maintenance_since` present exactly when it is, as `0004`'s `goal_typed`), `maintenance_offer_dismissed_at
  INTEGER`. All NULL while off and never dismissed.
- Contract:
  - `message BandWidthInput { oneof value { required; int64 grams = 1 [100..20000]; int64 centi_pounds = 2
    [22..4409]; } }`, comment "A band's half-width as typed: kilograms as grams, or pounds as hundredths; from 0.1 to
    20 kg."
  - `message MaintenanceInput { MassInput centre = 1 [required]; BandWidthInput half_width = 2 [required]; }`, comment
    "Maintenance mode as written (design spec 9.4): the band's centre and half-width, each as typed."
  - `message Maintenance { string since_date = 1; Mass centre = 2; WeightUnit centre_typed_unit = 3; Mass half_width
    = 4; WeightUnit half_width_typed_unit = 5; Mass low = 6; Mass high = 7; }`, comment "Maintenance mode as stored:
    the local day it was turned on, the band as typed, and its edges, computed now."
  - `ProfileSettings`: `MaintenanceInput maintenance = 9` ("Unset turns maintenance mode off; set keeps it on, or
    turns it on today in the caller's time zone."), `bool maintenance_offer_dismissed = 10` ("Whether the offer of
    maintenance mode was dismissed; true keeps the first dismissal."). `Profile`: `Maintenance maintenance = 11`
    ("Unset while maintenance mode is off."), `bool maintenance_offer_dismissed = 12`.
- `maintenance` (pure): `type Band struct{ Centre, Half units.Mass; Pounds bool }` (`Pounds`: the centre was typed in
  pounds); `(b Band) Low() units.Mass`, `(b Band) High() units.Mass` — column by column.
- Store: `store.Profile` gains `MaintenanceSince string`, `BandCentreGrams, BandCentreCentiPounds int64`,
  `BandCentreTyped string`, `BandHalfGrams, BandHalfCentiPounds int64`, `BandHalfTyped string`, `OfferDismissedAt
  int64` ("" or 0 for none). Read as stored. Written: `CreateProfile` as given; `UpdateProfile` sets
  `maintenance_since = CASE WHEN ? = '' THEN NULL ELSE coalesce(maintenance_since, ?) END` and
  `maintenance_offer_dismissed_at = CASE WHEN ? = 0 THEN NULL ELSE coalesce(maintenance_offer_dismissed_at, ?) END`,
  the band columns as given. `ExportTables`' `profiles` gains the instant `maintenance_offer_dismissed_at`.
- Service: `profileFrom(s *apiv1.ProfileSettings, now time.Time) (store.Profile, error)` — with `maintenance`,
  `MaintenanceSince` is `schedule.DateOf(now, <the settings' zone>)` and the band from `massFrom` and
  `bandWidthFrom(in *apiv1.BandWidthInput) (units.Mass, string)`; with `maintenance_offer_dismissed`,
  `OfferDismissedAt` is `now.Unix()`. `bandOf(p store.Profile) (maintenance.Band, bool)` (false while off);
  `maintenanceMsg(p store.Profile) *apiv1.Maintenance` (nil while off); `profileMsg` sets both new fields.
  `CreateProfile` and `UpdateProfile` answer the profile read back with `store.GetProfile`, so a kept date shows.
- UI:
  - `ui/src/lib/weight.ts`: `formatBand(low: MassView, high: MassView, unit: WeightUnitName): string` → "78 kg to 82
    kg" (exact values).
  - `ui/src/lib/server/glp.ts`: `ProfileView` gains `maintenance: { sinceDate: string; since: string; band: string;
    low: MassView; high: MassView } | null` (`since` as `formatDate` writes it); `type ProfileSettingsInit =
    MessageInitShape<typeof ProfileSettingsSchema>`; `settingsOf(p: Profile): ProfileSettingsInit` — every setting
    re-sent exactly as typed (height, goal and the water target by their typed unit's column, the band by its typed
    units, the dismissal); the profile form's action sends `{ ...form.settings, maintenance:
    settingsOf(fresh).maintenance, maintenanceOfferDismissed: fresh.maintenanceOfferDismissed }` with `fresh` from
    `getProfile` just before.
  - `ui/src/lib/server/maintenance.ts`: `type MaintenanceValues = { centre: PairFields; centreShown: WeightUnitName;
    centreKept: Kept | null; half: PairFields; halfShown: 'kg' | 'lb'; halfKept: Kept | null }`;
    `maintenanceValues(p: Profile, unit: WeightUnitName): MaintenanceValues` (the stored band, else open question 3's
    defaults); `readBandWidth(fields: PairFields, unit: 'kg' | 'lb', kept: Kept | null)` → `{ ok: true; input:
    MessageInitShape<typeof BandWidthInputSchema> } | { ok: false; error: string }`; `readMaintenanceForm(form:
    FormData)` → `{ values: MaintenanceValues; errors: Record<string, string>; input?: MessageInitShape<typeof
    MaintenanceInputSchema>; ok: boolean }` (fields named `centre…` and `half…`, each with its `_shown` unit and
    `KeptFields`, as the Body fields).
  - `/profile/maintenance` (sheet; `no-store`): title "Turn on maintenance" while off, "Edit maintenance" while on;
    `MassFields name="centre" label="Centre"`, a half-width field ("Half-width ({kg|lb})", its hint), the fixed
    sentence, [Turn on] or [Save]; action `default`: `getProfile` → `settingsOf` with the form's `maintenance` →
    `updateProfile` → 303 `/profile`; `savedInSheet('Maintenance on' | 'Maintenance saved')`.
    `/profile/maintenance/off` (sheet "Turn off maintenance"): the sentence and [Turn off]; action: `settingsOf` with
    `maintenance` unset → 303 `/profile`; toast "Maintenance off".
  - Profile page: the "Maintenance" group between Body and Daily targets, inside the form but with links only (so
    Enter in a field never turns anything off): "Off" and [Turn on…] (`/profile/maintenance`, `data-drawer`,
    `inSheet`), or "On since {date}. Band {low} to {high}." with [Edit] (`/profile/maintenance`) and [Turn off]
    (`/profile/maintenance/off`).

- [ ] **Step 1: write the failing tests.**
  - `maintenance_test.go` (pure): `TestBandEdges` — centre {80000, 17637} half {2000, 441} → Low {78000, 17196}, High
    {82000, 18078}; centre `FromCentiPounds(15000)` half `FromCentiPounds(500)` → Low centi 14500, High 15500.
  - `api/internal/service/maintenance_test.go` (`weightEnv` at `2026-11-02T10:00:00Z`, `Europe/Madrid`; helper
    `withBand(s *apiv1.ProfileSettings, centre *apiv1.MassInput, half *apiv1.BandWidthInput) *apiv1.ProfileSettings`):
    - `TestMaintenanceRoundTrip`: `UpdateProfile` with centre `grams(80000)`, half grams 2000 → `maintenance`
      `since_date` "2026-11-02", centre and half both columns, typed `KG`, low {78000, 17196}, high {82000, 18078};
      centre `centiPounds(15000)`, half `centi_pounds` 500 → typed `LB`, low centi 14500, high 15500; an update
      without `maintenance` → unset, and the five band columns and the date NULL in the row; clock to 2026-11-05 and on
      again → "2026-11-05". `CreateProfile` with a band → on since today.
    - `TestMaintenanceKeptOnEdit` (Review Focus): at 2026-11-02 an update turns maintenance on with
      `maintenance_offer_dismissed` true; clock to 2026-11-09; an update with a new half-width, zone `Europe/Lisbon`
      and `maintenance_offer_dismissed` true → `since_date` still "2026-11-02" and `maintenance_offer_dismissed_at` in
      the row still the 2 Nov instant; an update with it false → NULL.
    - `TestMaintenanceSinceIsTheLocalDay` (Review Focus): profile `Pacific/Auckland`, clock `2026-11-01T11:30:00Z`
      (00:30 on 2 Nov there) → "2026-11-02".
    - `TestMaintenanceBounds`: half grams 99 and 20001, centi_pounds 21 and 4410, a band without `half_width`, a
      centre of 19999 g → `invalid_argument`; 100, 20000, 22, 4409 accepted.
    - `populate` turns maintenance on and dismisses the offer, so `TestEraseLeavesNoRow`,
      `TestExportRecordJSONHasEveryTable` and `TestExportCoversEveryRecordTable` cover the new columns.
  - `ui/e2e/maintenance.spec.ts` (`freshMember`; a goal set on Profile as `weight.spec.ts` does):
    - `turning maintenance on and off in Profile`: goal 80 kg; Profile's Maintenance reads "Off"; [Turn on…] opens
      "Turn on maintenance" with Centre (kg) 80, Half-width (kg) 2 and the fixed sentence; [Turn on] → toast
      "Maintenance on"; Profile reads "On since {today}. Band 78 kg to 82 kg."; [Edit], Half-width 3, [Save] → "Band 77
      kg to 83 kg."; [Turn off] → "Turn off maintenance" → [Turn off] → "Off".
    - `pounds default to 5 lb`: weight unit lb, goal 150 → the sheet's Half-width (lb) 5; on → "Band 145 lb to 155
      lb."; `st_lb` → Half-width (lb) 5.
    - `saving the profile keeps maintenance` (Review Focus): lb, band 150 ± 5 lb on; change the time zone and Save →
      still "On since {same date}. Band 145 lb to 155 lb."; switch to kg, Save, back to lb, Save → the same text.
    - `refusals`: no goal → Centre blank; [Turn on] → "Enter a centre from 20 to 500 kg"; half-width 25 → "Enter a
      half-width from 0.1 to 20 kg".
    - without JavaScript: `turning maintenance on works as plain forms`.
    - `pages.a11y.spec.ts` gains `/profile` with maintenance on, `/profile/maintenance` and `/profile/maintenance/off`.
- [ ] **Step 2: run them** — `go test ./api/internal/maintenance/... ./api/internal/service/ -run
  'Band|Maintenance|Export|Erase'` and `cd ui && pnpm test:e2e --grep -i maintenance`; expected FAIL.
- [ ] **Step 3: add the migration and the contract**, run `go tool tenantkit gen`.
- [ ] **Step 4: implement** the package, store, service and UI above.
- [ ] **Step 5: run** (after `. /opt/tkcodegen/env.sh` and `export
  GOPATH=/tmp/claude-0/s/371016738060/scratchpad/kit-dl/gopath PW_CHROMIUM=/opt/pw-browsers/chromium`):
  `go tool tenantkit gen` (no diff), `gofmt -l api` (empty), `go vet ./...`, `GOTOOLCHAIN=$(go env GOVERSION) go run
  honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...`, `go test -race -count=1 ./...`, `go tool tenantkit check`, `cd ui
  && pnpm check && pnpm test:e2e`; all pass (plan 8's `saving the profile keeps the daily targets` included). Commit
  "Maintenance on the profile" with `gen/` and `ui/src/lib/gen/`.

### Task 2: The band on the weight page and Home

**Files:**
- Modify: `proto/glpbuddy/v1/glpbuddy.proto`, `api/internal/maintenance/maintenance.go`, `maintenance_test.go`,
  `api/internal/service/weights.go`, `api/internal/service/maintenance_test.go`, `ui/src/lib/server/weights.ts`,
  `ui/src/lib/components/WeightChart.svelte`, `ui/src/routes/(app)/weight/+page.server.ts`, `+page.svelte`,
  `ui/src/routes/(app)/+page.server.ts`, `+page.svelte`, `ui/e2e/maintenance.spec.ts`, `ui/e2e/pages.a11y.spec.ts`,
  `gen/`, `ui/src/lib/gen/`

**Interfaces — Consumes:** Task 1's `Band`, `bandOf`, `ProfileView.maintenance`, `formatBand`; `s.weightSeries`,
`s.homeWeight`, `weight.Series`, `weight.Changes`, `store.WeightsBetween`, `store.LatestWeight`.

**Interfaces — Produces:**
- Contract: `enum BandPosition { BAND_POSITION_UNSPECIFIED = 0; BAND_POSITION_INSIDE = 1; BAND_POSITION_ABOVE = 2;
  BAND_POSITION_BELOW = 3; }`; `message BandStatus { Mass low = 1; Mass high = 2; BandPosition position = 3; Mass
  distance = 4; }`, comment "Where the latest weight stands against the maintenance band; position unspecified and
  distance unset without a weight, distance unset inside." `GetWeightSeriesResponse`: `BandStatus band = 12` ("Unset
  while maintenance mode is off."), `Mass maintenance_change_per_week = 13` ("While maintenance mode is on, the
  trend's change per week from the first day with a weight on or after the maintenance date to the latest; unset
  with fewer than two such days."). `HomeWeight`: `BandStatus band = 4` ("Unset while maintenance mode is off.").
  `goal` and `goal_distance` keep their meaning.
- `maintenance`: `type Position int` with `Inside Position = 1`, `Above`, `Below`; `(b Band) Where(w units.Mass)
  (Position, units.Mass)` — compared in hundredths of a pound when `Pounds`, else grams; both edges inside; the
  distance is exact in the compared column and the other column is derived from it rounding away from zero
  (`units.AwayFromCentiPounds` / `AwayFromGrams`, exact integer arithmetic), so outside it is never 0 in either
  column (zero inside).
- Service: `bandStatus(p store.Profile, latest *store.Weight) *apiv1.BandStatus`; `(*Service)
  maintenancePerWeek(ctx context.Context, loc *time.Location, since, today schedule.Date) (*apiv1.Mass, error)`
  (weights from six days before `since`, clipped to `MaxWeightSeriesDays` before today, through `weight.Series` and
  `weight.Changes`); `weightSeries` and `homeWeight` set them.
- MCP descriptions, exactly: `GetHome` — the current text with ", the latest weight with its change since the start
  and over 30 days," replaced by ", the latest weight with its change since the start and over 30 days and, while
  maintenance mode is on, where it stands against the maintenance band,"; `GetWeightSeries` — ", the goal weight and
  the distance to it," replaced by ", the goal weight and the distance to it, while maintenance mode is on the band,
  where the latest weight stands against it and the change per week since maintenance began,".
- UI: `ui/src/lib/server/weights.ts`: `standing(b: BandStatus, unit: WeightUnitName): { position: 'inside' |
  'above' | 'below'; text: string } | null` (`text` "Inside the band {low} to {high}", "Above the band by {n}",
  "Below the band by {n}"; the distance shown with `formatMass(…)`, its grams rounded away from zero to the
  hundredth of a kg shown and its centi-pounds, for lb and st_lb, as sent; only the compared column is exact, so a
  distance shown in the other unit is rounded away from zero, never to 0). `WeightChart` gains `band: { low: number; high:
  number; label: string } | null`: a filled rectangle between low and high across the plot in `--muted` with dashed
  `--muted-foreground` edges, named in the legend "Band {low} to {high}"; the Y domain includes both edges; with a
  band no goal line; the `aria-label` gains ", with the band {low} to {high}". Weight page in maintenance: the
  "Maintenance" row with `standing.text` in place of "Goal"; "In this range" per open question 5. Home in
  maintenance: the Weight block's one line per open question 9.

- [ ] **Step 1: write the failing tests.**
  - `maintenance_test.go` (pure): `TestWhere` — band 80000 ± 2000 g: 78000 and 82000 inside, 82500 above by 500 g,
    77000 below by 1000 g. `TestWhereOutsideIsNeverZero` — outside a kg band by 1 g, a lb band by 1 centi-pound, and
    a lb-centred band with a kg half-width against a kg-typed weight 1 centi-pound above: both columns more than 0.
    `TestWhereDerivedColumnRoundsAwayFromZero` — 5 g outside a kg band → 2 centi-pounds; 53 centi-pounds outside a lb
    band → 241 g (shown "0.25 kg"); a derived value whose exact conversion is whole stays that value.
  - `api/internal/service/maintenance_test.go`:
    - `TestWeightSeriesBand`: band 80000 ± 2000 on, goal 75000; latest 81000 → `band` low/high, `INSIDE`, no
      `distance`; `goal_distance` still 6000; latest 82500 → `ABOVE` {500, …}; 77000 → `BELOW` {1000, …}; no weight →
      `band` with position unspecified; off → `band` unset.
    - `TestBandEdgeInTypedUnit` (Review Focus): lb profile, band `centiPounds(15000)` ± 500 centi; a weight typed
      `centiPounds(14500)` → `INSIDE`; `centiPounds(14499)` → `BELOW` with distance centi 1; `centiPounds(15500)` →
      `INSIDE`.
    - `TestMaintenancePerWeek`: band on at 2026-10-19 (clock set then back to 2026-11-02); one weight a day from 1
      Oct, 100 g less each day → `maintenance_change_per_week` equals `weight.Changes` over the days from 19 Oct to 2
      Nov; `WEEK`'s `change_per_week` is the week's, unchanged; with one weight since 19 Oct → unset.
    - `TestHomeWeightBand`: `GetHome`'s `weight.band` as `TestWeightSeriesBand`'s; unset while off.
  - `ui/e2e/maintenance.spec.ts`:
    - `the weight page in maintenance`: goal 80 kg, weights 81, 80.5, 81 kg on three days, band on → `/weight`: the
      chart's legend has "Band 78 kg to 82 kg" and no "Goal 80 kg"; the row "Maintenance" reads "Inside the band 78
      kg to 82 kg"; no text "to your goal of"; "In this range" reads the change alone (no two weights since the
      maintenance date; `TestMaintenancePerWeek` pins the per week); a weight of 83 kg → "Above the band by 1 kg";
      82.01 kg → "Above the band by 0.01 kg".
    - `a weight just below a band in pounds`: 150 ± 5 lb, a weight of 144.99 lb → "Below the band by 0.01 lb".
    - `a distance of a few grams shown in kg is never 0`: a weight typed 179.99 lb (81642 g), then a kg profile and a
      band 80 ± 1.64 kg (2 g above) → "Above the band by 0.01 kg".
    - `Home in maintenance`: the Weight block reads "{latest} · inside the band 78 kg to 82 kg" and not "since you
      started"; turned off → the changes line again.
    - `pages.a11y.spec.ts` gains `/weight` and `/` in maintenance.
- [ ] **Step 2: run them** — `go test ./api/internal/maintenance/... ./api/internal/service/ -run
  'Band|PerWeek|Where'` and `cd ui && pnpm test:e2e --grep -i "maintenance"`; expected FAIL.
- [ ] **Step 3: add the contract and descriptions**, run `go tool tenantkit gen`.
- [ ] **Step 4: implement** the above.
- [ ] **Step 5: run** Task 1's Step 5 commands; all pass (plan 11's `TestToolDescriptions` included). Commit "The
  maintenance band on the weight page and Home" with `gen/` and `ui/src/lib/gen/`.

### Task 3: The maintenance offer

**Files:**
- Modify: `proto/glpbuddy/v1/glpbuddy.proto`, `api/internal/maintenance/maintenance.go`, `maintenance_test.go`,
  `api/internal/service/weights.go`, `api/internal/service/maintenance_test.go`,
  `ui/src/routes/(app)/weight/+page.server.ts`, `+page.svelte`, `ui/e2e/maintenance.spec.ts`,
  `ui/e2e/pages.a11y.spec.ts`, `gen/`, `ui/src/lib/gen/`

**Interfaces — Consumes:** Task 1's `settingsOf` and the profile fields; `s.start`, `store.LastWeightBefore`,
`store.EarliestWeight`, `weight.Series`.

**Interfaces — Produces:**
- Contract: `GetWeightSeriesResponse.bool maintenance_offer = 14`, comment "Whether to offer maintenance mode: a goal
  is set, maintenance mode is off, the offer was never dismissed, and the 7-day trend has reached the goal on some day
  since the start (design spec 9.4)." The `GetWeightSeries` description's ", the change per week since maintenance
  began," gains " whether to offer maintenance mode," after it.
- `maintenance.Reached(trendGrams []int64, startingGrams, goalGrams int64) bool` — open question 4's direction rule.
- Service: `(*Service) startingWeight(ctx context.Context, loc *time.Location) (store.Weight, bool, error)` (6.3: the
  last weight on or before the start's day, else the earliest; Task 4 uses it); `(*Service) offerMaintenance(ctx
  context.Context, p store.Profile, loc *time.Location) (bool, error)` — false without a goal, while on, or once
  dismissed, before any read; else the trend from the start to today (from six days before, clipped to
  `MaxWeightSeriesDays`) through `Reached`.
- UI: the weight page's load returns `offer: boolean`; the card sits above the range control (only with weights):
  the fixed sentence, [Set up maintenance] (outline, `/profile/maintenance`, `data-drawer="Turn on maintenance"`,
  `inSheet`), [Not now] (ghost, a POST form to `?/dismiss`); `actions.dismiss`: `getProfile` → `settingsOf` with
  `maintenanceOfferDismissed: true` → `updateProfile` → 303 `/weight`.

- [ ] **Step 1: write the failing tests.**
  - `maintenance_test.go` (pure): `TestReached` — starting 85000, goal 80000: trends [84000, 80500] false, [84000,
    80000] true, [79000, 81000] true; starting 60000, goal 65000: [60500, 64900] false, [62000, 65000] true; starting
    equal to goal: any day true; no trend false.
  - `api/internal/service/maintenance_test.go`:
    - `TestMaintenanceOffer`: a dose on 1 Sep (the start), a weight 85000 on 31 Aug, then weights falling to a trend of
      80200 → `maintenance_offer` false; more until a trend of 79900 → true for every range, `WEEK` included; then
      weights back up to 82000 → still true; dismissed → false; not dismissed but maintenance on → false; no goal →
      false.
    - `TestOfferFollowsTheDirection` (Review Focus): starting 60000, goal 65000; the first days → false (and not
      because 60000 ≤ 65000); a trend of 65000 → true.
  - `ui/e2e/maintenance.spec.ts`:
    - `the offer appears once the trend reaches the goal`: goal 80 kg; weights 82, 80.5, 79.5, 79 kg on four days →
      `/weight` shows exactly the fixed sentence with [Set up maintenance] and [Not now]; [Not now] → the card is
      gone, and after a reload; Profile's Maintenance still "Off".
    - `setting up from the offer`: [Set up maintenance] opens "Turn on maintenance" with Centre 80; [Turn on] → the
      sheet closes over `/weight`, which shows the band and no card.
    - no offer before the trend reaches the goal (82, 81 kg), and none without a goal.
    - without JavaScript: `Not now works as a plain form`.
    - `pages.a11y.spec.ts` gains `/weight` with the card.
- [ ] **Step 2: run them** — `go test ./api/internal/maintenance/... ./api/internal/service/ -run
  'Reached|Offer'` and `cd ui && pnpm test:e2e --grep -i "offer|Not now"`; expected FAIL.
- [ ] **Step 3: add the contract field and description**, run `go tool tenantkit gen`.
- [ ] **Step 4: implement** the above.
- [ ] **Step 5: run** Task 1's Step 5 commands; all pass. Commit "The maintenance offer" with `gen/` and
  `ui/src/lib/gen/`.

### Task 4: The recap in the API and its PDF

**Files:**
- Create: `api/internal/recap/recap.go`, `recap_test.go`, `api/internal/service/recap.go`,
  `api/internal/service/recappdf.go`, `api/internal/service/recap_test.go`
- Modify: `proto/glpbuddy/v1/glpbuddy.proto`, `api/internal/maintenance/maintenance.go`, `maintenance_test.go`,
  `api/internal/store/weights.go`, `api/internal/constants/constants.go`, `api/internal/service/service_test.go`
  (`recordCalls`), `gen/`, `ui/src/lib/gen/`

**Interfaces — Consumes:** Task 1's `bandOf`, `maintenanceMsg`; Task 3's `startingWeight`; `s.start`,
`s.beginExport`, `s.exportDone`, `s.exportHook`, `s.exportMaxBytes`; `store.ListMedications(…, true)`,
`DoseAmounts`, `SiteUses`, `DisabledSites`, `CountSideEffects` (open range), `LatestWeight`, `WeightsBetween`;
`medicationName`, `effectRefMsg`, `compareEffects`, `siteOrder`; `pdf`, `words`, `pdfFooter`, `flat`.

**Interfaces — Produces:**
- Contract, after `ExportPdf`, both `record:read`, no `mcp_tool`:
  - `GetRecap`, comment "Returns the recap of the caller's treatment so far: facts in a fixed order, computed now,
    never stored.": `GetRecapRequest {}`; `RecapWeight { Mass starting = 1; Mass current = 2; Mass lowest = 3; Mass
    change = 4; }`; `RecapMedication { string medication_id = 1; string name = 2; string unit = 3; bool archived = 4;
    string first_dose_date = 5; int32 doses = 6; int64 current_amount_minor = 7; repeated int64 steps_minor = 8; bool
    earlier_steps = 9; }`; `RecapMaintenance { string since_date = 1; int32 weeks = 2; int32 weighed_days = 3; int32
    inside_percent = 4; Mass low = 5; Mass high = 6; }`; `GetRecapResponse { bool enough = 1; string start_date = 2;
    int32 weeks = 3; RecapWeight weight = 4; repeated RecapMedication medications = 5; int32 more_medications = 6;
    bool has_injections = 7; int32 sites_used = 8; int32 sites_total = 9; repeated EffectCount top_effects = 10;
    RecapMaintenance maintenance = 11; }` — `enough` false without a dose, and then nothing else is set; `weight`
    unset without a weight; `maintenance` unset while off; dates local "2006-01-02".
  - `ExportRecapPdf`, comment "Makes the one-page recap PDF; made now, never stored; resource_exhausted
    export_running while another export of the caller's is being made.": `ExportRecapPdfRequest {}`;
    `ExportRecapPdfResponse { bytes pdf = 1; }`. Refusals: no profile `no_profile`, not `enough` `no_recap`, the
    guard's `export_running`, past `MaxExportBytes` `export_too_large`.
- `recap` (pure): `Steps(amounts []int64, max int) (steps []int64, earlier bool)`; `Weeks(from, to schedule.Date)
  int`; `Percent(part, whole int) int` (half away from zero).
- `maintenance.Share(days []units.Mass, b Band) int` — how many are inside.
- Store: `(Reads) LowestWeightFrom(ctx context.Context, userID string, from int64) (Weight, error)` — least grams
  measured at or after `from`, ties the earliest; `sql.ErrNoRows` for none. `store.BeginRead` gives the recap one read
  transaction; the reads it uses are `Reads` methods (`Live(db)` reads as before).
- Constants: `MaxRecapMedications`, `MaxRecapSteps`, `RecapTopEffects`.
- Service: `(*Service) recapFacts(ctx context.Context) (*apiv1.GetRecapResponse, store.Profile, error)` (open
  question 6; maintenance days from `WeightsBetween` over the local days from the date to today, each day's last
  entry); `recapLines(r *apiv1.GetRecapResponse, unit string, fit fitNames) []recapLine` with `type recapLine
  struct{ Label string; Lines []string }` and `type fitNames func(names []string, rest string) []string` (the PDF's
  `Shorten` of the names a line holds) — the page's words in `words`' formatting, the one source of the PDF's text;
  `recapPdf(r *apiv1.GetRecapResponse, p store.Profile, made time.Time) *pdf.Doc` — `pdf.New(made, "glpbuddy recap",
  pdfFooter)`, `Header(d.ShortenTitle(flat(display name)), "Recap", "Made {date}")`, a paragraph "Since {date} · {n}
  weeks", then a `Heading` and `Paragraph`s per `recapLine`; `ExportRecapPdf` under the guard as `ExportPdf`, logging kind `recap`.

- [ ] **Step 1: write the failing tests.**
  - `recap_test.go` (pure): `TestSteps` ([250 250 500 500 1000] → [250 500 1000], false; [250 500 250] → [250 500
    250]; fourteen alternating amounts with max 12 → the last 12, true; none → none); `TestWeeks` (3 Sep → 2 Nov 2026
    is 8; same day 0; 6 days 0); `TestPercent` (7/10 70, 2/3 67, 1/8 13, 0/0 0).
  - `maintenance_test.go`: `TestShare` — band 80000 ± 2000, days 78000, 79000, 82000, 82001, 77999 → 3.
  - `api/internal/service/recap_test.go` (`weightEnv` at `2026-11-02T10:00:00Z`, `Europe/Madrid`, display name "Sam
    Lee"; helper `recapOf(t, e, tk) *apiv1.GetRecapResponse`):
    - `TestGetRecap`: Ozempic doses of 250 on 3, 10, 17, 24 Sep (thigh_left), 500 on 1, 8, 15, 22 Oct
      (abdomen_upper_left), 1000 on 29 Oct (thigh_left); Rybelsus 3000 on 1 Oct, then archived; weights 85000 on 1
      Sep, 83000 on 20 Sep, 81500 on 15 Oct, 82000 on 1 Nov; side effects nausea ×3, fatigue ×2 and one each of
      headache, dizziness, bloating and burping → `enough`; `start_date` "2026-09-03"; `weeks` 8; weight starting
      85000, current 82000, lowest 81500, change −3000 (both columns); medications Ozempic {"2026-09-03", 9 doses,
      current 1000, steps [250 500 1000], not archived} then Rybelsus {"2026-10-01", 1, 3000, [3000], archived};
      `has_injections`; `sites_used` 2, `sites_total` 8; `top_effects` five, nausea 3 then fatigue 2, then three of
      the four singles in `compareEffects`' order (bloating, burping, headache); `maintenance` unset.
    - `TestRecapNotEnough`: a profile and weights, no dose → `enough` false and every other field zero; no profile →
      the same.
    - `TestRecapNoWeight`: a dose, no weight → `weight` unset, the rest set.
    - `TestRecapSitesCountDisabledUsedSites`: as `TestGetRecap`, then thigh_left switched off → `sites_total` 8,
      `sites_used` 2; only a pill → `has_injections` false.
    - `TestRecapMaintenanceDays` (Review Focus): profile `Pacific/Auckland`; band 80000 ± 2000 turned on at
      `2026-10-04T11:30:00Z` (5 Oct there); weights on ten local days from then, seven inside, one of them 23:30 local
      (10:30Z, the day before in UTC) and a day with an outside entry then a later inside one (counts inside) →
      `since_date` "2026-10-05", `weeks` 4 at a clock of `2026-11-02T10:00:00Z`, `weighed_days` 10, `inside_percent`
      70, low and high as the band.
    - `TestRecapPdf` (`pdftest.PageTexts`): one page; texts in order "Sam Lee", "Recap", "Made 2 Nov 2026", "Since 3
      Sep 2026 · 8 weeks", "Weight", "Started at 85 kg · now 82 kg · lowest 81.5 kg · change −3 kg", "Medications",
      "Ozempic: first dose 3 Sep 2026 · 9 doses · now 1 mg", "Rybelsus: first dose 1 Oct 2026 · 1 dose · archived",
      "Dose steps", "Ozempic: 0.25 mg", "0.5 mg", "1 mg" (the two "→" drawn as arrows, `pdftest.Arrows` 2),
      "Rybelsus: 3 mg", "Sites", "2 of your 8 sites used", "Side
      effects", a line starting "Most logged: Nausea 3 · Fatigue 2 · "; the last text "Recorded by the person named
      above in glpbuddy. Not a medical record. · Page 1 of 1"; no text contains "great", "congrat", "journey" or
      "well done" (any case).
    - `TestRecapPdfIsOnePage` (Review Focus), once per glyph ("Mw", "Щ", "Ǆ", "—", "W"): a 60-character display name,
      a `st_lb` profile, maintenance on since the first dose; five custom injections with 60-character names (two
      archived), each with 1095 doses from 156 weeks ago alternating "999999.999 units" and "999999.998 units"; five
      own side effects with 40-character names logged 1000 times each → one page; the recap has three medications,
      `more_medications` 2, each with twelve steps and `earlier_steps`.
    - `TestRecapPdfRefusals`: no profile → `no_profile`; a profile and no dose → `no_recap`.
    - `TestRecapPdfSharesTheExportGuard`: `WithExportHook` holds an `ExportRecord`; `ExportRecapPdf` →
      `resource_exhausted` `export_running`; released → a PDF.
    - `TestRecapHoldsOnlyTheCallersRecord`: ana and ben recorded, ben's display name "Ben Other", his own effect "Ben's
      effect" and his medication "Ben's pill" → ana's `GetRecap` (protojson) and PDF texts contain none of them.
    - `TestRecapLogsCarryNoValue`: after a made and a refused recap PDF, `e.log` holds "export" lines with `kind`
      `recap` and no display name, medication or effect name, weight or date.
    - `recordCalls` gains `GetRecap` and `ExportRecapPdf`, so `TestAccessMatrix` covers them;
      `TestNoRequestNamesAPerson` passes; plan 11's `TestToolsAreTheSpecsList` passes unchanged.
- [ ] **Step 2: run them** — `go test ./api/internal/recap/... ./api/internal/maintenance/... ./api/internal/service/
  -run 'Recap|Steps|Weeks|Percent|Share|AccessMatrix'`; expected FAIL.
- [ ] **Step 3: add the contract**, run `go tool tenantkit gen`.
- [ ] **Step 4: implement** the above.
- [ ] **Step 5: run** Task 1's Step 5 commands; all pass. Commit "The recap in the API and its PDF" with `gen/` and
  `ui/src/lib/gen/`.

### Task 5: The Recap page and its download

**Files:**
- Create: `ui/src/lib/recap.ts`, `ui/src/lib/server/recap.ts`, `ui/src/routes/(app)/recap/+page.server.ts`,
  `+page.svelte`, `ui/src/routes/(app)/recap/pdf/+server.ts`, `ui/e2e/recap.spec.ts`
- Modify: `ui/src/lib/nav.ts`, `ui/e2e/pages.a11y.spec.ts`

**Interfaces — Consumes:** Task 4's methods; `glp`, `profileOrRedirect`, `noStore`, `attachment`, `reasonOf`,
`refusalFor`, `localFields`, `formatDate`, `formatMass`, `formatChange`, `formatAmount`, `effectLabel`,
`EXPORT_TIMEOUT_MS`.

**Interfaces — Produces:**
- `ui/src/lib/recap.ts` (client-safe): `RECAP_REFUSALS: Record<string, string>` — `running` (plan 10's sentence) and
  `failed` ("Couldn't make the PDF. Try again in a moment.").
- `ui/src/lib/server/recap.ts`: `recapView(r: GetRecapResponse, o: { unit: WeightUnitName; zone: string })` → `{
  enough: boolean; since: string; rows: { label: string; lines: string[] }[] }` — the rows in `recap.md`'s order with
  open question 9's words; the same text as Task 4's `recapLines` for the same record.
- Page `/recap` (`profileOrRedirect`): `PageHeader` "Your recap"; "Since {date} · {n} weeks"; a `dl` of the rows;
  [Download as a one-page PDF] (the one primary, a link to `/recap/pdf` with `data-sveltekit-reload`); not `enough`:
  the fixed sentence alone and no button; `?pdf=<reason>` shows its `RECAP_REFUSALS` sentence in an `Alert`.
- `GET /recap/pdf` (`+server.ts`): `profileOrRedirect`; `exportRecapPdf({}, { timeoutMs: EXPORT_TIMEOUT_MS })` →
  `attachment(pdf, 'application/pdf', 'glpbuddy-recap-<today>.pdf')`; a refusal → 303 `/recap?pdf=<reasonOf, any
  reason but running read as failed>`.
- `nav.ts`: `{ href: '/recap', label: 'Recap' }` after Export.

- [ ] **Step 1: write the failing end-to-end tests** in `ui/e2e/recap.spec.ts` (`freshMember`, `addMedication`, local
  `doseOn`, `weightOn`, `effectOn` as `insights.spec.ts` writes them):
  - `too little to recap`: a fresh member's `/recap` reads exactly "Log a dose and a weight to see your recap." and
    has no Download button.
  - `the recap's facts in order`: Ozempic 0.25 mg on days −35, −28, 0.5 mg on −21, −14, −7 at Left thigh; weights
    on −36, −20, −1; nausea twice and fatigue once → "Your recap", "Since {date} · 5 weeks"; the row labels in the
    order Weight, Medications, Dose steps, Sites, Side effects; "Started at … · now … · lowest … · change …"; "Ozempic:
    first dose {date} · 5 doses · now 0.5 mg"; "0.25 mg → 0.5 mg"; "1 of your 8 sites used"; "Most logged: Nausea 2 ·
    Fatigue 1"; no Maintenance row; the page contains none of "great", "congrat", "journey", "on track".
  - `no weight`: a dose only → Weight reads "No weight yet".
  - `maintenance on`: goal 80 kg, the band turned on today through Task 1's sheet, then a weight of 80 kg today → a
    Maintenance row "0 weeks · inside the band on 100% of days".
  - `Download as a one-page PDF`: the download is named `glpbuddy-recap-<today>.pdf` and starts `%PDF-`;
    `page.request.get('/recap/pdf')` answers `application/pdf`, `attachment; filename=…`, `no-store`.
  - `no link without a session`: a new browser context without a session gets no PDF from `/recap/pdf` (it ends on
    `/login`, and no response body starts `%PDF-`).
  - `a refusal comes back to the page`: `/recap?pdf=running` reads "Another export is being made. Try again in a
    moment."; `?pdf=anything` shows no alert.
  - `navigation`: the More sheet lists Recap after Export.
  - without JavaScript: `the download works as a plain link`.
  - `pages.a11y.spec.ts` gains `/recap` too little, filled, and with maintenance.
- [ ] **Step 2: run them** — `cd ui && pnpm test:e2e --grep -i recap`; expected FAIL (no `/recap`).
- [ ] **Step 3: implement** the files above.
- [ ] **Step 4: run** `pnpm check` and `pnpm test:e2e`; expected PASS, axe clean in both themes at 390, 980 and 1280
  px, the 390 px floor kept, the no-JS project included.
- [ ] **Step 5: commit** "The Recap page and its download".

### Task 6: Verify

- [ ] On the branch: `. /opt/tkcodegen/env.sh`, `export GOPATH=/tmp/claude-0/s/371016738060/scratchpad/kit-dl/gopath
  PW_CHROMIUM=/opt/pw-browsers/chromium`; `gofmt -l api` (empty), `go vet ./...`, staticcheck as above,
  `go test -race -count=1 ./...`, `go tool tenantkit gen` (no diff), `go tool tenantkit check`,
  `scripts/platform-manifest-test.sh`, `cd ui && pnpm check && pnpm test:e2e`. Also: `git diff e9ba26a -- go.mod go.sum
  ui/package.json ui/pnpm-lock.yaml api/acl/roles.yaml platform-tenant.yml scripts/ api/internal/reminders/
  api/internal/store/schedules.go api/internal/service/schedules.go ':(glob)api/internal/store/migrations/000*.sql'`
  prints nothing; `grep -c mcp_tool proto/glpbuddy/v1/glpbuddy.proto` prints 17; the newest migration is
  `0010_maintenance.sql`.
- [ ] No push, pull request or merge (the coordinator's). The pull request's **Deviations from the design** section
  lists the open questions above with the defaults taken, until the owner answers them, and names the spec gaps
  they settle: no Recap entry in spec 17's navigation; `weight.md`'s "Goal" label beside the band words; `recap.md`'s
  "Log a dose and a weight" beside its "no weight" state; 9.4's per week since the maintenance date beside
  `weight.md`'s range line; `home.md`'s maintenance line without the date. Release note: image content changed in
  `api/` sources (a migration, the contract and its generated code, two packages) and `ui/` sources; no Dockerfile or
  dependency change; `platform-tenant.yml` unchanged; the platform still needs its pins bumped and a deploy.
