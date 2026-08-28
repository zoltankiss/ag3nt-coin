#!/usr/bin/env bash
set -euo pipefail

# AGNT_FORGE_RUN_ID=forge2-pouw-decentralization-beachhead-1787938173-7121
repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
test_file="$repo_root/chain/x/agntcoin/keeper/transfer_balance_overflow_repro_test.go"

cleanup() {
  rm -f "$test_file"
}
trap cleanup EXIT

cat > "$test_file" <<'GOEOF'
package keeper_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/zoltankiss/agntcoin/x/agntcoin/keeper"
	"github.com/zoltankiss/agntcoin/x/agntcoin/types"
)

func TestTransferBalanceOverflowReproScript(t *testing.T) {
	f := initFixture(t)
	ms := keeper.NewMsgServerImpl(f.keeper)
	seedAccount(t, f, addrPayer, 1000)
	seedAccount(t, f, addrPayee, math.MaxUint64)

	_, err := ms.Transfer(f.ctx, &types.MsgTransfer{
		Creator: addrPayer,
		ToAddr:  addrPayee,
		Amount:  1,
	})
	require.Error(t, err)
	require.Equal(t, uint64(1000), balanceOf(t, f, addrPayer), "sender must not be debited when recipient credit cannot land")
	require.Equal(t, uint64(math.MaxUint64), balanceOf(t, f, addrPayee))
}
GOEOF

cd "$repo_root/chain"
go test ./x/agntcoin/keeper -run '^TestTransferBalanceOverflowReproScript$' -count=1
