#!/usr/bin/env bash
# 管理端 HTTP E2E 公共函数（由 e2e_admin_full.sh source）
# 依赖：curl、python3、go、docker(可选 mysql/redis)

: "${ROOT:?ROOT required}"
: "${BASE:?BASE required}"
PRIV="${PWD_PRIV:-c351ebb6ad36d77acffaa929e770d040033d67d454b3aacc543fc957524e5925}"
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

code_of() { python3 -c "import sys,json; print(json.load(sys.stdin).get('code',-999))"; }

expect_code() {
  local name="$1" want="$2" body="$3"
  local got
  if [[ -z "${body//[[:space:]]/}" ]]; then
    echo "FAIL $name empty response body (want=$want)" >&2
    exit 1
  fi
  got="$(printf '%s' "$body" | code_of)"
  if [[ "$got" != "$want" ]]; then
    echo "FAIL $name want=$want got=$got body=$body" >&2
    exit 1
  fi
  echo "OK   $name ($got)"
}

assert_ok() { expect_code "$1" 200 "$2"; }

assert_http_ok() {
  local name="$1" http_code="$2" body="$3"
  if [[ "$http_code" != "200" ]]; then
    echo "FAIL $name http=$http_code body=$body" >&2
    exit 1
  fi
  echo "OK   $name (http=$http_code)"
}

# assert_has NAME BODY DOT_PATH — 要求 data 路径存在且非空（相对 data. 前缀可选）
assert_has() {
  local name="$1" body="$2" path="$3"
  printf '%s' "$body" | python3 -c "
import sys, json
d=json.load(sys.stdin)
path='''$path'''
cur=d
for p in [x for x in path.strip('.').split('.') if x]:
  if not isinstance(cur, dict) or p not in cur:
    sys.stderr.write('FAIL $name missing '+path+'\\n')
    sys.exit(1)
  cur=cur[p]
if cur is None or cur == '' or cur == []:
  sys.stderr.write('FAIL $name empty '+path+'\\n')
  sys.exit(1)
" || exit 1
  echo "OK   $name.has($path)"
}

assert_page_shape() {
  local name="$1" body="$2"
  printf '%s' "$body" | python3 -c "
import sys, json
d=json.load(sys.stdin)
assert d.get('code')==200, d
data=d.get('data') or {}
for k in ('items','page','page_size','total'):
  assert k in data, 'missing '+k
assert isinstance(data['items'], list), 'items not list'
assert isinstance(data['page'], str) and data['page'].isdigit(), data['page']
assert isinstance(data['page_size'], str) and data['page_size'].isdigit(), data['page_size']
assert isinstance(data['total'], str) and data['total'].isdigit(), data['total']
" || { echo "FAIL $name page_shape body=$body" >&2; exit 1; }
  echo "OK   $name.page_shape"
}

clear_admin_rl() {
  while IFS= read -r k; do
    [[ -n "$k" ]] && redis_cli DEL "$k" >/dev/null || true
  done < <(redis_cli --scan --pattern 'admin:rl:*' 2>/dev/null || true)
}

clear_rbac_cache() {
  while IFS= read -r k; do
    [[ -n "$k" ]] && redis_cli DEL "$k" >/dev/null || true
  done < <(redis_cli --scan --pattern 'rbac:user:*' 2>/dev/null || true)
}

# login_sys USER PASS → 打印完整 login JSON
login_sys() {
  local u="$1" p="$2"
  local CAP CID CCODE CPWD LOGIN
  CAP="$(curl -sS "$BASE/auth/captcha")"
  CID="$(printf '%s' "$CAP" | json_get "['data']['captcha_id']")"
  CCODE="$(redis_cli GET "admin:captcha:$CID" | tr -d '\r')"
  CPWD="$(enc "$p")"
  LOGIN="$(curl -sS -X POST "$BASE/auth/login" -H 'Content-Type: application/json' \
    -d "{\"login_type\":\"password\",\"username\":\"$u\",\"password\":\"$CPWD\",\"captcha_id\":\"$CID\",\"captcha_code\":\"$CCODE\"}")"
  printf '%s' "$LOGIN"
}

# 使用全局 TOKEN / CPWD；设置 AUTH_R
refresh_reauth() {
  local tag="$1"
  local body ticket
  body="$(curl -sS -X POST "${AUTH[@]}" "$BASE/auth/reauth" -d "{\"password\":\"$CPWD\"}")"
  assert_ok "reauth_$tag" "$body"
  ticket="$(printf '%s' "$body" | json_get "['data']['reauth_ticket']")"
  AUTH_R=(-H "Authorization: $TOKEN" -H "X-Reauth-Ticket: $ticket" -H 'Content-Type: application/json')
}

# http_json METHOD PATH [json_body] [extra curl args via AUTH array name]
# 无鉴权调用
http_anon() {
  local method="$1" path="$2" body="${3:-}"
  if [[ "$method" == "GET" ]]; then
    curl -sS "$BASE$path"
  else
    curl -sS -X "$method" -H 'Content-Type: application/json' -d "${body:-{}}" "$BASE$path"
  fi
}

http_auth() {
  local method="$1" path="$2" body="${3:-}"
  if [[ "$method" == "GET" ]]; then
    curl -sS "${AUTH[@]}" "$BASE$path"
  else
    curl -sS -X "$method" "${AUTH[@]}" -d "${body:-{}}" "$BASE$path"
  fi
}

http_lim() {
  local method="$1" path="$2" body="${3:-}"
  if [[ "$method" == "GET" ]]; then
    curl -sS "${AUTH_LIM[@]}" "$BASE$path"
  else
    curl -sS -X "$method" "${AUTH_LIM[@]}" -d "${body:-{}}" "$BASE$path"
  fi
}

# 对需鉴权接口：无 token → 401；受限用户 → 403（login_only=1 时受限期望 200）
check_authz() {
  local name="$1" method="$2" path="$3" body="${4:-}" login_only="${5:-0}"
  local anon lim
  anon="$(http_anon "$method" "$path" "$body")"
  expect_code "${name}_401" 401 "$anon"
  lim="$(http_lim "$method" "$path" "$body")"
  if [[ "$login_only" == "1" ]]; then
    expect_code "${name}_lim_ok" 200 "$lim"
  else
    expect_code "${name}_403" 403 "$lim"
  fi
}

should_run() {
  local section="$1"
  if [[ -z "${E2E_SECTION:-}" || "${E2E_SECTION}" == "all" || "${E2E_SECTION}" == "$section" ]]; then
    return 0
  fi
  return 1
}

# abs_api_url PATH_OR_URL — 相对路径（含 /api/v1）拼 origin；勿用 BASE 直接拼接以免重复前缀。
abs_api_url() {
  local u="$1" origin
  if [[ "$u" == http://* || "$u" == https://* ]]; then
    printf '%s' "$u"
    return
  fi
  origin="$(printf '%s' "${BASE:-http://127.0.0.1:8888/api/v1}" | sed -E 's#(https?://[^/]+).*#\1#')"
  printf '%s%s' "$origin" "$u"
}

# put_upload_part TOKEN PART_URL_JSON FILE_PATH CHUNK_SHA256 HDR_OUT
# local HMAC / S3 预签名均不带 Authorization；仅使用 data.headers + Content-Length。
# TOKEN 参数保留兼容调用方，已忽略。
# 打印 HTTP 状态码到 stdout。
put_upload_part() {
  local _token="$1" urlr="$2" file="$3" hash="$4" hdr_out="$5"
  local uurl http sz
  uurl="$(printf '%s' "$urlr" | json_get "['data']['upload_url']")"
  uurl="${uurl/\/api\/system\/v1/\/api\/v1}"
  uurl="${uurl/\/api\/portal\/v1/\/api\/v1}"
  uurl="$(abs_api_url "$uurl")"
  local -a hdrs=()
  while IFS= read -r line; do
    [[ -n "$line" ]] && hdrs+=(-H "$line")
  done < <(printf '%s' "$urlr" | python3 -c "
import sys, json
d=json.load(sys.stdin)
h=(d.get('data') or {}).get('headers') or {}
for k, v in h.items():
  print(f'{k}: {v}')
")
  sz=$(wc -c <"$file" | tr -d ' ')
  if [[ ${#hdrs[@]} -eq 0 ]]; then
    hdrs+=(-H "Content-Type: application/octet-stream" -H "X-Chunk-SHA256: $hash")
  fi
  http=$(curl -sS -D "$hdr_out" -o /dev/null -w '%{http_code}' -X PUT "$uurl" \
    "${hdrs[@]}" -H "Content-Length: $sz" --data-binary @"$file")
  printf '%s' "$http"
}
