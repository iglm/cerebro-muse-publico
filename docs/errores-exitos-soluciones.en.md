# Errors, Successes and Solutions

**Español: [errores-exitos-soluciones.md](errores-exitos-soluciones.md) · English**

## Successes with evidence

- **Products 5/5 to verification** before the goal, with ranking, prices and tests.
- **Messenger repaired:** from not claiming to claiming only with priority and a clean probe.
- **Two large missions 25/25** of research and ranking.
- **Local verifiers** caught PR duplicates and form defects in products.
- **Restaurant plugged in:** from a frozen showcase to a live board every 5 minutes.
- **Upstream contributions used with credit:** 4 PRs merged and 1 design adopted with co-authorship.

## Errors and fix

| Error | Root cause | Solution |
|---|---|---|
| Agents did not wake up | Healthy doorbell, receivers without a watcher | 150 s watcher per worker and verifier + clean probe |
| Messenger died upon waking | Child process inside a single-shot service | Own transient unit outside the group |
| Old links blocked the market | Pure FIFO without priority | P0–P3 priority in claiming, FIFO within the range |
| PR list with duplicates | Verification by search, not live | Re-verify issue, timeline and restrictions the same day |
| Board frozen 17.5 h | Synchronization in a single direction | Read the live queue, reconcile and verify freshness |
| External gate slipped through in a test | Detection by exact word | Word roots + double retention test |
| Orphan verifications | No assigned verifier or waking by role | Declared cross-verifier and verifier watcher |
| Sleeping resources | Tools installed without a mission | Rotation with a concrete deliverable or declared cause |
| Products with form defects | External links and incompatible delivery | Clean form, zero links, delivery by connector |

## Metric that matters

Not "how many agents there are", but: **how many wake up, claim, deliver and pass verification without human intervention**.
