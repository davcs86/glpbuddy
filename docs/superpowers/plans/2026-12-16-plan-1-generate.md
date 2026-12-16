# Plan 1: Generate the tenant — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Turn this template repository into a generated tenantkit v1.4.1 tenant whose contract, roles, storage and
first screens are glpbuddy's own: profiles, the catalogue listing, erasure, the administrator's erasure, and the
access rules that keep every reader out of every other record.

**Architecture:** `tenantkit new` writes the tree; the sample `items` resource is replaced before its migration is
ever merged. Everything glpbuddy-specific lives in tenant-owned files (`proto/glpbuddy/v1/`, `api/internal/service/`,
`api/internal/store/`, `api/acl/roles.yaml`, `ui/src/routes/(app)/`, `ui/src/lib/`); kit-owned files are never edited.

**Tech Stack:** Go 1.27 (toolchain auto), Connect, protovalidate, SQLite (`modernc`), SvelteKit 3 / Svelte 5 on
`@hom3lab/tenant-kit-server` and `@hom3lab/tenant-kit-ui` 1.4.1, Playwright.

**Spec:** `docs/superpowers/specs/2026-12-09-glpbuddy-design.md` (sections 5, 6.1, 6.3, 6.4, 13, 14, 15, 16, 17).

## Global Constraints

- Kit `v1.4.1`; never edit a file whose first line says `tenantkit: generated, do not edit`.
- Toolchain in this environment: `. /opt/tkcodegen/env.sh` (Node 24, buf and plugins from the kit's codegen image,
  `TENANTKIT_CODEGEN=local`); `PW_CHROMIUM=/opt/pw-browsers/chromium` for Playwright.
- Record methods take the person from `principal.FromContext(ctx).UserID`; no request field names a person except
  `EraseDisabledUserRecord.user_id`.
- Another person's id answers `not_found`, byte-identical to an unknown id.
- No name, username, note or value in a log line or an error string.
- Instants are unix seconds UTC in INTEGER columns; RFC 3339 UTC on the wire.
- The welcome and profile pages show the fixed sentence: "The person who operates the server glpbuddy runs on could
  read its database and its backups."
- Every glpbuddy page that shows a record sends `Cache-Control: no-store`.

## Review Focus

- An account holding only `admin` opening `/`, `/profile` or `/welcome`: it sees the one admin card or a 403-free
  page, never a 500 and never a record. Test in Task 5.
- A time zone the browser does not report, or an invalid IANA name posted by hand: `CreateProfile` refuses it with
  `invalid_argument`, the page asks again. Test in Task 3 and Task 5.
- Erasing twice, or erasing with no profile yet: succeeds, idempotent. Test in Task 3.
- `EraseDisabledUserRecord` with an id that is no user at all: the same empty success as a disabled user. Test in
  Task 3.
- A person whose profile does not exist calling `GetProfile`: `not_found`, and every record page redirects to
  `/welcome` rather than failing. Test in Task 3 and Task 5.

---

### Task 1: Generate the tree

**Files:** `tenantkit.yaml` (fill), delete the template's `AGENTS.md CLAUDE.md README.md .agents .claude
.github/workflows/refresh.yml`, then everything `tenantkit new` writes; `ui/pnpm-lock.yaml`.

- [ ] **Step 1:** Write `tenantkit.yaml` exactly as spec 13.1.
- [ ] **Step 2:** `git rm -r --quiet AGENTS.md CLAUDE.md README.md .agents .claude .github/workflows/refresh.yml`.
- [ ] **Step 3:** `go run github.com/davcs86/homelab-tenant-kit/go/cmd/tenantkit@v1.4.1 new`; expect `generated .`.
- [ ] **Step 4:** `go mod tidy`; `cd ui && pnpm install` (writes the lockfile).
- [ ] **Step 5:** Verify: `go test -race ./...` passes, `go tool tenantkit check` prints `kit-owned files match
  tenantkit.yaml`, `cd ui && pnpm check` reports 0 errors.
- [ ] **Step 6:** Commit "Generate the tenant from tenantkit.yaml (kit v1.4.1)".

### Task 2: Contract, roles and migration

**Files:** Modify `proto/glpbuddy/v1/glpbuddy.proto`, `api/acl/roles.yaml`, `scripts/smoke-contract.sh`;
delete `api/internal/store/migrations/0001_items.sql`, `api/internal/store/items.go`; create
`api/internal/store/migrations/0001_profiles.sql`; regenerate `gen/` and `ui/src/lib/gen/` with `go tool tenantkit gen`.

**Interfaces — Produces:**
- `GetStatus` (public, kept).
- `GetProfile(GetProfileRequest{}) → {Profile profile}`, `record:read`; `not_found` when absent.
- `CreateProfile({display_name, time_zone, weight_unit, height_unit, water_unit}) → {Profile}`, `record:write`;
  `already_exists` when present.
- `UpdateProfile({display_name, time_zone, weight_unit, height_unit, water_unit}) → {Profile}`, `record:write`.
- `ListCatalog({}) → {repeated CatalogEntry entries}`, `catalog:read`, MCP tool `list_catalog`.
- `EraseMyRecord({optional SsoProof sso_proof}) → {}`, `record:write`. `SsoProof{issuer, subject, auth_time}`.
- `EraseDisabledUserRecord({user_id}) → {}`, `record:erase_disabled`.
- `Profile{display_name, time_zone, weight_unit, height_unit, water_unit}`; enums `WeightUnit{KG, LB, ST_LB}`,
  `HeightUnit{CM, FT_IN}`, `WaterUnit{ML, FLOZ}` (each with `_UNSPECIFIED = 0`, refused by validation).
- `CatalogEntry{id, generic_name, repeated brands, route (INJECTION|ORAL), unit}`.
- Validation: `display_name` 1–60 characters; `time_zone` 1–64; ids 1–64; `sso_proof.issuer` 1–512,
  `subject` 1–256.
- `roles.yaml` as spec 5.1. `smoke-contract.sh`: method `glpbuddy.v1.GlpbuddyService/ListCatalog` with `{}`,
  scope `catalog.read`, tool `list_catalog` with `{}`.

Migration `0001_profiles.sql`: `profiles(user_id TEXT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
display_name TEXT NOT NULL, time_zone TEXT NOT NULL, weight_unit TEXT NOT NULL, height_unit TEXT NOT NULL,
water_unit TEXT NOT NULL, created_at INTEGER NOT NULL, updated_at INTEGER NOT NULL) STRICT`, with CHECKs on the
three unit columns.

- [ ] **Step 1:** Write the proto, roles, migration and smoke contract; run `go tool tenantkit gen`.
- [ ] **Step 2:** Commit with Task 3 (the build fails until the service implements the interface).

### Task 3: Store and service

**Files:** Create `api/internal/store/profiles.go`, `api/internal/store/erase.go`, `api/internal/catalog/catalog.go`
with `catalog.json`; modify `api/internal/service/service.go`, `api/internal/service/service_test.go` (drop the
items tests).

**Interfaces — Produces:**
- `store.RecordTables []string` — every tenant table holding `user_id`, in delete order; `{"profiles"}` now.
- `store.GetProfile(ctx, db, userID) (Profile, error)` (`sql.ErrNoRows` when absent);
  `store.CreateProfile(ctx, db, userID, Profile) error` (`store.ErrExists`); `store.UpdateProfile(ctx, db, userID,
  Profile) error` (`sql.ErrNoRows`).
- `store.EraseRecord(ctx, db, userID) error` — one transaction over `RecordTables`.
- `store.UserDisabled(ctx, db, userID) (exists, disabled bool, err error)` — reads the kit's `users`.
- `store.SSOIdentity(ctx, db, userID, issuer, subject) (linked bool, anyOIDC bool, err error)` — reads the kit's
  `identities` (issuer `<> 'local'`).
- `catalog.Entries() []catalog.Entry` — the embedded `catalog.json`: semaglutide injection (Ozempic, Wegovy),
  tirzepatide injection (Mounjaro, Zepbound), liraglutide injection (Victoza, Saxenda), dulaglutide injection
  (Trulicity), semaglutide oral (Rybelsus, Wegovy pill), orforglipron oral; unit `mg`. No pharmacokinetic values
  yet (plan 6).

Rules: the time zone must load with `time.LoadLocation` and not be `Local`; `EraseMyRecord` requires `sso_proof`
exactly when the caller has an identity with issuer `<> 'local'`, and then requires it linked to the caller and
`auth_time` no older than 5 minutes (`failed_precondition` otherwise); `EraseDisabledUserRecord` answers
`failed_precondition` for an existing enabled user and empty success for a disabled or unknown one.

- [ ] **Step 1: Failing tests** in `service_test.go`:
  `TestProfileRoundTrip` (create, get, update; get before create is `not_found`; second create `already_exists`),
  `TestProfileRefusesBadTimeZone` (`"Mars/Base"` and `"Local"` → `invalid_argument`),
  `TestProfilesAreSeparate` (two members each read only their own; `UpdateProfile` by one never changes the other),
  `TestAccessMatrix` (for every method in `apiv1.Methods` whose permission is `record:*`: member ok-or-domain-error,
  admin-only `permission_denied`, no session `unauthenticated`; a method missing from the table fails the test),
  `TestNoRequestNamesAPerson` (walk `GlpbuddyService` request descriptors; fail on any field named `user_id`,
  `username`, `owner`, `person`, `account`, except `EraseDisabledUserRecord.user_id`),
  `TestEraseLeavesNoRow` (populate, erase, every table in `sqlite_master` with a `user_id` column created by the
  tenant stream is empty for that person; and `store.RecordTables` equals that set),
  `TestEraseTwiceAndWithoutProfile`, `TestEraseWithSSORequiresFreshProof` (stale, foreign, absent → refused; fresh
  own → ok), `TestEraseDisabledUserRecord` (enabled → `failed_precondition`; disabled and unknown → ok, rows gone;
  member → `permission_denied`), `TestListCatalogForBothRoles`.
- [ ] **Step 2:** `go test ./api/...` fails.
- [ ] **Step 3:** Implement the store and service.
- [ ] **Step 4:** `gofmt -l .` empty, `go vet ./...`, `go test -race ./...` pass.
- [ ] **Step 5:** Commit "Profiles, catalogue listing and erasure".

### Task 4: Manifest and rules

**Files:** `platform-tenant.yml` (spec 15, plan 1 additions: the `mcp` client's scopes, the `ui` route's rate
limits, the two probes); `AGENTS.md` (append `docs/agents/glpbuddy-rules.md`'s sections, then delete that file);
`README.md`.

- [ ] **Step 1:** Edit; run `scripts/platform-manifest-test.sh` and `go tool tenantkit check`; both pass.
- [ ] **Step 2:** Commit "Manifest additions and the repository's rules".

### Task 5: UI

**Files:** Create `ui/src/lib/server/glp.ts` (`profileOrRedirect(event)`), `ui/src/routes/(app)/welcome/`,
`ui/src/routes/(app)/profile/`, `ui/src/routes/(app)/profile/erase/`, `ui/src/routes/(app)/manage/erase/`,
`ui/src/lib/components/SessionsSection.svelte`; modify `ui/src/routes/(app)/+page.svelte` (+ `+page.server.ts`),
`ui/src/lib/nav.ts`, `ui/src/lib/slots/account.ts`; tests `ui/e2e/glp-setup.ts`, `ui/e2e/profile.spec.ts`,
`ui/e2e/erase.spec.ts`.

Page content and fixed words: `docs/plans/ui/pages/welcome.md`, `profile.md` (plan-1 rows only: You, Time and
units, Sign-in, Your data, Who can see), `erase.md`, `manage-erase.md`, `home.md` (admin-only card and a "No
medication yet" placeholder line only).

- `profileOrRedirect`: loads `GetProfile`; `not_found` → redirect 303 to `/welcome`; `permission_denied` (admin
  only) → redirect to `/`.
- Erase action: `EraseMyRecord`, then the kit's `SessionService.ListSessions` and `RevokeSession` for each, then
  redirect to `/login?erased=1`. The SSO confirmation uses `server().oidc.start(event, { tenant: 'erase' },
  '/profile/erase')` and `oidc.claims(event, 'erase')`.
- The sessions section lists `ListSessions` (device label, last use) with "Sign out that device".
- e2e: `glp-setup.ts` creates a `member` person through the kit's Add user page as the administrator. Tests:
  welcome creates a profile and lands on `/`; profile edits persist; a hand-posted invalid time zone is refused;
  the administrator sees the admin card on `/` and is sent away from `/profile`; erasing returns to `/login` and a
  new sign-in lands on `/welcome`; axe clean on each new page at 390 and 1280 px.

- [ ] **Step 1:** Write the e2e specs; `pnpm test:e2e` fails on them.
- [ ] **Step 2:** Implement the pages.
- [ ] **Step 3:** `pnpm check` 0 errors; `pnpm test:e2e` all pass.
- [ ] **Step 4:** Commit "Welcome, profile and erasure screens".

### Task 6: Verify and ship

- [ ] `gofmt -l .` empty; `go vet ./...`; staticcheck as CI runs it; `go test -race ./...`; `go tool tenantkit
  check`; `scripts/platform-manifest-test.sh`; `cd ui && pnpm check && pnpm test:e2e`.
- [ ] Push, open the PR; CI (contracts, API, UI, image, smoke) green; merge (owner's delegation, 2026-12-16).
