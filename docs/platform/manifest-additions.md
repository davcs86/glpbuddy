# `platform-tenant.yml`: what glpbuddy adds to the generated manifest

Status: revised 2026-12-16 against tenantkit v1.4.1 (design spec, section 15). The plan-1 entries are in `platform-tenant.yml`. `tenantkit new` writes
`platform-tenant.yml` once, for the answers in `tenantkit.yaml`; it then belongs to this repository.

## What the kit already writes

Generated from the `tenantkit.yaml` of spec 13.1 (read in a throwaway tree, 2026-12-16), nothing to add:
`roles: [admin, member]`; both images; the secrets `internal_api_token` and `session_seal_key`; the setting
`auth_mode` (default `both`); the routes `ui` (port 3000) and `mcp` (the API's port 8081 at `/mcp`, body limit
1 MiB, zone `mcp`); the OIDC clients `web` and `mcp`, both `groups: true`; both services with their environment,
`needs_sso_issuer`, `mem_limit` (API 96m, UI 128m) and the UI's health check; the backup of `glpbuddy.db`.

The vendored schema is `homelab-platform` v0.3.0; `scripts/platform-manifest-test.sh` checks against it.

## Plan 1 (generate)

```yaml
secrets:
  audit_key: …            # as `tenantkit check` prints it for `audit: {usernames: hashed}`
services:
  api:
    env:
      AUDIT_KEY: …        # likewise
oidc:
  - {client: mcp, name: mcp, route: mcp, scopes: [glpbuddy, record.read, record.write, catalog.read], groups: true}
routes:
  ui:
    service: ui
    port: 3000
    strip_sso_cookie: true
    rate_limits:
      - {name: login, methods: [POST], paths: [/login, /account]}
      - {name: login_hourly, methods: [POST], paths: [/login, /account]}
      - {name: sso_login, like: login, methods: [POST], paths: [/auth/login]}
      - {name: sso_login_hourly, like: login_hourly, methods: [POST], paths: [/auth/login]}
probes:
  - {name: ui-public, route: ui, path: /healthz, status: 200, certificate: true}
  - {name: api-public, route: ui, path: /healthz/api, status: 200}
```

- The `mcp` client's scopes: a token must carry `glpbuddy`, `groups` and at least one scope of `roles.yaml`, which
  narrows the caller's roles (kit). The platform renders the manifest's scopes as the Authelia client's (adding
  `groups` for `groups: true`), as it does for webhooks-mcp's own scope. Onboarding (2026-12-17) added
  `offline_access`, `openid` and `profile` and webhooks-mcp's lifespans (`access_token: 5m`, `refresh_token: 720h`),
  so Claude.ai keeps a refresh token instead of authorising again when the access token expires.
- The rate limits and probes copy HBT's manifest, but for the SSO start's: `/auth/login` answers POST only, so its limits
  name POST. `/healthz/api` passes the API's `/healthz` through, which from
  plan 9 includes the reminder checks, so no separate reminder probe exists.
- What the platform's owner does that no manifest does: put people in the groups `glpbuddy`, `glpbuddy-member` and
  `glpbuddy-admin`; each account is made at the person's first sign-in (`external_accounts: provision`).

## Plan 9 (reminders)

The entries below are in `platform-tenant.yml`.

```yaml
secrets:
  # Generated once. Rotating it invalidates every push subscription.
  vapid_private_key: {source: generated, kind: p256_scalar, pattern: '^[A-Za-z0-9_-]{43}$'}
services:
  api:
    env:
      VAPID_PRIVATE_KEY: "${secret.vapid_private_key}"
      VAPID_SUBJECT: "${route.ui.origin}"
```

- The vendored schema allows `kind: p256_scalar` (kit).
- Outbound 443 from the API to the browser push services (FCM, Mozilla autopush, Apple).
- ntfy (`NTFY_URL`, `NTFY_TOKEN`, `NTFY_TOPIC_PREFIX`, `NTFY_PUBLIC_URL`): not drafted. How the platform gives a
  tenant an ntfy user, a token and a network path is an open item for the owner (spec 19).

## Not asked for

No `ldap`, no `MCP_ACCEPT_ACCESS_TOKENS`, no owner-supplied secret, no second volume, no tenant listener.
