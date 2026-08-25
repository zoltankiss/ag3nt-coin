package keeper

import (
	"context"
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/zoltankiss/agntcoin/x/agntcoin/types"
)

// Supply-cap invariant (v0.7.1).
//
// The 21M hard cap is only "hard money" if it is enforced as an on-chain
// invariant, not merely by the per-mint reject inside mintProtocolReward. This
// module tracks emission with a single counter (EmissionState.TotalMined) that
// mintProtocolReward advances atomically with the recipient credit. Because AGNT
// balances ALSO move via transfers, escrow payouts and the genesis premine, a
// full Σ(balances) == TotalMined reconciliation is intractable at the block
// level. The strongest tractable guarantee is therefore a two-part construction:
//
//	(1) mintProtocolReward is atomic — the counter advances iff the credit
//	    landed (see emission.go), so TotalMined cannot drift from the real
//	    protocol-minted supply by construction; and
//	(2) TotalMined <= MaxSupply holds every block (this invariant), asserted in
//	    EndBlock so no block can ever be produced with the counter over the cap.
//
// Enforced together, the cap is un-inflatable: emission can only ever advance
// through the atomic rail, and that rail rejects any mint that would push the
// counter past MaxSupply, while the block invariant is the backstop that halts
// the chain rather than tolerating an over-cap state should any future rail
// ever regress.

// EmissionCapBroken reports whether the supply-cap invariant is currently
// violated, together with a human-readable message. The invariant is broken iff
// TotalMined has somehow exceeded MaxSupply.
func (k Keeper) EmissionCapBroken(ctx context.Context) (string, bool) {
	e, err := k.peekEmissionState(ctx)
	if err != nil {
		return fmt.Sprintf("failed to read emission state: %v", err), true
	}
	if e.TotalMined > e.MaxSupply {
		return fmt.Sprintf("total_mined %d exceeds max_supply %d", e.TotalMined, e.MaxSupply), true
	}
	return fmt.Sprintf("total_mined %d within max_supply %d", e.TotalMined, e.MaxSupply), false
}

// EmissionCapInvariant is a crisis-module-compatible invariant. It is registered
// via AppModule.RegisterInvariants, so a wired crisis module halts the chain on
// violation; the identical check also runs unconditionally in EndBlock, so the
// guarantee holds even on a chain that does not wire crisis.
func EmissionCapInvariant(k Keeper) sdk.Invariant {
	return func(ctx sdk.Context) (string, bool) {
		msg, broken := k.EmissionCapBroken(ctx)
		return sdk.FormatInvariant(types.ModuleName, "total-mined-under-cap", msg), broken
	}
}

// AssertEmissionCap enforces the supply cap. A broken invariant returns an
// error; returned from EndBlock that halts block production rather than letting
// the chain persist a state that has minted past 21M. Halt-over-inflate is the
// correct failure mode for hard money.
func (k Keeper) AssertEmissionCap(ctx context.Context) error {
	if msg, broken := k.EmissionCapBroken(ctx); broken {
		return fmt.Errorf("agntcoin supply-cap invariant broken: %s", msg)
	}
	return nil
}
