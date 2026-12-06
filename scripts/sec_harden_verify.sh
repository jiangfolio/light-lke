#!/usr/bin/env bash
# 防守验证：确认近期安全硬化控制生效（断言安全行为，非攻击步骤手册）。
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BASE="${BASE_URL:-http://127.0.0.1:8888/api/v1}"
PRIV="${PWD_PRIV:-c351ebb6ad36d77acffaa929e770d040033d67d454b3aacc543fc957524e5925}"
USER="${SMOKE_USER:-superadmin}"
PASS="${SMOKE_PASS:-Admin@123456}"
REDIS_PASS="${REDIS_PASS:-infra123!}"

redis_cli() {
  if [[ -n "${REDIS_HOST:-}" ]]; then
    redis-cli -h "$REDIS_HOST" -p "${REDIS_PORT:-6379}" -a "$REDIS_PASS" --no-auth-warning "$@"
  else
    docker exec redis redis-cli -a "$REDIS_PASS" --no-auth-warning "$@"
  fi
}

enc() { go run "$ROOT/scripts/pwdenc/main.go" "$PRIV" "$1"; }
code_of() { python3 -c "import sys,json; print(json.load(sys.stdin).get('code',-999))"; }
json_get() { python3 -c "import sys,json; d=json.load(sys.stdin); print(d$1)"; }

expect_code() {
  local name="$1" want="$2" body="$3"
  local got
  got="$(printf '%s' "$body" | code_of)"
  if [[ "$got" != "$want" ]]; then
    echo "FAIL $name want=$want got=$got body=$body" >&2
    exit 1
  fi
  echo "OK   $name ($got)"
}

login() {
  local u="$1" p="$2"
  local CAP CID CCODE CPWD
  CAP="$(curl -sS "$BASE/auth/captcha")"
  CID="$(printf '%s' "$CAP" | json_get "['data']['captcha_id']")"
  CCODE="$(redis_cli GET "admin:captcha:$CID" 2>/dev/null | tr -d '\r')"
  CPWD="$(enc "$p")"
  curl -sS -X POST "$BASE/auth/login" -H 'Content-Type: application/json' \
    -d "{\"username\":\"$u\",\"password\":\"$CPWD\",\"captcha_id\":\"$CID\",\"captcha_code\":\"$CCODE\"}"
}

echo "== harden verify: bootstrap superadmin =="
LOGIN="$(login "$USER" "$PASS")"
expect_code login_super 200 "$LOGIN"
TOKEN="$(printf '%s' "$LOGIN" | json_get "['data']['token']")"
ME="$(printf '%s' "$LOGIN" | json_get "['data']['user']['id']")"
AUTH=(-H "Authorization: $TOKEN" -H 'Content-Type: application/json')

echo "== 1) session/tokens must not leak raw token =="
ST="$(curl -sS "${AUTH[@]}" "$BASE/session/tokens?realm=admin&user_id=$ME")"
expect_code session_tokens 200 "$ST"
printf '%s' "$ST" > /tmp/sec_tokens.json
python3 - <<'PY'
import json
d=json.load(open('/tmp/sec_tokens.json'))
items=(d.get('data') or {}).get('items') or []
if not items:
    raise SystemExit('FAIL session_tokens empty items')
for it in items:
    if it.get('token'):
        raise SystemExit('FAIL raw token field present')
    tid=str(it.get('id') or '')
    if len(tid)!=64 or any(c not in '0123456789abcdef' for c in tid):
        raise SystemExit('FAIL token id not sha256 hex: '+tid)
    if not it.get('masked'):
        raise SystemExit('FAIL missing masked')
print('OK   session_tokens_no_raw / id+masked')
PY

echo "== 2) kick by token_id requires reauth =="
TID="$(python3 -c "import json; print(json.load(open('/tmp/sec_tokens.json'))['data']['items'][0]['id'])")"
expect_code kick_no_reauth 403 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/session/kick" -d "{\"realm\":\"admin\",\"user_id\":\"$ME\",\"token_id\":\"$TID\"}")"

echo "== 3) config secrets masked on read =="
CFG="$(curl -sS "${AUTH[@]}" "$BASE/config/page?page=1&page_size=50&group_name=storage")"
expect_code config_page 200 "$CFG"
printf '%s' "$CFG" > /tmp/sec_cfg.json
python3 - <<'PY'
import json
d=json.load(open('/tmp/sec_cfg.json'))
items=(d.get('data') or {}).get('items') or []
found=False
for it in items:
    if it.get('config_key') in ('storage.s3.secret_key','storage.s3.access_key'):
        found=True
        v=str(it.get('config_value') or '')
        if v and not v.startswith('****'):
            raise SystemExit('FAIL secret not masked: '+it['config_key']+'='+v)
print('OK   config_secrets_masked' + (' (keys present)' if found else ' (keys empty/absent)'))
PY

echo "== 4) storage.allowed_extensions=* blocked without/with policy =="
expect_code star_no_reauth 403 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/config/update" -d "{\"items\":[{\"config_key\":\"storage.allowed_extensions\",\"config_value\":\"*\"}]}")"

echo "== 5) file/public denied under private AccessMode =="
expect_code file_public_private_mode 403 "$(curl -sS "$BASE/file/public?key=sys/nope")"

echo "== 6) unauth sensitive endpoints =="
expect_code unauth_user_page 401 "$(curl -sS "$BASE/user/page?page=1&page_size=1")"
expect_code unauth_role_bind 401 "$(curl -sS -X POST -H 'Content-Type: application/json' "$BASE/role/bind_resources" -d '{}')"
expect_code unauth_download 401 "$(curl -sS "$BASE/file/download?key=x")"

echo "== 7) OTP login without captcha rejected =="
expect_code otp_no_captcha 400 "$(curl -sS -X POST "$BASE/auth/login" -H 'Content-Type: application/json' \
  -d '{"login_type":"email_otp","email":"nobody@example.com","otp_code":"123456","channel":"email"}')"

echo "== 8) new role defaults not DataScopeAll =="
CODE="sec_test_role_$(date +%s)"
CREATE="$(curl -sS -X POST "${AUTH[@]}" "$BASE/role/create" -d "{\"name\":\"sec-test\",\"code\":\"$CODE\",\"status\":\"1\"}")"
expect_code role_create_default_scope 200 "$CREATE"
RID="$(printf '%s' "$CREATE" | json_get "['data']['id']")"
DETAIL="$(curl -sS "${AUTH[@]}" "$BASE/role/detail?id=$RID")"
expect_code role_detail 200 "$DETAIL"
printf '%s' "$DETAIL" > /tmp/sec_role.json
python3 - <<'PY'
import json
d=json.load(open('/tmp/sec_role.json'))
scope=str((d.get('data') or {}).get('data_scope') or '')
if scope == '5':
    raise SystemExit('FAIL new role defaulted to DataScopeAll')
print('OK   role_create_default_not_all (data_scope='+scope+')')
PY
# cleanup：删除角色需要 reauth
REAUTH_PWD="$(enc "$PASS")"
REAUTH="$(curl -sS -X POST "${AUTH[@]}" "$BASE/auth/reauth" -d "{\"password\":\"$REAUTH_PWD\"}")"
expect_code reauth 200 "$REAUTH"
TICKET="$(printf '%s' "$REAUTH" | json_get "['data']['reauth_ticket']")"
AUTH_R=(-H "Authorization: $TOKEN" -H "Content-Type: application/json" -H "X-Reauth-Ticket: $TICKET")
expect_code role_delete_cleanup 200 "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/role/delete" -d "{\"ids\":[\"$RID\"]}")"

echo "== 9) go unit: upload type / session id =="
(cd "$ROOT" && go test ./common/storage/ ./common/session/ ./service/system/api/internal/logic/privceil/ -count=1)

echo "== ALL harden verify passed =="
