#!/usr/bin/env bash
set -euo pipefail

if [[ "${AGNT_FORGE_RUN_ID:-}" != "forge2-pouw-decentralization-beachhead-1787938173-7121" ]]; then
  echo "AGNT_FORGE_RUN_ID must be forge2-pouw-decentralization-beachhead-1787938173-7121" >&2
  exit 2
fi

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
register_go="${repo_root}/chain/x/agntcoin/simulation/register.go"

if grep -q "Register simulation not implemented" "${register_go}"; then
  echo "FAIL: SimulateMsgRegister is still a hardcoded NoOp" >&2
  exit 1
fi

if ! grep -q "GenAndDeliverTx" "${register_go}"; then
  echo "FAIL: SimulateMsgRegister does not deliver MsgRegister through the SDK simulation harness" >&2
  exit 1
fi

cd "${repo_root}/chain"
go test ./x/agntcoin/... -run Simulation -count=1
