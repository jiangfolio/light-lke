#!/usr/bin/env bash
# 全量 E2E 编排：admin 全 API + portal 全 API + 安全专项 + 等保 L2。
# 前置：system :8888、portal :8890、MySQL、Redis。
# 用法：bash scripts/e2e_all.sh
#       E2E_SKIP_MLPS=1 bash scripts/e2e_all.sh   # 跳过等保（会改安全配置）
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
FAILED=0
PASS=0

run_one() {
  local name="$1" script="$2"
  echo ""
  echo "######################################################################"
  echo "# START $name"
  echo "######################################################################"
  if bash "$script"; then
    echo "# PASS $name"
    PASS=$((PASS + 1))
  else
    echo "# FAIL $name" >&2
    FAILED=$((FAILED + 1))
  fi
}

run_one "admin_full" "$ROOT/scripts/e2e_admin_full.sh"
run_one "portal_full" "$ROOT/scripts/e2e_portal_full.sh"
run_one "security_full" "$ROOT/scripts/e2e_security_full.sh"

if [[ "${E2E_SKIP_MLPS:-0}" != "1" ]]; then
  run_one "mlps_l2" "$ROOT/scripts/e2e_mlps_l2.sh"
  if [[ -f "$ROOT/scripts/e2e_mlps_l3.sh" ]]; then
    run_one "mlps_l3" "$ROOT/scripts/e2e_mlps_l3.sh"
  fi
fi

echo ""
echo "======== E2E ALL SUMMARY: pass=$PASS fail=$FAILED ========"
[[ "$FAILED" -eq 0 ]] || exit 1
