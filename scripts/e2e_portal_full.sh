#!/usr/bin/env bash
# Portal 接口全量 E2E：公开/鉴权/字典/资料/文件；请求与响应字段校验；自清理。
# 前置：system :8888、portal :8890、MySQL、Redis。
# 用法：bash scripts/e2e_portal_full.sh
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
POR="${POR_URL:-http://127.0.0.1:8890/api/v1}"
SYS="${SYS_URL:-http://127.0.0.1:8888/api/v1}"
# admin_http.sh 需要 BASE；system 登录用 SYS
BASE="$SYS"
USER="${SMOKE_USER:-superadmin}"
PASS="${SMOKE_PASS:-Admin@123456}"
TS="$(date +%s)"
PU_NAME="e2e_p_${TS}"
PU_PASS='Portal@123456'
DICT_CODE="e2e_pdict_${TS}"

# shellcheck source=lib/admin_http.sh
source "$ROOT/scripts/lib/admin_http.sh"

assert_dict_items_shape() {
  local name="$1" body="$2" min_count="${3:-0}"
  printf '%s' "$body" | python3 -c "
import sys, json
d=json.load(sys.stdin)
assert d.get('code')==200, d
data=d.get('data') or {}
assert 'items' in data and isinstance(data['items'], list), data
items=data['items']
assert len(items) >= int('$min_count'), (len(items), '$min_count', items)
for it in items:
  assert isinstance(it, dict), it
  for k in ('label','value','sort'):
    assert k in it and isinstance(it[k], str), (k, it)
" || { echo "FAIL $name dict_items_shape body=$body" >&2; exit 1; }
  echo "OK   $name.dict_items_shape(n>=${min_count})"
}

clear_portal_rl() {
  while IFS= read -r k; do
    [[ -n "$k" ]] && redis_cli DEL "$k" >/dev/null || true
  done < <(redis_cli --scan --pattern 'portal:rl:*' 2>/dev/null || true)
}

# 仅向 stdout 打印 login JSON（断言放调用方，避免 OK 日志污染捕获）
login_portal() {
  local user="$1" pass="$2"
  local CAP CID CCODE CPWD LOGIN
  CAP="$(curl -sS "$POR/auth/captcha")"
  CID="$(printf '%s' "$CAP" | json_get "['data']['captcha_id']")"
  CCODE="$(redis_cli GET "portal:captcha:$CID" | tr -d '\r')"
  [[ -n "$CCODE" && "$CCODE" != "(nil)" ]] || { echo "FAIL portal captcha redis miss $CID" >&2; exit 1; }
  CPWD="$(enc "$pass")"
  LOGIN="$(curl -sS -X POST "$POR/auth/login" -H 'Content-Type: application/json' \
    -d "{\"login_type\":\"password\",\"username\":\"$user\",\"password\":\"$CPWD\",\"captcha_id\":\"$CID\",\"captcha_code\":\"$CCODE\"}")"
  printf '%s' "$LOGIN"
}

DID=""
IID=""
FID=""
BUID=""

cleanup() {
  set +e
  if [[ -n "${STOKEN:-}" ]]; then
    local SA=(-H "Authorization: $STOKEN" -H 'Content-Type: application/json')
    [[ -n "$IID" ]] && curl -sS -X POST "${SA[@]}" "$SYS/dict/item/delete" -d "{\"ids\":[\"$IID\"]}" >/dev/null
    [[ -n "$DID" ]] && curl -sS -X POST "${SA[@]}" "$SYS/dict/type/delete" -d "{\"ids\":[\"$DID\"]}" >/dev/null
    [[ -n "$BUID" ]] && curl -sS -X POST "${SA[@]}" "$SYS/biz/user/delete" -d "{\"ids\":[\"$BUID\"]}" >/dev/null
  fi
  mysql_cli -e "USE light_gozero;
    DELETE FROM biz_user WHERE username='${PU_NAME}';
    DELETE FROM sys_dict WHERE dict_code='${DICT_CODE}';
  " >/dev/null 2>&1 || true
  set -e
}
trap cleanup EXIT

clear_admin_rl
clear_portal_rl

echo "======== 0. system bootstrap (dict seed) ========"
BOOT="$(login_sys "$USER" "$PASS")"
assert_ok sys_login "$BOOT"
STOKEN="$(printf '%s' "$BOOT" | json_get "['data']['token']")"
SAUTH=(-H "Authorization: $STOKEN" -H 'Content-Type: application/json')
AUTH=("${SAUTH[@]}")

DC="$(curl -sS -X POST "${SAUTH[@]}" "$SYS/dict/type/create" -d "{\"dict_code\":\"$DICT_CODE\",\"label\":\"门户E2E字典\",\"sort\":\"0\",\"status\":\"1\"}")"
assert_ok dict_type_create "$DC"
DID="$(printf '%s' "$DC" | json_get "['data']['id']")"
IC="$(curl -sS -X POST "${SAUTH[@]}" "$SYS/dict/item/create" -d "{\"parent_id\":\"$DID\",\"label\":\"启用项\",\"value\":\"on\",\"sort\":\"1\",\"status\":\"1\"}")"
assert_ok dict_item_create "$IC"
IID="$(printf '%s' "$IC" | json_get "['data']['id']")"
IC2="$(curl -sS -X POST "${SAUTH[@]}" "$SYS/dict/item/create" -d "{\"parent_id\":\"$DID\",\"label\":\"禁用项\",\"value\":\"off\",\"sort\":\"2\",\"status\":\"0\"}")"
assert_ok dict_item_disabled_create "$IC2"
IID2="$(printf '%s' "$IC2" | json_get "['data']['id']")"

echo "======== 1. public endpoints ========"
assert_ok portal_captcha "$(curl -sS "$POR/auth/captcha")"
assert_ok portal_public_key "$(curl -sS "$POR/auth/public/key")"
PUB="$(curl -sS "$POR/config/public")"
assert_ok portal_config_public "$PUB"
assert_has portal_config_public "$PUB" "data.items"

# dict/by_code：公开
expect_code portal_dict_missing 400 "$(curl -sS "$POR/dict/by/code")"
EMPTY="$(curl -sS "$POR/dict/by/code?dict_code=__no_such_dict__")"
assert_ok portal_dict_empty "$EMPTY"
assert_dict_items_shape portal_dict_empty "$EMPTY" 0

DICT="$(curl -sS "$POR/dict/by/code?dict_code=$DICT_CODE")"
assert_ok portal_dict_by_code "$DICT"
assert_dict_items_shape portal_dict_by_code "$DICT" 1
printf '%s' "$DICT" | python3 -c "
import sys, json
items=json.load(sys.stdin)['data']['items']
vals={i['value'] for i in items}
assert vals=={'on'}, vals
assert all(i['label'] and i['sort'] for i in items)
" || { echo "FAIL portal_dict values/disabled filter" >&2; exit 1; }
echo "OK   portal_dict_by_code.values_and_enabled_only"

echo "======== 2. auth negatives ========"
expect_code portal_me_401 401 "$(curl -sS "$POR/profile/me")"
expect_code portal_upload_init_401 401 "$(curl -sS -X POST -H 'Content-Type: application/json' \
  "$POR/file/upload/init" -d '{"original_name":"x.txt","content_type":"text/plain"}')"

echo "======== 3. register + login ========"
clear_portal_rl
CAP="$(curl -sS "$POR/auth/captcha")"
assert_ok portal_reg_captcha "$CAP"
CID="$(printf '%s' "$CAP" | json_get "['data']['captcha_id']")"
CCODE="$(redis_cli GET "portal:captcha:$CID" | tr -d '\r')"
[[ -n "$CCODE" && "$CCODE" != "(nil)" ]] || { echo "FAIL portal reg captcha redis miss $CID" >&2; exit 1; }
CPWD="$(enc "$PU_PASS")"
REG="$(curl -sS -X POST "$POR/auth/register" -H 'Content-Type: application/json' \
  -d "{\"username\":\"$PU_NAME\",\"password\":\"$CPWD\",\"nickname\":\"门户E2E\",\"captcha_id\":\"$CID\",\"captcha_code\":\"$CCODE\"}")"
assert_ok portal_register "$REG"

clear_portal_rl
LOGIN="$(login_portal "$PU_NAME" "$PU_PASS")"
assert_ok "portal_login($PU_NAME)" "$LOGIN"
PTOKEN="$(printf '%s' "$LOGIN" | json_get "['data']['token']")"
assert_has portal_login "$LOGIN" "data.token"
assert_has portal_login "$LOGIN" "data.user.id"
assert_has portal_login "$LOGIN" "data.user.username"
BUID="$(printf '%s' "$LOGIN" | json_get "['data']['user']['id']")"
PAUTH=(-H "Authorization: $PTOKEN" -H 'Content-Type: application/json')

echo "======== 4. profile ========"
ME="$(curl -sS "${PAUTH[@]}" "$POR/profile/me")"
assert_ok portal_me "$ME"
assert_has portal_me "$ME" "data.id"
assert_has portal_me "$ME" "data.username"
printf '%s' "$ME" | python3 -c "
import sys,json
u=json.load(sys.stdin)['data']
assert u['username']=='$PU_NAME', u
assert u['id']=='$BUID', u
" || exit 1
echo "OK   portal_me.values"

UPD="$(curl -sS -X POST "${PAUTH[@]}" "$POR/profile/update" -d '{"nickname":"门户E2E改"}')"
assert_ok portal_profile_update "$UPD"
ME2="$(curl -sS "${PAUTH[@]}" "$POR/profile/me")"
assert_ok portal_me_after_update "$ME2"
printf '%s' "$ME2" | python3 -c "
import sys,json
assert json.load(sys.stdin)['data']['nickname']=='门户E2E改'
" || exit 1
echo "OK   portal_profile_update.values"

# 无头像：公开 avatar 期望 404
AV_CODE="$(curl -sS -o /tmp/e2e_portal_av.bin -w '%{http_code}' "$POR/profile/avatar?id=$BUID")"
[[ "$AV_CODE" == "404" || "$AV_CODE" == "400" ]] || {
  # 业务包装也可能是 JSON 404
  BODY="$(curl -sS "$POR/profile/avatar?id=$BUID" || true)"
  GOT="$(printf '%s' "$BODY" | code_of 2>/dev/null || echo bad)"
  [[ "$GOT" == "404" || "$GOT" == "400" ]] || { echo "FAIL portal_avatar_missing http=$AV_CODE body=$BODY" >&2; exit 1; }
}
echo "OK   portal_avatar_missing ($AV_CODE)"

echo "======== 5. file upload/download ========"
WORKDIR="$(mktemp -d)"
INIT="$(curl -sS -X POST "${PAUTH[@]}" "$POR/file/upload/init" -d '{"original_name":"e2e-p.txt","content_type":"text/plain"}')"
assert_ok portal_file_init "$INIT"
assert_has portal_file_init "$INIT" "data.upload_id"
assert_has portal_file_init "$INIT" "data.object_key"
UPID="$(printf '%s' "$INIT" | json_get "['data']['upload_id']")"
OKEY="$(printf '%s' "$INIT" | json_get "['data']['object_key']")"
[[ "$OKEY" == biz/* ]] || { echo "FAIL portal object_key prefix $OKEY" >&2; exit 1; }
UP_VIA="$(printf '%s' "$INIT" | json_get "['data']['upload_via']")"
[[ "$UP_VIA" == "part_url" ]] || { echo "FAIL upload_via=$UP_VIA" >&2; exit 1; }

printf 'e2e-portal-payload' >"$WORKDIR/p.bin"
SZ=$(wc -c <"$WORKDIR/p.bin" | tr -d ' ')
HASH=$(sha256sum "$WORKDIR/p.bin" | awk '{print $1}')
URLR="$(curl -sS -X POST "${PAUTH[@]}" "$POR/file/upload/part/url" \
  -d "{\"object_key\":\"$OKEY\",\"upload_id\":\"$UPID\",\"part_number\":\"1\",\"size\":\"$SZ\",\"chunk_sha256\":\"$HASH\"}")"
assert_ok portal_file_part_url "$URLR"
# put_upload_part 用 BASE 推断本机端口；门户相对路径时临时切 BASE
BASE_SAVE="$BASE"
BASE="$POR"
HTTP="$(put_upload_part "$PTOKEN" "$URLR" "$WORKDIR/p.bin" "$HASH" "$WORKDIR/h.txt")"
BASE="$BASE_SAVE"
[[ "$HTTP" == "200" ]] || { echo "FAIL portal put_part http=$HTTP"; cat "$WORKDIR/h.txt"; exit 1; }
echo "OK   portal_file_put_part (200)"
ETAG=$(awk 'BEGIN{FS=": "} tolower($1)=="etag"{gsub(/\r|"/,"",$2); print $2; exit}' "$WORKDIR/h.txt")
[[ -n "$ETAG" ]] || ETAG="$HASH"
QKEY="$(python3 -c "import urllib.parse; print(urllib.parse.quote('''$OKEY'''))")"
PARTS="$(curl -sS "${PAUTH[@]}" "$POR/file/upload/parts?object_key=$QKEY&upload_id=$UPID")"
assert_ok portal_file_parts "$PARTS"
COMP="$(curl -sS -X POST "${PAUTH[@]}" "$POR/file/upload/complete" \
  -d "{\"object_key\":\"$OKEY\",\"upload_id\":\"$UPID\",\"parts\":[{\"part_number\":\"1\",\"size\":\"$SZ\",\"sha256\":\"$HASH\",\"etag\":\"$ETAG\"}]}")"
assert_ok portal_file_complete "$COMP"
FID="$(printf '%s' "$COMP" | json_get "['data']['id']")"
assert_has portal_file_complete "$COMP" "data.object_key"

DL="$(curl -sS "${PAUTH[@]}" "$POR/file/download/url?id=$FID")"
assert_ok portal_file_download_url "$DL"
assert_has portal_file_download_url "$DL" "data.download_url"
DL_URL="$(printf '%s' "$DL" | json_get "['data']['download_url']")"
# local HMAC 含 sig=；s3 预签名含 X-Amz-Signature
[[ "$DL_URL" == *sig=* || "$DL_URL" == *X-Amz-Signature* || "$DL_URL" == *X-Amz-Credential* ]] \
  || { echo "FAIL portal private download_url not signed: $DL_URL" >&2; exit 1; }
BASE_SAVE2="$BASE"
BASE="$POR"
DL_URL="$(abs_api_url "$DL_URL")"
BASE="$BASE_SAVE2"
DH="$(curl -sS -o "$WORKDIR/out.bin" -w '%{http_code}' "$DL_URL")"
assert_http_ok portal_file_download_signed "$DH" ""
cmp -s "$WORKDIR/p.bin" "$WORKDIR/out.bin" || { echo "FAIL portal download content mismatch" >&2; exit 1; }
echo "OK   portal_file_download_signed.content"
BARE_BODY="$(curl -sS "$POR/file/download?key=$QKEY")"
BARE_CODE="$(printf '%s' "$BARE_BODY" | code_of)"
# local 验签失败 403；s3 无本地验签能力 400
[[ "$BARE_CODE" == "403" || "$BARE_CODE" == "400" ]] \
  || { echo "FAIL portal bare download want 403|400 got=$BARE_CODE body=$BARE_BODY" >&2; exit 1; }
echo "OK   portal_file_download_bare_denied ($BARE_CODE)"

PUBB="$(curl -sS "$POR/file/public?key=$QKEY")"
expect_code portal_file_public_private 403 "$PUBB"

# abort 路径
AB="$(curl -sS -X POST "${PAUTH[@]}" "$POR/file/upload/init" -d '{"original_name":"abort-p.txt","content_type":"text/plain"}')"
assert_ok portal_file_abort_init "$AB"
A_UP="$(printf '%s' "$AB" | json_get "['data']['upload_id']")"
A_KEY="$(printf '%s' "$AB" | json_get "['data']['object_key']")"
assert_ok portal_file_abort "$(curl -sS -X POST "${PAUTH[@]}" "$POR/file/upload/abort" \
  -d "{\"object_key\":\"$A_KEY\",\"upload_id\":\"$A_UP\"}")"

echo "======== 6. reauth / change_password / forgot / email ========"
assert_ok portal_reauth "$(curl -sS -X POST "${PAUTH[@]}" "$POR/auth/reauth" -d "{\"password\":\"$(enc "$PU_PASS")\"}")"
expect_code portal_change_pwd_bad_old 400 "$(curl -sS -X POST "${PAUTH[@]}" "$POR/auth/password/change" \
  -d "{\"old_password\":\"$(enc 'Wrong@999')\",\"new_password\":\"$(enc 'Portal@654321')\"}")"
PNEW='Portal@654321'
assert_ok portal_change_pwd "$(curl -sS -X POST "${PAUTH[@]}" "$POR/auth/password/change" \
  -d "{\"old_password\":\"$(enc "$PU_PASS")\",\"new_password\":\"$(enc "$PNEW")\"}")"
expect_code portal_me_after_pwd 401 "$(curl -sS "${PAUTH[@]}" "$POR/profile/me")"
clear_portal_rl
LOGIN2="$(login_portal "$PU_NAME" "$PNEW")"
assert_ok portal_login_after_pwd "$LOGIN2"
PTOKEN="$(printf '%s' "$LOGIN2" | json_get "['data']['token']")"
PAUTH=(-H "Authorization: $PTOKEN" -H 'Content-Type: application/json')
PU_PASS="$PNEW"

expect_code portal_forgot_empty 400 "$(curl -sS -X POST -H 'Content-Type: application/json' \
  "$POR/auth/password/forgot/send/code" -d '{}')"
FCAP="$(curl -sS "$POR/auth/captcha")"
FCID="$(printf '%s' "$FCAP" | json_get "['data']['captcha_id']")"
FCCODE="$(redis_cli GET "portal:captcha:$FCID" | tr -d '\r')"
assert_ok portal_forgot_unknown "$(curl -sS -X POST -H 'Content-Type: application/json' \
  "$POR/auth/password/forgot/send/code" \
  -d "{\"email\":\"nobody_${TS}@example.invalid\",\"captcha_id\":\"$FCID\",\"captcha_code\":\"$FCCODE\"}")"
expect_code portal_forgot_reset_bad 400 "$(curl -sS -X POST -H 'Content-Type: application/json' \
  "$POR/auth/password/forgot/reset" -d "{\"token\":\"bad\",\"new_password\":\"$(enc 'X@12345678')\"}")"
expect_code portal_email_send_empty 400 "$(curl -sS -X POST -H 'Content-Type: application/json' \
  "$POR/auth/email/send/code" -d '{}')"
# bind 需登录 + captcha；故意错验证码
expect_code portal_bind_send_bad_captcha 400 "$(curl -sS -X POST "${PAUTH[@]}" "$POR/auth/email/bind/send/code" \
  -d '{"email":"bind_'"$TS"'@example.invalid","captcha_id":"x","captcha_code":"y"}')"
expect_code portal_bind_confirm_bad 400 "$(curl -sS -X POST "${PAUTH[@]}" "$POR/auth/email/bind/confirm" \
  -d '{"email":"bind_'"$TS"'@example.invalid","otp_code":"000000"}')"

# avatar update：空/非法 object_key → 400
expect_code portal_avatar_empty 400 "$(curl -sS -X POST "${PAUTH[@]}" "$POR/profile/avatar/update" -d '{}')"
expect_code portal_avatar_bad_key 400 "$(curl -sS -X POST "${PAUTH[@]}" "$POR/profile/avatar/update" \
  -d '{"avatar":"sys/not-allowed.txt"}')"

echo "======== 7. logout ========"
assert_ok portal_logout "$(curl -sS -X POST "${PAUTH[@]}" "$POR/auth/logout" -d '{}')"
expect_code portal_me_after_logout 401 "$(curl -sS "${PAUTH[@]}" "$POR/profile/me")"

# 清理禁用项（启用项与 type 由 trap 清）
curl -sS -X POST "${SAUTH[@]}" "$SYS/dict/item/delete" -d "{\"ids\":[\"$IID2\"]}" >/dev/null || true
IID2=""

rm -rf "$WORKDIR"
echo "======== ALL PORTAL E2E PASSED ========"
