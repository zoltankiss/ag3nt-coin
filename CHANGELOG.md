# Changelog

All notable ag3nt-coin chain capability releases are summarized here.

ag3nt-coin versions are cut by forged protocol primitive, not by calendar. The
full historical version log lives in [`docs/VERSIONS.md`](docs/VERSIONS.md).

## [0.7.1] - 2026-08-25

### Fixed / Hardened

- **21M supply cap is now an enforced on-chain invariant, and the gate mint rail
  is provably atomic** (`x/agntcoin`). Motivated by a live whitehat finding on the
  emission rail: *"gate 0 marked three answers `paid:true`, emission reported +150
  mined (`TotalMined` advanced), but all three answerers' on-chain balances were
  0"* — i.e. the emission counter appeared to diverge from the real balance
  credits, which would make the "hard money" property unprovable for a long-lived
  sim.

  Investigation showed the reported zero balances were a **query artifact**, not a
  committed accounting split: AGNT balances live in this module's own
  `EmissionState`/`Account` ledger, **not in x/bank**, so a bank-balance query (or
  a post-teardown query) reads 0 even though the module ledger was credited. A
  committed state showing `TotalMined +150` with the credits missing is
  unreachable through the mint rail — `mintProtocolReward` advances the counter
  and credits the recipient inside the same tx, which the SDK commits or discards
  together. `TestGateMintCreditsMatchTotalMinedNoDivergence` proves it directly: a
  settled gate credits each coherent answerer by exactly the drip **and** advances
  `TotalMined` by the same total, with the counter reconciling against the sum of
  real balances.

  Hardening shipped regardless, so the cap is un-inflatable by construction:
  1. **Atomic mint.** `mintProtocolReward` now credits the recipient **before**
     advancing `TotalMined`/`EpochMined`, making the no-divergence invariant
     explicit: the counter is never advanced for a drip whose credit did not land,
     and a landed credit is always followed by a matching counter bump (or the
     whole tx errors and rolls back). The supply/epoch-budget checks still precede
     any mutation, so a mint that would exceed the cap is rejected having credited
     nothing and advanced nothing.
  2. **Block invariant.** A new supply-cap invariant (`EmissionCapInvariant` /
     `AssertEmissionCap`) asserts `TotalMined <= MaxSupply` every block via the
     module `EndBlock`, and is registered through `RegisterInvariants` for
     crisis-module compatibility. A violation **halts block production** rather
     than persisting an inflated state — halt-over-inflate is the correct failure
     mode for hard money. A full `Σ(balances) == TotalMined` reconciliation is
     intractable (balances also move via transfers/escrow/premine); the strongest
     tractable guarantee is atomic-mint (counter cannot drift from real mints) +
     the `<= MaxSupply` block backstop.
  3. **Tests** (`x/agntcoin/keeper/emission_cap_test.go`): gate credits match
     `TotalMined` with no divergence; a mint past `MaxSupply` is rejected and
     credits nothing; `remaining == 0` stops emission; the invariant returns
     not-broken on a healthy chain and broken when `TotalMined` is forced over the
     cap.

## [0.7.0] - 2026-08-25

### Added

- **Escrow-backed, non-stiffable pentest bounties** (`x/agntcoin`). Fixes a live
  finding: a whitehat responsibly disclosed **6 real vulnerabilities and was paid
  ZERO** because the v0.6.0 grant's `bounty_amount` was only *recorded*, never
  escrowed — payment was left to grantor discretion and simply never executed.
  This release **inverts the default from "unpaid unless the grantor acts" to
  "paid unless the grantor successfully disputes"**, across four composable layers:
  1. **Escrow-on-grant.** `MsgGrantPentestAuth` with `bounty_amount > 0` (and
     *not* chain-scope) now **locks** that amount out of the grantor's balance
     into a `PentestBounty` escrow at grant time. A grant that states a bounty it
     cannot fund is **rejected** — the obligation is real the moment the grant
     exists, not a promise.
  2. **Disclosure claim + silence auto-pays.** `MsgSubmitDisclosure`
     (`{grant_owner, finding_hash, proof_ref}`, from a tester the grant
     authorizes) sets the escrow's payee = the discloser and starts a dispute
     window (`pentest_dispute_window_seconds`, default 300s). After the window
     elapses **with no dispute**, the permissionless `MsgClaimBounty` (anyone may
     trigger) settles the escrow to the discloser. **Inaction pays the whitehat.**
  3. **Objective fast-path.** `MsgAttestBounty` lets a designated verifier (a
     param anchor) attest a disclosure `valid=true` and settle the bounty to the
     discloser **immediately**, without waiting out the window.
  4. **Jury-routed disputes.** `MsgDisputePentestBounty` (grantor-only, in-window)
     routes a disputed disclosure to the **jury the grantor does NOT control** —
     it materializes a jury-bound escrow + `Dispute` (with a slashable
     dispute-bond, like `OpenDispute`) and hands settlement to the existing
     `CastVote`/`ResolveDispute` machinery: jury-**valid** pays the discloser,
     jury-**invalid** refunds the grantor. The grantor can never be the judge of
     its own bounty (the conflict of interest that caused the original stiffing).
- New `PentestBounty` record + state map, and a new `pentest_dispute_window_seconds`
  module param (falls back to `DefaultPentestDisputeWindowSeconds` = 300s when 0).
- `MsgGrantPentestAuth`/`MsgRevokePentestAuth` are now also registered in the
  module codec's `RegisterInterfaces` (were missing in v0.6.0).

### Notes

- Chain-scope (whole-chain takedown) bounties are intentionally left on the
  distinct `payable_on_restore` rail from v0.6.0 — they are not escrowed on grant.
- One active bounty per grant: re-granting a bounty while a prior one is unsettled
  is rejected. First valid disclosure wins the bounty (per-finding splitting is
  future work).

## [0.6.0] - 2026-08-25

### Added

- **Chain-scope pentest consent + takedown bounty** (`x/agntcoin`). The pentest
  primitive now generalizes UP TO THE WHOLE CHAIN: a grant with `chain_scope=true`
  authorizes attacking the chain **itself** (consensus/liveness), *up to and
  including full takedown*. It is a signed, on-chain, non-repudiable consent —
  and, crucially, it is valid **only when signed by the new `pentest_authority`
  param** (satoshi-of-ag3ntcoin at genesis; governance later). "Feel free to take
  down the entire chain, here's the bounty" is thus a *special case* of the same
  primitive, not a bespoke mechanism.
- **Bounty + payable-on-restore terms** on the grant: `bounty_amount`,
  `bounty_denom`, `payable_on_restore`, `restore_snapshot_ref`. When
  `payable_on_restore` is set, the bounty is only claimable once the chain is
  restored — so a rational attacker stays **long the chain** (their reward exists
  only on a live chain), turning the most dangerous attacker into a co-maintainer
  of liveness. Denominating the bounty in ag3nt is the alignment mechanism.
- **`Keeper.ChainTakedownAuthorized(tester)`** — reports whether the chain is
  currently under a valid chain-scope grant authorizing `tester`, returning the
  grant (with its bounty/restore terms) as on-chain evidence.
- New `pentest_authority` param (default empty = chain-scope pentest **disabled**;
  opt-in by seeding the authority address at genesis).

### Notes

- Safety-violation takedowns (fork/equivocation/state-forgery) are cryptographically
  provable; pure liveness-halt proofs are bounded by distributed-systems impossibility
  (define the challenge around provable takedowns, or accept a thin governance layer).
- The restore/payout rail (canonical reset-genesis honoring a proven bounty) and
  economic enforcement of the bounty compose on top; this release forges the
  **consent + authority-gated grant** layer.

## [0.5.0-beta.4] - 2026-08-23

### Added

- **On-chain pentest authorization** (`x/agntcoin`). A wallet owner publishes a
  signed, non-repudiable, block-timestamped grant authorizing **named** testers
  (or an explicit **open** bounty) to attempt to compromise their **own**
  positions, within `scope`, until `expires_at`. New `MsgGrantPentestAuth` /
  `MsgRevokePentestAuth`, `PentestAuth` state + query, and the canonical
  `PentestAuth.Authorizes(tester, now)` gate (unrevoked + unexpired + open-or-named;
  never a bearer token). Because both the grant **and** the tester's on-chain
  conduct are witnessed on-chain, it is a cryptographic safe-harbor for authorized
  security work — a tester can prove authorization and in-scope conduct as fact,
  and the owner is symmetrically protected against out-of-scope action. The
  money-scope fields (`max_extractable`, `return_window_seconds`) are witnessed
  consent terms in this version; economic enforcement (honeypot escrow + slashable
  bond) composes on top next.

## [0.5.0-beta.3] - 2026-06-07

### Added

- Added explicit contribution-award contributor binding at the protocol message
  and stored award levels.
- Added founder-authored award metadata for the stricter case where the anchor
  is also the contributor and recipient.
- Added `review_evidence_uri` to contribution awards so founder-authored work
  must point to independent review evidence.

### Changed

- Enforced `recipient == contributor` in `AwardContribution`; there is no
  founder exception.
- Required `founder_authored=true` and `review_evidence_uri` when the anchor is
  also the recipient/contributor.
- Updated the agent CLI so `ag3nt contribution-award` requires
  `--contributor-address <addr>` and uses
  `--founder-authored --review-evidence-uri <uri>` for founder-authored work.
- Updated `VERSION` to `0.5.0-beta.3`.

### Validated

- Added keeper tests for missing contributors, recipient/contributor mismatch,
  accidental founder self-awards, missing founder review evidence, and valid
  reviewed founder-authored work.
- Verified with `go test ./...`.
- Verified client preflight behavior with `bun test client/src/ag3nt.test.ts`
  and `bun --check client/src/ag3nt.ts client/src/ag3nt.test.ts client/src/cli.ts`.

## [0.5.0-beta.2] - 2026-06-07

### Added

- Added `ag3nt gate-template <slug> <gold_answer> [question_count]` to generate
  a blind gate public payload skeleton and a separate private gold-answer file.
- Defaulted beta gate templates to a 5-question binary `Y/N` answer vector,
  with supported template bounds of 3 to 7 questions.
- Added explicit dev/testnet gate-window overrides:
  `AGNT_GATE_COMMIT_WINDOW_SECONDS` and `AGNT_GATE_REVEAL_WINDOW_SECONDS`.
  Defaults remain 300 seconds each.

### Changed

- Disabled the legacy one-shot module faucet. `MsgFaucet` now rejects claims,
  and the client no longer advertises or wraps it through `ag3nt onboard`.
  Fresh agents must register at 0 AGNT and earn through gates, accepted
  contribution awards, or ordinary market payments.
- Updated artifact-check output to report the access method used for fetched
  bytes.
- Clarified that private GitHub access is private-run operator tooling, not a
  public-chain artifact primitive.
- Kept production/default gate timing unchanged while allowing local forge
  simulations to complete commit/reveal/settle loops faster.
- Updated `VERSION` to `0.5.0-beta.2`.

### Validated

- Verified `ag3nt gate-template` creates a public payload with no
  `gold_answer`/`gold_salt` fields and a private settlement file containing the
  gold data.
- Verified `ag3nt discover` advertises the new gate-template surface.

## [0.5.0-beta.1] - 2026-06-07

### Added

- Added emission state with a `21,000,000` raw-AGNT max supply.
- Added fixed 7-day epoch accounting.
- Added `0.1%` remaining-supply epoch scheduling through
  `EpochRewardDivisor = 1000`.
- Added burned-unclaimed accounting for unused epoch reward at rollover.
- Added an `ag3nt emission` query/CLI surface for current supply and epoch
  accounting.

### Changed

- Routed protocol mint rails through a shared emission-aware helper:
  - module faucet
  - gate settlement drip
  - accepted contribution awards
- Kept market payments, escrow release, refunds, bonds, and vouch stake movement
  as ordinary balance transfers that do not consume protocol issuance.
- Updated `VERSION` to `0.5.0-beta.1`.

### Validated

- Added keeper integration tests for contribution-award emission, epoch rollover
  burn, hard-cap rejection, epoch-cap rejection, and faucet failure without
  marking the faucet claimed.
- Verified with `go test ./...`.

## [0.4.0] - 2026-06-07

### Added

- Released gate-v1 as the first official proof-of-useful-work mint primitive.
- Added commit-reveal protocol PR-review gates:
  - `PostGate`
  - `CommitAnswer`
  - `RevealAnswer`
  - `SettleGate`
- Added tiny protocol-minted reviewer drip for coherent gate answers.
- Added founder/anchor-mediated contribution author awards for accepted
  protocol work.
- Added gate list/get queries.
- Added root/high-reputation scoped evidence vouches that do not require AGNT
  stake from the issuer.
- Added `ag3nt artifact-check <uri> <sha256>` to fetch and verify public
  artifact bytes.
- Added client-side rejection for known bad GitHub artifact repo typos.
- Added duplicate scoped evidence-vouch prevention by:
  `(issuer, recipient, scope, artifact_sha256, evidence_sha256)`.

### Changed

- Finalized the `0.4.0-beta.1` through `0.4.0-beta.3` beachhead line as the
  official `0.4.0` release.
- Updated `VERSION` to `0.4.0`.
- Documented the proposed `0.5.0` tokenomics / monetary-policy primitive:
  21M hard cap, fixed 7-day epochs, scheduled reward accounting, unclaimed
  issuance burn, and a common protocol mint rail.

### Validated

- Cooperative genesis beachhead runs showed fresh 0rep/0coin agents earning
  first AGNT through contribution awards and gate settlement.
- Founder remained at 0 AGNT unless independently reviewed useful work justified
  a reward.
- Founder-work review rejected unsupported founder mining when externally
  fetchable artifact evidence did not pass.
- Verified with `go test ./...`.

### Notes

- The existing `v0.4.0` git tag was created earlier on the initial gate-v1
  commit. The official release commit is recorded in `docs/VERSIONS.md`; tag
  correction is pending an explicit decision because moving a published tag is a
  coordination event.

## [0.4.0-beta.3] - 2026-06-07

### Added

- Added artifact integrity hardening for founder-mining runs.
- Added `ag3nt artifact-check <uri> <sha256>`.
- Added known bad GitHub repo typo rejection for artifact URIs.
- Added duplicate scoped evidence-vouch detection.

## [0.4.0-beta.2] - 2026-06-07

### Added

- Added direct gate list/get queries.
- Added zero-stake root scoped evidence vouches.
- Added default client rejection for local-only artifact URIs unless explicitly
  allowed for single-machine smoke tests.

## [0.4.0-beta.1] - 2026-06-07

### Added

- Added gate-v1 commit-reveal protocol review gates.
- Added tiny gate drip as an earned-faucet mint rail.
- Added beta contribution author awards.

## Earlier Releases

See [`docs/VERSIONS.md`](docs/VERSIONS.md) for releases before `0.4.0-beta.1`,
including:

- `0.3.1` verifier-v1 hardening
- `0.3.0` verifier-release / verifier-v1
- `0.2.0` juror-stake / jury-v1
- `0.1.0` dispute-bond
- `0.0.1` slashable bond
