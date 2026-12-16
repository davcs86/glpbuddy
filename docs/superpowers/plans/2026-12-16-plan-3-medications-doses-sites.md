# Plan 3: Medications, doses and sites — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A person adds their medications (from the catalogue or their own), logs doses with the injection site,
sees the site to use next on a body map, reads a timeline of their doses, and installs the app as a PWA.

**Architecture:** Additive contract methods on `GlpbuddyService`; migration `0002_medications_doses.sql`; store
functions taking the caller's id first; derived values (next site, latest entries) computed on read. UI pages are
kit screens: list pages with Add and Edit forms opened in a `FormSheet` over their own pages (the `add-screen`
skill, step 4).

**Tech Stack:** as plan 1.

**Spec:** `docs/superpowers/specs/2026-12-09-glpbuddy-design.md` — 6.2 (dose amounts), 6.3 (`medications`, `doses`,
`site_settings`), 6.4, 6.5, 7.1, 7.2, 7.4 (rows 2 and 6, and the welcome state), 11 (manifest and service worker:
install only), 13.4; page specs `docs/plans/ui/pages/medications.md`, `dose.md`, `sites.md`, `timeline.md`,
`home.md`.

## Global Constraints

- Everything in plan 1's Global Constraints.
- The contract is additive: never rename, renumber or remove a field or method.
- A dose amount is an integer of the medication's minor unit: micrograms for `mg` and `mcg`, thousandths for
  `units` and `ml`; the wire carries `amount_minor` (int64) and the unit; the UI shows the display unit (0.25 mg).
- `MaxActiveMedications = 8` (`api/internal/constants/constants.go`, created by this plan).
- Sites, in this order: `abdomen_upper_left`, `abdomen_upper_right`, `abdomen_lower_left`, `abdomen_lower_right`,
  `thigh_left`, `thigh_right`, `arm_left_back`, `arm_right_back`; labels "Abdomen, upper left" … "Back of right
  upper arm" (spec 7.2).
- The next site: among enabled sites, the one whose last injection (any medication) is oldest; never used counts
  as oldest; ties by the order above. At least one site stays enabled.
- Words: "dose", never "shot"; the app never says why to rotate.

## Review Focus

- A dose logged with a `taken_at` in the future, or before 2000: refused with `invalid_argument` (bounds: not more
  than 1 day ahead, not before 2000-01-01). Test in Task 2.
- A site sent for a pill, or no site for an injection: a pill refuses any site; an injection accepts none (the
  person may not know). Test in Task 2.
- Another person's medication id in `LogDose`, `UpdateDose`, `ArchiveMedication`: `not_found`, identical to an
  unknown id. Test in Task 2 (the access matrix gains every new method).
- Deleting a medication that has doses: `failed_precondition`; archiving is the way. Test in Task 2.
- A ninth active medication, and restoring one when eight are active: `failed_precondition`. Test in Task 2.

---

### Task 1: Catalogue presets and constants

**Files:** `api/internal/catalog/catalog.json` (add `strengths_minor` and `usual_interval_days` per entry);
`catalog.go`; create `api/internal/constants/constants.go`; contract: `CatalogEntry` gains `repeated int64
strengths_minor = 6; int32 usual_interval_days = 7;`.

Presets (minor units = micrograms): semaglutide injection 250, 500, 1000, 1700, 2000, 2400 (7 days); tirzepatide
2500, 5000, 7500, 10000, 12500, 15000 (7); liraglutide 600, 1200, 1800, 2400, 3000 (1); dulaglutide 750, 1500,
3000, 4500 (7); semaglutide oral 1500, 3000, 4000, 7000, 9000, 14000, 25000 (1); orforglipron none (1). They are
choices offered on the form, not claims; "Another amount" is always offered.

- [ ] Test `TestCatalogPresets` (each entry has an interval ≥ 1; every strength > 0 and ascending). Fail, implement,
  pass, commit.

### Task 2: Medications and doses in the API

**Files:** `api/internal/store/migrations/0002_medications_doses.sql`; `api/internal/store/medications.go`,
`doses.go`, `sites.go`; `store.RecordTables` gains `doses`, `site_settings`, `medications` (delete order: doses,
site_settings, medications, profiles); `api/internal/service/medications.go`, `doses.go`, `sites.go`,
`timeline.go`, `home.go`; proto additions; tests in `api/internal/service/medications_test.go`.

Tables (all `STRICT`, `user_id` → `users(id) ON DELETE CASCADE`, `created_at`, `updated_at`):
- `medications(id PK, user_id, catalog_id NULL, brand NULL, custom_name NULL, route CHECK IN ('injection','oral'),
  unit CHECK IN ('mg','mcg','units','ml'), half_life_hours REAL NULL, time_to_peak_hours REAL NULL,
  colour_slot INTEGER CHECK 0..7, archived_at INTEGER NULL)`; exactly one of `catalog_id`, `custom_name`.
- `doses(id PK, user_id, medication_id → medications(id) ON DELETE RESTRICT, taken_at INTEGER, amount_minor
  INTEGER > 0, site NULL, note NULL)`; index `(user_id, taken_at)`.
- `site_settings(user_id, site, enabled INTEGER, PRIMARY KEY(user_id, site))`; a missing row means enabled.

**Interfaces — Produces** (permissions: reads `record:read`, writes `record:write`):
- `CreateMedication({oneof source {string catalog_id; CustomMedication custom}, string brand, }) →
  {Medication}`; `CustomMedication{name 1–60, Route route, string unit, optional double half_life_hours,
  optional double time_to_peak_hours}` (both or neither; each 0.1–2000).
- `ListMedications({bool include_archived}) → {repeated Medication}`; `UpdateMedication({id, optional
  CustomMedication custom, optional string brand})`; `ArchiveMedication({id})`; `RestoreMedication({id})`;
  `DeleteMedication({id})`.
- `Medication{id, catalog_id, brand, name (brand, else generic, else custom), route, unit, half_life_hours,
  time_to_peak_hours, colour_slot, archived (bool), first_dose_at (Timestamp, unset when none), dose_count}`.
- `LogDose({medication_id, Timestamp taken_at, int64 amount_minor, Site site, string note ≤ 500}) → {Dose}`;
  `UpdateDose({id, same fields})`; `DeleteDose({id})`; `ListDoses({Timestamp from, Timestamp to, string
  page_token, int32 page_size ≤ 200}) → {repeated Dose, next_page_token}`.
- `enum Site { SITE_UNSPECIFIED = 0; SITE_ABDOMEN_UPPER_LEFT … SITE_ARM_RIGHT_BACK }` in the order above.
- `GetSites({}) → {repeated SiteState sites (site, enabled, Timestamp last_used, int32 times_used), Site next}`;
  `PutSiteSettings({repeated Site enabled})` (≥ 1).
- `GetTimeline({from, to, repeated EntryType types, page_token, page_size}) → {repeated TimelineEntry, next}`;
  `TimelineEntry{oneof {Dose dose}}` (later plans add kinds).
- `GetHome({}) → {Site suggested_site, Timestamp suggested_last_used, repeated TimelineEntry latest (5),
  bool has_medication}`.
- Page tokens are opaque: base64 of `(taken_at, id)` of the last row, ordered newest first.

- [ ] **Step 1: failing tests**: medication create from catalogue (name = brand) and custom; custom values both or
  neither; ninth active refused, restore at eight refused; delete with doses refused, archive keeps doses; dose
  round trip with site; pill with site refused; future / pre-2000 `taken_at` refused; amount ≤ 0 refused;
  `GetSites` next-site rules (never-used first in order, oldest next, disabled never suggested, last site cannot be
  disabled); `ListDoses` paging (205 doses, two pages, no duplicate); timeline merges in time order newest first;
  `TestAccessMatrix` rows for every new method; another person's medication and dose ids are `not_found`;
  `TestRecordTablesAreEveryTenantTable` and `TestEraseLeavesNoRow` with doses present.
- [ ] Steps 2–5: run (fail), implement, run (pass; gofmt, vet, staticcheck), commit "Medications, doses and sites".

### Task 3: Screens

**Files:** `ui/src/routes/(app)/medications/` (+ `new/`, `[medication]/`), `ui/src/routes/(app)/doses/new/`,
`doses/[dose]/`, `ui/src/routes/(app)/sites/`, `ui/src/routes/(app)/timeline/`, `ui/src/lib/components/BodyMap.svelte`,
`ui/src/lib/dose.ts` (amount formatting and parsing per unit), `ui/src/lib/nav.ts` (Home primary, Timeline primary,
Medications, Sites, Profile), Home rows; e2e `medications.spec.ts`, `doses.spec.ts`, `sites.spec.ts`.

- Forms open in a `FormSheet` over Medications, Timeline and Home, and are pages without JavaScript.
- The body map: an inline SVG front outline drawn with palette tokens only (`currentColor` and `fill-*` token
  classes), eight labelled buttons placed on it, and the same eight as a list beneath; each button's accessible
  name is "<label>, last used <date>" or "<label>, not used yet", with ", next" for the suggestion. Without
  JavaScript it is a radio group with the same names.
- `ui/src/lib/dose.ts`: `formatAmount(minor: bigint, unit: string): string` ("0.25 mg"), `parseAmount(text: string,
  unit: string): bigint | null` (up to 3 decimals for mg/units/ml, whole for mcg).
- e2e: add a catalogue medication with a preset strength and a custom one; log a dose with the suggested site and
  see the next suggestion move; edit and delete a dose; archive a medication and see its doses stay on the
  timeline; disable sites; no-JS: the dose form as a page; axe at 390 and 1280 px on each new page.

- [ ] Steps: write e2e (fail), implement, `pnpm check`, `pnpm test:e2e` (all pass), commit "Medication, dose, site and
  timeline screens".

### Task 4: Installable

**Files:** `ui/static/manifest.webmanifest` (name "glpbuddy", `start_url` "/", `display` "standalone", icons 192 and
512 and a maskable 512), `ui/static/icons/*.png` (a plain glyph on the palette's primary, drawn once and committed),
`ui/static/sw.js` (install and activate only, no fetch handler, caches nothing), registration from the app layout
slot, `<link rel="manifest">` in `ui/src/app.html`.

- [ ] e2e: `/manifest.webmanifest`, the icons and `/sw.js` answer 200 without a session; the service worker
  registers; commit "Installable".

### Task 5: Verify and ship

- [ ] Plan 1's Task 6 checks; push; PR; CI green; merge.
