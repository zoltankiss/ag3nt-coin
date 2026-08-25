package keeper_test

import (
	"fmt"
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"

	"github.com/zoltankiss/agntcoin/testutil/sample"
	"github.com/zoltankiss/agntcoin/x/agntcoin/keeper"
	"github.com/zoltankiss/agntcoin/x/agntcoin/types"
)

// emission_cap_test.go (v0.7.1) — supply-cap invariant + gate mint-rail
// atomicity, motivated by the whitehat gate-payout finding: "gate 0 marked
// three answers paid:true, emission reported +150 mined (TotalMined advanced),
// but all three answerers' on-chain balances were 0."
//
// The tests below establish that the committed state the whitehat described is
// unreachable through the mint rail: a settled gate credits each coherent
// answerer by exactly the drip AND advances TotalMined by the same total, with
// no divergence — so the reported "balances 0" was a query artifact (the AGNT
// ledger is EmissionState/Account, not x/bank; a bank-balance or post-teardown
// query reads 0), not a real accounting split. They further pin the hard cap:
// a mint that would exceed MaxSupply is rejected (never credited, counter never
// advanced), remaining==0 stops emission, and the block invariant flags any
// artificially over-cap state.

// capEmission builds an EmissionState with a long epoch (no rollover during the
// gate window) and the whole cap schedulable this epoch, so the SUPPLY check —
// not the epoch check — is the binding constraint under test.
func capEmission(maxSupply, totalMined uint64) types.EmissionState {
	return types.EmissionState{
		MaxSupply:          maxSupply,
		EpochLengthSeconds: 1_000_000,
		EpochRewardDivisor: types.EpochRewardDivisor,
		GenesisTime:        1000,
		CurrentEpoch:       1,
		EpochStartedAt:     1000,
		EpochScheduled:     maxSupply,
		EpochMined:         totalMined,
		TotalMined:         totalMined,
	}
}

// settleDecoyGate runs a decoy gate end-to-end where every answerer answers the
// gold verdict (so all are coherent and paid `drip`). Returns the SettleGate
// error so rejection paths can be asserted.
func settleDecoyGate(t *testing.T, f *fixture, ms types.MsgServer, anchor string, drip uint64, answerers []string) error {
	t.Helper()
	const gold, goldSalt = "request_changes", "gold-salt"
	base := int64(1000)
	id := postGate(t, f, ms, anchor, base, gateCommit(gold, goldSalt), drip, types.MaxGateAnswers)
	for i, a := range answerers {
		_, err := ms.CommitAnswer(setBlockTime(f.ctx, base+1+int64(i)), &types.MsgCommitAnswer{
			Creator: a, GateId: id, Commit: gateCommit(gold, fmt.Sprintf("s-%d", i)),
		})
		require.NoError(t, err)
	}
	rt := base + types.GateCommitWindowSeconds + 1
	for i, a := range answerers {
		_, err := ms.RevealAnswer(setBlockTime(f.ctx, rt+int64(i)), &types.MsgRevealAnswer{
			Creator: a, GateId: id, Answer: gold, Salt: fmt.Sprintf("s-%d", i),
		})
		require.NoError(t, err)
	}
	st := base + types.GateCommitWindowSeconds + types.GateRevealWindowSeconds + 1
	_, err := ms.SettleGate(setBlockTime(f.ctx, st), &types.MsgSettleGate{
		Creator: anchor, GateId: id, GoldAnswer: gold, GoldSalt: goldSalt,
	})
	return err
}

// (a) A settled gate credits each coherent answerer by exactly the drip AND
// advances TotalMined by the same total — no divergence. This is the direct
// disproof of the whitehat "paid, +150 mined, balances 0" divergence: the
// counter and the real balances move together, so the reported zero balances
// were a query artifact, not a committed accounting split.
func TestGateMintCreditsMatchTotalMinedNoDivergence(t *testing.T) {
	f := initFixture(t)
	ms := keeper.NewMsgServerImpl(f.keeper)
	anchor := sample.AccAddress()
	setJurors(t, f, anchor)
	seedAccount(t, f, anchor, 0)

	const drip = uint64(50)
	answerers := []string{sample.AccAddress(), sample.AccAddress(), sample.AccAddress()}
	for _, a := range answerers {
		seedAccount(t, f, a, 0) // registered, zero balance — the entry ramp
	}

	require.NoError(t, settleDecoyGate(t, f, ms, anchor, drip, answerers))

	var sumBalances uint64
	for _, a := range answerers {
		require.Equal(t, drip, balanceOf(t, f, a), "each coherent answer credits exactly the drip")
		sumBalances += balanceOf(t, f, a)
	}

	e, err := f.keeper.EmissionState.Get(f.ctx)
	require.NoError(t, err)
	require.Equal(t, drip*uint64(len(answerers)), e.TotalMined, "TotalMined advanced by the exact minted total")
	require.Equal(t, sumBalances, e.TotalMined, "counter reconciles with the sum of real balance credits — no divergence")

	// Invariant holds on the healthy chain.
	_, broken := f.keeper.EmissionCapBroken(f.ctx)
	require.False(t, broken)
	require.NoError(t, f.keeper.AssertEmissionCap(f.ctx))
}

// (b) A mint that would push TotalMined past MaxSupply is rejected: the whole
// settle errors, and — because the supply check precedes any state mutation in
// mintProtocolReward — no answerer is credited and TotalMined does not advance.
func TestGateMintRejectedAtHardCapCreditsNothing(t *testing.T) {
	f := initFixture(t)
	ms := keeper.NewMsgServerImpl(f.keeper)
	anchor := sample.AccAddress()
	setJurors(t, f, anchor)
	seedAccount(t, f, anchor, 0)
	answerer := sample.AccAddress()
	seedAccount(t, f, answerer, 0)

	// Remaining scheduled supply is 40, below the 50 drip: the mint must reject.
	setEmission(t, f, capEmission(40, 0))

	err := settleDecoyGate(t, f, ms, anchor, 50, []string{answerer})
	require.ErrorContains(t, err, "mint exceeds remaining max supply")

	require.Equal(t, uint64(0), balanceOf(t, f, answerer), "a rejected mint credits nothing")
	e, err := f.keeper.EmissionState.Get(f.ctx)
	require.NoError(t, err)
	require.Equal(t, uint64(0), e.TotalMined, "a rejected mint never advances the counter")
	require.LessOrEqual(t, e.TotalMined, e.MaxSupply)
}

// (c) When remaining scheduled supply has reached 0, further emission stops
// cold: the drip is rejected and nothing is minted.
func TestEmissionStopsWhenRemainingReachesZero(t *testing.T) {
	f := initFixture(t)
	ms := keeper.NewMsgServerImpl(f.keeper)
	qs := keeper.NewQueryServerImpl(f.keeper)
	anchor := sample.AccAddress()
	setJurors(t, f, anchor)
	seedAccount(t, f, anchor, 0)
	answerer := sample.AccAddress()
	seedAccount(t, f, answerer, 0)

	// TotalMined == MaxSupply → remaining scheduled is exactly 0.
	setEmission(t, f, capEmission(50, 50))

	resp, err := qs.Emission(f.ctx, &types.QueryEmissionRequest{})
	require.NoError(t, err)
	require.Equal(t, uint64(0), resp.RemainingScheduled, "cap is exhausted")

	err = settleDecoyGate(t, f, ms, anchor, 50, []string{answerer})
	require.ErrorContains(t, err, "mint exceeds remaining max supply")
	require.Equal(t, uint64(0), balanceOf(t, f, answerer))

	e, err := f.keeper.EmissionState.Get(f.ctx)
	require.NoError(t, err)
	require.Equal(t, uint64(50), e.TotalMined, "the counter never moved past the cap")
	require.LessOrEqual(t, e.TotalMined, e.MaxSupply)
}

// (d) The block invariant returns not-broken on a healthy chain and broken when
// TotalMined is artificially forced over MaxSupply — the backstop that halts a
// chain rather than tolerating an inflated state.
func TestEmissionCapInvariantHealthyAndBroken(t *testing.T) {
	f := initFixture(t)
	sdkCtx := sdk.UnwrapSDKContext(f.ctx)

	// Healthy: default emission state (TotalMined 0, MaxSupply 21M).
	msg, broken := f.keeper.EmissionCapBroken(f.ctx)
	require.False(t, broken, msg)
	require.NoError(t, f.keeper.AssertEmissionCap(f.ctx))
	_, invBroken := keeper.EmissionCapInvariant(f.keeper)(sdkCtx)
	require.False(t, invBroken)

	// Broken: force the counter one unit over the cap.
	setEmission(t, f, capEmission(100, 101))

	msg, broken = f.keeper.EmissionCapBroken(f.ctx)
	require.True(t, broken, "TotalMined over MaxSupply must break the invariant")
	require.Contains(t, msg, "exceeds max_supply")
	require.Error(t, f.keeper.AssertEmissionCap(f.ctx))
	invMsg, invBroken := keeper.EmissionCapInvariant(f.keeper)(sdkCtx)
	require.True(t, invBroken, invMsg)
}
