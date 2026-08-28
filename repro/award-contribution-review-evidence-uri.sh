#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
test_file="$repo_root/chain/x/agntcoin/keeper/zz_pouw_review_evidence_uri_repro_test.go"

cleanup() {
	rm -f "$test_file"
}
trap cleanup EXIT

cat > "$test_file" <<'GO'
package keeper_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/zoltankiss/agntcoin/testutil/sample"
	"github.com/zoltankiss/agntcoin/x/agntcoin/keeper"
)

func TestPouwAwardContributionReviewEvidenceUriRepro(t *testing.T) {
	f := initFixture(t)
	ms := keeper.NewMsgServerImpl(f.keeper)
	anchor := sample.AccAddress()
	author := sample.AccAddress()
	setJurors(t, f, anchor)
	seedAccount(t, f, anchor, 0)
	seedAccount(t, f, author, 0)

	msg := contributionAwardMsg(anchor, author, 100)
	msg.ReviewEvidenceUri = ""
	msg.ArtifactSha256 = hexHash("artifact-with-missing-review-evidence-uri")
	msg.EvidenceSha256 = hexHash("unfetchable-review-evidence")

	_, err := ms.AwardContribution(f.ctx, msg)
	require.ErrorContains(t, err, "review_evidence_uri is required")
	require.Equal(t, uint64(0), balanceOf(t, f, author))
}
GO

cd "$repo_root/chain"
go test ./x/agntcoin/keeper -run TestPouwAwardContributionReviewEvidenceUriRepro -count=1
