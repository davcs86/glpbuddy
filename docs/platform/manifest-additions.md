# `platform-tenant.yml`: what glpbuddy adds to the generated manifest

Status: **draft** (2026-12-09), from the design spec, section 15. `tenantkit new` writes `platform-tenant.yml`
once, for the answers in `tenantkit.yaml`; it then belongs to this repository. Nothing here is written into a
manifest yet, because a hand-made one would only get in the generator's way.

The entries below are merged by hand in the plan that needs each, validated with
`scripts/platform-manifest-test.sh` and `go tool tenantkit check`, and handed to the platform's owner as the
`platform-manifest` skill describes. Key names inside `${...}` follow what the generated manifest uses; where
this file writes `<ui>` or `<api>`, read the generated key.

None of it was validated: the schema the kit vendors was not readable in the session that wrote this.

## Plan 1 (generate)

`tenantkit check` names these itself for `identity: [local, sso]` and the `mcp` part; they are listed so the
platform's owner knows what is coming.

```yaml
roles: [admin, member]            # one directory group glpbuddy-<role> each, beside the group glpbuddy
settings:
  auth_mode: {type: string, enum: [local, oidc, both]}
oidc:
  - {client: web, …, groups: true}
  - {client: mcp, …, groups: true}   # if `tenantkit new` did not already write it for the mcp part
```

What the platform's owner must do, which no manifest does: create the groups' members, and run
`glpbuddy-api admin create <username> --role admin` on the running service for the first administrator.

## Plan 9 (reminders)

```yaml
secrets:
  # Generated once. Rotating it invalidates every push subscription.
  vapid_private_key: {source: generated, kind: p256_scalar, pattern: '^[A-Za-z0-9_-]{43}$'}
services:
  <api>:
    env:
      VAPID_PRIVATE_KEY: "${secret.vapid_private_key}"
      VAPID_SUBJECT: "${route.<ui>.origin}"
probes:
  # Only if spec 13.2's (verify) allows a reminder health answer through the UI's route.
  - {name: reminders, route: <ui>, path: <the reminder health path of spec 13.2>, status: 200}
```

- `kind: p256_scalar` is copied from HBT's manifest. Whether the kit's vendored schema has it: to verify.
- Outbound 443 from the API to the browser push services (FCM, Mozilla autopush, Apple).
- ntfy (`NTFY_URL`, `NTFY_TOKEN`, `NTFY_TOPIC_PREFIX`, `NTFY_PUBLIC_URL`): not drafted. How the platform
  gives a tenant an ntfy user, a token and a network path is an open item for the owner (spec 19).

## To check against the generated manifest, not to add blindly

- Rate limits on the password POSTs (HBT declares `login` and `login_hourly` zones on its UI route).
- `mem_limit` of each service. HBT runs a Go API in 96 MB and a SvelteKit UI in 192 MB; the PDF and the
  export are the API's largest allocations and are capped in the constants file.
- The backup entry for the SQLite volume.

## Not asked for

No `ldap`, no `MCP_ACCEPT_ACCESS_TOKENS`, no owner-supplied secret, no second volume.
