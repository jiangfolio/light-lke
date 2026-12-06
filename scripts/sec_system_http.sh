#!/usr/bin/env bash
# 安全用例：未登录/坏 token/批量上限/深分页/限流等。
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BASE="${BASE_URL:-http://127.0.0.1:8888/api/v1}"
PRIV="${PWD_PRIV:-c351ebb6ad36d77acffaa929e770d040033d67d454b3aacc543fc957524e5925}"
USER="${SMOKE_USER:-superadmin}"
PASS="${SMOKE_PASS:-Admin@123456}"
REDIS_PASS="${REDIS_PASS:-infra123!}"

# 未设 REDIS_HOST 时走本地 docker 容器 redis；CI 设 Host 直连
redis_cli() {
  if [[ -n "${REDIS_HOST:-}" ]]; then
    redis-cli -h "$REDIS_HOST" -p "${REDIS_PORT:-6379}" -a "$REDIS_PASS" --no-auth-warning "$@"
  else
    docker exec redis redis-cli -a "$REDIS_PASS" --no-auth-warning "$@"
  fi
}

enc() { go run "$ROOT/scripts/pwdenc/main.go" "$PRIV" "$1"; }
code_of() { python3 -c "import sys,json; print(json.load(sys.stdin).get('code',-999))"; }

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

echo "== unauth / bad token =="
expect_code no_token 401 "$(curl -sS "$BASE/org/page?page=1&page_size=10")"
expect_code bad_token 401 "$(curl -sS -H 'Authorization: deadbeef' "$BASE/org/page?page=1&page_size=10")"

echo "== login for authed negatives =="
CAP="$(curl -sS "$BASE/auth/captcha")"
CID="$(printf '%s' "$CAP" | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['captcha_id'])")"
CCODE="$(redis_cli GET "admin:captcha:$CID" 2>/dev/null | tr -d '\r')"
CPWD="$(enc "$PASS")"
LOGIN="$(curl -sS -X POST "$BASE/auth/login" -H 'Content-Type: application/json' \
  -d "{\"username\":\"$USER\",\"password\":\"$CPWD\",\"captcha_id\":\"$CID\",\"captcha_code\":\"$CCODE\"}")"
TOKEN="$(printf '%s' "$LOGIN" | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['token'])")"
AUTH=(-H "Authorization: $TOKEN" -H 'Content-Type: application/json')

echo "== page / batch limits =="
expect_code page_size 400 "$(curl -sS "${AUTH[@]}" "$BASE/org/page?page=1&page_size=9999")"
expect_code page_deep 400 "$(curl -sS "${AUTH[@]}" "$BASE/org/page?page=10001&page_size=10")"
IDS="$(python3 -c "print(','.join(['\"x%d\"'%i for i in range(101)]))")"
expect_code too_many_ids 400 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/org/delete" -d "{\"ids\":[$IDS]}")"

echo "== dict by_code requires auth =="
expect_code dict_by_code_unauth 401 "$(curl -sS "$BASE/dict/by/code?dict_code=any_code")"

echo "== rate limit login (best-effort) =="
# 使用错误验证码快速打满配额，避免真实锁定账号
HIT=0
for i in $(seq 1 25); do
  BODY="$(curl -sS -X POST "$BASE/auth/login" -H 'Content-Type: application/json' \
    -d "{\"username\":\"nobody\",\"password\":\"aa\",\"captcha_id\":\"x\",\"captcha_code\":\"y\"}")"
  C="$(printf '%s' "$BODY" | code_of)"
  if [[ "$C" == "429" ]]; then HIT=1; break; fi
done
if [[ "$HIT" != "1" ]]; then
  echo "FAIL rate_limit_login never got 429" >&2
  exit 1
fi
echo "OK   rate_limit_login (429)"

echo "== audit export guards =="
expect_code export_unauth 401 "$(curl -sS "$BASE/audit/login/export?created_from=2026-01-01%2000:00:00&created_to=2026-01-02%2000:00:00")"
# 重新登录拿 token（前面限流可能影响；用新验证码）
CAP2="$(curl -sS "$BASE/auth/captcha")"
CID2="$(printf '%s' "$CAP2" | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['captcha_id'])")"
CCODE2="$(redis_cli GET "admin:captcha:$CID2" 2>/dev/null | tr -d '\r')"
CPWD2="$(enc "$PASS")"
LOGIN2="$(curl -sS -X POST "$BASE/auth/login" -H 'Content-Type: application/json' \
  -d "{\"username\":\"$USER\",\"password\":\"$CPWD2\",\"captcha_id\":\"$CID2\",\"captcha_code\":\"$CCODE2\"}")"
TOKEN2="$(printf '%s' "$LOGIN2" | python3 -c "import sys,json; d=json.load(sys.stdin); print((d.get('data') or {}).get('token') or '')")"
if [[ -z "$TOKEN2" ]]; then
  echo "SKIP export_missing_range (login after rate-limit failed: $LOGIN2)"
else
  AUTH2=(-H "Authorization: $TOKEN2")
  expect_code export_missing_range 400 "$(curl -sS "${AUTH2[@]}" "$BASE/audit/login/export")"
fi

echo "== bad token after lock-style revoke (delete session key) =="
if [[ -n "${TOKEN:-}" ]]; then
  redis_cli DEL "admin:auth:token:$TOKEN" >/dev/null
  expect_code revoked_token 401 "$(curl -sS -H "Authorization: $TOKEN" "$BASE/org/page?page=1&page_size=10")"
fi

echo "ALL SEC PASSED"
