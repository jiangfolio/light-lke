#!/usr/bin/env bash
# 全接口功能冒烟：依赖已启动的 system API、MySQL、Redis。
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BASE="${BASE_URL:-http://127.0.0.1:8888/api/v1}"
PRIV="${PWD_PRIV:-c351ebb6ad36d77acffaa929e770d040033d67d454b3aacc543fc957524e5925}"
USER="${SMOKE_USER:-superadmin}"
PASS="${SMOKE_PASS:-Admin@123456}"
ORG_ID="${SMOKE_ORG_ID:-1}"
REDIS_PASS="${REDIS_PASS:-infra123!}"
MYSQL_ROOT_PASSWORD="${MYSQL_ROOT_PASSWORD:-infra123!}"

redis_cli() {
  if [[ -n "${REDIS_HOST:-}" ]]; then
    redis-cli -h "$REDIS_HOST" -p "${REDIS_PORT:-6379}" -a "$REDIS_PASS" --no-auth-warning "$@"
  else
    docker exec redis redis-cli -a "$REDIS_PASS" --no-auth-warning "$@"
  fi
}

mysql_cli() {
  if [[ -n "${MYSQL_HOST:-}" ]]; then
    mysql -h"$MYSQL_HOST" -P"${MYSQL_PORT:-3306}" -uroot -p"$MYSQL_ROOT_PASSWORD" --default-character-set=utf8mb4 "$@"
  else
    docker exec mysql mysql -uroot -p"$MYSQL_ROOT_PASSWORD" --default-character-set=utf8mb4 "$@"
  fi
}

enc() { go run "$ROOT/scripts/pwdenc/main.go" "$PRIV" "$1"; }
json_get() { python3 -c "import sys,json; d=json.load(sys.stdin); print(d$1)"; }

assert_ok() {
  local name="$1" body="$2"
  local code
  if [[ -z "${body//[[:space:]]/}" ]]; then
    echo "FAIL $name empty response body" >&2
    exit 1
  fi
  code="$(printf '%s' "$body" | python3 -c "import sys,json; print(json.load(sys.stdin).get('code',-999))")"
  if [[ "$code" != "200" ]]; then
    echo "FAIL $name code=$code body=$body" >&2
    exit 1
  fi
  echo "OK   $name"
}

assert_http_ok() {
  local name="$1" http_code="$2" body="$3"
  if [[ "$http_code" != "200" ]]; then
    echo "FAIL $name http=$http_code body=$body" >&2
    exit 1
  fi
  echo "OK   $name (http=$http_code)"
}

# 断言业务包络 code（HTTP 常为 200）
assert_biz_code() {
  local name="$1" want="$2" body="$3"
  local got
  if [[ -z "${body//[[:space:]]/}" ]]; then
    echo "FAIL $name empty response body" >&2
    exit 1
  fi
  got="$(printf '%s' "$body" | python3 -c "import sys,json; print(json.load(sys.stdin).get('code',-999))")"
  if [[ "$got" != "$want" ]]; then
    echo "FAIL $name want=$want got=$got body=$body" >&2
    exit 1
  fi
  echo "OK   $name ($got)"
}

# 清限流，避免干扰
while IFS= read -r k; do
  [[ -n "$k" ]] && redis_cli DEL "$k" >/dev/null || true
done < <(redis_cli --scan --pattern 'admin:rl:*' 2>/dev/null || true)

echo "== captcha / public_key / config.public =="
CAP="$(curl -sS "$BASE/auth/captcha")"
assert_ok captcha "$CAP"
CID="$(printf '%s' "$CAP" | json_get "['data']['captcha_id']")"
CCODE="$(redis_cli GET "admin:captcha:$CID" 2>/dev/null | tr -d '\r')"
if [[ -z "$CCODE" ]]; then
  echo "FAIL captcha code missing in redis for $CID" >&2
  exit 1
fi
assert_ok public_key "$(curl -sS "$BASE/auth/public_key")"
assert_ok config_public "$(curl -sS "$BASE/config/public")"

echo "== login + reauth =="
CPWD="$(enc "$PASS")"
LOGIN="$(curl -sS -X POST "$BASE/auth/login" -H 'Content-Type: application/json' \
  -d "{\"login_type\":\"password\",\"username\":\"$USER\",\"password\":\"$CPWD\",\"captcha_id\":\"$CID\",\"captcha_code\":\"$CCODE\"}")"
assert_ok login "$LOGIN"
TOKEN="$(printf '%s' "$LOGIN" | json_get "['data']['token']")"
ME="$(printf '%s' "$LOGIN" | json_get "['data']['user']['id']")"
AUTH=(-H "Authorization: $TOKEN" -H 'Content-Type: application/json')
# 票据一次性消费；敏感操作前调用 refresh_reauth
refresh_reauth() {
  local body ticket
  body="$(curl -sS -X POST "${AUTH[@]}" "$BASE/auth/reauth" -d "{\"password\":\"$CPWD\"}")"
  assert_ok "reauth_$1" "$body"
  ticket="$(printf '%s' "$body" | json_get "['data']['reauth_ticket']")"
  AUTH_R=(-H "Authorization: $TOKEN" -H "X-Reauth-Ticket: $ticket" -H 'Content-Type: application/json')
}
refresh_reauth init

echo "== dict =="
assert_ok dict_type_page "$(curl -sS "${AUTH[@]}" "$BASE/dict/type/page?page=1&page_size=20")"
NEW_CODE="smoke_dict_$(date +%s)"
DCREATE="$(curl -sS -X POST "${AUTH[@]}" "$BASE/dict/type/create" -d "{\"dict_code\":\"$NEW_CODE\",\"label\":\"冒烟字典\",\"sort\":\"0\",\"status\":\"1\"}")"
assert_ok dict_type_create "$DCREATE"
DID="$(printf '%s' "$DCREATE" | json_get "['data']['id']")"
assert_ok dict_type_detail "$(curl -sS "${AUTH[@]}" "$BASE/dict/type/detail?id=$DID")"
ICREATE="$(curl -sS -X POST "${AUTH[@]}" "$BASE/dict/item/create" -d "{\"parent_id\":\"$DID\",\"label\":\"项A\",\"value\":\"a\",\"sort\":\"1\",\"status\":\"1\"}")"
assert_ok dict_item_create "$ICREATE"
IID="$(printf '%s' "$ICREATE" | json_get "['data']['id']")"
assert_ok dict_item_page "$(curl -sS "${AUTH[@]}" "$BASE/dict/item/page?page=1&page_size=20&parent_id=$DID")"
assert_ok dict_item_detail "$(curl -sS "${AUTH[@]}" "$BASE/dict/item/detail?id=$IID")"
assert_ok dict_item_update "$(curl -sS -X POST "${AUTH[@]}" "$BASE/dict/item/update" -d "{\"id\":\"$IID\",\"label\":\"项A改\"}")"
assert_ok dict_type_update "$(curl -sS -X POST "${AUTH[@]}" "$BASE/dict/type/update" -d "{\"id\":\"$DID\",\"label\":\"冒烟字典改\"}")"
assert_ok dict_by_code "$(curl -sS "${AUTH[@]}" "$BASE/dict/by_code?dict_code=$NEW_CODE")"
assert_ok dict_item_delete "$(curl -sS -X POST "${AUTH[@]}" "$BASE/dict/item/delete" -d "{\"ids\":[\"$IID\"]}")"
assert_ok dict_type_delete "$(curl -sS -X POST "${AUTH[@]}" "$BASE/dict/type/delete" -d "{\"ids\":[\"$DID\"]}")"

echo "== org =="
assert_ok org_page "$(curl -sS "${AUTH[@]}" "$BASE/org/page?page=1&page_size=20")"
assert_ok org_tree "$(curl -sS "${AUTH[@]}" "$BASE/org/tree")"
assert_ok org_detail "$(curl -sS "${AUTH[@]}" "$BASE/org/detail?id=$ORG_ID")"
OCREATE="$(curl -sS -X POST "${AUTH[@]}" "$BASE/org/create" -d "{\"parent_id\":\"$ORG_ID\",\"name\":\"冒烟组织\",\"code\":\"smoke_org_$(date +%s)\",\"sort\":\"9\",\"status\":\"1\"}")"
assert_ok org_create "$OCREATE"
OID="$(printf '%s' "$OCREATE" | json_get "['data']['id']")"
assert_ok org_update "$(curl -sS -X POST "${AUTH[@]}" "$BASE/org/update" -d "{\"id\":\"$OID\",\"name\":\"冒烟组织改\"}")"

echo "== user =="
assert_ok user_page "$(curl -sS "${AUTH[@]}" "$BASE/user/page?page=1&page_size=20")"
UPWD="$(enc 'Smoke@123456')"
UCREATE="$(curl -sS -X POST "${AUTH[@]}" "$BASE/user/create" -d "{\"org_id\":\"$ORG_ID\",\"username\":\"smoke_u_$(date +%s)\",\"password\":\"$UPWD\",\"nickname\":\"冒烟\",\"status\":\"1\"}")"
assert_ok user_create "$UCREATE"
USER_ID="$(printf '%s' "$UCREATE" | json_get "['data']['id']")"
assert_ok user_detail "$(curl -sS "${AUTH[@]}" "$BASE/user/detail?id=$USER_ID")"
assert_ok user_update "$(curl -sS -X POST "${AUTH[@]}" "$BASE/user/update" -d "{\"id\":\"$USER_ID\",\"nickname\":\"冒烟改\"}")"
# 绑非保护角色（sys_admin）；避免 smoke 依赖把 super_admin 绑给测试号
ROLE_ID="$(curl -sS "${AUTH[@]}" "$BASE/role/page?page=1&page_size=20" | python3 -c "import sys,json; items=json.load(sys.stdin)['data']['items'];
print(next((i['id'] for i in items if i.get('code')=='sys_admin'), items[1]['id'] if len(items)>1 else items[0]['id']))")"
refresh_reauth user_bind
assert_ok user_bind "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/user/bind_roles" -d "{\"user_id\":\"$USER_ID\",\"role_ids\":[\"$ROLE_ID\"]}")"
# bind 已消费一次性票据；unbind 同属敏感操作，需重新二次确认
refresh_reauth user_unbind
assert_ok user_unbind "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/user/unbind_roles" -d "{\"user_id\":\"$USER_ID\",\"role_ids\":[\"$ROLE_ID\"]}")"
assert_ok user_resources "$(curl -sS "${AUTH[@]}" "$BASE/user/resources?user_id=$ME")"
refresh_reauth user_unlock
assert_ok user_unlock "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/user/unlock" -d "{\"id\":\"$USER_ID\"}")"

echo "== biz user =="
assert_ok biz_user_page "$(curl -sS "${AUTH[@]}" "$BASE/biz/user/page?page=1&page_size=20")"
BU_NAME="smoke_biz_$(date +%s)"
BUCREATE="$(curl -sS -X POST "${AUTH[@]}" "$BASE/biz/user/create" -d "{\"username\":\"$BU_NAME\",\"password\":\"$UPWD\",\"nickname\":\"门户冒烟\",\"status\":\"1\"}")"
assert_ok biz_user_create "$BUCREATE"
BUID="$(printf '%s' "$BUCREATE" | json_get "['data']['id']")"
assert_ok biz_user_detail "$(curl -sS "${AUTH[@]}" "$BASE/biz/user/detail?id=$BUID")"
assert_ok biz_user_update "$(curl -sS -X POST "${AUTH[@]}" "$BASE/biz/user/update" -d "{\"id\":\"$BUID\",\"nickname\":\"门户冒烟改\"}")"
assert_ok biz_user_unlock "$(curl -sS -X POST "${AUTH[@]}" "$BASE/biz/user/unlock" -d "{\"id\":\"$BUID\"}")"

echo "== role =="
assert_ok role_page "$(curl -sS "${AUTH[@]}" "$BASE/role/page?page=1&page_size=20")"
RCREATE="$(curl -sS -X POST "${AUTH[@]}" "$BASE/role/create" -d "{\"name\":\"冒烟角色\",\"code\":\"smoke_role_$(date +%s)\",\"data_scope\":\"1\",\"status\":\"1\"}")"
assert_ok role_create "$RCREATE"
RID="$(printf '%s' "$RCREATE" | json_get "['data']['id']")"
assert_ok role_detail "$(curl -sS "${AUTH[@]}" "$BASE/role/detail?id=$RID")"
assert_ok role_update "$(curl -sS -X POST "${AUTH[@]}" "$BASE/role/update" -d "{\"id\":\"$RID\",\"name\":\"冒烟角色改\",\"data_scope\":\"1\"}")"
RES_ID="$(curl -sS "${AUTH[@]}" "$BASE/resource/page?page=1&page_size=5" | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['items'][0]['id'])")"
refresh_reauth role_bind
assert_ok role_bind "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/role/bind_resources" -d "{\"role_id\":\"$RID\",\"resource_ids\":[\"$RES_ID\"]}")"
refresh_reauth role_unbind
assert_ok role_unbind "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/role/unbind_resources" -d "{\"role_id\":\"$RID\",\"resource_ids\":[\"$RES_ID\"]}")"

echo "== resource =="
assert_ok resource_page "$(curl -sS "${AUTH[@]}" "$BASE/resource/page?page=1&page_size=20")"
# list 必须带 parent_id（按父节点拉子资源）
DIR_ID="$(curl -sS "${AUTH[@]}" "$BASE/resource/page?page=1&page_size=5&type=directory" | python3 -c "import sys,json; d=json.load(sys.stdin); print(d['data']['items'][0]['id'])")"
assert_ok resource_list "$(curl -sS "${AUTH[@]}" "$BASE/resource/list?parent_id=$DIR_ID")"
assert_ok resource_tree "$(curl -sS "${AUTH[@]}" "$BASE/resource/tree")"
assert_ok resource_detail "$(curl -sS "${AUTH[@]}" "$BASE/resource/detail?id=$RES_ID")"
RSC="$(curl -sS -X POST "${AUTH[@]}" "$BASE/resource/create" -d "{\"parent_id\":\"\",\"name\":\"冒烟目录\",\"type\":\"directory\",\"path\":\"/smoke_$(date +%s)\",\"sort\":\"99\",\"status\":\"1\"}")"
assert_ok resource_create "$RSC"
RSID="$(printf '%s' "$RSC" | json_get "['data']['id']")"
assert_ok resource_update "$(curl -sS -X POST "${AUTH[@]}" "$BASE/resource/update" -d "{\"id\":\"$RSID\",\"name\":\"冒烟目录改\"}")"

echo "== notice =="
assert_ok notice_page "$(curl -sS "${AUTH[@]}" "$BASE/notice/page?page=1&page_size=20&side=admin")"
assert_ok notice_published_page "$(curl -sS "${AUTH[@]}" "$BASE/notice/published_page?page=1&page_size=20&side=admin")"
# 创建强制草稿，需带 side；发布后再验 published_detail
NCREATE="$(curl -sS -X POST "${AUTH[@]}" "$BASE/notice/create" -d "{\"title\":\"冒烟公告\",\"content\":\"内容\",\"type\":\"1\",\"side\":\"admin\",\"sort\":\"0\"}")"
assert_ok notice_create "$NCREATE"
NID="$(printf '%s' "$NCREATE" | json_get "['data']['id']")"
assert_ok notice_detail "$(curl -sS "${AUTH[@]}" "$BASE/notice/detail?id=$NID")"
assert_ok notice_publish "$(curl -sS -X POST "${AUTH[@]}" "$BASE/notice/update" -d "{\"id\":\"$NID\",\"status\":\"1\"}")"
assert_ok notice_published_detail "$(curl -sS "${AUTH[@]}" "$BASE/notice/published_detail?id=$NID")"
assert_ok notice_update "$(curl -sS -X POST "${AUTH[@]}" "$BASE/notice/update" -d "{\"id\":\"$NID\",\"title\":\"冒烟公告改\"}")"
assert_ok notice_offline "$(curl -sS -X POST "${AUTH[@]}" "$BASE/notice/update" -d "{\"id\":\"$NID\",\"status\":\"0\"}")"
assert_ok notice_publish_again "$(curl -sS -X POST "${AUTH[@]}" "$BASE/notice/update" -d "{\"id\":\"$NID\",\"status\":\"1\"}")"

echo "== shortcut =="
SLIST="$(curl -sS "${AUTH[@]}" "$BASE/shortcut/list")"
assert_ok shortcut_list "$SLIST"
# 清掉已有快捷入口，保证 create 幂等可测
EXIST_IDS="$(printf '%s' "$SLIST" | python3 -c "import sys,json; d=json.load(sys.stdin); print(','.join([i['id'] for i in (d.get('data') or {}).get('items') or []]))")"
if [[ -n "$EXIST_IDS" ]]; then
  IDS_JSON="$(python3 -c "print(','.join(['\"%s\"'%x for x in '$EXIST_IDS'.split(',') if x]))")"
  assert_ok shortcut_clear "$(curl -sS -X POST "${AUTH[@]}" "$BASE/shortcut/delete" -d "{\"ids\":[$IDS_JSON]}")"
fi
MENU_ID="$(curl -sS "${AUTH[@]}" "$BASE/resource/page?page=1&page_size=20&type=menu" | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['items'][0]['id'])")"
SC="$(curl -sS -X POST "${AUTH[@]}" "$BASE/shortcut/create" -d "{\"resource_id\":\"$MENU_ID\",\"sort\":\"1\"}")"
assert_ok shortcut_create "$SC"
SCID="$(printf '%s' "$SC" | json_get "['data']['id']")"
assert_ok shortcut_update "$(curl -sS -X POST "${AUTH[@]}" "$BASE/shortcut/update" -d "{\"id\":\"$SCID\",\"sort\":\"2\"}")"

echo "== session =="
assert_ok session_stats "$(curl -sS "${AUTH[@]}" "$BASE/session/stats")"
assert_ok session_page "$(curl -sS "${AUTH[@]}" "$BASE/session/page?page=1&page_size=20&realm=admin")"
assert_ok session_tokens "$(curl -sS "${AUTH[@]}" "$BASE/session/tokens?realm=admin&user_id=$ME")"

echo "== config / storage / security / audit =="
assert_ok config_page "$(curl -sS "${AUTH[@]}" "$BASE/config/page?page=1&page_size=20")"
# 专用页分组：显式 group 可拉 storage
assert_ok config_page_storage "$(curl -sS "${AUTH[@]}" "$BASE/config/page?page=1&page_size=50&group_name=storage")"
CFG_ROW="$(curl -sS "${AUTH[@]}" "$BASE/config/detail?config_key=storage.local.root")"
assert_ok config_detail_storage "$CFG_ROW"
ROOT_VAL="$(printf '%s' "$CFG_ROW" | json_get "['data']['config_value']")"
assert_ok config_update_storage "$(curl -sS -X POST "${AUTH[@]}" "$BASE/config/update" -d "{\"items\":[{\"config_key\":\"storage.local.root\",\"config_value\":\"$ROOT_VAL\"}]}")"
# 安全项禁止走普通 config/detail；从 security/page 取 TTL 原值再幂等更新
assert_biz_code config_detail_security_deny 403 "$(curl -sS "${AUTH[@]}" "$BASE/config/detail?config_key=auth.token_ttl_seconds")"
SEC_PAGE="$(curl -sS "${AUTH[@]}" "$BASE/config/security/page?page=1&page_size=50")"
assert_ok config_security_page "$SEC_PAGE"
TTL_VAL="$(printf '%s' "$SEC_PAGE" | python3 -c "
import sys,json
items=json.load(sys.stdin)['data']['items']
print(next(i['config_value'] for i in items if i.get('config_key')=='auth.token_ttl_seconds'))
")"
[[ -n "$TTL_VAL" ]] || { echo "FAIL missing auth.token_ttl_seconds in security page" >&2; exit 1; }
refresh_reauth security_update
assert_ok config_security_update "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/config/security/update" -d "{\"items\":[{\"config_key\":\"auth.token_ttl_seconds\",\"config_value\":\"$TTL_VAL\"}]}")"
assert_ok audit_login "$(curl -sS "${AUTH[@]}" "$BASE/audit/login_page?page=1&page_size=10")"
assert_ok audit_oper "$(curl -sS "${AUTH[@]}" "$BASE/audit/oper_page?page=1&page_size=10")"
assert_ok audit_my_login "$(curl -sS "${AUTH[@]}" "$BASE/audit/my_login_page?page=1&page_size=10")"
assert_ok audit_my_oper "$(curl -sS "${AUTH[@]}" "$BASE/audit/my_oper_page?page=1&page_size=10")"
assert_ok audit_integrity "$(curl -sS "${AUTH[@]}" "$BASE/audit/integrity_check?limit=20")"
# 导出：超 31 天应业务 400；≤30 天返回 CSV（HTTP 200，非 JSON 包络）
refresh_reauth audit_export_span
SPAN_BODY="$(curl -sS "${AUTH_R[@]}" \
  "$BASE/audit/login_export?created_from=2020-01-01%2000:00:00&created_to=2099-01-01%2000:00:00")"
assert_biz_code audit_login_export_span 400 "$SPAN_BODY"
refresh_reauth audit_export
FROM_TS="$(python3 -c 'from datetime import datetime,timedelta; print((datetime.now()-timedelta(days=30)).strftime("%Y-%m-%d %H:%M:%S"))')"
TO_TS="$(python3 -c 'from datetime import datetime; print(datetime.now().strftime("%Y-%m-%d %H:%M:%S"))')"
EXP_CODE="$(curl -sS -o /tmp/audit_login_export.csv -w '%{http_code}' "${AUTH_R[@]}" \
  --get --data-urlencode "created_from=$FROM_TS" --data-urlencode "created_to=$TO_TS" \
  "$BASE/audit/login_export")"
assert_http_ok audit_login_export "$EXP_CODE" "$(head -c 80 /tmp/audit_login_export.csv)"
python3 -c '
raw=open("/tmp/audit_login_export.csv","rb").read()
text=raw.decode("utf-8-sig", errors="replace")
assert text.startswith("id,"), text[:80]
print("OK   audit_login_export_csv")
'

echo "== cleanup =="
assert_ok shortcut_delete "$(curl -sS -X POST "${AUTH[@]}" "$BASE/shortcut/delete" -d "{\"ids\":[\"$SCID\"]}")"
assert_ok notice_delete "$(curl -sS -X POST "${AUTH[@]}" "$BASE/notice/delete" -d "{\"ids\":[\"$NID\"]}")"
assert_ok biz_user_delete "$(curl -sS -X POST "${AUTH[@]}" "$BASE/biz/user/delete" -d "{\"ids\":[\"$BUID\"]}")"
refresh_reauth user_delete
assert_ok user_delete "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/user/delete" -d "{\"ids\":[\"$USER_ID\"]}")"
refresh_reauth role_delete
assert_ok role_delete "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/role/delete" -d "{\"ids\":[\"$RID\"]}")"
assert_ok resource_delete "$(curl -sS -X POST "${AUTH[@]}" "$BASE/resource/delete" -d "{\"ids\":[\"$RSID\"]}")"
assert_ok org_delete "$(curl -sS -X POST "${AUTH[@]}" "$BASE/org/delete" -d "{\"ids\":[\"$OID\"]}")"

echo "== change_password + logout =="
OLD_ENC="$(enc "$PASS")"
NEW_ENC="$(enc 'Admin@123456x')"
assert_ok change_password "$(curl -sS -X POST "${AUTH[@]}" "$BASE/auth/change_password" -d "{\"old_password\":\"$OLD_ENC\",\"new_password\":\"$NEW_ENC\"}")"
mysql_cli -e \
  "USE light_gozero; UPDATE sys_user SET must_change_password=0, password_hash='\$2a\$10\$h82iSyCZiOwJV9EbIq5awOd3zdB6WGMR8MHfgtzQoBTIpxymvz6zK' WHERE username='${USER}'; DELETE FROM sys_password_history WHERE user_id IN (SELECT id FROM (SELECT id FROM sys_user WHERE username='${USER}') t);" \
  >/dev/null 2>&1 || true
# 重新登录后 logout
CAP2="$(curl -sS "$BASE/auth/captcha")"
CID2="$(printf '%s' "$CAP2" | json_get "['data']['captcha_id']")"
CCODE2="$(redis_cli GET "admin:captcha:$CID2" | tr -d '\r')"
LOGIN2="$(curl -sS -X POST "$BASE/auth/login" -H 'Content-Type: application/json' \
  -d "{\"login_type\":\"password\",\"username\":\"$USER\",\"password\":\"$CPWD\",\"captcha_id\":\"$CID2\",\"captcha_code\":\"$CCODE2\"}")"
assert_ok login_again "$LOGIN2"
TOK2="$(printf '%s' "$LOGIN2" | json_get "['data']['token']")"
assert_ok logout "$(curl -sS -X POST -H "Authorization: $TOK2" -H 'Content-Type: application/json' "$BASE/auth/logout" -d '{}')"

echo "ALL SMOKE PASSED"
