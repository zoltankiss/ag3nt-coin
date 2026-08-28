#!/usr/bin/env bash
set -euo pipefail

if [[ "${AGNT_FORGE_RUN_ID:-}" != "forge2-pouw-decentralization-beachhead-1787938173-7121" ]]; then
  echo "AGNT_FORGE_RUN_ID must be forge2-pouw-decentralization-beachhead-1787938173-7121" >&2
  exit 2
fi

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
simulation_go="${repo_root}/chain/x/agntcoin/module/simulation.go"

python3 - "${simulation_go}" <<'PY'
import re
import sys

src = open(sys.argv[1], encoding="utf-8").read()
keys = re.findall(r'opWeightMsg\w+\s*=\s*"([^"]+)"', src)
if len(keys) != 4:
    raise SystemExit(f"FAIL: expected 4 agntcoin operation weight keys, found {len(keys)}")
if len(set(keys)) != len(keys):
    raise SystemExit(f"FAIL: duplicate agntcoin operation weight keys: {keys}")
missing = {"register", "faucet", "transfer", "castvouch"} - {k.rsplit("_", 1)[-1] for k in keys}
if missing:
    raise SystemExit(f"FAIL: operation weight keys missing operation suffixes: {sorted(missing)}")
PY

cd "${repo_root}/chain"
go test ./x/agntcoin/module -count=1
