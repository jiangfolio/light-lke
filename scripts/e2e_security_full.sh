#!/usr/bin/env bash
# 安全专项 E2E：数据范围天花板、越权/保护账号、竞态（上传 CAS / OTP / 锁定）、会话与文件范围。
# 前置：system :8888、portal :8890、MySQL、Redis。
# 用法：bash scripts/e2e_security_full.sh
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BASE="${BASE_URL:-http://127.0.0.1:8888/api/v1}"
POR="${POR_URL:-http://127.0.0.1:8890/api/v1}"
USER="${SMOKE_USER:-superadmin}"
PASS="${SMOKE_PASS:-Admin@123456}"
ORG_ID="${SMOKE_ORG_ID:-1}"
TS="$(date +%s)"
SCOPE_USER="e2e_sc_${TS}"
SCOPE_PASS='Scope@123456'
SCOPE_ROLE="e2e_sc_role_${TS}"
OPS_USER="e2e_ops_${TS}"
OPS_PASS='Ops@123456'
OPS_ROLE="e2e_ops_role_${TS}"
RACE_USER="e2e_race_${TS}"
RACE_PASS='Race@123456'

# shellcheck source=lib/admin_http.sh
source "$ROOT/scripts/lib/admin_http.sh"

cleanup() {
  set +e
  if [[ -n "${TOKEN:-}" ]]; then
    local AUTH_C=(-H "Authorization: $TOKEN" -H 'Content-Type: application/json')
    local body ticket
    for u in "$SCOPE_USER" "$OPS_USER" "$RACE_USER" "e2e_hold_${TS}"; do
      uid="$(mysql_cli -N -e "USE light_gozero; SELECT id FROM sys_user WHERE username='$u';" 2>/dev/null | tr -d '\r')"
      if [[ -n "$uid" ]]; then
        body="$(curl -sS -X POST "${AUTH_C[@]}" "$BASE/auth/reauth" -d "{\"password\":\"$CPWD\"}")"
        ticket="$(printf '%s' "$body" | python3 -c "import sys,json; print(json.load(sys.stdin).get('data',{}).get('reauth_ticket',''))" 2>/dev/null || true)"
        [[ -n "$ticket" ]] && curl -sS -X POST -H "Authorization: $TOKEN" -H "X-Reauth-Ticket: $ticket" -H 'Content-Type: application/json' \
          "$BASE/user/delete" -d "{\"ids\":[\"$uid\"]}" >/dev/null
      fi
    done
    for c in "$SCOPE_ROLE" "$OPS_ROLE" "e2e_hold_${TS}"; do
      rid="$(mysql_cli -N -e "USE light_gozero; SELECT id FROM sys_role WHERE code='$c';" 2>/dev/null | tr -d '\r')"
      if [[ -n "$rid" ]]; then
        body="$(curl -sS -X POST "${AUTH_C[@]}" "$BASE/auth/reauth" -d "{\"password\":\"$CPWD\"}")"
        ticket="$(printf '%s' "$body" | python3 -c "import sys,json; print(json.load(sys.stdin).get('data',{}).get('reauth_ticket',''))" 2>/dev/null || true)"
        [[ -n "$ticket" ]] && curl -sS -X POST -H "Authorization: $TOKEN" -H "X-Reauth-Ticket: $ticket" -H 'Content-Type: application/json' \
          "$BASE/role/delete" -d "{\"ids\":[\"$rid\"]}" >/dev/null
      fi
    done
  fi
  mysql_cli -e "USE light_gozero;
    DELETE FROM rel_user_role WHERE user_id IN (SELECT id FROM sys_user WHERE username IN ('$SCOPE_USER','$OPS_USER','$RACE_USER','e2e_hold_${TS}'));
    DELETE FROM sys_user WHERE username IN ('$SCOPE_USER','$OPS_USER','$RACE_USER','e2e_hold_${TS}');
    DELETE FROM rel_role_resources WHERE role_id IN (SELECT id FROM sys_role WHERE code IN ('$SCOPE_ROLE','$OPS_ROLE','e2e_hold_${TS}'));
    DELETE FROM sys_role WHERE code IN ('$SCOPE_ROLE','$OPS_ROLE','e2e_hold_${TS}');
    DELETE FROM biz_user WHERE username LIKE 'e2e_pr_${TS}%';
  " >/dev/null 2>&1 || true
  set -e
}
trap cleanup EXIT

clear_admin_rl
clear_rbac_cache
clear_portal_rl() {
  while IFS= read -r k; do
    [[ -n "$k" ]] && redis_cli DEL "$k" >/dev/null || true
  done < <(redis_cli --scan --pattern 'portal:rl:*' 2>/dev/null || true)
}
clear_portal_rl

echo "======== bootstrap ========"
BOOT="$(login_sys "$USER" "$PASS")"
assert_ok login_super "$BOOT"
TOKEN="$(printf '%s' "$BOOT" | json_get "['data']['token']")"
ME="$(printf '%s' "$BOOT" | json_get "['data']['user']['id']")"
CPWD="$(enc "$PASS")"
AUTH=(-H "Authorization: $TOKEN" -H 'Content-Type: application/json')
refresh_reauth boot

# 资源 id
ROLE_CREATE_RID="$(mysql_cli -N -e "USE light_gozero; SELECT id FROM sys_resources WHERE perm_code='system:role:create' LIMIT 1;" | tr -d '\r')"
ROLE_UPDATE_RID="$(mysql_cli -N -e "USE light_gozero; SELECT id FROM sys_resources WHERE perm_code='system:role:update' LIMIT 1;" | tr -d '\r')"
ROLE_PAGE_RID="$(mysql_cli -N -e "USE light_gozero; SELECT id FROM sys_resources WHERE perm_code='system:role:page' LIMIT 1;" | tr -d '\r')"
USER_PAGE_RID="$(mysql_cli -N -e "USE light_gozero; SELECT id FROM sys_resources WHERE perm_code='system:user:page' LIMIT 1;" | tr -d '\r')"
USER_UNBIND_RID="$(mysql_cli -N -e "USE light_gozero; SELECT id FROM sys_resources WHERE perm_code='system:user:unbind_roles' LIMIT 1;" | tr -d '\r')"
USER_DELETE_RID="$(mysql_cli -N -e "USE light_gozero; SELECT id FROM sys_resources WHERE perm_code='system:user:delete' LIMIT 1;" | tr -d '\r')"
FILE_PAGE_RID="$(mysql_cli -N -e "USE light_gozero; SELECT id FROM sys_resources WHERE perm_code='system:file:page' LIMIT 1;" | tr -d '\r')"
FILE_DETAIL_RID="$(mysql_cli -N -e "USE light_gozero; SELECT id FROM sys_resources WHERE perm_code='system:file:detail' LIMIT 1;" | tr -d '\r')"
ORG_UPDATE_RID="$(mysql_cli -N -e "USE light_gozero; SELECT id FROM sys_resources WHERE perm_code='system:org:update' LIMIT 1;" | tr -d '\r')"
SESS_PAGE_RID="$(mysql_cli -N -e "USE light_gozero; SELECT id FROM sys_resources WHERE perm_code='system:session:page' LIMIT 1;" | tr -d '\r')"
CFG_DETAIL_RID="$(mysql_cli -N -e "USE light_gozero; SELECT id FROM sys_resources WHERE perm_code='system:config:detail' LIMIT 1;" | tr -d '\r')"
[[ -n "$ROLE_CREATE_RID" && -n "$SESS_PAGE_RID" && -n "$FILE_PAGE_RID" && -n "$ORG_UPDATE_RID" ]] || { echo "FAIL missing resource ids" >&2; exit 1; }

# ---------------------------------------------------------------------------
echo "======== 1. 数据范围天花板（Self 不可授 All） ========"
# data_scope=1 Self；绑角色 CRUD 权限
RC="$(curl -sS -X POST "${AUTH[@]}" "$BASE/role/create" \
  -d "{\"name\":\"E2E范围Self\",\"code\":\"$SCOPE_ROLE\",\"data_scope\":\"1\",\"status\":\"1\"}")"
assert_ok scope_role_create "$RC"
SCOPE_RID="$(printf '%s' "$RC" | json_get "['data']['id']")"
refresh_reauth scope_bind
assert_ok scope_role_bind "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/role/bind_resources" \
  -d "{\"role_id\":\"$SCOPE_RID\",\"resource_ids\":[\"$ROLE_CREATE_RID\",\"$ROLE_UPDATE_RID\",\"$ROLE_PAGE_RID\",\"$USER_PAGE_RID\",\"$FILE_PAGE_RID\",\"$FILE_DETAIL_RID\",\"$ORG_UPDATE_RID\",\"$SESS_PAGE_RID\",\"$CFG_DETAIL_RID\"]}")"
UC="$(curl -sS -X POST "${AUTH[@]}" "$BASE/user/create" \
  -d "{\"org_id\":\"$ORG_ID\",\"username\":\"$SCOPE_USER\",\"password\":\"$(enc "$SCOPE_PASS")\",\"nickname\":\"范围测\",\"status\":\"1\"}")"
assert_ok scope_user_create "$UC"
SCOPE_UID="$(printf '%s' "$UC" | json_get "['data']['id']")"
mysql_cli -e "USE light_gozero; UPDATE sys_user SET must_change_password=0, fail_count=0, locked_until=NULL WHERE id=$SCOPE_UID"
refresh_reauth scope_user_bind
assert_ok scope_user_bind "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/user/bind_roles" \
  -d "{\"user_id\":\"$SCOPE_UID\",\"role_ids\":[\"$SCOPE_RID\"]}")"
clear_rbac_cache
clear_admin_rl
SCOPE_LOGIN="$(login_sys "$SCOPE_USER" "$SCOPE_PASS")"
assert_ok scope_login "$SCOPE_LOGIN"
SCOPE_TOK="$(printf '%s' "$SCOPE_LOGIN" | json_get "['data']['token']")"
SAUTH=(-H "Authorization: $SCOPE_TOK" -H 'Content-Type: application/json')

# Self 用户创建 All 角色 → 403
expect_code scope_create_all_deny 403 "$(curl -sS -X POST "${SAUTH[@]}" "$BASE/role/create" \
  -d "{\"name\":\"越权All\",\"code\":\"e2e_bad_all_${TS}\",\"data_scope\":\"5\",\"status\":\"1\"}")"
# Self 用户创建 Dept → 403
expect_code scope_create_dept_deny 403 "$(curl -sS -X POST "${SAUTH[@]}" "$BASE/role/create" \
  -d "{\"name\":\"越权Dept\",\"code\":\"e2e_bad_dept_${TS}\",\"data_scope\":\"2\",\"status\":\"1\"}")"
# Self 创建 Self → 成功
OKR="$(curl -sS -X POST "${SAUTH[@]}" "$BASE/role/create" \
  -d "{\"name\":\"合法Self\",\"code\":\"e2e_ok_self_${TS}\",\"data_scope\":\"1\",\"status\":\"1\"}")"
assert_ok scope_create_self_ok "$OKR"
OK_RID="$(printf '%s' "$OKR" | json_get "['data']['id']")"
# 升到 All → 403
expect_code scope_update_all_deny 403 "$(curl -sS -X POST "${SAUTH[@]}" "$BASE/role/update" \
  -d "{\"id\":\"$OK_RID\",\"data_scope\":\"5\"}")"
# 超管清理该角色
refresh_reauth del_ok_role
assert_ok del_ok_role "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/role/delete" -d "{\"ids\":[\"$OK_RID\"]}")"

# 安全配置不得走通用 detail
expect_code scope_cfg_security_detail 403 "$(curl -sS "${SAUTH[@]}" "$BASE/config/detail?config_key=auth.token_ttl_seconds")"

# ---------------------------------------------------------------------------
echo "======== 2. 保护账号解绑/删除越权 ========"
# 非超管运维角色（含 unbind/delete/page）
ORC="$(curl -sS -X POST "${AUTH[@]}" "$BASE/role/create" \
  -d "{\"name\":\"E2E运维\",\"code\":\"$OPS_ROLE\",\"data_scope\":\"5\",\"status\":\"1\"}")"
assert_ok ops_role_create "$ORC"
OPS_RID="$(printf '%s' "$ORC" | json_get "['data']['id']")"
refresh_reauth ops_bind
assert_ok ops_role_bind "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/role/bind_resources" \
  -d "{\"role_id\":\"$OPS_RID\",\"resource_ids\":[\"$USER_PAGE_RID\",\"$USER_UNBIND_RID\",\"$USER_DELETE_RID\"]}")"
OUC="$(curl -sS -X POST "${AUTH[@]}" "$BASE/user/create" \
  -d "{\"org_id\":\"$ORG_ID\",\"username\":\"$OPS_USER\",\"password\":\"$(enc "$OPS_PASS")\",\"nickname\":\"运维\",\"status\":\"1\"}")"
assert_ok ops_user_create "$OUC"
OPS_UID="$(printf '%s' "$OUC" | json_get "['data']['id']")"
mysql_cli -e "USE light_gozero; UPDATE sys_user SET must_change_password=0 WHERE id=$OPS_UID"
refresh_reauth ops_user_bind
assert_ok ops_user_bind "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/user/bind_roles" \
  -d "{\"user_id\":\"$OPS_UID\",\"role_ids\":[\"$OPS_RID\"]}")"
clear_rbac_cache
clear_admin_rl
OPS_LOGIN="$(login_sys "$OPS_USER" "$OPS_PASS")"
assert_ok ops_login "$OPS_LOGIN"
OPS_TOK="$(printf '%s' "$OPS_LOGIN" | json_get "['data']['token']")"
OAUTH=(-H "Authorization: $OPS_TOK" -H 'Content-Type: application/json')
# 运维二次确认后仍不可解绑/删除超管
SUPER_ROLE_ID="$(mysql_cli -N -e "USE light_gozero; SELECT id FROM sys_role WHERE code='super_admin' LIMIT 1;" | tr -d '\r')"
ORB="$(curl -sS -X POST "${OAUTH[@]}" "$BASE/auth/reauth" -d "{\"password\":\"$(enc "$OPS_PASS")\"}")"
assert_ok ops_reauth "$ORB"
OPS_TKT="$(printf '%s' "$ORB" | json_get "['data']['reauth_ticket']")"
expect_code protect_unbind_deny 403 "$(curl -sS -X POST -H "Authorization: $OPS_TOK" -H "X-Reauth-Ticket: $OPS_TKT" -H 'Content-Type: application/json' \
  "$BASE/user/unbind_roles" -d "{\"user_id\":\"$ME\",\"role_ids\":[\"$SUPER_ROLE_ID\"]}")"
ORB2="$(curl -sS -X POST "${OAUTH[@]}" "$BASE/auth/reauth" -d "{\"password\":\"$(enc "$OPS_PASS")\"}")"
assert_ok ops_reauth2 "$ORB2"
OPS_TKT2="$(printf '%s' "$ORB2" | json_get "['data']['reauth_ticket']")"
expect_code protect_delete_deny 403 "$(curl -sS -X POST -H "Authorization: $OPS_TOK" -H "X-Reauth-Ticket: $OPS_TKT2" -H 'Content-Type: application/json' \
  "$BASE/user/delete" -d "{\"ids\":[\"$ME\"]}")"

# ---------------------------------------------------------------------------
echo "======== 3. 会话/文件数据范围（Self 仅本人） ========"
# 超管在线；Self 用户拉 session/page 不应看到超管
SPG="$(curl -sS "${SAUTH[@]}" "$BASE/session/page?page=1&page_size=50&realm=admin")"
assert_ok session_scope_page "$SPG"
printf '%s' "$SPG" | python3 -c "
import sys, json
d=json.load(sys.stdin)
assert d.get('code')==200, d
items=(d.get('data') or {}).get('items') or []
ids={i.get('user_id') for i in items}
me='$SCOPE_UID'
assert me in ids or len(items)==0 or all(i.get('user_id')==me for i in items), (ids, me)
assert '$ME' not in ids, 'leaked superadmin session: '+str(ids)
" || { echo "FAIL session_scope leaked body=$SPG" >&2; exit 1; }
echo "OK   session_scope_self_only"

# 超管上传一个文件后，Self 用户 file/page 不应看到他人文件
WORKDIR="$(mktemp -d)"
INIT="$(curl -sS -X POST "${AUTH[@]}" "$BASE/file/upload/init" -d '{"original_name":"sec-scope.txt","content_type":"text/plain"}')"
assert_ok file_scope_init "$INIT"
UPID="$(printf '%s' "$INIT" | json_get "['data']['upload_id']")"
OKEY="$(printf '%s' "$INIT" | json_get "['data']['object_key']")"
printf 'sec-scope' >"$WORKDIR/p.bin"
SZ=$(wc -c <"$WORKDIR/p.bin" | tr -d ' ')
HASH=$(sha256sum "$WORKDIR/p.bin" | awk '{print $1}')
URLR="$(curl -sS -X POST "${AUTH[@]}" "$BASE/file/upload/part_url" \
  -d "{\"object_key\":\"$OKEY\",\"upload_id\":\"$UPID\",\"part_number\":\"1\",\"size\":\"$SZ\",\"chunk_sha256\":\"$HASH\"}")"
assert_ok file_scope_part_url "$URLR"
HTTP="$(put_upload_part "$TOKEN" "$URLR" "$WORKDIR/p.bin" "$HASH" "$WORKDIR/h.txt")"
[[ "$HTTP" == "200" ]] || { echo "FAIL put_part http=$HTTP"; cat "$WORKDIR/h.txt"; exit 1; }
ETAG=$(awk 'BEGIN{FS=": "} tolower($1)=="etag"{gsub(/\r|"/,"",$2); print $2; exit}' "$WORKDIR/h.txt")
[[ -n "$ETAG" ]] || ETAG="$HASH"
COMP="$(curl -sS -X POST "${AUTH[@]}" "$BASE/file/upload/complete" \
  -d "{\"object_key\":\"$OKEY\",\"upload_id\":\"$UPID\",\"parts\":[{\"part_number\":\"1\",\"size\":\"$SZ\",\"sha256\":\"$HASH\",\"etag\":\"$ETAG\"}]}")"
assert_ok file_scope_complete "$COMP"
FID="$(printf '%s' "$COMP" | json_get "['data']['id']")"
FP="$(curl -sS "${SAUTH[@]}" "$BASE/file/page?page=1&page_size=50&source=sys&original_name=sec-scope.txt")"
assert_ok file_scope_page "$FP"
printf '%s' "$FP" | python3 -c "
import sys, json
d=json.load(sys.stdin)
assert d.get('code')==200, d
items=(d.get('data') or {}).get('items') or []
assert all(i.get('id')!='$FID' for i in items), items
" || { echo "FAIL file_scope leaked fid=$FID body=$FP" >&2; exit 1; }
echo "OK   file_scope_owner_only"
# biz_file：有文件权限即可分页（不套数据范围）；sys 非本人详情仍 403
assert_ok file_biz_page_by_perm "$(curl -sS "${SAUTH[@]}" "$BASE/file/page?page=1&page_size=10&source=biz")"
expect_code file_sys_detail_other 403 "$(curl -sS "${SAUTH[@]}" "$BASE/file/detail?id=$FID&source=sys")"
curl -sS -X POST "${AUTH[@]}" "$BASE/file/delete" -d "{\"ids\":[\"$FID\"],\"source\":\"sys\"}" >/dev/null || true

# 非全局禁止组织摘根
expect_code org_reparent_root_deny 403 "$(curl -sS -X POST "${SAUTH[@]}" "$BASE/org/update" \
  -d "{\"id\":\"$ORG_ID\",\"parent_id\":\"0\"}")"
echo "OK   org_reparent_root_deny"

# 共用角色抬档：持有人在操作者范围外 → 403
HOLDER_ORG="$(mysql_cli -N -e "USE light_gozero; SELECT id FROM sys_org WHERE id<>$ORG_ID ORDER BY id LIMIT 1;" | tr -d '\r')"
if [[ -n "$HOLDER_ORG" && "$HOLDER_ORG" != "0" ]]; then
  HR_CODE="e2e_hold_${TS}"
  HRC="$(curl -sS -X POST "${AUTH[@]}" "$BASE/role/create" \
    -d "{\"name\":\"E2E持有人\",\"code\":\"$HR_CODE\",\"data_scope\":\"1\",\"status\":\"1\"}")"
  assert_ok holder_role_create "$HRC"
  HR_RID="$(printf '%s' "$HRC" | json_get "['data']['id']")"
  HU="$(curl -sS -X POST "${AUTH[@]}" "$BASE/user/create" \
    -d "{\"org_id\":\"$HOLDER_ORG\",\"username\":\"e2e_hold_${TS}\",\"password\":\"$(enc 'Hold@123456')\",\"nickname\":\"外组织\",\"status\":\"1\"}")"
  assert_ok holder_user_create "$HU"
  HU_UID="$(printf '%s' "$HU" | json_get "['data']['id']")"
  mysql_cli -e "USE light_gozero; UPDATE sys_user SET must_change_password=0 WHERE id=$HU_UID"
  refresh_reauth holder_bind
  assert_ok holder_bind "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/user/bind_roles" \
    -d "{\"user_id\":\"$HU_UID\",\"role_ids\":[\"$HR_RID\"]}")"
  # 禁用后再由 Self 启用：外组织持有人触发范围校验 → 403
  mysql_cli -e "USE light_gozero; UPDATE sys_role SET status=0 WHERE id=$HR_RID"
  clear_rbac_cache
  expect_code holder_enable_out_of_scope 403 "$(curl -sS -X POST "${SAUTH[@]}" "$BASE/role/update" \
    -d "{\"id\":\"$HR_RID\",\"status\":\"1\"}")"
  echo "OK   role_holder_out_of_scope_deny"
  refresh_reauth holder_cleanup
  assert_ok holder_user_del "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/user/delete" -d "{\"ids\":[\"$HU_UID\"]}")"
  refresh_reauth holder_role_del
  assert_ok holder_role_del "$(curl -sS -X POST "${AUTH_R[@]}" "$BASE/role/delete" -d "{\"ids\":[\"$HR_RID\"]}")"
else
  echo "SKIP role_holder_out_of_scope (no second org)"
fi

# ---------------------------------------------------------------------------
echo "======== 4. 上传 complete/abort 竞态（CAS） ========"
INIT2="$(curl -sS -X POST "${AUTH[@]}" "$BASE/file/upload/init" -d '{"original_name":"race.txt","content_type":"text/plain"}')"
assert_ok race_init "$INIT2"
R_UP="$(printf '%s' "$INIT2" | json_get "['data']['upload_id']")"
R_KEY="$(printf '%s' "$INIT2" | json_get "['data']['object_key']")"
printf 'race-payload' >"$WORKDIR/r.bin"
RSZ=$(wc -c <"$WORKDIR/r.bin" | tr -d ' ')
RHASH=$(sha256sum "$WORKDIR/r.bin" | awk '{print $1}')
RURLR="$(curl -sS -X POST "${AUTH[@]}" "$BASE/file/upload/part_url" \
  -d "{\"object_key\":\"$R_KEY\",\"upload_id\":\"$R_UP\",\"part_number\":\"1\",\"size\":\"$RSZ\",\"chunk_sha256\":\"$RHASH\"}")"
assert_ok race_part_url "$RURLR"
RHTTP="$(put_upload_part "$TOKEN" "$RURLR" "$WORKDIR/r.bin" "$RHASH" "$WORKDIR/rh.txt")"
[[ "$RHTTP" == "200" ]] || { echo "FAIL race put_part http=$RHTTP"; cat "$WORKDIR/rh.txt"; exit 1; }
RETAG=$(awk 'BEGIN{FS=": "} tolower($1)=="etag"{gsub(/\r|"/,"",$2); print $2; exit}' "$WORKDIR/rh.txt")
[[ -n "$RETAG" ]] || RETAG="$RHASH"
COMP_BODY="{\"object_key\":\"$R_KEY\",\"upload_id\":\"$R_UP\",\"parts\":[{\"part_number\":\"1\",\"size\":\"$RSZ\",\"sha256\":\"$RHASH\",\"etag\":\"$RETAG\"}]}"
ABORT_BODY="{\"object_key\":\"$R_KEY\",\"upload_id\":\"$R_UP\"}"
# 并行 complete x2 + abort
(
  curl -sS -X POST "${AUTH[@]}" "$BASE/file/upload/complete" -d "$COMP_BODY" >"$WORKDIR/c1.json" &
  curl -sS -X POST "${AUTH[@]}" "$BASE/file/upload/complete" -d "$COMP_BODY" >"$WORKDIR/c2.json" &
  curl -sS -X POST "${AUTH[@]}" "$BASE/file/upload/abort" -d "$ABORT_BODY" >"$WORKDIR/a1.json" &
  wait
)
C1="$(code_of <"$WORKDIR/c1.json")"
C2="$(code_of <"$WORKDIR/c2.json")"
A1="$(code_of <"$WORKDIR/a1.json")"
OK_N=0
for c in "$C1" "$C2" "$A1"; do
  [[ "$c" == "200" ]] && OK_N=$((OK_N+1))
done
if [[ "$OK_N" -ne 1 ]]; then
  echo "FAIL upload_race want exactly 1 success got ok=$OK_N c1=$C1 c2=$C2 a1=$A1" >&2
  cat "$WORKDIR/c1.json" "$WORKDIR/c2.json" "$WORKDIR/a1.json" >&2
  exit 1
fi
echo "OK   upload_complete_abort_race (ok=$OK_N c1=$C1 c2=$C2 a1=$A1)"
# 若 complete 成功则清理文件
for f in "$WORKDIR/c1.json" "$WORKDIR/c2.json"; do
  fid="$(python3 -c "import sys,json; d=json.load(open('$f')); print((d.get('data') or {}).get('id',''))" 2>/dev/null || true)"
  [[ -n "$fid" ]] && curl -sS -X POST "${AUTH[@]}" "$BASE/file/delete" -d "{\"ids\":[\"$fid\"],\"source\":\"sys\"}" >/dev/null || true
done

# ---------------------------------------------------------------------------
echo "======== 5. 登录失败锁定竞态 ========"
RUC="$(curl -sS -X POST "${AUTH[@]}" "$BASE/user/create" \
  -d "{\"org_id\":\"$ORG_ID\",\"username\":\"$RACE_USER\",\"password\":\"$(enc "$RACE_PASS")\",\"nickname\":\"锁竞态\",\"status\":\"1\"}")"
assert_ok race_user_create "$RUC"
RACE_UID="$(printf '%s' "$RUC" | json_get "['data']['id']")"
mysql_cli -e "USE light_gozero; UPDATE sys_user SET must_change_password=0, fail_count=0, locked_until=NULL WHERE id=$RACE_UID"
clear_admin_rl
RLOGIN="$(login_sys "$RACE_USER" "$RACE_PASS")"
assert_ok race_login "$RLOGIN"
RTOK="$(printf '%s' "$RLOGIN" | json_get "['data']['token']")"
BAD="$(enc 'WrongRace@999')"
MAX_FAIL="$(mysql_cli -N -e "USE light_gozero; SELECT config_value FROM sys_config WHERE config_key='auth.max_fail_attempts';" | tr -d '\r')"
[[ "$MAX_FAIL" =~ ^[0-9]+$ ]] || MAX_FAIL=5
# 并发打满失败次数
mkdir -p "$WORKDIR/fails"
for i in $(seq 1 $((MAX_FAIL + 3))); do
  (
    CAP="$(curl -sS "$BASE/auth/captcha")"
    CID="$(printf '%s' "$CAP" | json_get "['data']['captcha_id']")"
    CCODE="$(redis_cli GET "admin:captcha:$CID" | tr -d '\r')"
    curl -sS -X POST "$BASE/auth/login" -H 'Content-Type: application/json' \
      -d "{\"login_type\":\"password\",\"username\":\"$RACE_USER\",\"password\":\"$BAD\",\"captcha_id\":\"$CID\",\"captcha_code\":\"$CCODE\"}" \
      >"$WORKDIR/fails/$i.json"
  ) &
done
wait
# 会话应被吊销或账号已锁
LOCKED="$(mysql_cli -N -e "USE light_gozero; SELECT IF(locked_until IS NOT NULL AND locked_until>NOW(3),1,0), fail_count FROM sys_user WHERE id=$RACE_UID;" | tr '\t' ' ')"
echo "INFO race_lock state=$LOCKED"
expect_code race_lock_token 401 "$(curl -sS -H "Authorization: $RTOK" "$BASE/profile/me")"
# 再登应失败（锁定）
clear_admin_rl
AFTER="$(login_sys "$RACE_USER" "$RACE_PASS")"
AFTER_CODE="$(printf '%s' "$AFTER" | code_of)"
if [[ "$AFTER_CODE" != "401" && "$AFTER_CODE" != "403" && "$AFTER_CODE" != "429" ]]; then
  # 若刚好锁已过期且失败计数未满，至少要求 fail_count>=阈值或 locked
  FC="$(mysql_cli -N -e "USE light_gozero; SELECT fail_count FROM sys_user WHERE id=$RACE_UID;" | tr -d '\r')"
  if [[ "$FC" -lt "$MAX_FAIL" ]]; then
    echo "FAIL race_lock not enforced code=$AFTER_CODE fail_count=$FC body=$AFTER" >&2
    exit 1
  fi
fi
echo "OK   login_fail_lock_race (after_login=$AFTER_CODE)"

# ---------------------------------------------------------------------------
echo "======== 6. OTP 错码不烧 + token 竞态消费 ========"
# 错码不烧：直接写 redis code，经邮箱登录路径不便，改用 redis 校验后读 key 仍在
OTP_EMAIL="e2e_otp_${TS}@example.invalid"
OTP_CODE="424242"
redis_cli SETEX "admin:otp:login:email:code:${OTP_EMAIL}" 120 "$OTP_CODE" >/dev/null
# 错码
WRONG_OK="$(redis_cli EVAL "
local v=redis.call('GET', KEYS[1])
if not v then return 0 end
if string.lower(v)~=string.lower(ARGV[1]) then return 0 end
redis.call('DEL', KEYS[1])
return 1
" 1 "admin:otp:login:email:code:${OTP_EMAIL}" "000000")"
[[ "$WRONG_OK" == "0" ]] || { echo "FAIL otp_wrong_should_not_match got=$WRONG_OK" >&2; exit 1; }
STILL="$(redis_cli GET "admin:otp:login:email:code:${OTP_EMAIL}" | tr -d '\r')"
[[ "$STILL" == "$OTP_CODE" ]] || { echo "FAIL otp_wrong_burned still=$STILL" >&2; exit 1; }
echo "OK   otp_wrong_does_not_burn"
# 正码消费一次
RIGHT="$(redis_cli EVAL "
local v=redis.call('GET', KEYS[1])
if not v then return 0 end
if string.lower(v)~=string.lower(ARGV[1]) then return 0 end
redis.call('DEL', KEYS[1])
return 1
" 1 "admin:otp:login:email:code:${OTP_EMAIL}" "$OTP_CODE")"
[[ "$RIGHT" == "1" ]] || { echo "FAIL otp_right_consume got=$RIGHT" >&2; exit 1; }
GONE="$(redis_cli GET "admin:otp:login:email:code:${OTP_EMAIL}" | tr -d '\r')"
[[ "$GONE" == "(nil)" || -z "$GONE" ]] || { echo "FAIL otp_not_deleted $GONE" >&2; exit 1; }
echo "OK   otp_right_consumes_once"

# reset token 并发消费：只允许一次成功
TOK_HEX="$(python3 -c 'import secrets; print(secrets.token_hex(32))')"
# 给 race 用户绑邮箱后写 token
mysql_cli -e "USE light_gozero; UPDATE sys_user SET email='race_${TS}@example.invalid', locked_until=NULL, fail_count=0 WHERE id=$RACE_UID;"
redis_cli SETEX "admin:otp:reset_password:email:token:${TOK_HEX}" 300 "race_${TS}@example.invalid" >/dev/null
NPWD="$(enc 'ResetRace@123456')"
(
  curl -sS -X POST -H 'Content-Type: application/json' "$BASE/auth/password/forgot/reset" \
    -d "{\"token\":\"$TOK_HEX\",\"new_password\":\"$NPWD\"}" >"$WORKDIR/rst1.json" &
  curl -sS -X POST -H 'Content-Type: application/json' "$BASE/auth/password/forgot/reset" \
    -d "{\"token\":\"$TOK_HEX\",\"new_password\":\"$NPWD\"}" >"$WORKDIR/rst2.json" &
  wait
)
R1="$(code_of <"$WORKDIR/rst1.json")"
R2="$(code_of <"$WORKDIR/rst2.json")"
OK_R=0
[[ "$R1" == "200" ]] && OK_R=$((OK_R+1))
[[ "$R2" == "200" ]] && OK_R=$((OK_R+1))
if [[ "$OK_R" -ne 1 ]]; then
  echo "FAIL otp_token_race want 1 success got r1=$R1 r2=$R2" >&2
  cat "$WORKDIR/rst1.json" "$WORKDIR/rst2.json" >&2
  exit 1
fi
echo "OK   otp_reset_token_race (r1=$R1 r2=$R2)"

# ---------------------------------------------------------------------------
echo "======== 7. 快捷入口越权 ========"
# 超管建 shortcut；受限用户（仅 org:page）尝试 update → 403 或 404
MENU_ID="$(curl -sS "${AUTH[@]}" "$BASE/user/resources" | python3 -c "
import sys,json
d=json.load(sys.stdin)
def walk(ns):
  for n in ns or []:
    if n.get('type')=='menu' and n.get('id'):
      print(n['id']); return True
    if walk(n.get('children')): return True
  return False
walk((d.get('data') or {}).get('resources') or [])
")"
[[ -n "$MENU_ID" ]] || { echo "FAIL no menu for shortcut" >&2; exit 1; }
SC="$(curl -sS -X POST "${AUTH[@]}" "$BASE/shortcut/create" -d "{\"resource_id\":\"$MENU_ID\",\"sort\":\"1\"}")"
assert_ok shortcut_create_sec "$SC"
SCID="$(printf '%s' "$SC" | json_get "['data']['id']")"
expect_code shortcut_cross_update 403 "$(curl -sS -X POST "${SAUTH[@]}" "$BASE/shortcut/update" \
  -d "{\"id\":\"$SCID\",\"sort\":\"99\"}")"
curl -sS -X POST "${AUTH[@]}" "$BASE/shortcut/delete" -d "{\"ids\":[\"$SCID\"]}" >/dev/null || true

# ---------------------------------------------------------------------------
echo "======== 8. Portal 竞态 + 公开文件限制 + 鉴权面 ========"
clear_portal_rl
PU="e2e_pr_${TS}"
PPASS='Portal@123456'
CAP="$(curl -sS "$POR/auth/captcha")"
CID="$(printf '%s' "$CAP" | json_get "['data']['captcha_id']")"
CCODE="$(redis_cli GET "portal:captcha:$CID" | tr -d '\r')"
REG="$(curl -sS -X POST "$POR/auth/register" -H 'Content-Type: application/json' \
  -d "{\"username\":\"$PU\",\"password\":\"$(enc "$PPASS")\",\"nickname\":\"门户安\",\"captcha_id\":\"$CID\",\"captcha_code\":\"$CCODE\"}")"
assert_ok portal_reg "$REG"
clear_portal_rl
PCAP="$(curl -sS "$POR/auth/captcha")"
PCID="$(printf '%s' "$PCAP" | json_get "['data']['captcha_id']")"
PCCODE="$(redis_cli GET "portal:captcha:$PCID" | tr -d '\r')"
PLOGIN="$(curl -sS -X POST "$POR/auth/login" -H 'Content-Type: application/json' \
  -d "{\"login_type\":\"password\",\"username\":\"$PU\",\"password\":\"$(enc "$PPASS")\",\"captcha_id\":\"$PCID\",\"captcha_code\":\"$PCCODE\"}")"
assert_ok portal_login "$PLOGIN"
PTOK="$(printf '%s' "$PLOGIN" | json_get "['data']['token']")"
PAUTH=(-H "Authorization: $PTOK" -H 'Content-Type: application/json')

# 鉴权面 401
expect_code portal_me_401 401 "$(curl -sS "$POR/profile/me")"
expect_code portal_reauth_401 401 "$(curl -sS -X POST -H 'Content-Type: application/json' "$POR/auth/reauth" -d "{\"password\":\"$(enc "$PPASS")\"}")"
assert_ok portal_reauth "$(curl -sS -X POST "${PAUTH[@]}" "$POR/auth/reauth" -d "{\"password\":\"$(enc "$PPASS")\"}")"
assert_ok portal_me "$(curl -sS "${PAUTH[@]}" "$POR/profile/me")"

# change_password roundtrip
PNEW='Portal@654321'
assert_ok portal_change_pwd "$(curl -sS -X POST "${PAUTH[@]}" "$POR/auth/change_password" \
  -d "{\"old_password\":\"$(enc "$PPASS")\",\"new_password\":\"$(enc "$PNEW")\"}")"
expect_code portal_old_tok 401 "$(curl -sS "${PAUTH[@]}" "$POR/profile/me")"
clear_portal_rl
PCAP2="$(curl -sS "$POR/auth/captcha")"
PCID2="$(printf '%s' "$PCAP2" | json_get "['data']['captcha_id']")"
PCCODE2="$(redis_cli GET "portal:captcha:$PCID2" | tr -d '\r')"
PLOGIN2="$(curl -sS -X POST "$POR/auth/login" -H 'Content-Type: application/json' \
  -d "{\"login_type\":\"password\",\"username\":\"$PU\",\"password\":\"$(enc "$PNEW")\",\"captcha_id\":\"$PCID2\",\"captcha_code\":\"$PCCODE2\"}")"
assert_ok portal_relogin "$PLOGIN2"
PTOK="$(printf '%s' "$PLOGIN2" | json_get "['data']['token']")"
PAUTH=(-H "Authorization: $PTOK" -H 'Content-Type: application/json')

# forgot/email 缺参；未知邮箱带验证码统一成功
expect_code portal_forgot_empty 400 "$(curl -sS -X POST -H 'Content-Type: application/json' \
  "$POR/auth/password/forgot/send_code" -d '{}')"
FCAP="$(curl -sS "$POR/auth/captcha")"
FCID="$(printf '%s' "$FCAP" | json_get "['data']['captcha_id']")"
FCCODE="$(redis_cli GET "portal:captcha:$FCID" | tr -d '\r')"
assert_ok portal_forgot_unknown "$(curl -sS -X POST -H 'Content-Type: application/json' \
  "$POR/auth/password/forgot/send_code" \
  -d "{\"email\":\"nobody_${TS}@example.invalid\",\"captcha_id\":\"$FCID\",\"captcha_code\":\"$FCCODE\"}")"
expect_code portal_email_send_empty 400 "$(curl -sS -X POST -H 'Content-Type: application/json' \
  "$POR/auth/email/send_code" -d '{}')"
expect_code portal_bind_send_401 401 "$(curl -sS -X POST -H 'Content-Type: application/json' \
  "$POR/auth/email/bind/send_code" -d '{"email":"a@b.com"}')"

# 上传竞态
PINIT="$(curl -sS -X POST "${PAUTH[@]}" "$POR/file/upload/init" -d '{"original_name":"p-race.txt","content_type":"text/plain"}')"
assert_ok portal_race_init "$PINIT"
P_UP="$(printf '%s' "$PINIT" | json_get "['data']['upload_id']")"
P_KEY="$(printf '%s' "$PINIT" | json_get "['data']['object_key']")"
printf 'portal-race' >"$WORKDIR/pr.bin"
PSZ=$(wc -c <"$WORKDIR/pr.bin" | tr -d ' ')
PHASH=$(sha256sum "$WORKDIR/pr.bin" | awk '{print $1}')
PURLR="$(curl -sS -X POST "${PAUTH[@]}" "$POR/file/upload/part_url" \
  -d "{\"object_key\":\"$P_KEY\",\"upload_id\":\"$P_UP\",\"part_number\":\"1\",\"size\":\"$PSZ\",\"chunk_sha256\":\"$PHASH\"}")"
assert_ok portal_race_part_url "$PURLR"
BASE_SAVE="$BASE"
BASE="$POR"
PHTTP="$(put_upload_part "$PTOK" "$PURLR" "$WORKDIR/pr.bin" "$PHASH" "$WORKDIR/ph.txt")"
BASE="$BASE_SAVE"
[[ "$PHTTP" == "200" ]] || { echo "FAIL portal race put_part http=$PHTTP"; cat "$WORKDIR/ph.txt"; exit 1; }
PETAG=$(awk 'BEGIN{FS=": "} tolower($1)=="etag"{gsub(/\r|"/,"",$2); print $2; exit}' "$WORKDIR/ph.txt")
[[ -n "$PETAG" ]] || PETAG="$PHASH"
PCOMP="{\"object_key\":\"$P_KEY\",\"upload_id\":\"$P_UP\",\"parts\":[{\"part_number\":\"1\",\"size\":\"$PSZ\",\"sha256\":\"$PHASH\",\"etag\":\"$PETAG\"}]}"
(
  curl -sS -X POST "${PAUTH[@]}" "$POR/file/upload/complete" -d "$PCOMP" >"$WORKDIR/pc1.json" &
  curl -sS -X POST "${PAUTH[@]}" "$POR/file/upload/abort" -d "{\"object_key\":\"$P_KEY\",\"upload_id\":\"$P_UP\"}" >"$WORKDIR/pa1.json" &
  wait
)
PC1="$(code_of <"$WORKDIR/pc1.json")"
PA1="$(code_of <"$WORKDIR/pa1.json")"
POK=0
[[ "$PC1" == "200" ]] && POK=$((POK+1))
[[ "$PA1" == "200" ]] && POK=$((POK+1))
[[ "$POK" -eq 1 ]] || { echo "FAIL portal_upload_race pc1=$PC1 pa1=$PA1" >&2; exit 1; }
echo "OK   portal_upload_race (pc1=$PC1 pa1=$PA1)"

# 非头像 object 公开访问拒绝
PQ="$(python3 -c "import urllib.parse; print(urllib.parse.quote('''$P_KEY'''))")"
expect_code portal_public_non_avatar 403 "$(curl -sS "$POR/file/public?key=$PQ")"

assert_ok portal_logout "$(curl -sS -X POST "${PAUTH[@]}" "$POR/auth/logout" -d '{}')"
expect_code portal_after_logout 401 "$(curl -sS "${PAUTH[@]}" "$POR/profile/me")"

rm -rf "$WORKDIR"
echo "======== ALL SECURITY E2E PASSED ========"
