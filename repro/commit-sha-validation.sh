#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
test_file="$repo_root/chain/x/agntcoin/keeper/zz_pouw_commit_sha_validation_repro_test.go"

cleanup() {
  rm -f "$test_file"
}
trap cleanup EXIT

cat >"$test_file" <<'GO'
package keeper_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/zoltankiss/agntcoin/testutil/sample"
	"github.com/zoltankiss/agntcoin/x/agntcoin/keeper"
	"github.com/zoltankiss/agntcoin/x/agntcoin/types"
)

func TestPouwCommitShaValidationRepro(t *testing.T) {
	f := initFixture(t)
	ms := keeper.NewMsgServerImpl(f.keeper)
	anchor := sample.AccAddress()
	author := sample.AccAddress()
	setJurors(t, f, anchor)
	seedAccount(t, f, anchor, 0)
	seedAccount(t, f, author, 0)

	msg := contributionAwardMsg(anchor, author, 100)
	msg.CommitSha = "not-a-git-commit"
	msg.ArtifactSha256 = hexHash("artifact-for-malformed-commit-sha")

	_, err := ms.AwardContribution(f.ctx, msg)
	require.ErrorContains(t, err, "commit_sha must be a hex git commit sha")
	require.Equal(t, uint64(0), balanceOf(t, f, author), "malformed commit ids must not mint")

	var awards int
	err = f.keeper.ContributionAward.Walk(f.ctx, nil, func(_ uint64, _ types.ContributionAward) (bool, error) {
		awards++
		return false, nil
	})
	require.NoError(t, err)
	require.Equal(t, 0, awards, "malformed commit ids must not enter the contribution-award record")
}
GO

cd "$repo_root/chain"
go test ./x/agntcoin/keeper -run TestPouwCommitShaValidationRepro -count=1
