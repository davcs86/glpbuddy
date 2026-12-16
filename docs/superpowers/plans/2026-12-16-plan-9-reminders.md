# Plan 9: Reminders — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A due dose reminds the person: "Dose due" by Web Push to every device they turned on, and by ntfy when the
server has it, sent once, retried per target, never more than 30 minutes late, cancelled by a dose or a skip; a
Notifications page turns devices and ntfy on and off; disabling, unlinking or erasing a person removes their devices
and topic.

**Architecture:** Two pure packages send: `api/internal/webpush` (VAPID per RFC 8292, payload encryption per RFC 8291,
with the standard library) and `api/internal/ntfy`. Migration `0007_notifications.sql` adds `push_subscriptions` and
`ntfy_topics`, managed by six additive methods (spec 6.4's Reminders group) and emptied by the role-loss hook.
Migration `0008_reminder_deliveries.sql` adds one row per occurrence, reminder and target, which the worker
(`api/internal/reminders`, a task of `api/internal/tasks/tasks.go`) opens, claims, sends and settles every 30 seconds
after syncing every schedule (plan 4's `store.SyncAll`); two health checks join the API's `/healthz`. The per-schedule
settings (`remind`, `second_reminder_hours`) are stored and edited since plan 4; this plan only reads them. The UI adds
`/notifications` and the service worker's `push` and `notificationclick` handlers.

**Tech Stack:** as plan 1 (tenantkit v1.4.1, Go 1.27.4, SvelteKit with the Node adapter, SQLite). No new Go module and
no new npm package (open question 1).

**Spec:** `docs/superpowers/specs/2026-12-09-glpbuddy-design.md` — G11; 5.5 (erasure removes push and ntfy rows); 5.6
(the role-loss hook; the worker skips a disabled person); 6.3 (`push_subscriptions`, `ntfy_topics`, the occurrences'
reminder state); 6.4 (Reminders group); 6.5 and 7.3 (occurrences; Home and the worker read the same rows); 11 (all);
13.3 (`VAPID_*`, `GLPB_ALLOW_FAKE_PUSH`, `NTFY_*`, the refusals, the two health checks); 13.4; 14 (reminder and
role-loss tests, `SMOKE_ENV`); 15 (plan 9's manifest additions); 18 (push services and ntfy, residual 5); 19 item 11
(ntfy supported, none in the manifest); 21 (the reminder methods are never tools). Page spec
`docs/plans/ui/pages/notifications.md`; `schedule.md`'s "Remind me" (built in plan 4); `docs/platform/manifest-additions.md`
(Plan 9). Not 10–12.

**What this plan stands on:** plans 1 and 3–8 as merged on `claude/plan-9-reminders` (`fc4b2ec`). The names quoted
below (`store.SyncAll`, `store.RecordTables`, `inTx`, `newID`, `nullable`, `service.Option`, `WithClock`, `invalid`,
`notFound`, `instant`, `rpc.Refuse`; tests' `newEnv`, `serve`, `signIn`, `as`, `clock`, `scheduleEnv`, `put`, `putReq`,
`upcoming`, `dueAt`, `addMed`, `catalogMed`, `logDose`, `doseAt`, `linkSSO`, `populate`, `recordCalls`, `rowsOf`;
`tasks.List(svc *service.Service, d app.Deps) ([]app.Task, []health.Check, error)`, `hooks.RoleLoss`; the UI's `glp`,
`codeOf`, `noStore`, `profileOrRedirect`, `formatDay`, `freshMember`, `hydrated`) are as of that commit. If one differs
when a task starts, stop and report rather than adapt.

## Open questions for the owner

The design and the page spec are silent or disagree on the items below (AGENTS rule 13). The plan follows each
**recommended default** so execution can proceed; a "no" changes only the named task.

1. **Web Push library.** Options: (a) the standard library (`crypto/ecdh`, `crypto/ecdsa`, `crypto/hkdf`, AES-GCM),
   as HBT's `api/internal/push`, which this design's section 11 copies; (b) `github.com/SherClockHolmes/webpush-go`
   (pinned to its latest release by `go get`, recorded in the PR), which brings `golang-jwt/jwt` with it. **Recommended
   (a):** no new module, the RFC 8291 Appendix A vector pins it, and the sender keeps its own dial-time address check
   (question 7). (Task 1.)
2. **Where reminder state lives.** Spec 6.3 puts "reminder state and attempts" on `occurrences`, but spec 11 retries
   each target on its own, which one state per occurrence cannot hold. **Recommended:** a table `reminder_deliveries`,
   one row per (occurrence, its due time, first or second reminder, channel, target); `occurrences` is unchanged. It is
   a record table (erased with the person). Whether plan 10's export includes it is plan 10's question; this plan's
   recommendation is no (it is a delivery log, not something the person recorded). (Task 3.)
3. **Durations and caps the spec does not give**, HBT's values, in `constants.go`: retries after 30 s, 2 min and
   10 min, then `failed` (a later `Retry-After` wins, within the window); 10 s per push or ntfy request; 2 s to store an
   outcome after shutdown began; a VAPID token valid 12 h (RFC 8292 allows 24); 10 devices per person; 4 sends at
   once; 4 KiB read of a push service's answer. The push `TTL` is the time left in the 30-minute window (derived, no
   constant). (Tasks 1–3.)
4. **The second reminder's window.** Spec 11 says "a fixed number of hours after the first" and "not sent within 30
   minutes of its due time is never sent late". **Recommended:** the second reminder is due at due time + N hours, sent
   only while the occurrence is still `pending`, and like the first never more than 30 minutes after its own time.
   (Task 3.)
5. **Reading the second health check** ("no due reminder is still unsent 15 minutes after its due time (or none
   failed in the last 15 minutes)"). **Recommended:** it fails while a delivery is `pending` or `sending` 15 minutes
   or more after its reminder time, or while one ended `failed` or `expired` in the last 15 minutes; `gone` (404/410),
   `cancelled` and `unconfirmed` never fail it. (Task 3.)
6. **A restart mid-send.** **Recommended:** a delivery left `sending` (the process stopped before the answer was
   stored) becomes `unconfirmed` at the next start and is never sent again: spec 14 asks for no duplicate, so a
   possibly-missed reminder is preferred to a possible second one. (Task 3.)
7. **Which push endpoints the API will call** (spec silent; the threat model lists push services as the only
   outbound push target). **Recommended, as HBT:** registration accepts only an `https:` URL whose host is a DNS name
   (no IP literal, no `localhost` or `*.localhost`, no user info, no port but 443, at most 2048 characters), and the
   sender's dialer refuses any address that is not global unicast (loopback, private, link-local, unique-local,
   100.64.0.0/10, multicast, unspecified), so a name resolving inward is never called. (Tasks 1, 2.)
8. **A browser two people use.** One row per (person, endpoint): registering never changes another person's row
   (AGENTS rule 1), so a browser where both turned reminders on gets both people's "Dose due" until one turns off or
   the push service answers 410. The alternative, moving the endpoint to the latest person, writes to another person's
   record. Signing out removes nothing (spec 5.5/5.6 name erasure, disabling and unlinking only), and the page adds no
   sentence about it (the page spec has none). Turn off and Remove delete the person's row only; the browser's subscription
   is left for anyone else on it. **Recommended as written.** (Task 2.)
9. **The device label.** **Recommended:** the UI server derives it from the `User-Agent` with the kit's closed set of
   words ("Chrome on Android", "Safari on iPhone", "Browser"), copied from the kit's `device-label.ts`, which
   `@hom3lab/tenant-kit-server` does not export; never typed, never the agent string itself. (Task 4.)
10. **Which device is "This device".** **Recommended:** the UI server keeps the id `RegisterPushDevice` returns in an
    HttpOnly cookie `glpbuddy_push_device` (path `/notifications`, `SameSite=Lax`, `Secure` over https, 400 days, the
    browsers' cap); the row reads "On" when that id is among the person's devices and, with JavaScript, the browser
    still holds a push subscription. (Task 4.)
11. **What an ntfy message carries.** Spec 13.3 gives the API no origin for ntfy. **Recommended:** the body "Dose due",
    `Title: Dose due` (without it ntfy shows the topic's address as the title), and `Click: <VAPID_SUBJECT>/` when Web Push is configured, no
    click address otherwise. (Tasks 1, 3.)
12. **`SMOKE_ENV`.** Spec 14 sets `GLPB_ALLOW_FAKE_PUSH=1` and a throwaway VAPID pair. **Recommended:** also
    `NTFY_URL=https://ntfy.invalid` and `NTFY_TOPIC_PREFIX=glpbuddy`, so the end-to-end run covers the ntfy states;
    no test person there has both a topic and a due reminder, so nothing is published. (Tasks 3, 4.)
13. **Reads keep syncing.** Plan 4 made `GetHome`, `GetSchedule`, `ListUpcoming` and `MatchDose` sync occurrences
    "until plan 9's worker exists". **Recommended:** keep them; the worker syncs as well. Removing them would let Home
    show a row up to 30 s stale and rewrite plan 4's tests. (Task 3.)
14. **Words the page spec lacks.** **Recommended:** blocked by the browser: "Notifications are blocked for this site.
    Allow them in your browser's site settings, then reload this page."; a browser without Web Push, or no JavaScript:
    "This browser can't show reminders. Due doses still show on Home."; no device: "No device has reminders on.";
    the device refusals "You can turn reminders on for up to 10 devices. Remove one first." and "Couldn't turn on
    reminders on this device."; toasts "Reminders on for this device", "Reminders off for this device", "Device
    removed", "ntfy on", "New topic made", "ntfy off", "Topic copied"; [Remove]'s accessible name "Remove {label}" (it
    starts with the visible word); [New topic] without a confirm (the page spec shows none); navigation entry
    "Notifications" after "Sites". (Task 4.)

## Global Constraints

- Everything in plans 1 and 3–8's Global Constraints. The contract is additive; migrations 0001–0006 are not edited
  (new: `0007_notifications.sql`, `0008_reminder_deliveries.sql`); every new table holding `user_id` is in
  `store.RecordTables` and references `users (id) ON DELETE CASCADE`.
- **The words a reminder carries**: Web Push payload and ntfy body are the UTF-8 bytes `Dose due`; the service worker
  shows the fixed title "Dose due" with no body whatever the payload, and opens `/` (spec 11; AGENTS rule 4).
- **Spec values** (`constants.go`): `ReminderTick = 30 * time.Second`; `ReminderWindow = 30 * time.Minute` (never sent
  later); `ReminderTickStale = 60 * time.Second`; `ReminderUnsentStale = 15 * time.Minute`; `NtfyTopicRandomLen = 22`.
  Open question 3's: `ReminderRetryDelays = []time.Duration{30 * time.Second, 2 * time.Minute, 10 * time.Minute}`,
  `PushSendTimeout = 10 * time.Second`, `NtfySendTimeout = 10 * time.Second`, `ReminderSettleTimeout = 2 * time.Second`,
  `PushJWTLifetime = 12 * time.Hour`, `MaxPushDevices = 10`, `ReminderSendConcurrency = 4`,
  `OutboundResponseMaxBytes = 4096`.
- **When a reminder is due**: an occurrence `pending`, its schedule `remind = 1` and not paused, its person not
  disabled; the first at `due_at`, the second at `due_at + second_reminder_hours` (when > 0); each sent only in
  `[time, time + ReminderWindow)` (open question 4). A dose that settles the occurrence, a skip, a pause, `remind`
  turned off, a changed second-reminder time or a moved due time cancels what is not yet sent; a moved due time opens
  reminders for the new time.
- **Outcomes**: 2xx sent; push 404 or 410 deletes that subscription (`gone`); 429, 5xx or a network error retries per
  `ReminderRetryDelays`; any other answer `failed`; ntfy 401 or 403 `failed`, not retried, logged once per tick as a
  configuration fault with the status and no topic.
- **Configuration** (spec 13.3, read in `tasks.List` from `d.Getenv`, refusing to start with an error that names the
  variable and never its value): both `VAPID_PRIVATE_KEY` (43 base64url characters, a P-256 scalar) and
  `VAPID_SUBJECT` (an `https:` URL with a host and no user info, query or fragment), or neither; `GLPB_ALLOW_FAKE_PUSH`
  unset or `1`, and `1` only with the VAPID pair; `NTFY_URL` (an `http:` or `https:` URL with a host) needs
  `NTFY_TOPIC_PREFIX` (`^[a-z0-9-]{1,32}$`); `NTFY_TOKEN`, `NTFY_TOPIC_PREFIX` and `NTFY_PUBLIC_URL` (an `http:` or
  `https:` URL) are refused while `NTFY_URL` is unset. Web Push is on with the VAPID pair; ntfy with `NTFY_URL`.
- **The role-loss hook** (`hooks.RoleLoss`) deletes the person's `push_subscriptions` and `ntfy_topics` rows through
  `tx` and nothing else, whatever the roles; it is safe to run twice. With `identity: [local, sso]` the kit calls it
  when a person is disabled or their last single sign-on identity is unlinked **(kit)**.
- **Never logged, never in an error or a response other than the person's own settings**: an endpoint, `p256dh`,
  `auth`, a topic, a VAPID key, a token, the payload. glpbuddy's reminder lines carry the delivery, occurrence and
  person ids, the channel, the outcome, the HTTP status, the attempt and the duration.
- **Shutdown**: `Worker.Run` returns `nil` once its context ends; an in-flight request is cancelled with it, and an
  outcome is stored under `context.WithoutCancel` with `ReminderSettleTimeout`, inside the kit's 8 s budget.
- The six methods carry no `mcp_tool` mark (spec 21). Reads `record:read`, writes `record:write`.
- **Words, unchanged** from `notifications.md`: "Notifications", "This device", "Off", "Turn on reminders on this
  device", "On · {label}", "Turn off", "A reminder says "Dose due" and nothing more. It never shows a medication or an
  amount.", "Your devices", "{label} · added {date}", "Remove", "Which doses remind you is set on each medication's
  schedule.", "Medications", "ntfy", "Turn on", "On: server {address} · topic {topic}", "Copy", "New topic",
  "Reminders by notification are not set up on this server. Due doses still show on Home.", "Add glpbuddy to your Home
  Screen first, then open it from there and turn reminders on." Words the page spec lacks are open question 14's.

## Review Focus

- **A shared browser**: ana and ben register the same endpoint; ben's Turn off removes his row only, ana's devices and
  reminders are unchanged, and neither learns the other exists. Test `TestSameEndpointTwoPeople` in Task 2.
- **An endpoint pointing inward** (`https://10.0.0.5/x`, `https://localhost/x`, or a name that resolves to 127.0.0.1)
  never receives a request: the first two are refused `push_endpoint` at registration, the third by the dialer. Tests
  `TestRegisterPushDeviceRules` in Task 2 and `TestSendRefusesNonPublicAddresses` in Task 1.
- **A due time edited after its first reminder went out** (today's 09:00 moved to 18:00): the 09:00 delivery stays
  sent, 18:00 reminds again, and nothing is sent twice for one time. Test `TestMovedOccurrenceRemindsAtItsNewTime` in
  Task 3.
- **A browser holding a subscription made with another server key** (the VAPID secret was regenerated): Turn on
  unsubscribes it and subscribes with the page's key instead of failing. E2e `a subscription made with an earlier
  server key is replaced` in Task 4.
- **Shutdown during a hanging send**: `Run` returns within 3 s of cancellation, and the restarted worker never sends
  that delivery again. Tests `TestRunStopsPromptlyWithAHangingPushService` and `TestNoDuplicateAfterRestartMidSend` in
  Task 3.

---

### Task 1: The Web Push and ntfy senders

**Files:**
- Create: `api/internal/webpush/vapid.go`, `encrypt.go`, `send.go`, `recorder.go`, `vapid_test.go`, `encrypt_test.go`,
  `send_test.go`; `api/internal/ntfy/publish.go`, `publish_test.go`
- Modify: `api/internal/constants/constants.go` (`PushSendTimeout`, `NtfySendTimeout`, `PushJWTLifetime`,
  `OutboundResponseMaxBytes`)

**Interfaces — Consumes:** nothing from this plan.

**Interfaces — Produces:**
- `webpush.ParsePrivateKey(s string) (*ecdsa.PrivateKey, error)` — 43 unpadded base64url characters of a non-zero
  P-256 scalar (`ecdsa.ParseRawPrivateKey`); the error never echoes `s`.
- `webpush.PublicKey(k *ecdsa.PrivateKey) string` — the 65-byte uncompressed point, unpadded base64url (87 characters).
- `webpush.ValidSubject(s string) bool`; `webpush.ValidEndpoint(endpoint string) bool` (open question 7's syntax).
- `webpush.ParseKeys(p256dh, auth string) (*ecdh.PublicKey, []byte, error)` — base64url with or without padding; a
  P-256 point (`ecdh.P256().NewPublicKey`) and 16 bytes.
- `type Signer`; `webpush.NewSigner(k *ecdsa.PrivateKey, subject string) (*Signer, error)`; `(*Signer)
  Authorization(endpoint string, now time.Time) (string, error)` → `vapid t=<JWT>, k=<PublicKey>`, the JWT ES256
  (`{"typ":"JWT","alg":"ES256"}`, claims `aud` the endpoint's origin, `exp` now + `PushJWTLifetime`, `sub` the subject,
  signature the raw 64-byte r‖s).
- `encrypt(plaintext []byte, ua *ecdh.PublicKey, auth []byte, as *ecdh.PrivateKey, salt []byte) ([]byte, error)`
  (unexported) — RFC 8291 sections 3–4 with RFC 8188 `aes128gcm`, one record, rs 4096, the `0x02` delimiter; `Send`
  calls it with a fresh key pair and salt.
- `type Subscription struct{ Endpoint, P256dh, Auth string }`; `type Outcome int` with `Sent = iota + 1`, `Gone`,
  `Retry`, `Failed`; `type Result struct{ Outcome Outcome; Status int; RetryAfter time.Duration }` (no text);
  `type Sender interface{ Send(ctx context.Context, sub Subscription, payload []byte, ttl time.Duration) Result }`.
- `webpush.NewSender(sig *Signer, now func() time.Time, opts ...Option) Sender` — POST with `Content-Encoding:
  aes128gcm`, `Content-Type: application/octet-stream`, `TTL` (whole seconds, at least 1), `Urgency: high`,
  `Authorization`; no redirects; reads at most `OutboundResponseMaxBytes`; `PushSendTimeout` per request; its dialer
  resolves the host and refuses any address that is not global unicast before connecting. Options:
  `WithHTTPClient(c *http.Client) Option` (tests only: replaces the client and its dialer) and `WithResolver(r
  Resolver) Option` with `type Resolver interface{ LookupNetIP(ctx context.Context, network, host string)
  ([]netip.Addr, error) }`. A `Retry-After` of seconds or an HTTP date sets `RetryAfter`.
- `type Recorder struct` — a `Sender` that records and answers `Sent`; `(*Recorder) Count() int`. For
  `GLPB_ALLOW_FAKE_PUSH=1`.
- `ntfy.New(baseURL, token, click string, opts ...Option) *Publisher`; `ntfy.WithHTTPClient(c *http.Client) Option`;
  `(*Publisher) Publish(ctx context.Context, topic string) Result` → POST `<baseURL>/<topic>` with the body `Dose due`,
  `Authorization: Bearer <token>` when a token is set, `Click: <click>` when non-empty, `NtfySendTimeout`;
  `type ntfy.Outcome` (`Sent = iota + 1`, `Retry`, `Failed`); `type ntfy.Result struct{ Outcome Outcome; Status int;
  RetryAfter time.Duration; ConfigFault bool }` (401/403).

- [ ] **Step 1: write the failing tests.**
  - `encrypt_test.go`: `TestEncryptMatchesRFC8291Example` — the plaintext, the user agent's keys, `auth`, the
    application server's key pair and the salt of RFC 8291 Appendix A, copied verbatim from the RFC, give exactly its
    encrypted body; `TestEncryptRoundTrip` — a test-only `decrypt` with the user agent's private key returns the
    plaintext `Dose due`.
  - `vapid_test.go`: `TestParsePrivateKey` (a generated key round-trips through `PublicKey`; 42 and 44 characters,
    `=` padding, a non-base64url character and the zero scalar are errors whose text holds none of the input);
    `TestValidSubject` (`https://glpbuddy.example` and `https://glpbuddy.example/` true; `http://…`,
    `mailto:a@b.example`, `https://u@glpbuddy.example`, `https://glpbuddy.example/?q`, `…#f`, `""` false);
    `TestValidEndpoint` (`https://fcm.googleapis.com/fcm/send/x` true; `http://push.example/x`,
    `https://10.0.0.5/x`, `https://[::1]/x`, `https://localhost/x`, `https://a.localhost/x`, `https://u@push.example/x`,
    `https://push.example:8443/x`, 2049 characters false); `TestSignerAuthorization` (for endpoint
    `https://push.example/send/x` at a fixed instant: the header, `aud` `https://push.example`, `exp` instant + 12 h,
    `sub`, the signature verifying with the key's public half, `k=` equal to `PublicKey`); `TestParseKeys` (padded
    and unpadded keys from a generated pair accepted; 64 bytes, an off-curve point and a 15-byte `auth` refused).
  - `send_test.go`, against `httptest.NewTLSServer` with `WithHTTPClient(srv.Client())`: `TestSendHeadersAndBody`
    (the request's headers as above, `TTL` "1800" for 30 minutes and "1" for 10 ms, the body decrypting to the
    payload); `TestSendClassifies` (201 Sent; 404 and 410 Gone; 429 with `Retry-After: 120` Retry 2 min; 503 with an
    HTTP date Retry; 400 and 403 Failed; a closed server Retry; a 302 Failed and not followed);
    `TestSendRefusesNonPublicAddresses` (the default client with a `WithResolver` answering 127.0.0.1, 10.0.0.1,
    100.64.0.1, 169.254.1.1, ::1 and fd00::1 for `push.example`: Failed, and a server listening on 127.0.0.1 counts no
    request); `TestSendHonoursTheContext` (a server that never answers, a context cancelled after 50 ms: Retry within
    1 s).
  - `publish_test.go`: `TestPublish` (path `/glpb-abc`, body `Dose due`, `Authorization: Bearer tk`, `Click:
    https://glpbuddy.example/`; without a token no `Authorization`, without a click no `Click`); `TestPublishClassifies`
    (200 Sent; 429 and 503 Retry; 401 and 403 Failed with `ConfigFault`; 404 Failed without it; a closed server Retry).
- [ ] **Step 2: run them** — `go test ./api/internal/webpush/... ./api/internal/ntfy/...`; expected FAIL (no package).
- [ ] **Step 3: implement** the two packages and the constants.
- [ ] **Step 4: run** (after `. /opt/tkcodegen/env.sh` and `export
  GOPATH=/tmp/claude-0/s/371016738060/scratchpad/kit-dl/gopath PW_CHROMIUM=/opt/pw-browsers/chromium`): `gofmt -l api`
  (empty), `go vet ./...`, `GOTOOLCHAIN=$(go env GOVERSION) go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...`,
  `go test -race -count=1 ./api/internal/webpush/... ./api/internal/ntfy/...`; all pass; `go.mod` unchanged.
- [ ] **Step 5: commit** "Web Push and ntfy senders".

### Task 2: Devices, topics and their removal in the API

**Files:**
- Create: `api/internal/store/migrations/0007_notifications.sql`, `api/internal/store/notifications.go`,
  `api/internal/service/notifications.go`, `api/internal/service/notifications_test.go`
- Modify: `proto/glpbuddy/v1/glpbuddy.proto`, `api/internal/store/store.go` (`RecordTables`),
  `api/internal/service/service.go`, `api/internal/hooks/roleloss.go`, `api/internal/constants/constants.go`
  (`MaxPushDevices`, `NtfyTopicRandomLen`), `api/internal/service/service_test.go` (`serve`, `recordCalls`,
  `populate`), `api/internal/service/medications_test.go` (`TestOtherPersonsIdsAreNotFound`), `gen/`, `ui/src/lib/gen/`

**Migration** `0007_notifications.sql` (STRICT, `created_at`, `updated_at`):
- `push_subscriptions (id TEXT PRIMARY KEY, user_id → users ON DELETE CASCADE, label TEXT NOT NULL, endpoint TEXT NOT
  NULL, p256dh TEXT NOT NULL, auth TEXT NOT NULL, UNIQUE (user_id, endpoint))`.
- `ntfy_topics (user_id TEXT PRIMARY KEY → users ON DELETE CASCADE, topic TEXT NOT NULL UNIQUE)`.
- `RecordTables` gains `push_subscriptions` and `ntfy_topics` (before `profiles`).

**Interfaces — Consumes:** Task 1's `ValidEndpoint`, `ParseKeys`.

**Interfaces — Produces:**
- Contract, after `GetDailyIntake`, each with a one-line comment saying what it returns or changes on the caller's own
  record, no `mcp_tool`:
  - `message PushDevice { string id = 1; string label = 2; google.protobuf.Timestamp added_at = 3; }` — no endpoint, no
    keys.
  - `GetNotificationSettings({}) → {bool push_available = 1; string vapid_public_key = 2; repeated PushDevice devices
    = 3; bool ntfy_available = 4; string ntfy_server = 5; string ntfy_topic = 6;}` (`record:read`; devices oldest
    first; `ntfy_topic` empty when off or when ntfy is not configured).
  - `RegisterPushDevice({string endpoint = 1 [1..2048, prefix "https://"]; string p256dh = 2 [1..128]; string auth = 3
    [1..64]; string label = 4 [1..40]}) → {PushDevice device = 1}` — the caller's row for that endpoint is updated
    (keys, label; same id and `added_at`), else created. Refusals: push not configured `failed_precondition
    push_unavailable`; `!ValidEndpoint` `invalid_argument push_endpoint`; keys `invalid_argument push_keys`; an 11th
    device `failed_precondition too_many_devices`.
  - `RemovePushDevice({string id = 1 [1..64]}) → {}` — another person's or no row `not_found`.
  - `EnableNtfy({}) → {string topic = 1}` (an existing topic is kept); `RegenerateNtfyTopic({}) → {string topic = 1}`
    (none yet `failed_precondition ntfy_off`); both refuse `failed_precondition ntfy_unavailable` without ntfy.
    `DisableNtfy({}) → {}` deletes any topic, always succeeds.
  - A topic is `<prefix>-` and `NtfyTopicRandomLen` characters of `[0-9A-Za-z]` from `crypto/rand` by rejection
    sampling (uniform).
- `service.Notifications struct{ VAPIDPublicKey, NtfyServer, NtfyTopicPrefix string }` (push on when
  `VAPIDPublicKey != ""`, ntfy when `NtfyTopicPrefix != ""`); `service.WithNotifications(n Notifications) Option`;
  `(*Service) SetNotifications(n Notifications)` — called by `tasks.List` before any listener serves.
- Store (`notifications.go`): `PushDevice{ID, Label, Endpoint, P256dh, Auth string; CreatedAt int64}`;
  `PutPushDevice(ctx, db, userID string, d PushDevice, max int, now time.Time) (PushDevice, error)`
  (`ErrTooManyDevices`); `ListPushDevices(ctx, db, userID string) ([]PushDevice, error)`; `DeletePushDevice(ctx, db,
  userID, id string) error` (`sql.ErrNoRows`); `NtfyTopic(ctx, db, userID string) (string, error)` ("" for none);
  `PutNtfyTopic(ctx, db, userID, topic string, now time.Time) error`; `DeleteNtfyTopic(ctx, db, userID string) error`;
  `RemoveNotifications(ctx context.Context, tx *sql.Tx, userID string) error`.
- `hooks.RoleLoss` calls `store.RemoveNotifications(ctx, tx, userID)`.
- Test helpers: `serve` prepends `service.WithNotifications(testNotifications)` (a generated key's `PublicKey`,
  `https://ntfy.example`, prefix `glpb`) so every env has both on; a test wanting them off passes
  `service.WithNotifications(service.Notifications{})` after it. `registerDevice(t, e, tk, n int) (*apiv1.PushDevice,
  *ecdh.PrivateKey, []byte)` registers endpoint `https://push.example/s/<n>` with a generated key pair's `p256dh` and a
  random 16-byte `auth`, and returns the device, the pair's private key and `auth` (Task 3 decrypts with them).

- [ ] **Step 1: write the failing tests** in `api/internal/service/notifications_test.go`:
  - `TestNotificationSettingsReflectConfig`: with both on, `push_available`, the key, `ntfy_available`,
    `ntfy_server` "https://ntfy.example"; with `Notifications{}`, false, "", false, "".
  - `TestPushDeviceRoundTrip` (clock fixed): register → id, label "Chrome on Android", `added_at` the clock; listed;
    the same endpoint with new keys and label "Chrome on Linux" → same id and `added_at`, one device; remove →
    none; remove again `not_found`.
  - `TestRegisterPushDeviceRules`: push off `push_unavailable`; `http://push.example/x` and a 2049-character
    endpoint `invalid_argument`; `https://10.0.0.5/x`, `https://localhost/x`, `https://push.example:8443/x`
    `push_endpoint`; a 64-byte `p256dh`, an off-curve point, a 15-byte `auth` `push_keys`; the 11th endpoint
    `too_many_devices`; a 41-character label `invalid_argument`.
  - `TestSameEndpointTwoPeople`: ana and ben register one endpoint → each lists one device; ben removes his; ana's list
    and row are unchanged.
  - `TestNtfyTopics`: enable → topic matches `^glpb-[0-9A-Za-z]{22}$` and shows in the settings; enable again → the
    same; regenerate → a different one, the old row gone; disable → empty; disable again ok; regenerate when off
    `ntfy_off`; with ntfy off, enable and regenerate `ntfy_unavailable`.
  - `TestRoleLossRemovesNotifications`: an `admin` exists (the kit's lock-out guard); a member with two devices, a
    topic and a dose; `useradmin.New(e.db, e.roles, nil, useradmin.WithRoleLossHook(hooks.RoleLoss)).SetDisabled(ctx,
    useradmin.HostOperator, id, true)` → `rowsOf` shows 0 `push_subscriptions` and `ntfy_topics`, every other count
    unchanged; `hooks.RoleLoss` again in its own transaction → nil and no change; enabled again, the dose is there and
    the devices list is empty. `TestUnlinkRemovesNotifications`: `linkSSO`, then `Unlink(ctx, useradmin.HostOperator,
    id, issuer)` → the same rows gone.
  - `TestNotificationLogsCarryNoEndpoint`: after registering, a refused registration, removing, enabling and
    regenerating, `e.log.String()` holds no endpoint, `p256dh`, `auth` or topic.
  - `recordCalls` gains the six methods; `TestAccessMatrix` covers them; `TestOtherPersonsIdsAreNotFound` gains
    `RemovePushDevice` on ana's device by ben (`not_found` equal to the unknown id's, ana's device kept);
    `populate` registers a device and enables ntfy, so `TestEraseLeavesNoRow` covers both tables;
    `TestRecordTablesAreEveryTenantTable` and `TestNoRequestNamesAPerson` pass.
- [ ] **Step 2: run them** — `go test ./api/internal/...`; expected FAIL (no `RegisterPushDevice`).
- [ ] **Step 3: add the contract** and run `go tool tenantkit gen`.
- [ ] **Step 4: implement** the migration, `RecordTables`, the store, the service methods, `Notifications`, the hook.
- [ ] **Step 5: run** Task 1's Step 4 commands over `./...`, plus `go tool tenantkit gen` (no diff) and `go tool
  tenantkit check`; all pass. Commit "Push devices and ntfy topics in the API" with `gen/` and `ui/src/lib/gen/`.

### Task 3: The reminder worker, its checks and the manifest

**Files:**
- Create: `api/internal/store/migrations/0008_reminder_deliveries.sql`, `api/internal/store/reminders.go`,
  `api/internal/reminders/config.go`, `config_test.go`, `worker.go`, `api/internal/tasks/tasks_test.go`,
  `api/internal/service/reminders_test.go`
- Modify: `api/internal/tasks/tasks.go`, `api/internal/store/store.go` (`RecordTables`),
  `api/internal/constants/constants.go`, `api/internal/service/service_test.go` (`populate`),
  `scripts/smoke-contract.sh`, `platform-tenant.yml`, `docs/platform/manifest-additions.md`

**Migration** `0008_reminder_deliveries.sql` (STRICT): `reminder_deliveries (id TEXT PRIMARY KEY, user_id → users ON
DELETE CASCADE, occurrence_id TEXT NOT NULL REFERENCES occurrences (id) ON DELETE CASCADE, due_at INTEGER NOT NULL,
which INTEGER NOT NULL CHECK (which IN (1, 2)), remind_at INTEGER NOT NULL, channel TEXT NOT NULL CHECK (channel IN
('push', 'ntfy')), target_id TEXT NOT NULL, state TEXT NOT NULL CHECK (state IN ('pending', 'sending', 'sent', 'gone',
'failed', 'expired', 'unconfirmed', 'cancelled')), attempts INTEGER NOT NULL DEFAULT 0, next_attempt_at INTEGER NOT
NULL, settled_at INTEGER, created_at, updated_at, UNIQUE (occurrence_id, due_at, which, channel, target_id))`; index
`(state, next_attempt_at)`. `target_id` is the subscription id, or `ntfy`. `RecordTables` starts with
`reminder_deliveries`.

**Interfaces — Consumes:** Task 1's packages; Task 2's store, `service.Notifications`, `SetNotifications`;
`store.SyncAll`.

**Interfaces — Produces:**
- `reminders.Config struct{ VAPIDKey *ecdsa.PrivateKey; Subject string; FakePush bool; NtfyURL, NtfyToken,
  NtfyPrefix, NtfyPublicURL string }`; `reminders.LoadConfig(getenv func(string) string) (Config, error)` (the Global
  Constraints' refusals).
- `reminders.Deps struct{ DB *kitstore.DB; Push webpush.Sender; Ntfy *ntfy.Publisher; Now func() time.Time; Log
  *slog.Logger }` (nil `Push` or `Ntfy`: that channel off); `reminders.New(d Deps) *Worker`; `(*Worker) Run(ctx
  context.Context) error` (marks `sending` rows `unconfirmed`, ticks at once and every `ReminderTick`, returns nil when
  ctx ends); `(*Worker) Tick(ctx context.Context) error` (in order: `SyncAll` for every person with a schedule; open
  due deliveries; expire; claim and send with `ReminderSendConcurrency`; record the tick; each step's failure logged
  once per tick and never skipping the next step); `(*Worker) Checks() []health.Check` — `reminder_worker` (fails
  when the last tick, or the worker's creation before the first, is more than `ReminderTickStale` ago) and
  `reminder_delivery` (open question 5, via `store.DeliveryHealthy`).
- Store (`reminders.go`): `ScheduleOwners(ctx, db) ([]string, error)`; `OpenDue(ctx, db, now time.Time, push, ntfy
  bool) (int, error)` (`INSERT OR IGNORE` one row per due reminder and current target, `next_attempt_at = now`);
  `ExpireDeliveries(ctx, db, now time.Time, push, ntfy bool) (int, error)` (`pending` past `remind_at + ReminderWindow`,
  cancelled when no longer due); `MarkUnconfirmed(ctx, db, now time.Time) (int, error)`; `type Delivery struct{ ID, UserID, OccurrenceID, Channel, TargetID string;
  Which, Attempts int; RemindAt int64 }`; `type Target struct{ Endpoint, P256dh, Auth, Topic string }`;
  `ClaimDelivery(ctx, db, now time.Time, push, ntfy bool) (Delivery, Target, bool, error)` (one transaction: the
  oldest `pending` with `next_attempt_at ≤ now`; one no longer due by the Global Constraints' rules, or whose target or
  channel is gone, becomes `cancelled`, else one past its window `expired`, and the next is tried; else `sending`, attempts + 1);
  `SettleDelivery(ctx, db, id, state string, nextAttemptAt int64, now time.Time) error` (`sent`, `gone` (also deletes
  the subscription), `failed`, `expired`, or `pending` with `nextAttemptAt`); `DeliveryHealthy(ctx, db, now
  time.Time) (bool, error)`.
- `tasks.List`: `LoadConfig(d.Getenv)`; `svc.SetNotifications(...)` (`VAPIDPublicKey` from the key, `NtfyServer`
  `NtfyPublicURL` else `NtfyURL`, the prefix); `Push` a `*webpush.Recorder` with `FakePush`, else `NewSender` when the
  key is set; `Ntfy` `ntfy.New(NtfyURL, NtfyToken, click)` with click `Subject + "/"` when the key is set (open question
  11); returns `[]app.Task{{Name: "reminders", Run: w.Run}}` and `w.Checks()`.

- [ ] **Step 1: write the failing tests.**
  - `config_test.go`: `TestLoadConfigRefusals` — each of: `VAPID_PRIVATE_KEY` alone, `VAPID_SUBJECT` alone, a 42-character
    key, subject `http://glpbuddy.example`, `GLPB_ALLOW_FAKE_PUSH=yes`, `GLPB_ALLOW_FAKE_PUSH=1` without the pair,
    `NTFY_URL` without a prefix, prefix `Glp_b`, a 33-character prefix, `NTFY_URL=ftp://ntfy.example`,
    `NTFY_TOKEN`/`NTFY_TOPIC_PREFIX`/`NTFY_PUBLIC_URL` without `NTFY_URL` → an error naming that variable and not
    containing its value; `TestLoadConfigAccepts` — nothing set (both off), the pair, the pair with fake push, ntfy with
    and without token and public URL.
  - `tasks_test.go`: `TestListStartsOneTaskAndTwoChecks` (a migrated database, nothing set: task "reminders", checks
    `reminder_worker` and `reminder_delivery`); `TestListRefusesBadSettings` (one refusal from above reaches `List`).
  - `api/internal/service/reminders_test.go`, with `scheduleEnv`'s clock, a TLS push server (`pushServer`: a queue of
    answers, the requests it got, each body decrypted with `registerDevice`'s key and `auth`), endpoints `https://push.example/s/<n>` reached
    through a client that dials the test server, an ntfy `httptest` server, and `remindTick(t, w, at)` setting the
    clock and calling `Tick`; a daily schedule at 09:00 UTC, `remind` on, a device and a topic:
    - `TestReminderSentOnceAtItsTime`: tick at 08:59 → nothing; at 09:00 → one push whose body decrypts to `Dose
      due`, `TTL` 1800, and one ntfy publish; ticks at 09:00:30 and 09:05 → nothing more.
    - `TestNoSendAfterThirtyMinutes`: first tick at 09:30 → nothing, no delivery row; a push answering 503 from 09:00
      on → retried at 09:00:30, 09:02:30 and 09:12:30 (`ReminderRetryDelays`), then `failed`; with `Retry-After: 1800`
      the delivery ends `expired` at 09:30, never sent.
    - `TestGoneRemovesTheDevice`: 410 → the device is gone from `GetNotificationSettings`, the delivery `gone`; the same
      for 404.
    - `TestSettledOccurrenceCancels`: a dose logged at 08:50 → nothing at 09:00; a push answering 503 at 09:00, a
      dose at 09:00:10 → the 09:00:30 tick cancels it; a skip does the same.
    - `TestDisabledPersonGetsNone`: `UPDATE users SET disabled = 1` after a 503 at 09:00 → no retry; a fresh occurrence
      tomorrow → nothing opened.
    - `TestRemindOffAndPausedSendNothing`: `remind` false → nothing; paused → nothing.
    - `TestSecondReminder`: `second_reminder_hours` 3 → pushes at 09:00 and 12:00; a dose at 10:00 → only 09:00; the
      setting changed to 4 after 09:00 → 13:00, not 12:00.
    - `TestMovedOccurrenceRemindsAtItsNewTime` (Review Focus): sent at 09:00; the clock time put to 18:00 → one more
      push at 18:00, none at 18:00:30.
    - `TestChannelsAreIndependent`: a push server that never answers → the ntfy publish of the same tick still goes
      out (within `NtfySendTimeout`); ntfy answering 500 → the push is sent and ntfy retried alone; ntfy 401 → `failed`,
      one log line "ntfy refused" with status 401 and no topic.
    - `TestNoDuplicateAfterRestartMidSend` (Review Focus): a hanging push server, the tick's context cancelled mid-send;
      a new worker's `Run` marks the row `unconfirmed`; later ticks send nothing for it.
    - `TestRunStopsPromptlyWithAHangingPushService` (Review Focus): `Run` with a hanging push server returns nil
      within 3 s of cancelling its context.
    - `TestOnlyConfiguredChannelsOpen`: `Push` nil → no push row; `Ntfy` nil → no ntfy row.
    - `TestReminderChecks`: `reminder_worker` passes after a tick and fails at +61 s; `reminder_delivery` fails at
      09:15 while a delivery waits on `Retry-After: 1200`; with four 503s the delivery ends `failed` at 09:12:30 and the
      check fails until 09:27:30 and passes at 09:28; a `gone` delivery never fails it.
    - `TestReminderLogsCarryNoSecrets`: after the cases above, `e.log` and the worker's log hold no endpoint, `p256dh`,
      `auth`, topic or key.
  - `populate` ends by registering its device's reminder: a worker with a `*webpush.Recorder` ticks at
    `dueAt(occs[2])`, so `TestEraseLeavesNoRow` and `TestRecordTablesAreEveryTenantTable` cover
    `reminder_deliveries`.
- [ ] **Step 2: run them** — `go test ./api/internal/...`; expected FAIL (no `reminders` package).
- [ ] **Step 3: implement** the migration, `RecordTables`, the constants, `store/reminders.go`, `config.go`,
  `worker.go` and `tasks.go`. A retried delivery's next attempt is `now + max(ReminderRetryDelays[attempts-1],
  RetryAfter)`; with no delay left it is `failed`, and past its window `expired`.
- [ ] **Step 4: the deployment's files.**
  - `platform-tenant.yml`, as `docs/platform/manifest-additions.md`'s Plan 9 block: the secret `vapid_private_key:
    {source: generated, kind: p256_scalar, pattern: '^[A-Za-z0-9_-]{43}$'}` with the comment "Generated once. Rotating it
    invalidates every push subscription.", and the API's `VAPID_PRIVATE_KEY: "${secret.vapid_private_key}"` and
    `VAPID_SUBJECT: "${route.ui.origin}"`. No ntfy entry (spec 19 item 11). The manifest-additions file says the Plan 9
    entries are now in `platform-tenant.yml`.
  - `scripts/smoke-contract.sh`: `SMOKE_ENV=(GLPB_ALLOW_FAKE_PUSH=1 VAPID_PRIVATE_KEY=<a key generated now for this
    file only> VAPID_SUBJECT=https://smoke.invalid NTFY_URL=https://ntfy.invalid NTFY_TOPIC_PREFIX=glpbuddy)` (open
    question 12), with a comment that the key is a throwaway.
- [ ] **Step 5: run** Task 2's Step 5 commands and `scripts/platform-manifest-test.sh`; all pass. Commit "The reminder
  worker, its health checks and the VAPID secret".

### Task 4: The Notifications page and the service worker

**Files:**
- Create: `ui/src/routes/(app)/notifications/+page.server.ts`, `+page.svelte`, `ui/src/lib/server/notifications.ts`,
  `ui/src/lib/notifications.ts`, `ui/e2e/notifications.spec.ts`
- Modify: `ui/static/sw.js`, `ui/src/lib/nav.ts`, `ui/src/lib/server/constants.ts`, `ui/e2e/install.spec.ts`,
  `ui/e2e/pages.a11y.spec.ts`

**Interfaces — Consumes:** Task 2's methods; `glp`, `codeOf`, `noStore`, `profileOrRedirect`, `formatDay`.

**Interfaces — Produces:**
- `ui/src/lib/server/constants.ts`: `PUSH_DEVICE_COOKIE = 'glpbuddy_push_device'`, `PUSH_DEVICE_COOKIE_DAYS = 400`.
- `ui/src/lib/server/notifications.ts`: `deviceLabel(userAgent: string): string` (the kit's words, open question 9);
  `settingsView(res: GetNotificationSettingsResponse, thisDevice: string | undefined, zone: string)` → `{ push:
  boolean; publicKey: string; devices: { id; label; added; text }[]; thisDevice: { id; label } | null; ntfy: boolean;
  server: string; topic: string }` (`text` "{label} · added {date}").
- `ui/src/lib/notifications.ts` (client-safe): the open question 14 sentences as constants; `keyBytes(base64url:
  string): Uint8Array`; `deviceState(): 'unsupported' | 'ios' | 'denied' | 'ready'` (no `PushManager` or service
  worker; an iPhone or iPad, or a Mac with touch, not in standalone display mode; `Notification.permission ===
  'denied'`).
- Page `/notifications` (`noStore`; `profileOrRedirect` for the zone): `PageHeader` "Notifications". Without push on
  the server, the server sentence in place of "This device" and "Your devices". Else a "This device" section: SSR
  shows "On · {label}" and [Turn off] (a POST form, works without JavaScript) when the cookie's id is a device, else
  the no-browser sentence; after hydration, by `deviceState()`: the iOS sentence, the blocked sentence (no button), the
  no-browser sentence, "On · {label}" [Turn off] (when the browser also holds a subscription), or "Off" [Turn on
  reminders on this device] (the one primary button). Turn on: `Notification.requestPermission()`, then
  `pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: keyBytes(publicKey) })` (an
  `InvalidStateError`, a subscription made with another key, unsubscribes the old one and subscribes once more), then
  posts `endpoint`, `p256dh`, `auth` from `toJSON()` to `?/on`; Turn off posts `?/off` and leaves the browser's subscription. The fixed
  sentence under the row. "Your devices": rows "{label} · added {date}" each with a text button [Remove] (`?/remove`,
  hidden `id`, accessible name "Remove {label}"); none: "No device has reminders on." Then "Which doses remind you is
  set on each medication's schedule." with an outline link [Medications] to `/medications`. When `ntfy`: a section
  "ntfy": "Off" [Turn on] (`?/ntfy_on`), or "On: server {address} · topic {topic}" with [Copy] (JavaScript only,
  `navigator.clipboard.writeText`, toast "Topic copied"), [New topic] (`?/ntfy_new`) and [Turn off] (`?/ntfy_off`).
- Actions: `on` (`RegisterPushDevice` with `deviceLabel` of the request's agent; sets the cookie to the id,
  `httpOnly`, `sameSite: 'lax'`, `secure` over https, path `/notifications`; `too_many_devices` → its sentence, any
  other refusal "Couldn't turn on reminders on this device.", each `fail(400)`); `off` (`RemovePushDevice` of the
  cookie's id, `not_found` taken as done; clears the cookie); `remove` (likewise for `id`, clearing the cookie when it
  names it); `ntfy_on`, `ntfy_new`, `ntfy_off`. Each success returns the toast's words (open question 14).
- `ui/static/sw.js` keeps install and activate and adds: `push` → `event.waitUntil(self.registration.showNotification('Dose
  due', { icon: '/icons/icon-192.png' }))`, reading nothing from the payload; `notificationclick` → close it, then
  focus an open window of the app and navigate it to `/`, else `clients.openWindow('/')`. Still no fetch handler.
- `nav.ts`: `{ href: '/notifications', label: 'Notifications' }` after Sites.

- [ ] **Step 1: write the failing end-to-end tests** (helpers `freshMember`, `hydrated`; a `fakePush(context, opts)`
  init script, as HBT's `ui/e2e/notifications.spec.ts`, replacing `PushManager.prototype.subscribe` and
  `getSubscription` with a fake whose subscription lives in `localStorage`, counting `unsubscribe` calls and recording
  the `applicationServerKey` it was given; `Notification.permission` reported as the test sets it):
  - `notifications.spec.ts`:
    - `a member turns reminders on and off on this device`: "This device", "Off", the fixed sentence; [Turn on
      reminders on this device] → "On · Chrome on Linux", toast "Reminders on for this device", "Your devices" reads
      "Chrome on Linux · added {today}", the fake got the page's server key; [Turn off] → "Off", no `unsubscribe`,
      "No device has reminders on."
    - `Remove takes a device off the list`: turned on, then [Remove Chrome on Linux] → "Device removed", the list empty,
      "This device" "Off".
    - `an iPhone that has not added glpbuddy to its Home Screen` (an iPhone user agent): the iOS sentence and no [Turn on
      reminders on this device].
    - `notifications blocked by the browser`: the blocked sentence and no button.
    - `a browser without Web Push` (`PushManager` deleted): "This browser can't show reminders. Due doses still show
      on Home."
    - `a subscription made with an earlier server key is replaced` (Review Focus): the fake holds a subscription with
      another key and throws `InvalidStateError` on subscribe until it is unsubscribed: Turn on ends "On", one
      `unsubscribe`, the new subscription has the page's key.
    - `ntfy on, a new topic, off`: [Turn on] in "ntfy" → "On: server https://ntfy.invalid · topic glpbuddy-" followed
      by 22 letters or digits; [Copy] → "Topic copied" and the clipboard holds the topic; [New topic] → another topic;
      [Turn off] → "Off".
    - `the schedule link`: the sentence and [Medications] going to `/medications`.
    - without JavaScript: `the page works as forms`: the no-browser sentence in "This device"; ntfy [Turn on] posts
      and shows the topic; [Turn off] posts and reads "Off".
  - `install.spec.ts`: `a push shows "Dose due" and nothing else` (dispatch a `PushEvent` with data `{"title":"Mia"}`
    and with none in the controlled worker: `showNotification` got "Dose due" with no `body`, as HBT's
    `service-worker.spec.ts` does); `a notification click opens Home` (no window: `openWindow('/')`; an open window:
    focused and sent to `/`); the existing tests still pass.
  - `pages.a11y.spec.ts`: `/notifications` off, on with a device, with the blocked sentence, and with ntfy on.
- [ ] **Step 2: run them** — `cd ui && pnpm test:e2e --grep -i "notification|push"`; expected FAIL (no
  `/notifications`).
- [ ] **Step 3: implement** the files above.
- [ ] **Step 4: run** `pnpm check` and `pnpm test:e2e`; expected PASS, axe clean in both themes at 390, 980 and 1280
  px, the 390 px floor kept, the kit's no-JS project included. The server-without-push sentence is not reachable end
  to end (the run's API has Web Push on); `TestNotificationSettingsReflectConfig` covers the API side and the page
  shows it from `push_available` alone.
- [ ] **Step 5: commit** "The Notifications page and the service worker's push".

### Task 5: Verify

- [ ] On the branch: `. /opt/tkcodegen/env.sh`, `export GOPATH=/tmp/claude-0/s/371016738060/scratchpad/kit-dl/gopath
  PW_CHROMIUM=/opt/pw-browsers/chromium`; `gofmt -l api` (empty), `go vet ./...`, staticcheck as above,
  `go test -race -count=1 ./...`, `go tool tenantkit gen` (no diff), `go tool tenantkit check`,
  `scripts/platform-manifest-test.sh` (prints that `platform-tenant.yml` passes the edge platform's schema), `bash -n
  scripts/smoke-contract.sh`, `cd ui && pnpm check && pnpm test:e2e`. `go.mod` and `ui/package.json` unchanged. No
  push, pull request or merge (the coordinator's). The pull request's **Deviations from the design** section lists the
  open questions above with the defaults taken, until the owner answers them. Release note: image content changed in
  `api/` and `ui/` sources (and the generated code), `ui/static/sw.js`; no Dockerfile or dependency change;
  `platform-tenant.yml` changed (the generated secret `vapid_private_key` and the API's `VAPID_PRIVATE_KEY` and
  `VAPID_SUBJECT`), so the platform's owner copies the manifest, lets the platform generate the key once, bumps the
  pins and deploys; the deployment runs on Web Push alone (no ntfy until the platform offers it).
