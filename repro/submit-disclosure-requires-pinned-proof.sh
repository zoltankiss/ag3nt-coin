#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TEST_FILE="$ROOT/chain/x/agntcoin/keeper/submit_disclosure_validation_repro_test.go"

cleanup() {
  rm -f "$TEST_FILE"
}
trap cleanup EXIT

cat > "$TEST_FILE" <<'GO'
package keeper_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/zoltankiss/agntcoin/x/agntcoin/keeper"
	"github.com/zoltankiss/agntcoin/x/agntcoin/types"
)

func TestReproSubmitDisclosureRequiresPinnedProof(t *testing.T) {
	f := initFixture(t)
	ms := keeper.NewMsgServerImpl(f.keeper)
	ctx := setBlockTime(f.ctx, 1000)
	seedAccount(t, f, addrPayer, 5000)
	grantWithBounty(t, ms, ctx, 1000)

	_, err := ms.SubmitDisclosure(ctx, &types.MsgSubmitDisclosure{
		Creator: addrPayee, GrantOwner: addrPayer, FindingHash: "not-a-sha", ProofRef: "ipfs://x",
	})
	require.ErrorContains(t, err, "finding_hash must be a hex sha256")

	_, err = ms.SubmitDisclosure(ctx, &types.MsgSubmitDisclosure{
		Creator:     addrPayee,
		GrantOwner: addrPayer,
		FindingHash: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
		ProofRef:    "   ",
	})
	require.ErrorContains(t, err, "proof_ref is required")

	b, err := f.keeper.PentestBounty.Get(ctx, addrPayer)
	require.NoError(t, err)
	require.Equal(t, types.PentestBountyStatusFunded, b.Status)
	require.Empty(t, b.Discloser)
}
GO

cd "$ROOT/chain"
go test ./x/agntcoin/keeper -run TestReproSubmitDisclosureRequiresPinnedProof -count=1
