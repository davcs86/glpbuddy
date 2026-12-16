#!/usr/bin/env bash
# tenantkit: generated, do not edit
# Runs the API image hardened as the edge runs it and checks health, the admin CLI, signing in, the MCP listener and restarts.
# The method, scope and tool it calls, and settings of the tenant's own, are from scripts/smoke-contract.sh.
# Needs Linux, bash, curl and a Docker daemon.
set -euo pipefail

IMAGE="${1:?usage: smoke.sh <api-image>}"
CONTRACT="$(dirname "$0")/smoke-contract.sh"
[ -f "$CONTRACT" ] || { echo "FAIL contract: ${CONTRACT} is missing; it is yours: name your method, scope and tool (the setup-tenant skill)" >&2; exit 1; }
# A contract written before SMOKE_ENV or SMOKE_SERVICES existed sets none.
SMOKE_ENV=()
SMOKE_SERVICES=()
# shellcheck source-path=SCRIPTDIR source=smoke-contract.sh
. "$CONTRACT"
for v in SMOKE_GUARDED_METHOD SMOKE_GUARDED_BODY SMOKE_MCP_SCOPE SMOKE_MCP_TOOL SMOKE_MCP_TOOL_ARGS; do
  [ -n "${!v:-}" ] || { echo "FAIL contract: ${v} is empty or unset in ${CONTRACT}" >&2; exit 1; }
done
case "$SMOKE_MCP_TOOL_ARGS" in
"{"*"}") ;;
*) echo "FAIL contract: SMOKE_MCP_TOOL_ARGS in ${CONTRACT} is not a JSON object" >&2; exit 1 ;;
esac
# The tenant's own settings, as -e NAME=value for every docker run of the API image; an entry's value is never printed.
TENANT_ENV=()
OWN_SERVICE_KEYS=""
for v in "${SMOKE_ENV[@]}"; do
  case "${v%%=*}" in
  "$v" | "" | [!A-Za-z_]* | *[!A-Za-z0-9_]*) echo "FAIL contract: SMOKE_ENV in ${CONTRACT} has an entry that is not NAME=value" >&2; exit 1 ;;
  SERVICE_KEYS) OWN_SERVICE_KEYS=1 ;;
  esac
  TENANT_ENV+=(-e "$v")
done
PORT="${SMOKE_PORT:-18080}"
MCP_PORT="${SMOKE_MCP_PORT:-18081}"
MCP_OUT="$(mktemp)"

SUFFIX="$(head -c 6 /dev/urandom | od -An -tx1 | tr -d ' \n')"
NAME="glpbuddy-smoke-${SUFFIX}"
VOLUME="glpbuddy-smoke-${SUFFIX}"
LEGACY="$(mktemp -d)"
IMPORT_VOLUME="glpbuddy-smoke-import-${SUFFIX}"
IMPORT_OUT="$(mktemp)"
TOKEN="$(head -c 24 /dev/urandom | od -An -tx1 | tr -d ' \n')"
# The key of audit lines' username_hmac (tenantkit.yaml's audit: {usernames: hashed}), for every serve.
AUDIT_ENV=(-e "AUDIT_KEY=$(head -c 24 /dev/urandom | od -An -tx1 | tr -d ' \n')")
PERSON="smoke-${SUFFIX}"
SECRET="$(head -c 24 /dev/urandom | od -An -tx1 | tr -d ' \n')"
# Never fetched here: the API only compares the issuer the UI server names with OIDC_ISSUER.
ISSUER="https://sso-${SUFFIX}.invalid"
SSO_ENV=(-e "OIDC_ISSUER=${ISSUER}" -e "MCP_OAUTH_ISSUER=${ISSUER}" -e "MCP_OAUTH_RESOURCE=https://smoke-${SUFFIX}.invalid/mcp"
  -e MCP_ACCEPT_ACCESS_TOKENS=true)
# The limit the edge runs the API at: services.api.mem_limit of platform-tenant.yml.
MEMORY="$(cd "$(dirname "$0")/.." && go tool tenantkit manifest mem-limit api)" ||
  { echo "FAIL manifest: services.api.mem_limit could not be read from platform-tenant.yml" >&2; exit 1; }
HARDENED=(--read-only --cap-drop ALL --security-opt no-new-privileges --memory "$MEMORY")
# serve needs SERVICE_KEYS while api/acl/roles.yaml declares service_classes: unless SMOKE_ENV gives its own, every
# serve gets a throwaway key of each class, under the class's name, and of each service the contract's SMOKE_SERVICES
# names (name:class). No key is printed.
SERVICE_ENV=()
if [ -z "$OWN_SERVICE_KEYS" ]; then
  CLASSES="$(cd "$(dirname "$0")/.." && go tool tenantkit roles service-classes)" ||
    { echo "FAIL roles: the service classes could not be read from api/acl/roles.yaml" >&2; exit 1; }
  KEYS="" NAMED=" "
  for class in $CLASSES; do
    KEYS+="${KEYS:+,}\"${class}\":{\"key\":\"$(head -c 24 /dev/urandom | od -An -tx1 | tr -d ' \n')\",\"class\":\"${class}\"}"
    NAMED+="${class} "
  done
  for service in "${SMOKE_SERVICES[@]}"; do
    name="${service%%:*}" class="${service#*:}"
    valid=1
    case "$service" in *:*) ;; *) valid="" ;; esac
    case "$name" in "" | [!a-z]* | *[!a-z0-9_.-]*) valid="" ;; esac
    [ "${#name}" -le 64 ] || valid=""
    case " ${CLASSES//$'\n'/ } " in *" ${class} "*) ;; *) valid="" ;; esac
    case "$NAMED" in *" ${name} "*) valid="" ;; esac
    if [ -z "$valid" ]; then
      echo "FAIL contract: SMOKE_SERVICES in ${CONTRACT} has an entry that is not name:class with a service name, a declared class and a name not used before" >&2
      exit 1
    fi
    KEYS+=",\"${name}\":{\"key\":\"$(head -c 24 /dev/urandom | od -An -tx1 | tr -d ' \n')\",\"class\":\"${class}\"}"
    NAMED+="${name} "
  done
  [ -z "$KEYS" ] || SERVICE_ENV=(-e "SERVICE_KEYS={${KEYS}}")
fi

cleanup() {
  docker rm -f "$NAME" >/dev/null 2>&1 || true
  docker volume rm "$VOLUME" "$IMPORT_VOLUME" >/dev/null 2>&1 || true
  rm -rf "$LEGACY" "$IMPORT_OUT"
  rm -f "$MCP_OUT"
}
trap cleanup EXIT

pass() { echo "PASS $1"; }

fail() {
  echo "FAIL $1${2:+: $2}" >&2
  docker logs "$NAME" >&2 || true
  exit 1
}

wait_healthy() {
  local _
  for _ in $(seq 1 30); do
    if curl -fsS "http://127.0.0.1:${PORT}/healthz" >/dev/null 2>&1; then
      pass "$1"
      return 0
    fi
    sleep 1
  done
  fail "$1" "no 200 from /healthz within 30 s"
}

admin() {
  docker run -i --rm --network none "${HARDENED[@]}" -v "$VOLUME":/data "${TENANT_ENV[@]}" "$IMAGE" admin "$@"
}

user="$(docker inspect --format '{{.Config.User}}' "$IMAGE")"
[ "$user" = "10001:10001" ] || fail "image user" "got ${user}"
pass "image runs as 10001:10001"

# A SQLite file holding one table, smoke_legacy_rows, and no tenantkit_schema_version (gzip, then base64), mounted
# read-only as DATA_DIR under the kit's file name: serve refuses before the store opens, naming the file only.
base64 -d <<<"H4sIAAAAAAACAwsO9MksSVVIyy/KTSxRMGZgYmBkZHBQUGBgYGAEYiYGBADxWdD4hAAjg97Uk7wgBuMyBiAaBWSBCEY2cX19xsSSxKSc1OLc/OzU+JzU9MTkyvii/PJiDAEm5yBXxxBXhRBHJx9XBQxpBY2k/JRKhRDXiBBNUNygxPIoGFEAAACalWsABAAA" |
  gzip -dc >"${LEGACY}/glpbuddy.db"
chmod 755 "$LEGACY"
chmod 644 "${LEGACY}/glpbuddy.db"
if out="$(docker run --rm --network none "${HARDENED[@]}" -v "${LEGACY}:/data:ro" -e INTERNAL_API_TOKEN="$TOKEN" \
  "${AUDIT_ENV[@]}" "${SERVICE_ENV[@]}" "${TENANT_ENV[@]}" "$IMAGE" 2>&1)"; then
  fail "legacy data" "serve started on a legacy file under the kit's name"
fi
grep -q "/data/glpbuddy.db has tables and no tenantkit_schema_version" <<<"$out" || fail "legacy data" "the refusal does not name the file: ${out}"
if grep -q smoke_legacy_rows <<<"$out"; then fail "legacy data" "the refusal prints what the file holds"; fi
pass "a legacy file under the kit's name refuses start"

# The same file as IMPORT_FROM, mounted read-only: no importer knows it, so the import refuses, with no_importer from
# the tenant-owned stub or source_unknown from a real importer, and serve stays up answering only /healthz, 503 with
# the code, on the kit's listeners; both listeners and the one log line name the same code.
docker run -d --name "$NAME" "${HARDENED[@]}" -v "${IMPORT_VOLUME}:/data" -v "${LEGACY}:/legacy:ro" -e IMPORT_FROM=/legacy \
  -p "127.0.0.1:${PORT}:8080" -p "127.0.0.1:${MCP_PORT}:8081" -e INTERNAL_API_TOKEN="$TOKEN" \
  "${AUDIT_ENV[@]}" "${SSO_ENV[@]}" "${SERVICE_ENV[@]}" "${TENANT_ENV[@]}" "$IMAGE" >/dev/null
status=""
for _ in $(seq 1 30); do
  status="$(curl -sS -o "$IMPORT_OUT" -w '%{http_code}' "http://127.0.0.1:${PORT}/healthz" 2>/dev/null)" && break
  sleep 1
done
code=""
refused_on() {
  local port="$1" c found=""
  status="$(curl -sS -o "$IMPORT_OUT" -w '%{http_code}' "http://127.0.0.1:${port}/healthz")" || fail "import" "no answer on ${port}"
  [ "$status" = 503 ] || fail "import" "/healthz on ${port} answered ${status}, want 503"
  for c in no_importer source_unknown; do
    if printf '{"status":"unavailable","reason":"%s"}\n' "$c" | cmp -s - "$IMPORT_OUT"; then found="$c"; fi
  done
  if [ -z "$found" ] || [ "${code:-$found}" != "$found" ]; then
    fail "import" "/healthz on ${port} answered $(cat "$IMPORT_OUT")${code:+, want ${code}}"
  fi
  code="$found"
  status="$(curl -sS -o /dev/null -w '%{http_code}' "http://127.0.0.1:${port}/")"
  [ "$status" = 404 ] || fail "import" "/ on ${port} answered ${status}, want 404"
}
refused_on "$PORT"
refused_on "$MCP_PORT"
[ "$(docker inspect --format '{{.State.Running}}' "$NAME")" = true ] || fail "import" "serve exited"
refusals="$(docker logs "$NAME" 2>&1 | grep '"msg":"import refused"' || true)"
if [ "$(grep -c . <<<"$refusals")" != 1 ] || ! grep -q "\"reason\":\"${code}\"" <<<"$refusals"; then
  fail "import" "not one log line naming the refusal ${code}"
fi
docker rm -f "$NAME" >/dev/null
pass "an import of a source the importer does not know refuses and serves only /healthz"

docker volume create "$VOLUME" >/dev/null
docker run -d --name "$NAME" "${HARDENED[@]}" -v "$VOLUME":/data -p "127.0.0.1:${PORT}:8080" \
  -p "127.0.0.1:${MCP_PORT}:8081" \
  -e INTERNAL_API_TOKEN="$TOKEN" "${AUDIT_ENV[@]}" "${SSO_ENV[@]}" "${SERVICE_ENV[@]}" "${TENANT_ENV[@]}" "$IMAGE" >/dev/null
wait_healthy "serve answers /healthz on a read-only root"

logs="$(docker logs "$NAME" 2>&1)"
grep -q '^{.*"msg":"listening"' <<<"$logs" || fail "logs" "no JSON line saying listening"
pass "logs are JSON lines"

# Lines of `admin list` other than its header and the JSON log lines are users.
users() {
  local out
  out="$(admin list)" || return 1
  grep -v -e '^{' -e '^USERNAME' <<<"$out" || true
}

list="$(users)" || fail "admin list" "exit $?"
[ -z "$list" ] || fail "no user at start" "admin list shows users"
pass "no user exists until admin create"

# The tenant's own roles.yaml decides the administrator's role: one that manages users, else any.
roles="$(admin roles | grep -v '^{' | tail -n +2)" || fail "admin roles" "exit $?"
ROLE="$(awk '$2 ~ /(^|,)tenantkit_users:manage(,|$)/ { print $1; exit }' <<<"$roles")"
ROLE="${ROLE:-$(awk 'NR == 1 { print $1 }' <<<"$roles")}"
[ -n "$ROLE" ] || fail "admin roles" "api/acl/roles.yaml declares no role"

# call POSTs stdin as JSON to an RPC (Connect protocol) as the UI server does, with a session if given.
call() {
  local headers=(-H "Content-Type: application/json" -H "Authorization: Bearer ${TOKEN}")
  [ -z "${2:-}" ] || headers+=(-H "X-Session-Token: $2")
  curl -fsS -X POST "${headers[@]}" --data-binary @- "http://127.0.0.1:${PORT}/$1"
}

printf '%s\n' "$SECRET" | admin create "$PERSON" --role "$ROLE" >/dev/null || fail "admin create" "exit $?"
list="$(users)" || fail "admin list" "exit $?"
grep -q "^${PERSON} .*${ROLE}" <<<"$list" || fail "admin list" "${PERSON} with role ${ROLE} not listed"
pass "admin create makes the first administrator"

answer="$(printf '{"username":"%s","password":"%s","clientAddress":"127.0.0.1"}' "$PERSON" "$SECRET" |
  call tenantkit.identity.v1.SessionService/SignIn)" || fail "sign in" "exit $?"
session="$(sed -n 's/.*"sessionToken": *"\([^"]*\)".*/\1/p' <<<"$answer")"
[ -n "$session" ] || fail "sign in" "no session token in the answer"
pass "the administrator signs in"

# tenantkit.yaml's audit: {usernames: hashed}: a refused sign-in's audit line holds the username's keyed hash, and no
# log line holds the username.
AUDITED="audit-${SUFFIX}"
status="$(printf '{"username":"%s","password":"wrong-%s","clientAddress":"127.0.0.3"}' "$AUDITED" "$SUFFIX" |
  curl -sS -o /dev/null -w '%{http_code}' -X POST -H "Content-Type: application/json" -H "Authorization: Bearer ${TOKEN}" \
    --data-binary @- "http://127.0.0.1:${PORT}/tenantkit.identity.v1.SessionService/SignIn")"
[ "$status" = 401 ] || fail "audit" "a sign-in as an unknown user got ${status}, want 401"
logs="$(docker logs "$NAME" 2>&1)"
grep -q '^{.*"msg":"audit".*"username_hmac":"[0-9a-f]\{64\}".*"action":"SignIn"' <<<"$logs" ||
  fail "audit" "no SignIn audit line holding username_hmac"
if grep -qi "$AUDITED" <<<"$logs"; then fail "audit" "a log line holds the username tried"; fi
pass "a refused sign-in's audit line holds the username's keyed hash, never the username"
printf '%s\n' "$SMOKE_GUARDED_BODY" | call "$SMOKE_GUARDED_METHOD" "$session" >/dev/null || fail "guarded method" "exit $?"
pass "a guarded method accepts the session"

# mcp POSTs the JSON-RPC request $2 to the MCP listener with bearer $1 (none when empty) and prints the status.
mcp() {
  local headers=(-H "Content-Type: application/json" -H "Accept: application/json, text/event-stream")
  [ -z "$1" ] || headers+=(-H "Authorization: Bearer $1")
  curl -sS -o "$MCP_OUT" -w '%{http_code}' -X POST "${headers[@]}" --data-binary "$2" "http://127.0.0.1:${MCP_PORT}/mcp"
}

list_tools='{"jsonrpc":"2.0","id":1,"method":"tools/list"}'
[ "$(mcp "" "$list_tools")" = 401 ] || fail "mcp" "a request without a token was not refused with 401"
pass "the MCP listener refuses a request without a token"
[ "$(mcp "$TOKEN" "$list_tools")" = 401 ] || fail "mcp" "the internal token was not refused with 401"
pass "the MCP listener refuses the internal token"
status="$(curl -sS -o "$MCP_OUT" -w '%{http_code}' "http://127.0.0.1:${MCP_PORT}/healthz")"
[ "$status" = 200 ] || fail "mcp" "/healthz on ${MCP_PORT} answered ${status}, want 200"
printf '{"status":"ok"}\n' | cmp -s - "$MCP_OUT" || fail "mcp" "/healthz on ${MCP_PORT} answered $(cat "$MCP_OUT")"
pass "the MCP listener answers /healthz without a token"
status="$(curl -sS -o /dev/null -w '%{http_code}' -X POST "http://127.0.0.1:${PORT}/mcp")"
[ "$status" = 404 ] || fail "mcp" "the internal listener answered /mcp with ${status}"
pass "the internal listener does not serve /mcp"
meta="$(curl -fsS "http://127.0.0.1:${MCP_PORT}/.well-known/oauth-protected-resource/mcp")" || fail "mcp" "no metadata"
grep -q '"groups"' <<<"$meta" || fail "mcp" "the protected-resource metadata does not list the groups scope"
pass "the MCP listener's metadata asks for the groups scope"

answer="$(printf '{"name":"smoke","scopes":["%s"],"ttl":"3600s"}\n' "$SMOKE_MCP_SCOPE" |
  call tenantkit.identity.v1.AccessTokenService/CreateToken "$session")" || fail "create token" "exit $?"
access="$(sed -n 's/.*"token": *"\([^"]*\)".*/\1/p' <<<"$answer")"
[ -n "$access" ] || fail "create token" "no token in the answer"
call_tool="$(printf '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"%s","arguments":%s}}' \
  "$SMOKE_MCP_TOOL" "$SMOKE_MCP_TOOL_ARGS")"
[ "$(mcp "$access" "$call_tool")" = 200 ] || fail "mcp" "tools/call ${SMOKE_MCP_TOOL} was not answered with 200"
if ! grep -q '"result"' "$MCP_OUT" || grep -q '"isError": *true' "$MCP_OUT"; then
  fail "mcp" "${SMOKE_MCP_TOOL} failed: $(cat "$MCP_OUT")"
fi
pass "an access token calls the ${SMOKE_MCP_TOOL} tool"
# The same arguments and one the tool does not declare.
known="${SMOKE_MCP_TOOL_ARGS#\{}"
known="${known%\}}"
case "$known" in *[![:space:]]*) known+="," ;; esac
unknown="$(printf '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"%s","arguments":{%s"smokeUnknown":1}}}' \
  "$SMOKE_MCP_TOOL" "$known")"
[ "$(mcp "$access" "$unknown")" = 200 ] || fail "mcp" "tools/call with an unknown argument was not answered with 200"
if ! grep -q '"isError": *true' "$MCP_OUT" || ! grep -q 'invalid_argument: unknown argument \\"smokeUnknown\\"' "$MCP_OUT"; then
  fail "mcp" "an unknown argument was not refused: $(cat "$MCP_OUT")"
fi
pass "the ${SMOKE_MCP_TOOL} tool refuses an unknown argument"

docker restart "$NAME" >/dev/null
wait_healthy "serve comes back after a restart"
list="$(users)" || fail "admin list" "exit $?"
grep -q "^${PERSON} " <<<"$list" || fail "restart" "${PERSON} lost"
pass "the database survives a restart"

[ "$(docker inspect --format '{{.State.OOMKilled}}' "$NAME")" = "false" ] || fail "memory" "OOM-killed"
pass "within ${MEMORY}"
