# Plan 11: MCP tools — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A person's MCP client can read their own record and add doses, weights, side effects and intakes to it, or
skip a scheduled dose, through sixteen new tools beside `list_catalog`; nothing else is a tool. Every entry records
where it was added (`app` or `mcp`), and the timeline says "added through MCP" for the ones a client added.

**Architecture:** The kit's mechanism only: each listed method of `GlpbuddyService` gets `option
(tenantkit.auth.v1.mcp_tool) = {description: …}`; `go tool tenantkit gen` writes `gen/glpbuddy/v1/mcp_tools.gen.json`
(input schemas from the request messages, their protovalidate rules and their field comments), which the kit's MCP
listener (`:8081`) embeds and dispatches through the same interceptor chain as a Connect call. No tool handler, no new
scope, no manifest change. Migration `0009_entry_source.sql` adds `source` to the four entry tables; the service sets it
at insert from `principal.FromContext(ctx).Session` (true only for a web session, **(kit)** `session/session.go`) and
returns it as an additive `EntrySource` field. Tests run through the kit's real listeners in `api/cmd/glpbuddy-api/`
(`newServer` for the web path, `newMCPServer` for MCP, on one database) and pin the kit's behaviour. The UI adds the
words to the timeline rows.

**Tech Stack:** as plan 1 (tenantkit v1.4.1, Go 1.27.4, SvelteKit with the Node adapter, SQLite). No new Go module and
no new npm package; the end-to-end test uses Node's built-in `node:sqlite` (Task 4).

**Spec:** `docs/superpowers/specs/2026-12-09-glpbuddy-design.md` — G20; 3.1 item 10; 5.1 (roles and scopes; `admin`
holds `catalog:read` for the smoke's one tool); 5.3 (`MCP_ACCEPT_ACCESS_TOKENS` unset); 6.1 ("Plan 11 adds a `source`
column (`app` or `mcp`)"); 6.3; 6.4 (methods, `not_found` byte-identical); 7.3 (the late-or-early question; "A dose
logged through MCP is asked this way"); 8.4 (the sentence); 13.2 (the MCP listener); 14 (the MCP tests); 15 (the `mcp`
client's scopes, already in `platform-tenant.yml` since plan 1); 18 (the MCP listener's row, residual 7); 19 items 4 and
12; 21 (all). Page spec `docs/plans/ui/pages/timeline.md` ("An entry a client added through MCP says 'added through
MCP'"); no other page spec mentions MCP. Not 12 (`GetRecap` is plan 12's and not in 21's lists).

**What this plan stands on:** plans 1 and 3–10 as merged on `main` (`e5273fb`). The names quoted below (`caller`,
`invalid`, `notFound`, `instant`, `levelDisclaimer`, `doseMsg`, `weightMsg`, `weightFrom`, `sideEffectMsg`,
`intakeMsg`; `store.LogDose`, `store.LogWeight`, `store.LogSideEffects`, `store.LogIntake`, `doseSelect`,
`weightSelect`, `sideEffectSelect`, `intakeSelect`, `scanDose`, `scanWeight`, `scanSideEffect`, `scanIntake`,
`store.Dose`, `store.Weight`, `store.SideEffect`, `store.Intake`; service tests' `newEnv`, `signIn`, `as`, `settings`,
`populate`, `addMed`, `catalogMed`, `logDose`, `doseAt`, `logWeight`, `weighed`, `grams`, `logEffects`, `effectAt`,
`logIntake`, `protein`, `put`, `putReq`, `step`, `upcoming`, `dueAt`, `TestExportRecordJSONHasEveryTable`; the kit's
`main_test.go` helpers `openDB`, `newServer`, `newMCPServer`, `mcpCall`, `testInternalToken`, and `main.go`'s
`identitySources`; the UI's `doseView`, `weightView`, `sideEffectView`, `intakeView`, `freshMember`, `addMedication`,
`hydrated`) are as of that commit. If one differs when a task starts, stop and report rather than adapt.

## Open questions for the owner

The design and the page specs are silent or leave a choice on the items below (AGENTS rule 13). The plan follows each
**recommended default** so execution can proceed; a "no" changes only the named task.

1. **Spreadsheet formulas in the CSV export** (plan 10's PR). Once a client holds `record.write` it can write a note such
   as `=HYPERLINK(…)`, which a spreadsheet opening the CSV export may run. Options: (a) leave the export as stored,
   as spec 12.4 says ("Values appear as stored") and plan 10's `TestRecordFilesKeepAwkwardText` pins, and record it in
   the PR as an addition to residual 7 for the owner to accept: the export is the person's own backup, JSON is
   preselected, and every exported entry row now carries `source`, so a client's rows can be found; (b) prefix a `'`
   to every CSV field starting with `=`, `+`, `-`, `@`, a tab or a carriage return, which changes what is stored
   (a note "-1 kg since Monday" would gain a quote) and needs spec 12.4 changed. **Recommended (a).** (No task; Task
   5's PR text.)
2. **A skip through MCP is not marked.** Spec 6.1 puts `source` on "the tables of entries" and the page spec has words
   only for an entry "added"; a skipped scheduled dose is a state of an `occurrences` row. **Recommended:** only
   `doses`, `weights`, `side_effects` and `intakes` carry `source`; a skip through `skip_occurrence` shows as any skip.
   A later additive migration can mark it with words the owner chooses. A skip through MCP cannot be undone, stops
   that dose's reminder, and a dose logged afterwards settles nothing, so a dose plan does not advance until the person
   sets the position; the timeline shows it as an ordinary skip. (Task 2.)
3. **An edit keeps the source.** **Recommended:** `source` is written at insert only; editing or moving an entry in
   the app never changes it, so "added through MCP" stays true of where it was added. (Task 2.)
4. **Own side-effect names through MCP.** `log_side_effects` takes own names by id, but `ListSideEffectTypes` is not
   in spec 21's read list and AGENTS rule 10 forbids marking it. **Recommended:** keep the spec's lists; a client
   learns an own name's id from `list_side_effects` entries (`effect.typeId`) and otherwise logs built-in effects. (Task 3.)
5. **The data export's schema version.** The four entry tables' rows gain a `source` column. **Recommended:** keep
   `ExportSchemaVersion = 1`: plan 10's shape is "every column but `user_id`", which a new column keeps. (Task 2.)
6. **Words the spec lacks.** **Recommended:** the tool descriptions of Tasks 1 and 3 and the field descriptions of
   Task 1, exactly as written there; on the timeline, the words appended to the row's text after " · ", as the row
   already separates its parts ("Weight · 80 kg · added through MCP"). (Tasks 1, 3, 4.)

## Global Constraints

- Everything in plans 1 and 3–10's Global Constraints. The contract is additive (new enum, four new fields, options and
  comments only); migrations 0001–0008 are not edited; one migration is added, `0009_entry_source.sql`. No kit-owned
  file is edited: `api/cmd/glpbuddy-api/main.go`, `main_test.go`, `scripts/smoke.sh`, `scripts/ui-e2e.sh` stay as
  generated (`go tool tenantkit check`).
- **The tools are exactly spec 21's** (AGENTS rule 10), named by the kit in snake case from the method:
  read, `record:read` — `get_home`, `list_doses`, `list_upcoming`, `get_sites`, `list_weights`, `get_weight_series`,
  `get_levels`, `list_side_effects`, `get_daily_intake`, `get_insights`, `list_medications`; `catalog:read` —
  `list_catalog` (plan 1's, unchanged); write, `record:write` — `log_dose`, `log_weight`, `log_side_effects`,
  `log_intake`, `skip_occurrence`. Never a tool: every other method, `AnswerLateDose`, `MatchDose`, `GetTimeline`,
  `ListSideEffectTypes`, the documents, the reminder methods and both erasures included.
- **No access change:** `api/acl/roles.yaml`, `platform-tenant.yml` and `scripts/smoke-contract.sh` unchanged (the
  `mcp` client already asks for `glpbuddy`, `record.read`, `record.write`, `catalog.read` with `groups: true`; the
  smoke keeps `list_catalog` with `catalog.read`). `MCP_ACCEPT_ACCESS_TOKENS` appears in no deployed configuration.
- **Where an entry came from:** column `source TEXT NOT NULL DEFAULT 'app' CHECK (source IN ('app', 'mcp'))` on
  `doses`, `weights`, `side_effects`, `intakes`; written at insert only, `app` when the caller's principal has
  `Session`, else `mcp`; on the wire `EntrySource` (`ENTRY_SOURCE_APP`, `ENTRY_SOURCE_MCP`). A tool has no argument that
  sets it.
- **The late-or-early question through MCP** stays pending (spec 7.3, 21): `LogDose` already never answers it and
  `AnswerLateDose` is not a tool; nothing in this plan answers it on a client's behalf.
- **The caveat:** `get_levels` and `get_home` results carry `level.disclaimer` with exactly "Estimated from the doses
  you logged and published averages for this medication. It is not a measurement of your body and not medical
  advice." (plan 6's `levelDisclaimer`; `customDisclaimer` beside it for a custom curve).
- **Descriptions** (spec 21): each says what the tool returns; each but `list_catalog` contains "the caller's own
  health record"; none contains "should", "must", "recommend", "advi", "ignore" or "you" (case-insensitive). Every
  argument of every tool, nested ones included, has a description from its field's leading comment.
- **No value in a log or an error** (AGENTS rule 4): no new log line; tool arguments and results are never logged
  (the kit's chain logs the procedure and the code only).
- **Words, unchanged** from `timeline.md`: "added through MCP".

## Review Focus

- **A client logs a dose two days late**: the dose settles that scheduled dose, its question stays pending, Home asks
  the person, and the usual day does not move until they answer. Test `TestLateDoseThroughMCPWaitsForThePerson` in
  Task 3.
- **The person corrects a client's entry in the app** (a weight typed in the wrong unit): it still says added through
  MCP, and an app entry edited stays `app`. Test `TestEditKeepsTheSource` in Task 2.
- **A client given `record.read` alone tries every write tool**: each answers `permission_denied` and no table gains a
  row. Test `TestReadScopeWritesNothing` in Task 3.
- **A client passes another person's ids** (a medication id to `log_dose`, an occurrence id to `skip_occurrence`): the
  error text equals an unknown id's, and neither record changes; no read tool returns the other person's ids or notes.
  Test `TestToolsReachOnlyTheCallersRecord` in Tasks 1 and 3.
- **A client sends arguments the way results write them**: `amountMinor` as the string `"250"` (protojson writes int64
  as strings in results, the schema wants a number), an extra `source: "app"`, a missing `measuredAt`: each is an
  `invalid_argument` tool error and nothing is written. Test `TestBadArgumentsNeverReachTheMethod` in Task 3.

---

### Task 1: The read tools

**Files:**
- Create: `api/cmd/glpbuddy-api/tools_test.go` (package `main`, the `add-mcp-tool` skill's place for a tenant's tool tests)
- Modify: `proto/glpbuddy/v1/glpbuddy.proto`, `gen/`, `ui/src/lib/gen/`

**Interfaces — Consumes:** the kit's `newServer(t) (*httptest.Server, *store.DB)`, `newMCPServer(t, db, roles)
*httptest.Server`, `mcpCall(t, srv, bearer, method string, params any) (int, json.RawMessage)`, `testInternalToken`;
`acl.LoadRoles(aclfiles.FS, "roles.yaml")`; `local.Create(ctx, db, username, password string, roles ...string)`;
`session.NewTokens(db).Create(ctx, userID, name string, scopes []string, ttl time.Duration) (token, id string, err
error)`; `mcp.LoadTools(apiv1.MCPTools)`; `apiv1.Methods`.

**Interfaces — Produces** (in `tools_test.go`, for Task 3):
- `type toolEnv struct{ db *store.DB; roles acl.RoleSet; mcp *httptest.Server; web apiv1connect.GlpbuddyServiceClient;
  sessions identityv1connect.SessionServiceClient }`; `newToolEnv(t *testing.T) toolEnv` — `newServer` and
  `newMCPServer` over the same database, so a web write and a tool read meet.
- `(e toolEnv) person(t *testing.T, username string, roles ...string) (userID, session string)` — `local.Create`,
  then `SignIn` with `testInternalToken` as `TestSignInGivesASessionForTheAPI` does.
- `asWeb[T any](session string, msg *T) *connect.Request[T]` — the internal token and `X-Session-Token`, as the UI server sends.
- `(e toolEnv) token(t *testing.T, userID string, scopes ...string) string` — an access token (the kit's tests run MCP
  with `AcceptAccessTokens: true`; Task 3 pins the OAuth path separately).
- `type toolResult struct{ Status int; IsError bool; Text string }`; `(e toolEnv) call(t *testing.T, token, tool string,
  args map[string]any) toolResult` — `tools/call` through `mcpCall`; `Text` the first content item's text (the
  response's protojson, or the error `"<code>: <message>"`); a JSON-RPC error (an unknown tool) reads as `IsError`
  with an empty `Text`.
- `type seeded struct{ MedicationID, DoseID, WeightID, SideEffectID, IntakeID, OccurrenceID, Note string }`;
  `(e toolEnv) seed(t *testing.T, session string) seeded` — through the web client: profile in `UTC`; Ozempic
  (`semaglutide-injection`, brand `Ozempic`); a weekly schedule anchored today at `00:00`, one open step of 250; a dose
  of 250 at its first due time at `thigh_left`; a weight of 80 000 g, a nausea entry and a 30 g protein intake now,
  each with `Note` (`"note of <username>"`); `OccurrenceID` the next pending one from `ListUpcoming`.
- `var specTools = map[string]string{…}` — tool name → permission; this task the eleven read tools and `list_catalog`.
- `toolArgs(s seeded, now time.Time) map[string]map[string]any` — one valid argument object per tool: `{}` for
  `get_home`, `list_doses`, `list_upcoming`, `get_sites`, `list_weights`, `list_side_effects`, `get_daily_intake`,
  `list_medications`, `list_catalog`; `{"range": "WEIGHT_RANGE_MONTH"}`, `{"range": "LEVEL_RANGE_MONTH"}`,
  `{"range": "INSIGHTS_RANGE_THREE_MONTHS"}` for the three ranged ones.
- `const levelCaveat` — the 8.4 sentence of the Global Constraints.

**The marks** (contract, each beside its existing `access` option; the kit names the tool):

| Method | `description` |
|---|---|
| `GetHome` | Returns the summary of the caller's own health record that glpbuddy's home page shows: each active medication's next scheduled dose, doses whose late-or-early question is unanswered, the suggested injection site, the estimated medication level over the last and next dosing interval with its fixed caveat, the latest weight with its change since the start and over 30 days, today's protein, calories and water with the daily targets, and the newest entries. |
| `ListDoses` | Lists the doses in the caller's own health record, newest first, a page at a time, optionally between two instants. Each has its medication id, the time taken, the amount in the unit's minor unit (micrograms for mg and mcg, thousandths for units and ml), the injection site, the note and the scheduled dose it settles. |
| `ListUpcoming` | Lists the pending scheduled doses in the caller's own health record, soonest first, a page at a time, for one medication or every one, optionally between two instants. Each has its id, medication id, due time and planned amount in the unit's minor unit. |
| `GetSites` | Returns the injection sites of the caller's own health record: for each of the eight sites whether it is in use, when it was last used and how many times, and the in-use site whose last injection is oldest, which glpbuddy suggests next for rotation. |
| `ListWeights` | Lists the weights in the caller's own health record, newest first, a page at a time, optionally between two instants. Each has the time measured, the value in grams and in hundredths of a pound, the unit it was typed in and the note. |
| `GetWeightSeries` | Returns the weight chart of a range from the caller's own health record: each day's last weight and 7-day trend, the dose amount of one medication in effect, the days that amount changes, the change over the range and per week, the goal weight and the distance to it, and BMI in tenths when a height is set. |
| `GetLevels` | Returns the estimated medication level from the caller's own health record over a range, one curve per medication: dose-equivalent amounts in the medication's minor unit, recorded and planned samples, the peak, trough and value now, the doses, the published half-life and time to peak with their citations, and the fixed sentence saying it is an estimate and not a measurement. Optionally the side effects in the range against the curves. |
| `ListSideEffects` | Lists the side effects in the caller's own health record, newest first, a page at a time, optionally between two instants. Each has the effect, the time, the severity, the note and the dose taken within 7 days before it; every page also counts each effect over the whole range. |
| `GetDailyIntake` | Returns each day's protein, calories and water totals from the caller's own health record over a range of dates in the caller's time zone, with the daily targets. |
| `GetInsights` | Returns counts and differences from the caller's own health record over a range: the weight change while each dose amount of one medication was in effect, injections and side effects by injection site, side effects by month and weekly intake averages. |
| `ListMedications` | Lists the medications in the caller's own health record, active ones first and archived ones when asked. Each has its id, name, route, unit, catalogue entry, first and last dose time and number of doses. |

**Field comments** (the input schema's descriptions; add a leading comment where a field reachable from a tool's
request has none, these words exactly):
`ListMedicationsRequest.include_archived` "Also list archived medications."; `page_token` of `ListDosesRequest`,
`ListUpcomingRequest`, `ListWeightsRequest`, `ListSideEffectsRequest` "The nextPageToken of the previous page; empty
for the first."; `GetWeightSeriesRequest.range` "WEEK, MONTH, THREE_MONTHS and SIX_MONTHS end today; SINCE_START starts
on the first dose, else the first weight."; `GetLevelsRequest.range` "TWO_WEEKS, MONTH, THREE_MONTHS and SIX_MONTHS end
now; ALL covers the whole record."; `GetInsightsRequest.range` "THREE_MONTHS (91 days) and SIX_MONTHS (182 days) end
today; SINCE_START starts on the first dose; CUSTOM uses fromDate and toDate." Task 3 adds the write tools' fields.

- [ ] **Step 1: write the failing tests** in `tools_test.go`:
  - `TestToolsAreTheSpecsList`: `mcp.LoadTools(apiv1.MCPTools)` holds exactly the names of `specTools`, each tool's
    `apiv1.Methods[tool.Method].Permission` equals its entry; `tools/list` through MCP with a member's `record.write`
    token lists exactly those names; `tools/call` of `erase_my_record`, `export_record`, `export_pdf`, `update_dose`,
    `delete_weight`, `answer_late_dose` and `get_timeline` is an error.
  - `TestToolMatrix` (spec 14): for every tool of `mcp.LoadTools` (a tool without a `toolArgs` row fails the test, as a
    method without a `recordCalls` row does), with each caller's own seed as arguments:
    member with `record.write` → no tool error; member with `record.read` → no tool error for `record:read` and
    `catalog:read` tools, `permission_denied` for `record:write` ones; member with `catalog.read` → only `list_catalog`
    succeeds, every other tool's text starts `permission_denied`; `admin` alone with a token of `record.read`,
    `record.write` and `catalog.read` → only `list_catalog` succeeds, every other `permission_denied`; an account holding
    `member` and `admin` with `record.write` → no tool error; a member disabled as `TestAccessMatrix` does → HTTP 401.
  - `TestToolArgumentsAreDescribed`: walking every tool's `input_schema` (into nested `properties` and `items`), each
    property has a non-empty `description`.
  - `TestToolDescriptions`: as the Global Constraints' "Descriptions" line.
  - `TestToolsReachOnlyTheCallersRecord` (Review Focus): ana and ben seeded; with ben's `record.write` token every read
    tool's text holds none of ana's `MedicationID`, `DoseID`, `WeightID`, `SideEffectID`, `IntakeID`, `OccurrenceID` or
    `Note`, and `list_doses` with ana's token holds her `DoseID`.
  - `TestLevelToolsCarryTheCaveat`: ana seeded; `get_levels` (`LEVEL_RANGE_MONTH`) and `get_home` results decode to a
    `level.disclaimer` equal to `levelCaveat`, beside a curve with samples.
- [ ] **Step 2: run them** — `go test ./api/cmd/glpbuddy-api/ -run 'Tool|Caveat'`; expected FAIL (one tool listed).
- [ ] **Step 3: mark the methods and add the comments**, then `go tool tenantkit gen`; `gen/glpbuddy/v1/mcp_tools.gen.json`
  lists the twelve tools.
- [ ] **Step 4: run** (after `. /opt/tkcodegen/env.sh` and `export
  GOPATH=/tmp/claude-0/s/371016738060/scratchpad/kit-dl/gopath PW_CHROMIUM=/opt/pw-browsers/chromium`):
  `go tool tenantkit gen` (no diff), `gofmt -l api` (empty), `go vet ./...`, `GOTOOLCHAIN=$(go env GOVERSION) go run
  honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...`, `go test -race -count=1 ./...`, `go tool tenantkit check`; all pass.
  Commit "The read tools" with `gen/` and `ui/src/lib/gen/`.

### Task 2: Where an entry came from

**Files:**
- Create: `api/internal/store/migrations/0009_entry_source.sql`, `api/internal/service/source_test.go`
- Modify: `proto/glpbuddy/v1/glpbuddy.proto`, `api/internal/store/doses.go`, `weights.go`, `sideeffects.go`,
  `intakes.go`, `api/internal/service/service.go`, `doses.go`, `weights.go`, `sideeffects.go`, `intakes.go`,
  `api/internal/service/exports_test.go`, `gen/`, `ui/src/lib/gen/`

**Interfaces — Consumes:** `principal.FromContext`; `store.LogDose`, `LogWeight`, `LogSideEffects`, `LogIntake`; the
four selects and scans; `doseMsg`, `weightMsg`, `sideEffectMsg`, `intakeMsg`.

**Interfaces — Produces:**
- Migration: for each of `doses`, `weights`, `side_effects`, `intakes`, `ALTER TABLE <t> ADD COLUMN source TEXT NOT
  NULL DEFAULT 'app' CHECK (source IN ('app', 'mcp'));` (every existing row was added in the app: until Task 3 no tool
  writes).
- Contract: `enum EntrySource { ENTRY_SOURCE_UNSPECIFIED = 0; ENTRY_SOURCE_APP = 1; ENTRY_SOURCE_MCP = 2; }`, comment
  "Where an entry was added: in glpbuddy, or by an MCP client (design spec 21)."; `EntrySource source` added as
  `Dose` field 11, `Weight` field 6, `SideEffect` field 8, `Intake` field 8, each with the comment "Where it was added;
  set when it is added, never changed." No request gains a field.
- Store: `const SourceApp = "app"`, `SourceMCP = "mcp"`; `Source string` in `store.Dose`, `store.Weight`,
  `store.SideEffect`, `store.Intake`; the four `Log*` insert it; the four selects read it and the scans fill it; no
  `Update*` writes it.
- Service: `sourceOf(ctx context.Context) string` in `service.go` (`store.SourceApp` when
  `principal.FromContext(ctx).Session`, else `store.SourceMCP`; its comment names the kit fact and Task 3's pin);
  `sourceMsg(s string) apiv1.EntrySource`; `LogDose`, `LogWeight`, `LogSideEffects` (every entry) and `LogIntake` set
  `Source: sourceOf(ctx)`; the four `…Msg` functions set `source`.

- [ ] **Step 1: write the failing tests** in `source_test.go`:
  - `TestEntriesAddedInTheAppAreFromTheApp`: through `newEnv` and a session, `logDose`, `logWeight`, `logEffects` (two
    effects) and `logIntake` → each response's `source` is `ENTRY_SOURCE_APP`; `GetTimeline` returns every entry `APP`
    (a skipped occurrence has no `source`); each table's row has `source = 'app'`.
  - `TestCallerWithoutASessionAddsMCPEntries`: a member's profile and medication made through the session; then
    `service.New(e.db, log)`'s `LogDose`, `LogWeight`, `LogSideEffects` and `LogIntake` called directly with
    `principal.NewContext(ctx, principal.Principal{Kind: principal.User, UserID: id, Roles: []string{"member"}})` →
    each response and each row `mcp`; the session's `GetTimeline` shows them `ENTRY_SOURCE_MCP` and the app's own entry
    `APP`.
  - `TestEditKeepsTheSource` (Review Focus): an `mcp` weight (as above) edited through the session with
    `UpdateWeight` (new value, new unit) → still `ENTRY_SOURCE_MCP`; an `mcp` dose moved with `UpdateDose` → still
    `MCP`; an app intake edited with `UpdateIntake` → still `APP`.
  - `exports_test.go`'s `TestExportRecordJSONHasEveryTable` also asserts the `doses`, `weights`, `side_effects` and
    `intakes` rows carry `source` `"app"`, and `schema_version` stays 1 (open question 5).
- [ ] **Step 2: run them** — `go test ./api/internal/service/ -run 'Source|Entries|Export'`; expected FAIL (no
  `Source` field).
- [ ] **Step 3: add the migration and the contract**, run `go tool tenantkit gen`.
- [ ] **Step 4: implement** the store and service changes above.
- [ ] **Step 5: run** Task 1's Step 4 commands; all pass (`TestEraseLeavesNoRow`, `TestRecordTablesAreEveryTenantTable`
  and plan 10's export tests unchanged). Commit "Entries record where they were added" with `gen/` and `ui/src/lib/gen/`.

### Task 3: The write tools

**Files:**
- Modify: `proto/glpbuddy/v1/glpbuddy.proto`, `api/cmd/glpbuddy-api/tools_test.go`, `gen/`, `ui/src/lib/gen/`

**Interfaces — Consumes:** Task 1's `toolEnv`, `seed`, `call`, `token`, `asWeb`, `specTools`, `toolArgs`; Task 2's
`EntrySource`; `mcp.NewGuard(sources []string, s mcp.Settings, accounts identity.ExternalAccounts, db *store.DB, roles
acl.RoleSet, tenant string, log *slog.Logger, opts ...mcp.GuardOption) (mcp.Guard, error)` and its `Authenticators`;
`session.NewTokens(db).Resolve(ctx, token) (principal.Principal, error)`.

**Interfaces — Produces:** `specTools` gains the five write tools (`record:write`); `toolArgs` gains: `log_dose` `{"dose":
{"medicationId": s.MedicationID, "takenAt": <now, RFC 3339>, "amountMinor": 250, "unlinked": true}}`; `log_weight`
`{"weight": {"measuredAt": <now>, "weight": {"grams": 80000}}}`; `log_side_effects` `{"builtin":
["BUILTIN_EFFECT_HEADACHE"], "occurredAt": <now>}`; `log_intake` `{"intake": {"proteinGrams": 20, "at": <now>}}`;
`skip_occurrence` `{"id": s.OccurrenceID}`.

**The marks:**

| Method | `description` |
|---|---|
| `LogDose` | Adds a dose to the caller's own health record and returns it: the medication's id as list_medications gives it, the time taken, the amount in the unit's minor unit (micrograms for mg and mcg, thousandths for units and ml), an optional injection site and note. The dose settles the scheduled dose it matches; when that was due more than 12 hours earlier or later, the dose's late-or-early question stays unanswered until the person answers it in glpbuddy. |
| `LogWeight` | Adds a weight to the caller's own health record and returns it: the time measured and the value as grams or as hundredths of a pound, with an optional note. |
| `LogSideEffects` | Adds side effects to the caller's own health record and returns them: one entry per built-in effect, or own effect id as list_side_effects gives it, all at one time, with one optional severity and note. |
| `LogIntake` | Adds one intake to the caller's own health record and returns it: protein in grams, calories in kilocalories, or water in millilitres or hundredths of a US fluid ounce, with its time and an optional note. |
| `SkipOccurrence` | Marks a pending scheduled dose in the caller's own health record as skipped, by its id as list_upcoming gives it, and returns it. A skipped dose does not advance the dose plan and sends no reminder. A skip cannot be undone. |

**Field comments** (where none exists, these words exactly): `LogDoseRequest.dose` "The dose taken.";
`DoseFields.medication_id` "The id of one of the caller's medications."; `DoseFields.amount_minor` "In the medication
unit's minor unit: micrograms for mg and mcg (0.25 mg is 250), thousandths for units and ml."; `note` of `DoseFields`,
`WeightFields`, `IntakeFields`, `LogSideEffectsRequest` "Optional; at most 500 characters."; `LogWeightRequest.weight`
"The weight measured."; `WeightFields.weight` "The value, in one of its two units."; `MassInput.grams` "Kilograms as
grams (80.5 kg is 80500)."; `MassInput.centi_pounds` "Pounds as hundredths (177.5 lb is 17750); stones are typed as
pounds."; `LogSideEffectsRequest.builtin` "Built-in effects felt."; `type_ids` "Ids of the caller's own effect
names."; `severity` "Optional; unspecified for none."; `LogIntakeRequest.intake` "The intake."; `IntakeFields.water`
"Water, in one of its two units."; `VolumeInput.millilitres` "Millilitres."; `VolumeInput.centi_fluid_ounces` "US fluid
ounces as hundredths (8 fl oz is 800)."; `SkipOccurrenceRequest.id` "The id of a pending scheduled dose."

- [ ] **Step 1: write the failing tests** in `tools_test.go` (`TestToolsAreTheSpecsList` and `TestToolMatrix` now cover
  seventeen tools through `specTools` and `toolArgs`):
  - `TestToolWritesAreMarkedMCP`: ana seeded through the web; with her `record.write` token `log_dose`, `log_weight`,
    `log_side_effects` and `log_intake` → each result's `source` is `ENTRY_SOURCE_MCP`; her web `GetTimeline` shows those
    four `MCP` and the seed's four `APP`; the rows hold `mcp` and `app` alike. This is the source rule through the kit's
    two real listeners.
  - `TestKitMarksOnlySessionsAsSessions` (spec 21's pin): `session.NewTokens(db).Resolve` of an access token → `Kind`
    user, `Session` false; and the provider's path: an `httptest.NewTLSServer` issuer serving
    `/.well-known/openid-configuration` (`{"issuer": <its URL>, "jwks_uri": <its URL>/jwks}`) and `/jwks` (one RSA 2048
    key, `kty` RSA, `kid` `k1`, `alg` RS256, `use` sig); `mcp.NewGuard(identitySources, mcp.Settings{OAuthIssuer:
    <its URL>, OAuthResource: "https://glpbuddy.example.test/mcp"}, identity.ProvisionAccounts, db, roles, "glpbuddy",
    log, func(c *mcp.OAuthConfig) { c.Client = issuer.Client() })`; a JWT with header `{"alg":"RS256","typ":"at+jwt",
    "kid":"k1"}` and claims `iss`, `aud` the resource, `sub` `sub-oauth`, `preferred_username` `oauth-mia`, `scope`
    `glpbuddy groups record.write`, `groups` `["glpbuddy", "glpbuddy-member"]`, `iat` now, `exp` now + 5 min, signed
    RS256 → `guard.Authenticators[0].Authenticate` gives `ok`, `Kind` user, roles holding `member`, `Session` false.
    (The web side is `TestToolWritesAreMarkedMCP`'s `APP` rows.)
  - `TestLateDoseThroughMCPWaitsForThePerson` (Review Focus): through the web, a profile in `UTC`, Ozempic and a weekly
    schedule anchored two days before today (UTC) at `00:00` with one open step of 250; `log_dose` now through MCP →
    the result's `dose.settles.id` is that occurrence and `dose.lateQuestion.state` is `LATE_STATE_PENDING`; the web
    `GetHome` lists the dose in `late_questions`; `GetSchedule`'s anchor date is unchanged.
  - `TestReadScopeWritesNothing` (Review Focus): ana seeded; with a `record.read` token every write tool's text starts
    `permission_denied`; afterwards each of her entry tables and her occurrences hold what they held before (row counts
    and the skipped count).
  - `TestToolsReachOnlyTheCallersRecord` (Review Focus) gains: with ben's token, `log_dose` with ana's `MedicationID`
    and `skip_occurrence` with ana's `OccurrenceID` give exactly the text the same tool gives for the id `no-such-id`
    (a `not_found` error); ana's doses and pending occurrences are unchanged and ben's record gains nothing.
  - `TestBadArgumentsNeverReachTheMethod` (Review Focus): `log_dose` with `"amountMinor": "250"`; `log_dose` with a
    valid `dose` and `"source": "app"` → text `invalid_argument: unknown argument "source"`; `log_weight` without
    `measuredAt`; each is a tool error starting `invalid_argument`, and ana's doses and weights are unchanged.
- [ ] **Step 2: run them** — `go test ./api/cmd/glpbuddy-api/ -run 'Tool|Late|Scope|Bad|Kit'`; expected FAIL (no write
  tool).
- [ ] **Step 3: mark the methods and add the comments**, then `go tool tenantkit gen`; the generated list holds seventeen
  tools.
- [ ] **Step 4: run** Task 1's Step 4 commands; all pass. Commit "The write tools" with `gen/` and `ui/src/lib/gen/`.

### Task 4: The timeline says "added through MCP"

**Files:**
- Create: `ui/e2e/mcp.spec.ts`
- Modify: `ui/src/lib/server/records.ts`, `ui/src/lib/server/weights.ts`, `ui/src/lib/server/sideEffects.ts`,
  `ui/src/lib/server/intakes.ts`, `ui/src/routes/(app)/timeline/+page.svelte`

**Interfaces — Consumes:** Task 2's `EntrySource` and the `source` fields in `ui/src/lib/gen/`; `freshMember`,
`addMedication`, `hydrated`.

**Interfaces — Produces:** `DoseView` gains `mcp: boolean`; `weightView`, `sideEffectView` and `intakeView` return
`mcp: boolean` too (each `x.source === EntrySource.MCP`). The timeline's dose, weight, side-effect and intake rows
append `' · added through MCP'` to their text when `mcp` is true, inside the row's link; skipped rows, Home's "Latest
entries" and every edit form are unchanged (the page specs say it of the timeline only).

The kit's end-to-end harness (`scripts/ui-e2e.sh`, kit-owned) starts the API without `MCP_ACCEPT_ACCESS_TOKENS`, and
its stub provider issues opaque access tokens over plain http, which the MCP listener cannot verify (its JWKS must be
https). So no e2e test can write through MCP; Tasks 2 and 3 prove the marking, and this test sets a row's `source` the
way the MCP listener would leave it.

- [ ] **Step 1: write the failing test** `ui/e2e/mcp.spec.ts`:
  - a helper `markAddedThroughMcp(table: 'doses' | 'weights' | 'side_effects' | 'intakes', id: string)`: `DatabaseSync`
    from `node:sqlite` on `join(process.env.DATA_DIR, 'glpbuddy.db')` (exported by `scripts/ui-e2e.sh`), `PRAGMA
    busy_timeout = 5000`, `UPDATE <table> SET source = 'mcp' WHERE id = ?`, closed after; the test fails, naming
    `DATA_DIR`, when it is unset.
  - `an entry added through MCP says so on the timeline`: `freshMember`; `addMedication(page, 'Ozempic (semaglutide,
    injection)', '0.25 mg')`; a dose, a weight, a side effect and an intake logged through their pages, as
    `doses.spec.ts`, `weight.spec.ts`, `side-effects.spec.ts` and `intake.spec.ts` do; the weight's and the side
    effect's ids read from their timeline links (`/weight/<id>`, `/side-effects/<id>`) and marked; on `/timeline` the
    weight row's link name matches `/Weight · .+ · added through MCP$/`, the side-effect row's ends "· added through MCP", and the dose
    and intake rows do not contain "added through MCP"; then the dose and intake are marked and, reloaded, both rows end
    "· added through MCP".
  - `the marked timeline passes axe`: the page above at 390 and 1280 px, as `doses.spec.ts`'s `axeClean` does.
- [ ] **Step 2: run it** — `cd ui && pnpm test:e2e --grep -i "through MCP|marked timeline"`; expected FAIL (no words).
- [ ] **Step 3: implement** the views and the timeline rows.
- [ ] **Step 4: run** `pnpm check` and `pnpm test:e2e`; expected PASS, the no-JS project included.
- [ ] **Step 5: commit** "The timeline says added through MCP".

### Task 5: Verify

- [ ] On the branch: `. /opt/tkcodegen/env.sh`, `export GOPATH=/tmp/claude-0/s/371016738060/scratchpad/kit-dl/gopath
  PW_CHROMIUM=/opt/pw-browsers/chromium`; `gofmt -l api` (empty), `go vet ./...`, staticcheck as above,
  `go test -race -count=1 ./...`, `go tool tenantkit gen` (no diff), `go tool tenantkit check`,
  `scripts/platform-manifest-test.sh`, `cd ui && pnpm check && pnpm test:e2e`. Also: `git diff e5273fb -- go.mod go.sum
  ui/package.json ui/pnpm-lock.yaml api/acl/roles.yaml platform-tenant.yml scripts/` is empty; `grep -c mcp_tool
  proto/glpbuddy/v1/glpbuddy.proto` prints 17; `grep -rn MCP_ACCEPT_ACCESS_TOKENS platform-tenant.yml` prints nothing.
- [ ] No push, pull request or merge (the coordinator's). The pull request lists the seventeen tools with their
  scopes, states that `MCP_ACCEPT_ACCESS_TOKENS` stays unset, and its **Deviations from the design** section lists the
  open questions above with the defaults taken, until the owner answers them; under open question 1 it adds, for the
  owner to accept with the threat model, "An MCP client with `record.write` can write a note that a spreadsheet opening
  the CSV export may treat as a formula; the export keeps it as stored." Release note: image content changed in `api/`
  sources (a migration, the contract and its generated code) and `ui/` sources; no Dockerfile or dependency change;
  `platform-tenant.yml` unchanged; the platform still needs its pins bumped and a deploy, after which an MCP client of
  the `mcp` OIDC client can call the tools (spec 15's **(verify)** of the provider issuing the scopes still holds).
