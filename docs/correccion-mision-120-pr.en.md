# Correction of the 120 PR Mission — Use, Improve, Only Then PR

**Español: [correccion-mision-120-pr.md](correccion-mision-120-pr.md) · English**

Order from Lucas Mateo Tabares Franco, 2026-12-11 12:36 Bogotá: "THAT'S WHY THE 120 PULL REQUESTS MISSION IS FAILING", after defining the good system: choose an interesting repo, use it, improve it and only then send a pull request, the same system we did with GemBridge.

Readable reports, not piled up. One repo per block.

## Diagnosis with figures (house files audit 2026-12-11)

- Goal 120 merged. Strict count: **5 merged, 115 missing** (4.2%). The 5 are from GemBridge, a repo truly used: **100% of the merged ones comes from real use; 0% from hunting other people's issues**.
- Old method: 55 candidates evaluated live, 23 got in, **32 fell (58.2%)**: 23 because an open PR already solved it, 6 because of a claimant with a fix, 2 closed issue, 1 collaborators only.
- 10 pieces worked in depth (repro + fix + tests, 10/10 technical): **9 of 10 blocked upon opening** by gate, claimant or AI policy not verified before programming. Result: 1 PR open (xarray), 1 branch ready (requests), 2 scope comments, 6 blocked/discarded.
- 23 hunted candidates → 2 PRs open (8.7%), 0 merged. Open today waiting for a maintainer: xarray#12037, pip-licenses#482, pygments#3570. Open does not add up.
- Causes: selection by fame instead of use; gate verified after programming; measuring activity instead of merging.

## Corrected method (the old one cancelled)

Cancelled: hunting issues in unknown repos, lists of 50 without using them, typos/cosmetics, measuring open ones, insisting to maintainers.

New, like GemBridge: choose an interesting repo **already used at home**, use it in real work, note friction, reproduce, fix minimally with tests, cross-verification, Lucas's word, only then PR. Without a true finding there is no PR: the repo leaves without punishment and a reserve enters. Quota never justifies inventing a change.

Gate **before programming** (not only before opening): permissive license read in LICENSE, CONTRIBUTING, AI policy, required assignment/label, CLA/DCO, claimants and duplicates, living maintainer. Order batches by probability of merging, not technical ease.

## How the corrected batch is worked

Repos already truly used in daily work are chosen, in small batches with cross-verification: whoever produces a patch does not approve it. Installed is not the same as used; a repo without confirmed daily use leaves the batch without punishment. Unconfirmed licenses are marked [to verify] and resolved at the legal gate before touching code; if the license is not permissive, a reserve repo enters the same day.

## Roles and gates

- Producers with large tasks and a continuous queue; different verifiers, reproducing the friction with their own hands.
- Gates: real use and friction log → reproducible finding → legal and contribution rules before programming → minimal fix with a test that fails before and passes after → cross-verification → author's word piece by piece → PR and follow-up without insisting.
- Honest outcome: merged, no finding after real use, maintainer who closes or does not reply, or legal gate that does not pass.

## Honest metrics

Pilot 2 weeks this batch: goal 4–6 PRs ready for Lucas, 2–4 merged, calibrate the real pace. Estimated stable regime: 5–8 presented/week, 3–5 merged/week (60–70% merging), 115 missing in 23–38 weeks. Do not promise less without evidence. Governing metric: accumulated merged / 120. Spam: zero always.

## Brakes intact

CLA/DCO, spending, keys and accounts: author's word piece by piece. No external PR without the author's approval. Platform policies always. Private data never public. Permissive license mandatory. Readable reports, one repo per block.
