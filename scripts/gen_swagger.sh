#!/usr/bin/env bash
# 从各服务入口 .api 生成 swagger.json，并校正统一响应包络字段名 / 流式例外。
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
GOCTL="${GOCTL:-$(command -v goctl || true)}"
if [[ -z "$GOCTL" && -x "$HOME/go/bin/goctl" ]]; then
  GOCTL="$HOME/go/bin/goctl"
fi
if [[ -z "$GOCTL" ]]; then
  echo "FAIL goctl not found" >&2
  exit 1
fi

postprocess() {
  local file="$1"
  python3 - "$file" <<'PY'
import json, sys

path = sys.argv[1]
with open(path, encoding="utf-8") as f:
    doc = json.load(f)

STREAM = {
    ("get", "/api/v1/file/download"): "application/octet-stream",
    ("get", "/api/v1/file/public"): "application/octet-stream",
    ("get", "/api/v1/user/avatar"): "application/octet-stream",
    ("get", "/api/v1/profile/avatar"): "application/octet-stream",
    ("get", "/api/v1/audit/login_export"): "text/csv",
    ("get", "/api/v1/audit/oper_export"): "text/csv",
}

ENVELOPE_NOTE = (
    "统一响应包络：成功为 {code:200, message:\"成功\", data:<业务体>}；"
    "业务/鉴权错误仍 HTTP 200，{code:非200, message:..., data:null}；"
    "code/message/data 三字段常驻，失败时 data 为 null 而非省略。"
)

def fix_envelope_schema(obj):
    """递归：msg→message；包络 code 示例改为 200。"""
    if isinstance(obj, dict):
        props = obj.get("properties")
        if isinstance(props, dict):
            if "msg" in props:
                props["message"] = props.pop("msg")
                msg_schema = props["message"]
                if isinstance(msg_schema, dict):
                    msg_schema["example"] = "成功"
                    if msg_schema.get("description") in (None, "", "business message"):
                        msg_schema["description"] = "业务提示文案"
            # 同时含 code+message/data 的包络对象：成功码示例对齐 200
            if "code" in props and ("message" in props or "data" in props):
                code_schema = props.get("code")
                if isinstance(code_schema, dict):
                    code_schema["example"] = 200
        req = obj.get("required")
        if isinstance(req, list):
            obj["required"] = ["message" if x == "msg" else x for x in req]
        for v in obj.values():
            fix_envelope_schema(v)
    elif isinstance(obj, list):
        for v in obj:
            fix_envelope_schema(v)

fix_envelope_schema(doc)

# 流式路径：去掉包络，改为 binary
paths = doc.get("paths") or {}
for pth, item in list(paths.items()):
    if not isinstance(item, dict):
        continue
    for method, op in list(item.items()):
        if method.startswith("x-") or not isinstance(op, dict):
            continue
        key = (method.lower(), pth)
        if key not in STREAM:
            # JSON 接口补充 200 说明
            responses = op.get("responses") or {}
            r200 = responses.get("200")
            if isinstance(r200, dict):
                desc = (r200.get("description") or "").strip()
                if ENVELOPE_NOTE not in desc:
                    r200["description"] = (desc + "\n\n" + ENVELOPE_NOTE).strip() if desc else ENVELOPE_NOTE
            continue
        produces = STREAM[key]
        op["produces"] = [produces]
        op["responses"] = {
            "200": {
                "description": "原始字节流（或 CSV），不走统一 JSON 包络。",
                "schema": {
                    "type": "file",
                },
            }
        }

with open(path, "w", encoding="utf-8") as f:
    json.dump(doc, f, ensure_ascii=False, indent=2)
    f.write("\n")
print(f"postprocessed {path}")
PY
}

gen_one() {
  local name="$1"
  local api="$ROOT/service/$name/api/$name.api"
  local dir="$ROOT/service/$name/api/docs"
  mkdir -p "$dir"
  echo "== generate $name =="
  "$GOCTL" api swagger --api "$api" --dir "$dir" --filename swagger
  # goctl 可能产出 swagger.json 或 swagger.swagger.json，统一为 swagger.json
  if [[ -f "$dir/swagger.swagger.json" && ! -f "$dir/swagger.json" ]]; then
    mv "$dir/swagger.swagger.json" "$dir/swagger.json"
  fi
  if [[ ! -f "$dir/swagger.json" ]]; then
    # 有的版本直接用 filename.json
    local found
    found="$(ls "$dir"/*.json 2>/dev/null | head -1 || true)"
    if [[ -n "$found" && "$(basename "$found")" != "swagger.json" ]]; then
      mv "$found" "$dir/swagger.json"
    fi
  fi
  [[ -f "$dir/swagger.json" ]] || { echo "FAIL missing $dir/swagger.json" >&2; exit 1; }
  postprocess "$dir/swagger.json"
}

gen_one system
gen_one portal
gen_one demoservice

echo "OK all swagger.json generated"
