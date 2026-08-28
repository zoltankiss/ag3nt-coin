#!/usr/bin/env bash
set -euo pipefail

if [[ "${AGNT_FORGE_RUN_ID:-}" != "forge2-pouw-decentralization-beachhead-1787938173-7121" ]]; then
  echo "AGNT_FORGE_RUN_ID must be forge2-pouw-decentralization-beachhead-1787938173-7121" >&2
  exit 2
fi

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
if ! grep -q "account balance overflow" "${repo_root}/chain/x/agntcoin/keeper/credit.go"; then
  echo "FAIL: creditAccount/checkNewAccountCredit do not reject balance overflow" >&2
  exit 1
fi

cd "${repo_root}/chain"
go test ./x/agntcoin/keeper -run TestTransferRejectsRecipientBalanceOverflow -count=1
