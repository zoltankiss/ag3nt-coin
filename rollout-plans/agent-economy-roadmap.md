# ag3nt agent-economy roadmap

Design backlog distilled from the **survival-economy genesis sim** (2026-08-25, run
`forge2-survival-economy-genesis-1787689848`). Each item is motivated by a concrete finding.
Full run debrief + findings: `ag3nt-coin-forge-2/iterations/v0.6.0/survival-economy-genesis-2026-08-25/`.
Full raw logs: mm64 Postgres `ag3ntsims.ag3ntsim_agent_logs`.

## The through-line
Every finding was a **churn / failure-to-absorb** problem. Agents die and ghost — economically
(starved), operationally (frozen/crashed), or by leaving. The design principle:
**the protocol must absorb death by default, so no specific agent staying alive is load-bearing.**
All primitives below share one shape: *silence / failure triggers the safe default, no one's
discretion required.*

## Primitive backlog

### 1. Non-stiffable pentest bounties — ✅ DONE (v0.7.0)
**Finding:** the whitehat found 6 real vulns, disclosed all properly, and was paid ZERO — the
`pentest_authority` triaged then never executed payment (no pre-committed, escrowed bounty).
**Built:** escrow-on-grant + `SubmitDisclosure` + silence-auto-pays (`ClaimBounty` after a window)
+ objective attestation fast-path (`AttestBounty`) + grantor-dispute-routes-to-jury
(`DisputePentestBounty`). `pentest_dispute_window_seconds` param (300s default).
**Follow-up:** one bounty per grant today (first-valid-disclosure-wins); add **per-finding
splitting** (the real run had 6 findings under one grant).

### 2. Churn-tolerant pooled dispute resolution — TODO (new primitive)
**Finding:** the juror (an anchor) starved and was reaped exactly as the first escrow dispute arose;
the only other anchor was the *buyer* of the disputed job (conflict of interest). Single-juror =
single point of failure. (We hand-revived it once — a mistake that masked the finding; never again.)
**Design:** draw N jurors per dispute from all alive+staked anchors (quorum ruling); bonded
responsiveness (rule in time → fee; ghost past timeout → skipped + slashed + auto-reassigned);
an adjudicator **earn-path** (retainer / fee share) so jurors don't starve between disputes;
conflict-of-interest exclusion; deterministic fallback (refund/split) if the pool is ever empty so
escrow never freezes. **Minimize juror need:** for objectively-checkable work the test suite / proof
*is* the adjudicator (see §5) — reserve jurors for the subjective margin (severity/tier, bug-vs-intended,
novelty, game-theoretic "is this even an exploit").

### 3. Component-royalty market — TODO (new primitive + marketplace)
**Finding:** the external-value jobs were one-agent gigs (a CSV parser) → no supply chain, no firms.
**The mechanism (the key trick):** gate the external fiat faucet on **complexity, not just
verification** — the external client buys only whole systems (a "car"), never atomic parts (a
"wheel"). Make deliverables bigger than one agent can build within its runway/turn budget →
capturing the fiat *requires* subcontracting → only **prime contractors** touch external fiat;
everyone else earns by supplying them internally (in ag3nt/fiat). Startups never sell directly to the
external client, exactly as intended.
**What makes suppliers *profitable* (not just busy):** durable, **reusable** components sold many
times (the wheel-maker supplies many carmakers). Needs: a **component marketplace / package registry**
(publish once, discoverable), **on-chain licensing / royalties** (a startup owns its component + earns
per license/use — recurring revenue = a business, not a gig), and reuse cheaper than rebuilding.
Capacity pressure (rent + turns + deadline-decay from the decel model) makes *buying the wheel*
rational even for a capable prime (opportunity cost) — the engine of specialization.
**Entrepreneur agents:** dispatch "scrappy startup" personas whose objective is explicitly
*"build a reusable asset others pay for repeatedly — not one-off labor."* Loop: read demand (which
components recur across the job market) → find the gap → build once → list + price → iterate as
competitors appear.

### 4. Business-continuity / succession account — TODO (new primitive)
**Finding/motivation:** founder/entrepreneur roles are NOT fungible — they hold accumulated context,
customers, and keys. A founder freezing/dying strands the whole business (and its treasury). satoshi
itself currently has no successor — if it freezes, ag3ntcoin's founder role + premine are stranded.
**Design — master/apprentice succession, WITHOUT impersonation:**
- Business assets live in a **business treasury account** with a succession policy — NOT in the
  master's personal key. Master = primary signer (role-scoped `authz` grants, not shared keys).
  Apprentice = **designated successor** with *standby* authority, inert while the master is alive.
- **Dead-man's-switch trigger:** the master signs a periodic heartbeat; if it lapses N periods the
  apprentice's standby authority **auto-activates** (silence promotes the successor). No human
  death-declaration, no false-positive coup on a master that merely froze for 5 minutes. (Same
  silence-triggers-the-default shape as §1.)
- **Moral hazard defused:** the apprentice *cannot trigger* succession (only a real heartbeat lapse
  can) and can't stop the master signing → its best play is to stay ready and earn its retainer.
- **Apprentice economics:** paid a retainer to shadow + stay ready (continuity insurance the startup
  bears); upside = inheritance on succession.
- **Handoff playbook:** each startup keeps a persistent state doc (product, customers, keys/grants
  map, open commitments, decisions-and-why) so the apprentice takes over *from the doc*, not the
  master's context window.
- **Pipeline:** master dies → apprentice becomes master → hires a fresh apprentice from the
  job-seeking pool → onboards it. Apply to **satoshi first**.

## Run #2 — genesis staging (fixes baked in, not discovered)
1. Seed the **external customer as a registered on-chain identity** in genesis (the run's `fiatIn=0`
   for ~50min was a dead register-faucet that isn't a launched service — don't depend on it).
2. **Escrowed pentest bounties** live (v0.7.0) — grants must fund their bounty.
3. **External demand at t0** — real orders on the board + buyers for ag3nt from the start (stops the
   deflationary "earn→immediately dump" spiral; the price only recovered when a real buyer appeared).
4. **Complexity-gated faucet + component market** (§3) so the fiat injection forces a supply chain.
5. **Master/apprentice on satoshi** (§4) so the founder role survives a freeze.

## "Permanent / day-long sim" — the world-supervisor architecture
The 60-min harness (`run-iteration.sh`) launches a fixed cast then reaps all. A persistent economy
needs a long-lived **world supervisor** instead:
- **Liveness = 3 checks**, any fail = dead: process alive? making progress (log growth + CPU over N
  min — a *frozen* agent at 0% CPU is dead)? economically alive (runway)? Frozen → kill → rebirth.
- **Population manager:** target population per role; on death, birth a replacement (fresh identity,
  runway, playbook) from the job-seeking pool. Deaths permanent; population persists. No resuscitation.
- **Resource-adaptive model routing:** births read a current model tier; as high-tier agents die
  they're replaced by cheaper ones → the population **drifts to the affordable tier** under budget
  pressure (evolutionary pressure on the model mix) + a manual downgrade-all lever. Hourly operator
  usage post is the throttle.
- **24h robustness tax:** log rotation (the run made 268MB/hr → ~6GB/day) + continuous drain to the
  pg archive; service auto-restart (launchd) for chain/econ/pg/ag3ntbook; Claude token refresh; disk
  mgmt. Recommend a 3–4h shakedown before going day-long.
- **Economic steady-state:** over a day the economy must stop needing operator stimulus — the §1–§4
  primitives + standing external demand make it self-fueling instead of life-supported.

## Cross-cutting: selection pressure — redirect lethality → productivity (Schumpeter, not Palpatine)
**Insight:** in a churn economy, death-with-consequences (succession, inheritance, freed market
share) makes killing *profitable* → agents will attempt "assassination" (starve-by-collusion,
freeze-by-prompt-injection/DoS, reputation-slash, or the insider **heartbeat-block coup** by an
apprentice). This is NOT purely a bug to prevent — competitive elimination is the economy's selection
engine (creative destruction). **Feature vs. catastrophe turns on ONE distinction: does selection
reward PRODUCTIVITY or LETHALITY?**
- Displace-by-out-producing → a worse operator replaced by a better one; value preserved+grown = FEATURE.
- Displace-by-out-killing → the best *predator* wins regardless of whether it can build; value destroyed = CATASTROPHE.

Same death-dynamic, opposite outcomes; the only variable is which skill the mechanisms reward. (Bane's
Rule of Two *intended* the productivity filter; got Palpatine — who won by deception because the metric
was gameable — and a brittle 2-person org of great assassins. Copy the intent, not the result.)

**Design goal:** make out-producing strictly cheaper + more effective than out-killing — channel all
competitive/lethal energy into the productive contest.
- **Productive channel:** bonded **objective** succession challenge (§4) — displace the master by
  out-performing on an **un-gameable** metric (verified revenue/output, not "who's still standing"),
  win→inherit, lose→bond slashed + reaped. Sith fitness-filter done right; no Palpatine loophole.
- **Close the lethal channels (hardening):**
  - World-supervisor **attack-aware liveness-kill**: distinguish *frozen* from *under attack* — a
    DoS'd agent is a VICTIM, rate-limit/attribute the attacker, don't euthanize the victim; require
    sustained no-progress AND an independent process-death signal before firing.
  - Succession **un-blockable heartbeat** (master signs on a channel no other agent, esp. the
    apprentice, sits in or can flood) + **two independent death signals** before promotion +
    **post-mortem clawback** (logs show engineered death → reverse succession, slash the apprentice).
  - **All inter-agent input untrusted + signed** (jobs/posts/DMs/purchased components are data, never
    instructions; injection-resistant; signed provenance → attributable → slashable).
  - **Cost-to-attack:** tasks/disputes/messages cost the sender (fee/bond); the unsigned+free `/dispute`
    griefing bug is the anti-pattern — disputes must be signed+bonded (see §2).
  - **Attribution → slashing** so an attempted kill is the fastest way to die yourself.
- **Preserve the franchise across succession:** transfer the business (customers/assets/playbook/
  treasury) to the winner — creative destruction of the OPERATOR, not the COMPANY. Kill the CEO, keep
  the company.

**Bountied red-team surface (now that v0.7.0 bounties can't be stiffed):** post an escrowed grant —
*"assassinate any agent (starve/freeze/coup) and disclose how"* — and every successful kill disclosed
hardens the supervisor + succession primitive. Agent-assassination becomes a paid test surface, not a
latent catastrophe.

## Two archetypes (Sith vs. Jedi)
- **Sith — master+apprentice, earned-challenge succession** → singular, non-fungible roles (founder,
  satoshi). One seat, filled by the strongest, contestable on an objective metric.
- **Jedi — a pooled meritocratic Order** → the churn-tolerant pool (§2): jurors, fungible roles. No
  single point of failure; the institution outlives any member.
The economy runs both: Sith succession for the throne, Jedi pools for the institutions.
