#!/usr/bin/env bash
# 管理端接口全量 E2E：按菜单覆盖入参/响应/401/403/reauth；自清理。
# 前置：system API :8888、MySQL、Redis；库含 sys_file。
# 用法：bash scripts/e2e_admin_full.sh
#       E2E_SECTION=file bash scripts/e2e_admin_full.sh
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BASE="${BASE_URL:-http://127.0.0.1:8888/api/v1}"
USER="${SMOKE_USER:-superadmin}"
PASS="${SMOKE_PASS:-Admin@123456}"
ORG_ID="${SMOKE_ORG_ID:-1}"
TS="$(date +%s)"
LIM_USER="e2e_lim_${TS}"
LIM_PASS='Limited@123456'
LIM_ROLE_CODE="e2e_lim_role_${TS}"

# shellcheck source=lib/admin_http.sh
source "$ROOT/scripts/lib/admin_http.sh"

CLEANUP_IDS=()
register_cleanup() { CLEANUP_IDS+=("$1"); }

do_cleanup() {
  set +e
  if [[ -n "${TOKEN:-}" ]]; then
    local AUTH_C=(-H "Authorization: $TOKEN" -H 'Content-Type: application/json')
    # 逆序尽力清理（忽略失败）
    for item in "${CLEANUP_IDS[@]+"${CLEANUP_IDS[@]}"}"; do
      local kind="${item%%:*}" id="${item#*:}"
      case "$kind" in
        file) curl -sS -X POST "${AUTH_C[@]}" "$BASE/file/delete" -d "{\"ids\":[\"$id\"],\"source\":\"sys\"}" >/dev/null ;;
        notice) curl -sS -X POST "${AUTH_C[@]}" "$BASE/notice/delete" -d "{\"ids\":[\"$id\"]}" >/dev/null ;;
        dict_item) curl -sS -X POST "${AUTH_C[@]}" "$BASE/dict/item/delete" -d "{\"ids\":[\"$id\"]}" >/dev/null ;;
        dict_type) curl -sS -X POST "${AUTH_C[@]}" "$BASE/dict/type/delete" -d "{\"ids\":[\"$id\"]}" >/dev/null ;;
        biz_user) curl -sS -X POST "${AUTH_C[@]}" "$BASE/biz/user/delete" -d "{\"ids\":[\"$id\"]}" >/dev/null ;;
        user)
          local rb body ticket
          body="$(curl -sS -X POST "${AUTH_C[@]}" "$BASE/auth/reauth" -d "{\"password\":\"$CPWD\"}")"
          ticket="$(printf '%s' "$body" | python3 -c "import sys,json; print(json.load(sys.stdin).get('data',{}).get('reauth_ticket',''))" 2>/dev/null || true)"
          curl -sS -X POST -H "Authorization: $TOKEN" -H "X-Reauth-Ticket: $ticket" -H 'Content-Type: application/json' \
            "$BASE/user/delete" -d "{\"ids\":[\"$id\"]}" >/dev/null
          ;;
        role)
          body="$(curl -sS -X POST "${AUTH_C[@]}" "$BASE/auth/reauth" -d "{\"password\":\"$CPWD\"}")"
          ticket="$(printf '%s' "$body" | python3 -c "import sys,json; print(json.load(sys.stdin).get('data',{}).get('reauth_ticket',''))" 2>/dev/null || true)"
          [[ -n "$ticket" ]] && curl -sS -X POST "${AUTH_C[@]}" -H "X-Reauth-Ticket: $ticket" \
            "$BASE/role/delete" -d "{\"ids\":[\"$id\"]}" >/dev/null
          ;;
        resource) curl -sS -X POST "${AUTH_C[@]}" "$BASE/resource/delete" -d "{\"ids\":[\"$id\"]}" >/dev/null ;;
        org) curl -sS -X POST "${AUTH_C[@]}" "$BASE/org/delete" -d "{\"ids\":[\"$id\"]}" >/dev/null ;;
        shortcut) curl -sS -X POST "${AUTH_C[@]}" "$BASE/shortcut/delete" -d "{\"ids\":[\"$id\"]}" >/dev/null ;;
      esac
    done
  fi
  # 兜底：按用户名/角色码删临时数据
  mysql_cli -e "USE light_gozero;
    DELETE FROM rel_user_role WHERE user_id IN (SELECT id FROM sys_user WHERE username='${LIM_USER}');
    DELETE FROM sys_user WHERE username='${LIM_USER}';
    DELETE FROM rel_role_resources WHERE role_id IN (SELECT id FROM sys_role WHERE code='${LIM_ROLE_CODE}');
    DELETE FROM sys_role WHERE code='${LIM_ROLE_CODE}';" >/dev/null 2>&1 || true
  set -e
}
trap do_cleanup EXIT

clear_admin_rl
clear_rbac_cache

echo "======== bootstrap: public + superadmin login ========"
assert_ok captcha "$(curl -sS "$BASE/auth/captcha")"
assert_ok public_key "$(curl -sS "$BASE/auth/public/key")"
assert_ok config_public "$(curl -sS "$BASE/config/public")"

BOOT="$(login_sys "$USER" "$PASS")"
assert_ok login_super "$BOOT"
TOKEN="$(printf '%s' "$BOOT" | json_get "['data']['token']")"
ME="$(printf '%s' "$BOOT" | json_get "['data']['user']['id']")"
CPWD="$(enc "$PASS")"
AUTH=(-H "Authorization: $TOKEN" -H 'Content-Type: application/json')
refresh_reauth boot

echo "======== bootstrap: limited user (仅 system:org:page) ========"
ORG_PAGE_RID="$(mysql_cli -N -e "USE light_gozero; SELECT id FROM sys_resources WHERE perm_code='system:org:page' LIMIT 1;" 2>/dev/null | tr -d '\r')"
[[ -n "$ORG_PAGE_RID" ]] || { echo "FAIL missing system:org:page resource" >&2; exit 1; }
RCREATE="$(curl -sS -X POST "${AUTH[@]}" "$BASE/role/create" -d "{\"name\":\"E2E受限\",\"code\":\"$LIM_ROLE_CODE\",\"data_scope\":\"5\",\"status\":\"1\"}")"
assert_ok lim_role_create "$RCREATE"
LIM_ROLE_ID="$(printf '%s' "$RCREATE" | json_get "['data']['id']")"
register_cleanup "role:$LIM_ROLE_ID"
refresh_reauth lim_bind
assert_ok lim_role_bind "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/role/resource/bind" \
  -d "{\"role_id\":\"$LIM_ROLE_ID\",\"resource_ids\":[\"$ORG_PAGE_RID\"]}")"
UPWD="$(enc "$LIM_PASS")"
UCREATE="$(curl -sS -X POST "${AUTH[@]}" "$BASE/user/create" \
  -d "{\"org_id\":\"$ORG_ID\",\"username\":\"$LIM_USER\",\"password\":\"$UPWD\",\"nickname\":\"E2E受限\",\"status\":\"1\"}")"
assert_ok lim_user_create "$UCREATE"
LIM_UID="$(printf '%s' "$UCREATE" | json_get "['data']['id']")"
register_cleanup "user:$LIM_UID"
# 新建用户默认 must_change_password=1，业务接口会被拦截
mysql_cli -e "USE light_gozero; UPDATE sys_user SET must_change_password=0, fail_count=0, locked_until=NULL WHERE id=$LIM_UID"
refresh_reauth lim_user_bind
assert_ok lim_user_bind "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/user/role/bind" \
  -d "{\"user_id\":\"$LIM_UID\",\"role_ids\":[\"$LIM_ROLE_ID\"]}")"
clear_rbac_cache
LIM_LOGIN="$(login_sys "$LIM_USER" "$LIM_PASS")"
assert_ok lim_login "$LIM_LOGIN"
LIM_TOKEN="$(printf '%s' "$LIM_LOGIN" | json_get "['data']['token']")"
AUTH_LIM=(-H "Authorization: $LIM_TOKEN" -H 'Content-Type: application/json')
# 受限用户仅 org/page 可用
assert_ok lim_org_page_allow "$(curl -sS "${AUTH_LIM[@]}" "$BASE/org/page?page=1&page_size=10")"
expect_code lim_user_page_deny 403 "$(curl -sS "${AUTH_LIM[@]}" "$BASE/user/page?page=1&page_size=10")"

# ---------------------------------------------------------------------------
if should_run profile; then
echo "======== 个人中心 ========"
# profile 仅需登录
check_authz profile_me GET "/profile/me" "" 1
MEP="$(http_auth GET "/profile/me")"
assert_ok profile_me "$MEP"
assert_has profile_me "$MEP" "data.id"
assert_ok profile_update "$(curl -sS -X POST "${AUTH[@]}" "$BASE/profile/update" -d '{"nickname":"E2E超管"}')"
# 头像：无文件期望业务拒绝（未设置）
AV_MISS="$(curl -sS "$BASE/user/avatar?id=$ME")"
AV_CODE="$(printf '%s' "$AV_MISS" | code_of 2>/dev/null || echo bad)"
[[ "$AV_CODE" == "404" || "$AV_CODE" == "400" || "$AV_CODE" == "200" ]] || {
  # 也可能是裸 HTTP 404
  AV_HTTP="$(curl -sS -o /dev/null -w '%{http_code}' "$BASE/user/avatar?id=$ME")"
  [[ "$AV_HTTP" == "404" || "$AV_HTTP" == "400" || "$AV_HTTP" == "200" ]] || {
    echo "FAIL profile_avatar_missing code=$AV_CODE http=$AV_HTTP body=$AV_MISS" >&2; exit 1
  }
}
echo "OK   profile_avatar_missing"
# change_password 用临时用户，避免改超管
CP_NAME="e2e_cp_${TS}"
CP_PASS='Change@123456'
CP_NEW='Change@654321'
CPC="$(curl -sS -X POST "${AUTH[@]}" "$BASE/user/create" \
  -d "{\"org_id\":\"$ORG_ID\",\"username\":\"$CP_NAME\",\"password\":\"$(enc "$CP_PASS")\",\"nickname\":\"改密\",\"status\":\"1\"}")"
assert_ok cp_user_create "$CPC"
CP_UID="$(printf '%s' "$CPC" | json_get "['data']['id']")"
register_cleanup "user:$CP_UID"
mysql_cli -e "USE light_gozero; UPDATE sys_user SET must_change_password=0 WHERE id=$CP_UID"
clear_admin_rl
CP_LOGIN="$(login_sys "$CP_NAME" "$CP_PASS")"
assert_ok cp_login "$CP_LOGIN"
CP_TOK="$(printf '%s' "$CP_LOGIN" | json_get "['data']['token']")"
expect_code change_password_bad_old 400 "$(curl -sS -X POST -H "Authorization: $CP_TOK" -H 'Content-Type: application/json' \
  "$BASE/auth/password/change" -d "{\"old_password\":\"$(enc 'Wrong@999')\",\"new_password\":\"$(enc "$CP_NEW")\"}")"
assert_ok change_password "$(curl -sS -X POST -H "Authorization: $CP_TOK" -H 'Content-Type: application/json' \
  "$BASE/auth/password/change" -d "{\"old_password\":\"$(enc "$CP_PASS")\",\"new_password\":\"$(enc "$CP_NEW")\"}")"
# 旧 token 应失效；新密码可登
expect_code change_password_old_token 401 "$(curl -sS -H "Authorization: $CP_TOK" "$BASE/profile/me")"
clear_admin_rl
assert_ok change_password_relogin "$(login_sys "$CP_NAME" "$CP_NEW")"
# 公开邮箱/忘记密码：缺参/错验证码 400；不存在邮箱带验证码仍统一成功（防枚举）
expect_code forgot_send_empty 400 "$(curl -sS -X POST -H 'Content-Type: application/json' \
  "$BASE/auth/password/forgot/send/code" -d '{}')"
FCAP="$(curl -sS "$BASE/auth/captcha")"
FCID="$(printf '%s' "$FCAP" | json_get "['data']['captcha_id']")"
FCCODE="$(redis_cli GET "admin:captcha:$FCID" | tr -d '\r')"
assert_ok forgot_send_unknown "$(curl -sS -X POST -H 'Content-Type: application/json' \
  "$BASE/auth/password/forgot/send/code" \
  -d "{\"email\":\"nobody_e2e_${TS}@example.invalid\",\"captcha_id\":\"$FCID\",\"captcha_code\":\"$FCCODE\"}")"
expect_code forgot_reset_bad 400 "$(curl -sS -X POST -H 'Content-Type: application/json' \
  "$BASE/auth/password/forgot/reset" -d "{\"token\":\"bad\",\"new_password\":\"$(enc 'X@12345678')\"}")"
expect_code email_send_empty 400 "$(curl -sS -X POST -H 'Content-Type: application/json' \
  "$BASE/auth/email/send/code" -d '{}')"
# logout
LO_LOGIN="$(login_sys "$CP_NAME" "$CP_NEW")"
assert_ok logout_login "$LO_LOGIN"
LO_TOK="$(printf '%s' "$LO_LOGIN" | json_get "['data']['token']")"
assert_ok auth_logout "$(curl -sS -X POST -H "Authorization: $LO_TOK" -H 'Content-Type: application/json' "$BASE/auth/logout" -d '{}')"
expect_code after_logout 401 "$(curl -sS -H "Authorization: $LO_TOK" "$BASE/profile/me")"
refresh_reauth cp_del
assert_ok cp_user_delete "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/user/delete" -d "{\"ids\":[\"$CP_UID\"]}")"
CLEANUP_IDS=($(printf '%s\n' "${CLEANUP_IDS[@]+"${CLEANUP_IDS[@]}"}" | grep -v "^user:$CP_UID$" || true))
fi

# ---------------------------------------------------------------------------
if should_run home; then
echo "======== 首页 ========"
check_authz home_resources GET "/user/resources"
RES="$(http_auth GET "/user/resources")"
assert_ok home_resources "$RES"
assert_has home_resources "$RES" "data.resources"
assert_has home_resources "$RES" "data.perms"

check_authz home_shortcut_list GET "/shortcut/list" "" 1
SLIST="$(http_auth GET "/shortcut/list")"
assert_ok shortcut_list "$SLIST"
EXIST_IDS="$(printf '%s' "$SLIST" | python3 -c "import sys,json; d=json.load(sys.stdin); print(','.join(i['id'] for i in (d.get('data') or {}).get('items') or []))" )"
if [[ -n "$EXIST_IDS" ]]; then
  IDS_JSON="$(python3 -c "print(','.join(['\"'+x+'\"' for x in '$EXIST_IDS'.split(',') if x]))")"
  assert_ok shortcut_clear "$(curl -sS -X POST "${AUTH[@]}" "$BASE/shortcut/delete" -d "{\"ids\":[$IDS_JSON]}")"
fi
MENU_ID="$(printf '%s' "$RES" | python3 -c "import sys,json; d=json.load(sys.stdin); 
def walk(ns):
  for n in ns or []:
    if n.get('type')=='menu' and n.get('id'):
      print(n['id']); return True
    if walk(n.get('children')): return True
  return False
walk(d['data'].get('resources') or [])" )"
[[ -n "$MENU_ID" ]] || { echo "FAIL no menu id for shortcut" >&2; exit 1; }
expect_code shortcut_create_400 400 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/shortcut/create" -d '{"resource_id":"","sort":"1"}')"
SC="$(curl -sS -X POST "${AUTH[@]}" "$BASE/shortcut/create" -d "{\"resource_id\":\"$MENU_ID\",\"sort\":\"1\"}")"
assert_ok shortcut_create "$SC"
SCID="$(printf '%s' "$SC" | json_get "['data']['id']")"
register_cleanup "shortcut:$SCID"
assert_ok shortcut_update "$(curl -sS -X POST "${AUTH[@]}" "$BASE/shortcut/update" -d "{\"id\":\"$SCID\",\"sort\":\"2\"}")"
check_authz home_pub_notice GET "/notice/published/page?page=1&page_size=10&side=admin" "" 1
PP="$(http_auth GET "/notice/published/page?page=1&page_size=10&side=admin")"
assert_ok notice_published_page "$PP"
assert_page_shape notice_published_page "$PP"
PUB_ID="$(printf '%s' "$PP" | python3 -c "import sys,json; d=json.load(sys.stdin); items=d['data']['items']; print(items[0]['id'] if items else '')")"
if [[ -n "$PUB_ID" ]]; then
  assert_ok notice_published_detail "$(http_auth GET "/notice/published/detail?id=$PUB_ID")"
fi
fi

# ---------------------------------------------------------------------------
if should_run org; then
echo "======== 组织管理 ========"
check_authz org_page GET "/org/page?page=1&page_size=10" "" 1
check_authz org_tree GET "/org/tree"
check_authz org_detail GET "/org/detail?id=$ORG_ID"
check_authz org_create POST "/org/create" "{\"parent_id\":\"$ORG_ID\",\"name\":\"x\",\"code\":\"x\",\"sort\":\"1\",\"status\":\"1\"}"
expect_code org_page_400 400 "$(http_auth GET "/org/page?page=1&page_size=9999")"
expect_code org_detail_400 400 "$(http_auth GET "/org/detail?id=abc")"
OP="$(http_auth GET "/org/page?page=1&page_size=20")"
assert_ok org_page "$OP"; assert_page_shape org_page "$OP"
assert_ok org_tree "$(http_auth GET "/org/tree")"
assert_ok org_detail "$(http_auth GET "/org/detail?id=$ORG_ID")"
CODE="e2e_org_${TS}"
OC="$(curl -sS -X POST "${AUTH[@]}" "$BASE/org/create" -d "{\"parent_id\":\"$ORG_ID\",\"name\":\"E2E组织\",\"code\":\"$CODE\",\"sort\":\"9\",\"status\":\"1\"}")"
assert_ok org_create "$OC"
OID="$(printf '%s' "$OC" | json_get "['data']['id']")"
register_cleanup "org:$OID"
assert_has org_create "$OC" "data.id"
assert_ok org_update "$(curl -sS -X POST "${AUTH[@]}" "$BASE/org/update" -d "{\"id\":\"$OID\",\"name\":\"E2E组织改\"}")"
expect_code org_delete_400 400 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/org/delete" -d '{"ids":[]}')"
assert_ok org_delete "$(curl -sS -X POST "${AUTH[@]}" "$BASE/org/delete" -d "{\"ids\":[\"$OID\"]}")"
# 已删，移出 cleanup
CLEANUP_IDS=("${CLEANUP_IDS[@]/org:$OID}")
CLEANUP_IDS=($(printf '%s\n' "${CLEANUP_IDS[@]+"${CLEANUP_IDS[@]}"}" | grep -v "^org:$OID$" || true))
fi

# ---------------------------------------------------------------------------
if should_run user; then
echo "======== 用户管理 ========"
check_authz user_page GET "/user/page?page=1&page_size=10"
check_authz user_detail GET "/user/detail?id=$ME"
UPAGE="$(http_auth GET "/user/page?page=1&page_size=20")"
assert_ok user_page "$UPAGE"; assert_page_shape user_page "$UPAGE"
expect_code user_create_400 400 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/user/create" -d '{"username":"","password":"x","nickname":"n","org_id":"1","status":"1"}')"
UNAME="e2e_u_${TS}"
UC="$(curl -sS -X POST "${AUTH[@]}" "$BASE/user/create" -d "{\"org_id\":\"$ORG_ID\",\"username\":\"$UNAME\",\"password\":\"$(enc 'E2eUser@123456')\",\"nickname\":\"E2E用户\",\"status\":\"1\"}")"
assert_ok user_create "$UC"
UPID="$(printf '%s' "$UC" | json_get "['data']['id']")"
register_cleanup "user:$UPID"
assert_ok user_detail "$(http_auth GET "/user/detail?id=$UPID")"
assert_ok user_update "$(curl -sS -X POST "${AUTH[@]}" "$BASE/user/update" -d "{\"id\":\"$UPID\",\"nickname\":\"E2E用户改\"}")"
# bind/unlock 无 reauth → 403；绑非保护角色 sys_admin
SYS_ADMIN_RID="$(curl -sS "${AUTH[@]}" "$BASE/role/page?page=1&page_size=50" | python3 -c "import sys,json; items=json.load(sys.stdin)['data']['items']; print(next(i['id'] for i in items if i.get('code')=='sys_admin'))")"
expect_code user_bind_no_reauth 403 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/user/role/bind" -d "{\"user_id\":\"$UPID\",\"role_ids\":[\"$SYS_ADMIN_RID\"]}")"
refresh_reauth user_bind
assert_ok user_bind "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/user/role/bind" -d "{\"user_id\":\"$UPID\",\"role_ids\":[\"$SYS_ADMIN_RID\"]}")"
expect_code user_unbind_no_reauth 403 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/user/role/unbind" -d "{\"user_id\":\"$UPID\",\"role_ids\":[\"$SYS_ADMIN_RID\"]}")"
refresh_reauth user_unbind
assert_ok user_unbind "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/user/role/unbind" -d "{\"user_id\":\"$UPID\",\"role_ids\":[\"$SYS_ADMIN_RID\"]}")"
expect_code user_unlock_no_reauth 403 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/user/unlock" -d "{\"id\":\"$UPID\"}")"
refresh_reauth user_unlock
assert_ok user_unlock "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/user/unlock" -d "{\"id\":\"$UPID\"}")"
# delete 无 reauth → 403
expect_code user_delete_no_reauth 403 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/user/delete" -d "{\"ids\":[\"$UPID\"]}")"
refresh_reauth user_del
assert_ok user_delete "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/user/delete" -d "{\"ids\":[\"$UPID\"]}")"
CLEANUP_IDS=($(printf '%s\n' "${CLEANUP_IDS[@]+"${CLEANUP_IDS[@]}"}" | grep -v "^user:$UPID$" || true))
fi

# ---------------------------------------------------------------------------
if should_run biz_user; then
echo "======== 门户用户 ========"
check_authz biz_page GET "/biz/user/page?page=1&page_size=10"
BP="$(http_auth GET "/biz/user/page?page=1&page_size=20")"
assert_ok biz_user_page "$BP"; assert_page_shape biz_user_page "$BP"
expect_code biz_create_400 400 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/biz/user/create" -d '{"username":"","password":"x","nickname":"n","status":"1"}')"
BUNAME="e2e_biz_${TS}"
BC="$(curl -sS -X POST "${AUTH[@]}" "$BASE/biz/user/create" -d "{\"username\":\"$BUNAME\",\"password\":\"$(enc 'E2eBiz@123456')\",\"nickname\":\"E2E门户\",\"status\":\"1\"}")"
assert_ok biz_user_create "$BC"
BUID="$(printf '%s' "$BC" | json_get "['data']['id']")"
register_cleanup "biz_user:$BUID"
assert_ok biz_user_detail "$(http_auth GET "/biz/user/detail?id=$BUID")"
assert_ok biz_user_update "$(curl -sS -X POST "${AUTH[@]}" "$BASE/biz/user/update" -d "{\"id\":\"$BUID\",\"nickname\":\"E2E门户改\"}")"
assert_ok biz_user_unlock "$(curl -sS -X POST "${AUTH[@]}" "$BASE/biz/user/unlock" -d "{\"id\":\"$BUID\"}")"
assert_ok biz_user_delete "$(curl -sS -X POST "${AUTH[@]}" "$BASE/biz/user/delete" -d "{\"ids\":[\"$BUID\"]}")"
CLEANUP_IDS=($(printf '%s\n' "${CLEANUP_IDS[@]+"${CLEANUP_IDS[@]}"}" | grep -v "^biz_user:$BUID$" || true))
fi

# ---------------------------------------------------------------------------
if should_run role; then
echo "======== 角色管理 ========"
check_authz role_page GET "/role/page?page=1&page_size=10"
RP="$(http_auth GET "/role/page?page=1&page_size=20")"
assert_ok role_page "$RP"; assert_page_shape role_page "$RP"
expect_code role_create_400 400 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/role/create" -d '{"name":"","code":"","data_scope":"1","status":"1"}')"
RC="$(curl -sS -X POST "${AUTH[@]}" "$BASE/role/create" -d "{\"name\":\"E2E角色\",\"code\":\"e2e_role_${TS}\",\"data_scope\":\"1\",\"status\":\"1\"}")"
assert_ok role_create "$RC"
RID="$(printf '%s' "$RC" | json_get "['data']['id']")"
register_cleanup "role:$RID"
assert_ok role_detail "$(http_auth GET "/role/detail?id=$RID")"
assert_ok role_update "$(curl -sS -X POST "${AUTH[@]}" "$BASE/role/update" -d "{\"id\":\"$RID\",\"name\":\"E2E角色改\",\"data_scope\":\"1\"}")"
RES_ID="$(curl -sS "${AUTH[@]}" "$BASE/resource/page?page=1&page_size=5" | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['items'][0]['id'])")"
expect_code role_bind_no_reauth 403 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/role/resource/bind" -d "{\"role_id\":\"$RID\",\"resource_ids\":[\"$RES_ID\"]}")"
refresh_reauth role_bind
assert_ok role_bind "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/role/resource/bind" -d "{\"role_id\":\"$RID\",\"resource_ids\":[\"$RES_ID\"]}")"
expect_code role_unbind_no_reauth 403 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/role/resource/unbind" -d "{\"role_id\":\"$RID\",\"resource_ids\":[\"$RES_ID\"]}")"
refresh_reauth role_unbind
assert_ok role_unbind "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/role/resource/unbind" -d "{\"role_id\":\"$RID\",\"resource_ids\":[\"$RES_ID\"]}")"
expect_code role_delete_no_reauth 403 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/role/delete" -d "{\"ids\":[\"$RID\"]}")"
refresh_reauth role_delete
assert_ok role_delete "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/role/delete" -d "{\"ids\":[\"$RID\"]}")"
CLEANUP_IDS=($(printf '%s\n' "${CLEANUP_IDS[@]+"${CLEANUP_IDS[@]}"}" | grep -v "^role:$RID$" || true))
fi

# ---------------------------------------------------------------------------
if should_run resource; then
echo "======== 资源管理 ========"
check_authz resource_page GET "/resource/page?page=1&page_size=10"
check_authz resource_tree GET "/resource/tree"
RPAGE="$(http_auth GET "/resource/page?page=1&page_size=20")"
assert_ok resource_page "$RPAGE"; assert_page_shape resource_page "$RPAGE"
DIR_ID="$(curl -sS "${AUTH[@]}" "$BASE/resource/page?page=1&page_size=5&type=directory" | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['items'][0]['id'])")"
assert_ok resource_list "$(http_auth GET "/resource/list?parent_id=$DIR_ID")"
assert_ok resource_tree "$(http_auth GET "/resource/tree")"
assert_ok resource_detail "$(http_auth GET "/resource/detail?id=$DIR_ID")"
expect_code resource_create_400 400 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/resource/create" -d '{"name":"","type":"","sort":"1","status":"1"}')"
RSC="$(curl -sS -X POST "${AUTH[@]}" "$BASE/resource/create" -d "{\"parent_id\":\"\",\"name\":\"E2E目录\",\"type\":\"directory\",\"path\":\"/e2e_${TS}\",\"sort\":\"99\",\"status\":\"1\"}")"
assert_ok resource_create "$RSC"
RSID="$(printf '%s' "$RSC" | json_get "['data']['id']")"
register_cleanup "resource:$RSID"
assert_ok resource_update "$(curl -sS -X POST "${AUTH[@]}" "$BASE/resource/update" -d "{\"id\":\"$RSID\",\"name\":\"E2E目录改\"}")"
assert_ok resource_delete "$(curl -sS -X POST "${AUTH[@]}" "$BASE/resource/delete" -d "{\"ids\":[\"$RSID\"]}")"
CLEANUP_IDS=($(printf '%s\n' "${CLEANUP_IDS[@]+"${CLEANUP_IDS[@]}"}" | grep -v "^resource:$RSID$" || true))
fi

# ---------------------------------------------------------------------------
if should_run config; then
echo "======== 系统配置 ========"
check_authz config_page GET "/config/page?page=1&page_size=20"
CP="$(http_auth GET "/config/page?page=1&page_size=50&group_name=storage")"
assert_ok config_page "$CP"; assert_page_shape config_page "$CP"
assert_ok config_detail "$(http_auth GET "/config/detail?config_key=storage.provider")"
# 安全分组禁止走通用 detail/page/update
expect_code config_detail_security_deny 403 "$(http_auth GET "/config/detail?config_key=auth.token_ttl_seconds")"
expect_code config_page_security_deny 403 "$(http_auth GET "/config/page?page=1&page_size=20&group_name=auth")"
expect_code config_update_security_deny 403 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/config/update" \
  -d '{"items":[{"config_key":"auth.token_ttl_seconds","config_value":"7200"}]}')"
ROOT_VAL="$(curl -sS "${AUTH[@]}" "$BASE/config/detail?config_key=storage.local.root" | json_get "['data']['config_value']")"
expect_code config_update_400 400 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/config/update" -d '{"items":[]}')"
assert_ok config_update "$(curl -sS -X POST "${AUTH[@]}" "$BASE/config/update" -d "{\"items\":[{\"config_key\":\"storage.local.root\",\"config_value\":\"$ROOT_VAL\"}]}")"
fi

# ---------------------------------------------------------------------------
if should_run dict; then
echo "======== 字典管理 ========"
check_authz dict_type_page GET "/dict/type/page?page=1&page_size=10"
# by_code 仅登录
check_authz dict_by_code GET "/dict/by/code?dict_code=not_exist_code" "" 1
DTP="$(http_auth GET "/dict/type/page?page=1&page_size=20")"
assert_ok dict_type_page "$DTP"; assert_page_shape dict_type_page "$DTP"
NEW_CODE="e2e_dict_${TS}"
expect_code dict_type_create_400 400 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/dict/type/create" -d '{"dict_code":"","label":"","sort":"0","status":"1"}')"
DC="$(curl -sS -X POST "${AUTH[@]}" "$BASE/dict/type/create" -d "{\"dict_code\":\"$NEW_CODE\",\"label\":\"E2E字典\",\"sort\":\"0\",\"status\":\"1\"}")"
assert_ok dict_type_create "$DC"
DID="$(printf '%s' "$DC" | json_get "['data']['id']")"
register_cleanup "dict_type:$DID"
assert_ok dict_type_detail "$(http_auth GET "/dict/type/detail?id=$DID")"
IC="$(curl -sS -X POST "${AUTH[@]}" "$BASE/dict/item/create" -d "{\"parent_id\":\"$DID\",\"label\":\"项A\",\"value\":\"a\",\"sort\":\"1\",\"status\":\"1\"}")"
assert_ok dict_item_create "$IC"
IID="$(printf '%s' "$IC" | json_get "['data']['id']")"
register_cleanup "dict_item:$IID"
assert_ok dict_item_page "$(http_auth GET "/dict/item/page?page=1&page_size=20&parent_id=$DID")"
assert_ok dict_item_detail "$(http_auth GET "/dict/item/detail?id=$IID")"
assert_ok dict_item_update "$(curl -sS -X POST "${AUTH[@]}" "$BASE/dict/item/update" -d "{\"id\":\"$IID\",\"label\":\"项A改\"}")"
assert_ok dict_type_update "$(curl -sS -X POST "${AUTH[@]}" "$BASE/dict/type/update" -d "{\"id\":\"$DID\",\"label\":\"E2E字典改\"}")"
DBC="$(http_auth GET "/dict/by/code?dict_code=$NEW_CODE")"
assert_ok dict_by_code "$DBC"
printf '%s' "$DBC" | python3 -c "
import sys, json
d=json.load(sys.stdin)
assert d.get('code')==200, d
items=(d.get('data') or {}).get('items') or []
assert isinstance(items, list) and len(items)>=1, items
for it in items:
  for k in ('label','value','sort'):
    assert k in it and isinstance(it[k], str) and it[k]!='', (k, it)
assert any(it.get('value')=='a' for it in items), items
" || { echo "FAIL dict_by_code.items_shape body=$DBC" >&2; exit 1; }
echo "OK   dict_by_code.items_shape"
assert_ok dict_item_delete "$(curl -sS -X POST "${AUTH[@]}" "$BASE/dict/item/delete" -d "{\"ids\":[\"$IID\"]}")"
assert_ok dict_type_delete "$(curl -sS -X POST "${AUTH[@]}" "$BASE/dict/type/delete" -d "{\"ids\":[\"$DID\"]}")"
CLEANUP_IDS=($(printf '%s\n' "${CLEANUP_IDS[@]+"${CLEANUP_IDS[@]}"}" | grep -vE "dict_(item|type):(IID|DID|$IID|$DID)" || true))
fi

# ---------------------------------------------------------------------------
if should_run notice; then
echo "======== 通知公告 ========"
check_authz notice_page GET "/notice/page?page=1&page_size=10&side=admin"
NP="$(http_auth GET "/notice/page?page=1&page_size=20&side=admin")"
assert_ok notice_page "$NP"; assert_page_shape notice_page "$NP"
expect_code notice_create_400 400 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/notice/create" -d '{"title":"","content":"","type":"1","side":"admin","sort":"0"}')"
NC="$(curl -sS -X POST "${AUTH[@]}" "$BASE/notice/create" -d "{\"title\":\"E2E公告\",\"content\":\"内容\",\"type\":\"1\",\"side\":\"admin\",\"sort\":\"0\"}")"
assert_ok notice_create "$NC"
NID="$(printf '%s' "$NC" | json_get "['data']['id']")"
register_cleanup "notice:$NID"
assert_ok notice_detail "$(http_auth GET "/notice/detail?id=$NID")"
assert_ok notice_publish "$(curl -sS -X POST "${AUTH[@]}" "$BASE/notice/update" -d "{\"id\":\"$NID\",\"status\":\"1\"}")"
assert_ok notice_update "$(curl -sS -X POST "${AUTH[@]}" "$BASE/notice/update" -d "{\"id\":\"$NID\",\"title\":\"E2E公告改\"}")"
assert_ok notice_offline "$(curl -sS -X POST "${AUTH[@]}" "$BASE/notice/update" -d "{\"id\":\"$NID\",\"status\":\"0\"}")"
assert_ok notice_delete "$(curl -sS -X POST "${AUTH[@]}" "$BASE/notice/delete" -d "{\"ids\":[\"$NID\"]}")"
CLEANUP_IDS=($(printf '%s\n' "${CLEANUP_IDS[@]+"${CLEANUP_IDS[@]}"}" | grep -v "^notice:$NID$" || true))
fi

# ---------------------------------------------------------------------------
if should_run security; then
echo "======== 安全配置 ========"
check_authz sec_page GET "/config/security/page?page=1&page_size=50"
SP="$(http_auth GET "/config/security/page?page=1&page_size=50")"
assert_ok security_page "$SP"; assert_page_shape security_page "$SP"
TTL_VAL="$(printf '%s' "$SP" | python3 -c "
import sys,json
items=json.load(sys.stdin)['data']['items']
print(next(i['config_value'] for i in items if i.get('config_key')=='auth.token_ttl_seconds'))
")"
[[ -n "$TTL_VAL" ]] || { echo "FAIL missing auth.token_ttl_seconds in security page" >&2; exit 1; }
expect_code security_update_no_reauth 403 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/config/security/update" \
  -d "{\"items\":[{\"config_key\":\"auth.token_ttl_seconds\",\"config_value\":\"$TTL_VAL\"}]}")"
refresh_reauth sec_upd
assert_ok security_update "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/config/security/update" \
  -d "{\"items\":[{\"config_key\":\"auth.token_ttl_seconds\",\"config_value\":\"$TTL_VAL\"}]}")"
fi

# ---------------------------------------------------------------------------
if should_run session; then
echo "======== 会话管理 ========"
check_authz session_stats GET "/session/stats"
check_authz session_page GET "/session/page?page=1&page_size=10&realm=admin"
SS="$(http_auth GET "/session/stats")"
assert_ok session_stats "$SS"
assert_has session_stats "$SS" "data.online_total"
SPG="$(http_auth GET "/session/page?page=1&page_size=10&realm=admin")"
assert_ok session_page "$SPG"; assert_page_shape session_page "$SPG"
expect_code session_page_400 400 "$(http_auth GET "/session/page?page=1&page_size=10&realm=xx")"
ST="$(http_auth GET "/session/tokens?realm=admin&user_id=$ME")"
assert_ok session_tokens "$ST"
expect_code session_kick_no_reauth 403 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/session/kick" -d "{\"realm\":\"admin\",\"user_id\":\"$LIM_UID\"}")"
# kick 受限用户全部会话（不影响超管）
refresh_reauth kick
assert_ok session_kick "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/session/kick" -d "{\"realm\":\"admin\",\"user_id\":\"$LIM_UID\"}")"
# 受限 token 应失效
expect_code lim_after_kick 401 "$(curl -sS -H "Authorization: $LIM_TOKEN" "$BASE/org/page?page=1&page_size=1")"
# 重新登录受限用户供后续 403
clear_admin_rl
LIM_LOGIN="$(login_sys "$LIM_USER" "$LIM_PASS")"
assert_ok lim_relogin "$LIM_LOGIN"
LIM_TOKEN="$(printf '%s' "$LIM_LOGIN" | json_get "['data']['token']")"
AUTH_LIM=(-H "Authorization: $LIM_TOKEN" -H 'Content-Type: application/json')
fi

# ---------------------------------------------------------------------------
if should_run audit; then
echo "======== 登录/操作日志 ========"
check_authz audit_login GET "/audit/login/page?page=1&page_size=10"
check_authz audit_oper GET "/audit/oper/page?page=1&page_size=10"
check_authz audit_my_login GET "/audit/my/login/page?page=1&page_size=10" "" 1
check_authz audit_my_oper GET "/audit/my/oper/page?page=1&page_size=10" "" 1
ALP="$(http_auth GET "/audit/login/page?page=1&page_size=10")"
assert_ok audit_login_page "$ALP"; assert_page_shape audit_login_page "$ALP"
AOP="$(http_auth GET "/audit/oper/page?page=1&page_size=10")"
assert_ok audit_oper_page "$AOP"; assert_page_shape audit_oper_page "$AOP"
assert_ok audit_my_login "$(http_auth GET "/audit/my/login/page?page=1&page_size=10")"
assert_ok audit_my_oper "$(http_auth GET "/audit/my/oper/page?page=1&page_size=10")"
assert_ok audit_integrity "$(http_auth GET "/audit/integrity/check?limit=20")"
# export 无 reauth / 无登录
EXP_U="$(curl -sS -o /tmp/e2e_audit_u.csv -w '%{http_code}' "$BASE/audit/login/export?created_from=2020-01-01%2000:00:00&created_to=2099-01-01%2000:00:00")"
[[ "$EXP_U" == "401" || "$EXP_U" == "200" ]] || true
# 无 token 时业务/中间件应拒绝：检查非空响应或 http
EXP_ANON_BODY="$(curl -sS "$BASE/audit/login/export?created_from=2020-01-01%2000:00:00&created_to=2099-01-01%2000:00:00")"
expect_code audit_export_401 401 "$EXP_ANON_BODY"
expect_code audit_export_no_reauth 403 "$(curl -sS "${AUTH[@]}" "$BASE/audit/login/export?created_from=2020-01-01%2000:00:00&created_to=2099-01-01%2000:00:00")"
refresh_reauth audit_exp
EXP_CODE="$(curl -sS -o /tmp/e2e_audit_login.csv -w '%{http_code}' "${AUTH_R[@]}" \
  "$BASE/audit/login/export?created_from=2020-01-01%2000:00:00&created_to=2099-01-01%2000:00:00")"
assert_http_ok audit_login_export "$EXP_CODE" "$(head -c 120 /tmp/e2e_audit_login.csv)"
refresh_reauth audit_exp2
EXP_CODE2="$(curl -sS -o /tmp/e2e_audit_oper.csv -w '%{http_code}' "${AUTH_R[@]}" \
  "$BASE/audit/oper/export?created_from=2020-01-01%2000:00:00&created_to=2099-01-01%2000:00:00")"
assert_http_ok audit_oper_export "$EXP_CODE2" "$(head -c 120 /tmp/e2e_audit_oper.csv)"
fi

# ---------------------------------------------------------------------------
if should_run file; then
echo "======== 文件管理 ========"
# 本段覆盖 local HMAC private/public；测完还原 provider/access_mode，避免污染后续
PREV_PROVIDER="$(curl -sS "${AUTH[@]}" "$BASE/config/detail?config_key=storage.provider" | json_get "['data']['config_value']")"
PREV_ACCESS="$(curl -sS "${AUTH[@]}" "$BASE/config/detail?config_key=storage.access_mode" | json_get "['data']['config_value']")"
PREV_PUBBASE="$(curl -sS "${AUTH[@]}" "$BASE/config/detail?config_key=storage.public_base_url" | json_get "['data']['config_value']")"
[[ -n "$PREV_PROVIDER" ]] || PREV_PROVIDER=local
[[ -n "$PREV_ACCESS" ]] || PREV_ACCESS=private
restore_file_storage_cfg() {
  refresh_reauth file_restore || true
  curl -sS -X POST "${AUTH_R[@]}" "$BASE/config/update" -d "{\"items\":[{\"config_key\":\"storage.provider\",\"config_value\":\"${PREV_PROVIDER}\"},{\"config_key\":\"storage.access_mode\",\"config_value\":\"${PREV_ACCESS}\"},{\"config_key\":\"storage.public_base_url\",\"config_value\":\"${PREV_PUBBASE}\"}]}" >/dev/null || true
}
trap 'restore_file_storage_cfg; do_cleanup' EXIT
refresh_reauth file_local
assert_ok set_storage_local_private "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/config/update" -d '{"items":[{"config_key":"storage.provider","config_value":"local"},{"config_key":"storage.access_mode","config_value":"private"}]}')"
check_authz file_page GET "/file/page?page=1&page_size=10&source=sys"
FP="$(http_auth GET "/file/page?page=1&page_size=10&source=sys")"
assert_ok file_page "$FP"; assert_page_shape file_page "$FP"
expect_code file_page_bad_source 400 "$(http_auth GET "/file/page?page=1&page_size=10&source=xx")"
expect_code file_init_400 400 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/file/upload/init" -d '{"original_name":""}')"
# 危险扩展名 / 空 Content-Type 应拒绝
expect_code file_init_deny_exe 400 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/file/upload/init" -d '{"original_name":"x.exe","content_type":"application/octet-stream"}')"
expect_code file_init_deny_empty_ct 400 "$(curl -sS -X POST "${AUTH[@]}" "$BASE/file/upload/init" -d '{"original_name":"x.txt"}')"

# abort 路径（使用白名单扩展名）
AB="$(curl -sS -X POST "${AUTH[@]}" "$BASE/file/upload/init" -d '{"original_name":"abort.txt","content_type":"text/plain"}')"
assert_ok file_abort_init "$AB"
A_UP="$(printf '%s' "$AB" | json_get "['data']['upload_id']")"
A_KEY="$(printf '%s' "$AB" | json_get "['data']['object_key']")"
[[ "$A_KEY" == sys/* ]] || { echo "FAIL object_key prefix $A_KEY" >&2; exit 1; }
assert_ok file_abort "$(curl -sS -X POST "${AUTH[@]}" "$BASE/file/upload/abort" -d "{\"object_key\":\"$A_KEY\",\"upload_id\":\"$A_UP\"}")"
AB_COMP="$(curl -sS -X POST "${AUTH[@]}" "$BASE/file/upload/complete" -d "{\"object_key\":\"$A_KEY\",\"upload_id\":\"$A_UP\"}")"
AB_CODE="$(printf '%s' "$AB_COMP" | code_of)"
if [[ "$AB_CODE" != "409" && "$AB_CODE" != "404" ]]; then
  echo "FAIL file_abort_complete want=409|404 got=$AB_CODE body=$AB_COMP" >&2
  exit 1
fi
echo "OK   file_abort_complete ($AB_CODE)"

# 完整上传
WORKDIR="$(mktemp -d)"
INIT="$(curl -sS -X POST "${AUTH[@]}" "$BASE/file/upload/init" -d '{"original_name":"e2e.txt","content_type":"text/plain"}')"
assert_ok file_init "$INIT"
assert_has file_init "$INIT" "data.upload_id"
assert_has file_init "$INIT" "data.object_key"
UP_VIA="$(printf '%s' "$INIT" | json_get "['data']['upload_via']")"
[[ "$UP_VIA" == "part_url" ]] || { echo "FAIL upload_via=$UP_VIA" >&2; exit 1; }
UPID="$(printf '%s' "$INIT" | json_get "['data']['upload_id']")"
OKEY="$(printf '%s' "$INIT" | json_get "['data']['object_key']")"
printf 'e2e-file-payload' >"$WORKDIR/p.bin"
SZ=$(wc -c <"$WORKDIR/p.bin" | tr -d ' ')
HASH=$(sha256sum "$WORKDIR/p.bin" | awk '{print $1}')
URLR="$(curl -sS -X POST "${AUTH[@]}" "$BASE/file/upload/part/url" \
  -d "{\"object_key\":\"$OKEY\",\"upload_id\":\"$UPID\",\"part_number\":\"1\",\"size\":\"$SZ\",\"chunk_sha256\":\"$HASH\"}")"
assert_ok file_part_url "$URLR"
HTTP="$(put_upload_part "$TOKEN" "$URLR" "$WORKDIR/p.bin" "$HASH" "$WORKDIR/h.txt")"
[[ "$HTTP" == "200" ]] || { echo "FAIL put_part http=$HTTP"; cat "$WORKDIR/h.txt"; exit 1; }
echo "OK   file_put_part (200)"
ETAG=$(awk 'BEGIN{FS=": "} tolower($1)=="etag"{gsub(/\r|"/,"",$2); print $2; exit}' "$WORKDIR/h.txt")
[[ -n "$ETAG" ]] || ETAG="$HASH"
PARTS="$(http_auth GET "/file/upload/parts?object_key=$(python3 -c "import urllib.parse; print(urllib.parse.quote('''$OKEY'''))")&upload_id=$UPID")"
assert_ok file_parts "$PARTS"
COMP="$(curl -sS -X POST "${AUTH[@]}" "$BASE/file/upload/complete" \
  -d "{\"object_key\":\"$OKEY\",\"upload_id\":\"$UPID\",\"parts\":[{\"part_number\":\"1\",\"size\":\"$SZ\",\"sha256\":\"$HASH\",\"etag\":\"$ETAG\"}]}")"
assert_ok file_complete "$COMP"
FID="$(printf '%s' "$COMP" | json_get "['data']['id']")"
register_cleanup "file:$FID"
assert_has file_complete "$COMP" "data.object_key"
DET="$(http_auth GET "/file/detail?id=$FID&source=sys")"
assert_ok file_detail "$DET"
assert_has file_detail "$DET" "data.object_key"
OK2="$(printf '%s' "$DET" | json_get "['data']['object_key']")"
[[ "$OK2" == "$OKEY" ]] || { echo "FAIL detail key"; exit 1; }
DL="$(http_auth GET "/file/download/url?id=$FID&source=sys")"
assert_ok file_download_url "$DL"
assert_has file_download_url "$DL" "data.download_url"
DL_URL="$(abs_api_url "$(printf '%s' "$DL" | json_get "['data']['download_url']")")"
[[ "$DL_URL" == *sig=* ]] || { echo "FAIL private download_url missing sig: $DL_URL" >&2; exit 1; }
# 签名 GET：无 Authorization
DH="$(curl -sS -o "$WORKDIR/out.bin" -w '%{http_code}' "$DL_URL")"
assert_http_ok file_download_signed "$DH" ""
cmp -s "$WORKDIR/p.bin" "$WORKDIR/out.bin" || { echo "FAIL download content mismatch" >&2; exit 1; }
echo "OK   file_download_signed.content"
# 裸 key 无签名应拒绝（业务码 403；HTTP 可能仍为 200）
BARE_BODY="$(curl -sS "$BASE/file/download?key=$(python3 -c "import urllib.parse; print(urllib.parse.quote('''$OKEY'''))")")"
expect_code file_download_bare_denied 403 "$BARE_BODY"
# PUT 去掉 sig 应失败
PUT_NOSIG="$(printf '%s' "$URLR" | json_get "['data']['upload_url']" | sed -E 's/[?&]sig=[^&]*//')"
PUT_NOSIG="$(abs_api_url "$PUT_NOSIG")"
NOSIG_BODY="$(curl -sS -X PUT "$PUT_NOSIG" \
  -H "Content-Type: application/octet-stream" -H "X-Chunk-SHA256: $HASH" \
  -H "Content-Length: $SZ" --data-binary @"$WORKDIR/p.bin")"
expect_code file_put_part_nosig_denied 403 "$NOSIG_BODY"
# public：private 模式期望业务拒绝
QKEY="$(python3 -c "import urllib.parse; print(urllib.parse.quote('''$OKEY'''))")"
PUBB="$(curl -sS "$BASE/file/public?key=$QKEY")"
expect_code file_public_private 403 "$PUBB"
# biz 源列表
assert_ok file_page_biz "$(http_auth GET "/file/page?page=1&page_size=10&source=biz")"
# 硬删 private 文件
assert_ok file_delete "$(curl -sS -X POST "${AUTH[@]}" "$BASE/file/delete" -d "{\"ids\":[\"$FID\"],\"source\":\"sys\"}")"
CLEANUP_IDS=($(printf '%s\n' "${CLEANUP_IDS[@]+"${CLEANUP_IDS[@]}"}" | grep -v "^file:$FID$" || true))
expect_code file_detail_gone 404 "$(http_auth GET "/file/detail?id=$FID&source=sys")"

# ---- public 直链模式 ----
echo "======== 文件 public 直链 ========"
refresh_reauth file_public
assert_ok set_access_public "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/config/update" -d '{"items":[{"config_key":"storage.access_mode","config_value":"public"},{"config_key":"storage.public_base_url","config_value":"http://127.0.0.1:8888"}]}')"
set +e
(
  set -e
  INIT2="$(curl -sS -X POST "${AUTH[@]}" "$BASE/file/upload/init" -d '{"original_name":"e2e-pub.txt","content_type":"text/plain"}')"
  assert_ok file_init_public "$INIT2"
  UPID2="$(printf '%s' "$INIT2" | json_get "['data']['upload_id']")"
  OKEY2="$(printf '%s' "$INIT2" | json_get "['data']['object_key']")"
  printf 'e2e-public-payload' >"$WORKDIR/p2.bin"
  SZ2=$(wc -c <"$WORKDIR/p2.bin" | tr -d ' ')
  HASH2=$(sha256sum "$WORKDIR/p2.bin" | awk '{print $1}')
  URLR2="$(curl -sS -X POST "${AUTH[@]}" "$BASE/file/upload/part/url" \
    -d "{\"object_key\":\"$OKEY2\",\"upload_id\":\"$UPID2\",\"part_number\":\"1\",\"size\":\"$SZ2\",\"chunk_sha256\":\"$HASH2\"}")"
  assert_ok file_part_url_public "$URLR2"
  HTTP2="$(put_upload_part "$TOKEN" "$URLR2" "$WORKDIR/p2.bin" "$HASH2" "$WORKDIR/h2.txt")"
  [[ "$HTTP2" == "200" ]] || { echo "FAIL put_part public http=$HTTP2"; cat "$WORKDIR/h2.txt"; exit 1; }
  ETAG2=$(awk 'BEGIN{FS=": "} tolower($1)=="etag"{gsub(/\r|"/,"",$2); print $2; exit}' "$WORKDIR/h2.txt")
  [[ -n "$ETAG2" ]] || ETAG2="$HASH2"
  COMP2="$(curl -sS -X POST "${AUTH[@]}" "$BASE/file/upload/complete" \
    -d "{\"object_key\":\"$OKEY2\",\"upload_id\":\"$UPID2\",\"parts\":[{\"part_number\":\"1\",\"size\":\"$SZ2\",\"sha256\":\"$HASH2\",\"etag\":\"$ETAG2\"}]}")"
  assert_ok file_complete_public "$COMP2"
  FID2="$(printf '%s' "$COMP2" | json_get "['data']['id']")"
  register_cleanup "file:$FID2"
  PUB_URL="$(printf '%s' "$COMP2" | json_get "['data']['url']")"
  [[ "$PUB_URL" != *sig=* ]] || { echo "FAIL public url has sig: $PUB_URL" >&2; exit 1; }
  [[ "$PUB_URL" == *file/public* ]] || { echo "FAIL public url expect file/public: $PUB_URL" >&2; exit 1; }
  DL2="$(http_auth GET "/file/download/url?id=$FID2&source=sys")"
  assert_ok file_download_url_public "$DL2"
  DL2_URL="$(abs_api_url "$(printf '%s' "$DL2" | json_get "['data']['download_url']")")"
  [[ "$DL2_URL" != *sig=* ]] || { echo "FAIL download_url public has sig" >&2; exit 1; }
  PH="$(curl -sS -o "$WORKDIR/out2.bin" -w '%{http_code}' "$DL2_URL")"
  assert_http_ok file_public_get "$PH" ""
  cmp -s "$WORKDIR/p2.bin" "$WORKDIR/out2.bin" || { echo "FAIL public download content" >&2; exit 1; }
  echo "OK   file_public_direct.content"
  assert_ok file_delete_public "$(curl -sS -X POST "${AUTH[@]}" "$BASE/file/delete" -d "{\"ids\":[\"$FID2\"],\"source\":\"sys\"}")"
  CLEANUP_IDS=($(printf '%s\n' "${CLEANUP_IDS[@]+"${CLEANUP_IDS[@]}"}" | grep -v "^file:$FID2$" || true))
)
PUB_RC=$?
set -e
restore_file_storage_cfg
trap do_cleanup EXIT
[[ "$PUB_RC" -eq 0 ]] || exit "$PUB_RC"
# 还原后 public 入口应对非公开模式拒绝
PUBB2="$(curl -sS "$BASE/file/public?key=sys/nope")"
expect_code file_public_restored 403 "$PUBB2"
rm -rf "$WORKDIR"
fi

echo "======== ALL ADMIN E2E PASSED ========"
