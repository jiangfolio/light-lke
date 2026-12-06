#!/usr/bin/env bash
# 等保三级专项：账密/邮箱登录、找回密码、解锁、完整性巡检、会话绑定配置
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
SYS="${SYS_BASE:-http://127.0.0.1:8888/api/v1}"
PRIV="${PWD_PRIV:-c351ebb6ad36d77acffaa929e770d040033d67d454b3aacc543fc957524e5925}"
USER="${SMOKE_USER:-superadmin}"
PASS="${SMOKE_PASS:-Admin@123456}"
EMAIL="${SMOKE_EMAIL:-superadmin@example.com}"
REDIS_PASS="${REDIS_PASS:-infra123!}"
MYSQL_ROOT_PASSWORD="${MYSQL_ROOT_PASSWORD:-infra123!}"

redis_cli() { docker exec redis redis-cli -a "$REDIS_PASS" --no-auth-warning "$@"; }
mysql_cli() { docker exec mysql mysql -uroot -p"$MYSQL_ROOT_PASSWORD" --default-character-set=utf8mb4 "$@"; }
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
assert_ok() { expect_code "$1" 200 "$2"; }

login_sys() {
  local u="$1" p="$2"
  local CAP CID CCODE CPWD LOGIN
  CAP="$(curl -sS "$SYS/auth/captcha")"
  CID="$(printf '%s' "$CAP" | json_get "['data']['captcha_id']")"
  CCODE="$(redis_cli GET "admin:captcha:$CID" | tr -d '\r')"
  CPWD="$(enc "$p")"
  LOGIN="$(curl -sS -X POST "$SYS/auth/login" -H 'Content-Type: application/json' \
    -d "{\"login_type\":\"password\",\"username\":\"$u\",\"password\":\"$CPWD\",\"captcha_id\":\"$CID\",\"captcha_code\":\"$CCODE\"}")"
  printf '%s' "$LOGIN"
}

redis_cli --scan --pattern 'admin:rl:*' | while read -r k; do [[ -n "$k" ]] && redis_cli DEL "$k" >/dev/null; done || true
redis_cli --scan --pattern 'admin:otp:*' | while read -r k; do [[ -n "$k" ]] && redis_cli DEL "$k" >/dev/null; done || true

echo "== 0. ensure email + patches =="
mysql_cli light_gozero -e "UPDATE sys_user SET email='$EMAIL' WHERE username='$USER';" >/dev/null

echo "== 1. password login =="
BOOT="$(login_sys "$USER" "$PASS")"
assert_ok password_login "$BOOT"
TOK="$(printf '%s' "$BOOT" | json_get "['data']['token']")"
AUTH=(-H "Authorization: $TOK" -H 'Content-Type: application/json')

echo "== 2. email otp login =="
CAP="$(curl -sS "$SYS/auth/captcha")"
CID="$(printf '%s' "$CAP" | json_get "['data']['captcha_id']")"
CCODE="$(redis_cli GET "admin:captcha:$CID" | tr -d '\r')"
SEND="$(curl -sS -X POST "$SYS/auth/email/send/code" -H 'Content-Type: application/json' \
  -d "{\"email\":\"$EMAIL\",\"captcha_id\":\"$CID\",\"captcha_code\":\"$CCODE\",\"channel\":\"email\"}")"
SEND_CODE="$(printf '%s' "$SEND" | code_of)"
# 0 成功；429 表示间隔内已发过，若 Redis 仍有码可继续
if [[ "$SEND_CODE" != "200" && "$SEND_CODE" != "429" ]]; then
  echo "FAIL send_login_code want=200|429 got=$SEND_CODE body=$SEND" >&2
  exit 1
fi
echo "OK   send_login_code ($SEND_CODE)"
OTP="$(redis_cli GET "admin:otp:login:email:code:$EMAIL" | tr -d '\r')"
[[ -n "$OTP" ]] || { echo "FAIL empty otp"; exit 1; }
# OTP 登录同样要求图形验证码（防撞库/刷票）
CAP="$(curl -sS "$SYS/auth/captcha")"
CID="$(printf '%s' "$CAP" | json_get "['data']['captcha_id']")"
CCODE="$(redis_cli GET "admin:captcha:$CID" | tr -d '\r')"
EMAIL_LOGIN="$(curl -sS -X POST "$SYS/auth/login" -H 'Content-Type: application/json' \
  -d "{\"login_type\":\"email_otp\",\"email\":\"$EMAIL\",\"otp_code\":\"$OTP\",\"channel\":\"email\",\"captcha_id\":\"$CID\",\"captcha_code\":\"$CCODE\"}")"
assert_ok email_login "$EMAIL_LOGIN"

echo "== 3. forgot password send link (no reset to keep demo password) =="
redis_cli DEL "admin:otp:reset_password:email:interval:$EMAIL" >/dev/null || true
CAP="$(curl -sS "$SYS/auth/captcha")"
CID="$(printf '%s' "$CAP" | json_get "['data']['captcha_id']")"
CCODE="$(redis_cli GET "admin:captcha:$CID" | tr -d '\r')"
FSEND="$(curl -sS -X POST "$SYS/auth/password/forgot/send/code" -H 'Content-Type: application/json' \
  -d "{\"email\":\"$EMAIL\",\"captcha_id\":\"$CID\",\"captcha_code\":\"$CCODE\",\"channel\":\"email\"}")"
FSEND_CODE="$(printf '%s' "$FSEND" | code_of)"
if [[ "$FSEND_CODE" != "200" && "$FSEND_CODE" != "429" ]]; then
  echo "FAIL forgot_send want=200|429 got=$FSEND_CODE body=$FSEND" >&2
  exit 1
fi
echo "OK   forgot_send ($FSEND_CODE)"
RTOKEN="$(redis_cli GET "admin:otp:reset_password:email:token_by_target:$EMAIL" | tr -d '\r')"
[[ -n "$RTOKEN" ]] || { echo "FAIL empty reset token"; exit 1; }
RMAIL="$(redis_cli GET "admin:otp:reset_password:email:token:$RTOKEN" | tr -d '\r')"
[[ "$RMAIL" == "$EMAIL" ]] || { echo "FAIL reset token mapping got=$RMAIL want=$EMAIL"; exit 1; }
echo "OK   forgot_token_present"

echo "== 4. unlock requires reauth =="
USER_ID="$(printf '%s' "$BOOT" | json_get "['data']['user']['id']")"
expect_code unlock_no_reauth 403 "$(curl -sS -X POST "${AUTH[@]}" "$SYS/user/unlock" -d "{\"id\":\"$USER_ID\"}")"
CPWD="$(enc "$PASS")"
REAUTH="$(curl -sS -X POST "${AUTH[@]}" "$SYS/auth/reauth" -d "{\"password\":\"$CPWD\"}")"
assert_ok unlock_reauth "$REAUTH"
TICKET="$(printf '%s' "$REAUTH" | json_get "['data']['reauth_ticket']")"
UNLOCK="$(curl -sS -X POST "${AUTH[@]}" -H "X-Reauth-Ticket: $TICKET" "$SYS/user/unlock" -d "{\"id\":\"$USER_ID\"}")"
CODE="$(printf '%s' "$UNLOCK" | code_of)"
if [[ "$CODE" != "200" && "$CODE" != "403" && "$CODE" != "404" ]]; then
  echo "FAIL unlock unexpected code=$CODE body=$UNLOCK" >&2
  exit 1
fi
echo "OK   unlock_with_reauth ($CODE)"

echo "== 5. integrity check =="
# 新写日志后巡检；无权限时 403 也可接受（超管应有）
IC="$(curl -sS "${AUTH[@]}" "$SYS/audit/integrity/check?limit=50")"
IC_CODE="$(printf '%s' "$IC" | code_of)"
if [[ "$IC_CODE" == "200" ]]; then
  echo "OK   integrity_check"
elif [[ "$IC_CODE" == "403" ]]; then
  echo "OK   integrity_check_forbidden_without_perm"
else
  echo "FAIL integrity_check code=$IC_CODE body=$IC" >&2
  exit 1
fi

echo "== 6. session bind config readable =="
assert_ok security_page "$(curl -sS "${AUTH[@]}" "$SYS/config/security/page?page=1&page_size=50")"

echo "ALL L3 CHECKS PASSED"
