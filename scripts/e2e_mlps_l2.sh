#!/usr/bin/env bash
# 等保二级专项联调：并发会话 / 锁定吊销 / 停用角色 / 空闲超时 / 审计导出 / portal
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
SYS="${SYS_BASE:-http://127.0.0.1:8888/api/v1}"
PORTAL="${PORTAL_BASE:-http://127.0.0.1:8890/api/v1}"
PRIV="${PWD_PRIV:-c351ebb6ad36d77acffaa929e770d040033d67d454b3aacc543fc957524e5925}"
USER="${SMOKE_USER:-superadmin}"
PASS="${SMOKE_PASS:-Admin@123456}"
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

assert_ok() {
  local name="$1" body="$2"
  expect_code "$name" 200 "$body"
}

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

# 清限流，避免干扰
redis_cli --scan --pattern 'admin:rl:*' | while read -r k; do [[ -n "$k" ]] && redis_cli DEL "$k" >/dev/null; done || true
redis_cli --scan --pattern 'portal:rl:*' | while read -r k; do [[ -n "$k" ]] && redis_cli DEL "$k" >/dev/null; done || true

echo "== 0. public config includes idle =="
PUB="$(curl -sS "$SYS/config/public")"
assert_ok config_public "$PUB"
echo "$PUB" | python3 -c "import sys,json; items=json.load(sys.stdin)['data']['items']; keys={i['config_key'] for i in items}; assert 'auth.idle_timeout_seconds' in keys, keys"

echo "== 1. concurrent sessions (max=2) =="
# 先登录超管，经安全配置接口改并发上限并刷缓存
BOOT="$(login_sys "$USER" "$PASS")"
assert_ok boot_login "$BOOT"
BTOK="$(printf '%s' "$BOOT" | json_get "['data']['token']")"
BAUTH=(-H "Authorization: $BTOK" -H 'Content-Type: application/json')
RT="$(curl -sS -X POST "${BAUTH[@]}" "$SYS/auth/reauth" -d "{\"password\":\"$(enc "$PASS")\"}")"
assert_ok reauth_boot "$RT"
BTKT="$(printf '%s' "$RT" | json_get "['data']['reauth_ticket']")"
assert_ok set_max_concurrent "$(curl -sS -X POST -H "Authorization: $BTOK" -H "X-Reauth-Ticket: $BTKT" -H 'Content-Type: application/json' \
  "$SYS/config/security/update" -d \
  '{"items":[{"config_key":"auth.max_concurrent_sessions","config_value":"2"}]}')"
# 踢掉 boot 会话，重新连登 3 次
curl -sS -X POST -H "Authorization: $BTOK" "$SYS/auth/logout" >/dev/null || true

TOKENS=()
for i in 1 2 3; do
  BODY="$(login_sys "$USER" "$PASS")"
  assert_ok "login_$i" "$BODY"
  TOKENS+=("$(printf '%s' "$BODY" | json_get "['data']['token']")")
  sleep 1
done
ALIVE=0
for t in "${TOKENS[@]}"; do
  C="$(curl -sS -H "Authorization: $t" "$SYS/org/page?page=1&page_size=1" | code_of)"
  if [[ "$C" == "200" ]]; then ALIVE=$((ALIVE+1)); fi
done
if [[ "$ALIVE" -gt 2 ]]; then
  echo "FAIL concurrent: alive=$ALIVE want<=2" >&2
  exit 1
fi
expect_code newest_alive 200 "$(curl -sS -H "Authorization: ${TOKENS[2]}" "$SYS/org/page?page=1&page_size=1")"
echo "OK   concurrent_sessions (alive=$ALIVE)"

echo "== 2. lock kills existing sessions =="
# 建测试用户并登录，再用错误密码打满失败次数（Go 侧写入 locked_until + 吊销会话）
mysql_cli -e "USE light_gozero;
INSERT INTO sys_user (username,nickname,password_hash,org_id,status,fail_count,must_change_password,password_changed_at,created_by,updated_by)
SELECT 'mlps_lock','锁测','\$2a\$10\$h82iSyCZiOwJV9EbIq5awOd3zdB6WGMR8MHfgtzQoBTIpxymvz6zK',1,1,0,0,NOW(3),0,0
FROM DUAL WHERE NOT EXISTS (SELECT 1 FROM sys_user WHERE username='mlps_lock');
UPDATE sys_user SET fail_count=0, locked_until=NULL, status=1 WHERE username='mlps_lock';
" >/dev/null
LOCK_LOGIN="$(login_sys mlps_lock "$PASS")"
if [[ "$(printf '%s' "$LOCK_LOGIN" | code_of)" != "200" ]]; then
  echo "FAIL lock user login: $LOCK_LOGIN" >&2
  exit 1
fi
LOCK_TOK="$(printf '%s' "$LOCK_LOGIN" | json_get "['data']['token']")"
# 连续错误密码触发锁定（默认阈值 5）
BAD="$(enc 'WrongPass@999')"
for i in 1 2 3 4 5; do
  CAP="$(curl -sS "$SYS/auth/captcha")"
  CID="$(printf '%s' "$CAP" | json_get "['data']['captcha_id']")"
  CCODE="$(redis_cli GET "admin:captcha:$CID" | tr -d '\r')"
  curl -sS -X POST "$SYS/auth/login" -H 'Content-Type: application/json' \
    -d "{\"username\":\"mlps_lock\",\"password\":\"$BAD\",\"captcha_id\":\"$CID\",\"captcha_code\":\"$CCODE\"}" >/dev/null
done
expect_code locked_token_blocked 401 "$(curl -sS -X POST -H "Authorization: $LOCK_TOK" "$SYS/auth/logout")"
echo "OK   lock_blocks_existing_session"

echo "== 3. disabled role drops permissions =="
# 用超管建角色+用户绑定，停用角色后资源权限应空（或无按钮码）
ADMIN="$(login_sys "$USER" "$PASS")"
assert_ok admin_login "$ADMIN"
ATOK="$(printf '%s' "$ADMIN" | json_get "['data']['token']")"
AUTH=(-H "Authorization: $ATOK" -H 'Content-Type: application/json')
# 清理上次残留
mysql_cli -e "USE light_gozero;
DELETE FROM rel_user_role WHERE role_id IN (SELECT id FROM sys_role WHERE code='mlps_role_tmp');
DELETE FROM rel_role_resources WHERE role_id IN (SELECT id FROM sys_role WHERE code='mlps_role_tmp');
DELETE FROM sys_role WHERE code='mlps_role_tmp';" >/dev/null
ROLE="$(curl -sS -X POST "${AUTH[@]}" "$SYS/role/create" -d '{"name":"mlps角色","code":"mlps_role_tmp","data_scope":"1","status":"1"}')"
assert_ok role_create "$ROLE"
RID="$(printf '%s' "$ROLE" | json_get "['data']['id']")"
# 绑定一个已知按钮资源 id=54 login_page（需二次确认）
BRT="$(curl -sS -X POST "${AUTH[@]}" "$SYS/auth/reauth" -d "{\"password\":\"$(enc "$PASS")\"}")"
assert_ok reauth_bind "$BRT"
BTKT2="$(printf '%s' "$BRT" | json_get "['data']['reauth_ticket']")"
assert_ok role_bind "$(curl -sS -X POST -H "Authorization: $ATOK" -H "X-Reauth-Ticket: $BTKT2" -H 'Content-Type: application/json' \
  "$SYS/role/bind_resources" -d "{\"role_id\":\"$RID\",\"resource_ids\":[\"54\"]}")"
mysql_cli -e "USE light_gozero;
INSERT INTO sys_user (username,nickname,password_hash,org_id,status,fail_count,must_change_password,password_changed_at,created_by,updated_by)
SELECT 'mlps_rbac','权测','\$2a\$10\$h82iSyCZiOwJV9EbIq5awOd3zdB6WGMR8MHfgtzQoBTIpxymvz6zK',1,1,0,0,NOW(3),0,0
FROM DUAL WHERE NOT EXISTS (SELECT 1 FROM sys_user WHERE username='mlps_rbac');
UPDATE sys_user SET status=1, fail_count=0, locked_until=NULL, must_change_password=0 WHERE username='mlps_rbac';
SET @uid=(SELECT id FROM sys_user WHERE username='mlps_rbac');
DELETE FROM rel_user_role WHERE user_id=@uid;
INSERT INTO rel_user_role (user_id, role_id, created_by) VALUES (@uid, $RID, 0);
" >/dev/null
# 清 rbac 缓存
redis_cli --scan --pattern 'rbac:*' | while read -r k; do [[ -n "$k" ]] && redis_cli DEL "$k" >/dev/null; done || true
RBAC_LOGIN="$(login_sys mlps_rbac "$PASS")"
assert_ok rbac_user_login "$RBAC_LOGIN"
RTOK="$(printf '%s' "$RBAC_LOGIN" | json_get "['data']['token']")"
# 有权限时应能 login_page
expect_code rbac_before 200 "$(curl -sS -H "Authorization: $RTOK" "$SYS/audit/login_page?page=1&page_size=1")"
# 停用角色
assert_ok role_disable "$(curl -sS -X POST "${AUTH[@]}" "$SYS/role/update" -d "{\"id\":\"$RID\",\"status\":\"0\"}")"
expect_code rbac_after 403 "$(curl -sS -H "Authorization: $RTOK" "$SYS/audit/login_page?page=1&page_size=1")"
echo "OK   disabled_role_no_perm"

echo "== 4. idle timeout =="
IDLE_ADMIN="$(login_sys "$USER" "$PASS")"
assert_ok idle_admin_login "$IDLE_ADMIN"
IATOK="$(printf '%s' "$IDLE_ADMIN" | json_get "['data']['token']")"
IAUTH=(-H "Authorization: $IATOK" -H 'Content-Type: application/json')
IRT="$(curl -sS -X POST "${IAUTH[@]}" "$SYS/auth/reauth" -d "{\"password\":\"$(enc "$PASS")\"}")"
assert_ok reauth_idle "$IRT"
ITKT="$(printf '%s' "$IRT" | json_get "['data']['reauth_ticket']")"
assert_ok set_idle "$(curl -sS -X POST -H "Authorization: $IATOK" -H "X-Reauth-Ticket: $ITKT" -H 'Content-Type: application/json' \
  "$SYS/config/security/update" -d \
  '{"items":[{"config_key":"auth.idle_timeout_seconds","config_value":"2"}]}')"
IDLE_LOGIN="$(login_sys "$USER" "$PASS")"
assert_ok idle_login "$IDLE_LOGIN"
ITOK="$(printf '%s' "$IDLE_LOGIN" | json_get "['data']['token']")"
KEY="admin:auth:token:$ITOK"
RAW="$(redis_cli GET "$KEY")"
python3 - <<PY
import json,time
raw='''$RAW'''
info=json.loads(raw)
info['last_active_at']=int(time.time())-10
open('/tmp/mlps_sess.json','w').write(json.dumps(info))
PY
redis_cli SETEX "$KEY" 60 "$(cat /tmp/mlps_sess.json)" >/dev/null
expect_code idle_expired 401 "$(curl -sS -H "Authorization: $ITOK" "$SYS/org/page?page=1&page_size=1")"
echo "OK   idle_timeout"

echo "== 5. audit export =="
redis_cli --scan --pattern 'admin:rl:*' | while read -r k; do [[ -n "$k" ]] && redis_cli DEL "$k" >/dev/null; done || true
ADMIN2="$(login_sys "$USER" "$PASS")"
assert_ok admin_login2 "$ADMIN2"
ATOK2="$(printf '%s' "$ADMIN2" | json_get "['data']['token']")"
# 恢复空闲/并发默认，避免影响后续
RRT="$(curl -sS -X POST -H "Authorization: $ATOK2" -H 'Content-Type: application/json' \
  "$SYS/auth/reauth" -d "{\"password\":\"$(enc "$PASS")\"}")"
assert_ok reauth_restore "$RRT"
RTKT="$(printf '%s' "$RRT" | json_get "['data']['reauth_ticket']")"
assert_ok restore_sess_cfg "$(curl -sS -X POST -H "Authorization: $ATOK2" -H "X-Reauth-Ticket: $RTKT" -H 'Content-Type: application/json' \
  "$SYS/config/security/update" -d \
  '{"items":[{"config_key":"auth.idle_timeout_seconds","config_value":"1800"},{"config_key":"auth.max_concurrent_sessions","config_value":"5"}]}')"
FROM="$(date -d '7 days ago' '+%Y-%m-%d 00:00:00' 2>/dev/null || date -v-7d '+%Y-%m-%d 00:00:00')"
TO="$(date '+%Y-%m-%d 23:59:59')"
FROM_Q="$(python3 -c "import urllib.parse; print(urllib.parse.quote('''$FROM'''))")"
TO_Q="$(python3 -c "import urllib.parse; print(urllib.parse.quote('''$TO'''))")"
ERT="$(curl -sS -X POST -H "Authorization: $ATOK2" -H 'Content-Type: application/json' \
  "$SYS/auth/reauth" -d "{\"password\":\"$(enc "$PASS")\"}")"
assert_ok reauth_export "$ERT"
ETKT="$(printf '%s' "$ERT" | json_get "['data']['reauth_ticket']")"
EXP="$(curl -sS -o /tmp/mlps_login.csv -w '%{http_code}' \
  -H "Authorization: $ATOK2" -H "X-Reauth-Ticket: $ETKT" \
  "$SYS/audit/login_export?created_from=${FROM_Q}&created_to=${TO_Q}")"
if [[ "$EXP" != "200" ]]; then
  echo "FAIL login_export http=$EXP body=$(head -c 400 /tmp/mlps_login.csv)" >&2
  exit 1
fi
if ! grep -q 'username' /tmp/mlps_login.csv; then
  echo "FAIL login_export csv header missing" >&2
  exit 1
fi
echo "OK   audit_login_export"
# 缺参也应走业务 400；二次确认票据一次性，需重新签发
MRT="$(curl -sS -X POST -H "Authorization: $ATOK2" -H 'Content-Type: application/json' \
  "$SYS/auth/reauth" -d "{\"password\":\"$(enc "$PASS")\"}")"
assert_ok reauth_export_missing "$MRT"
MTKT="$(printf '%s' "$MRT" | json_get "['data']['reauth_ticket']")"
expect_code export_missing 400 "$(curl -sS -H "Authorization: $ATOK2" -H "X-Reauth-Ticket: $MTKT" "$SYS/audit/login_export")"

echo "== 6. portal login + register rate limit =="
PCAP="$(curl -sS "$PORTAL/auth/captcha")"
assert_ok portal_captcha "$PCAP"
PCID="$(printf '%s' "$PCAP" | json_get "['data']['captcha_id']")"
PCCODE="$(redis_cli GET "portal:captcha:$PCID" | tr -d '\r')"
# 注册一个用户
REG_USER="mlps_p_$(date +%s)"
REG_PWD="$(enc 'Portal@123456')"
PREG="$(curl -sS -X POST "$PORTAL/auth/register" -H 'Content-Type: application/json' \
  -d "{\"username\":\"$REG_USER\",\"password\":\"$REG_PWD\",\"nickname\":\"门户测\",\"captcha_id\":\"$PCID\",\"captcha_code\":\"$PCCODE\"}")"
assert_ok portal_register "$PREG"
# 打满注册/登录限流
HIT=0
for i in $(seq 1 25); do
  B="$(curl -sS -X POST "$PORTAL/auth/register" -H 'Content-Type: application/json' \
    -d '{"username":"x","password":"aa","captcha_id":"x","captcha_code":"y"}')"
  if [[ "$(printf '%s' "$B" | code_of)" == "429" ]]; then HIT=1; break; fi
done
if [[ "$HIT" != "1" ]]; then
  echo "FAIL portal_register_rate_limit never 429" >&2
  exit 1
fi
echo "OK   portal_register_rate_limit"

echo "== 7. cleanup temp =="
mysql_cli -e "USE light_gozero;
DELETE FROM rel_user_role WHERE user_id IN (SELECT id FROM sys_user WHERE username IN ('mlps_rbac','mlps_lock'));
DELETE FROM sys_user WHERE username IN ('mlps_rbac','mlps_lock');
DELETE FROM rel_role_resources WHERE role_id IN (SELECT id FROM sys_role WHERE code='mlps_role_tmp');
DELETE FROM sys_role WHERE code='mlps_role_tmp';
DELETE FROM biz_user WHERE username LIKE 'mlps_p_%';
UPDATE sys_config SET config_value='1800' WHERE config_key='auth.idle_timeout_seconds';
UPDATE sys_config SET config_value='5' WHERE config_key='auth.max_concurrent_sessions';
" >/dev/null

echo "ALL MLPS L2 E2E PASSED"
