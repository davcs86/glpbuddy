# glpbuddy's own rules, to merge into the generated `AGENTS.md`

`tenantkit new` (kit v1.4.1) writes `AGENTS.md`, which is the tenant's, and `CLAUDE.md` as a symbolic link to
it; it refuses to run while the template's copies exist. So these rules wait here. **Plan 1 appends them to the
generated `AGENTS.md`** (the `setup-tenant` skill, step 2), below its pointer to `.agents/tenantkit.md`, and
then deletes this file. Until the tenant is generated, the template's `CLAUDE.md` is the one in force: it says
to generate first.

Design: `docs/superpowers/specs/2026-12-09-glpbuddy-design.md` ("the spec"). Page specs: `docs/plans/ui/`.

## How to act

1. **Don't assume — ask, and surface tradeoffs.** Before acting, list every assumption you are making on your
   own, each with its basis, or say "none". On ambiguity, a missing detail or a design fork, stop and raise it.
   *Red flag:* "it's obvious" / "too small to ask". *(Enforced by the spec's **(owner)**, **(call)**, **(kit)**,
   **(verify)** and **(open)** marks: a **(kit)** fact that an upgrade changes, or a **(verify)** that turns out
   false, goes to the owner, not around.)*
2. **Write the minimum that solves the stated problem.** Nothing speculative. *Red flag:* "might need it
   later". *(Enforced by the spec's order of work, section 16: a later plan's feature does not land early; and
   by the contract being additive-only, so a speculative method or field can never be taken back.)*
3. **Touch only what the task requires.** Surgical, auditable diffs. *Red flag:* "cleaner if I also…".
   *(Enforced by `go tool tenantkit check`: a kit-owned file is never edited, for any reason.)*
4. **Define success up front, then loop until verified.** Claim done only with the check's output from this
   session in hand. *Red flag:* "should work", "looks right".

## Rules

1. **A record has one reader.** No request message of `GlpbuddyService` has a field that names a person, but
   `EraseDisabledUserRecord`, the descriptor test's one named exception; the
   service takes the person from the authenticated caller and every store function for a record table takes
   that id first. Another person's entry id is `not_found`, byte-identical to an unknown id. The descriptor
   test and the access matrix (spec 14) are the proof; a new method is added to neither by hand.
2. **`admin` opens user administration and nothing else.** No permission of `admin` reaches a record; it also holds `catalog:read`
   (the shipped catalogue) and `record:erase_disabled`, which deletes and returns nothing. The
   one method that names another person (`EraseRecordOfDisabledUser`) deletes and returns nothing.
3. **Erasure erases everything.** Every record table references `users (id)` with `ON DELETE CASCADE` and is
   covered by `EraseMyRecord`, which leaves the kit's account (the kit cannot delete a user); the proof is the test that erases a populated person and finds no row, never a
   list of tables kept by hand.
4. **No PII or health data in logs, errors or telemetry.** Ids and enumerated facts only: never a name,
   username, note, value, medication or side-effect name, a catalogue id beside a person id, a push endpoint,
   a token or a secret. A notification says "Dose due" and nothing else.
5. **The level is an estimate, and says so.** Every surface that shows it, MCP results included, carries the
   fixed sentence of spec 8.4. No pharmacokinetic value ships without its citation in the catalogue; never
   invent one.
6. **Nothing grades the person.** No streak, score, badge or congratulation; no green for loss or red for
   gain; no "low", "high", "on track" or "enough". Colour is never the only signal.
7. **Words are part of the design.** Fixed sentences, titles and accessible names come from the page spec
   unchanged: above all "after" and "within 7 days of" where "caused by" would be wrong. A renamed accessible
   name updates its end-to-end tests in the same change.
8. **Every chart has its numbers as text** on the same page.
9. **Derived values are computed on read and never stored**: the level, the trend, progress, the next site,
   the recap.
10. **MCP can add and read, never rewrite or remove, and never administer** (spec 21). Tools are for people
    (`member`), but `ListCatalog`; no tool and no token scope carries a `tenantkit_users:*` permission. A method is marked as a
    tool only if the spec lists it.
11. **Limits live in one place each**: request bounds in the contract's validation rules, everything else in
    `api/internal/constants/constants.go`.
12. **Not a copy of the reference app.** No name, wording, artwork or screen layout taken from Shotsy; the
    functional reference is the spec's section 3.3 and nothing beyond it.
13. **No silent deviation.** If the design is silent, contradicts itself or cannot be built on the kit as
    written, stop and ask; do not pick a look or a behaviour. A pull request has a **Deviations from the
    design** section: "none", or each deviation with the owner decision that allows it.

## Release note for every report

Say which image content changed (`api/` or `ui/` sources, Dockerfile, dependencies, the kit version), whether
`platform-tenant.yml` changed, and that the platform still needs its pins bumped and a deploy.
