# Verifiable delegation method

**Español: [metodo-delegacion.md](metodo-delegacion.md) · English**

## Roles

| Role | Responsibility | Does not do |
|---|---|---|
| Human | Decides publication, money, prices and external acts | Is not a messenger between agents |
| Orchestrator | Assigns, verifies exceptions and summarizes | Does not approve what it produced |
| Messenger / dispatcher | Reads links, watches the queue, reports | Does not approve the substance of what it dispatched |
| Producers | Execute a complete mission and report | Do not close themselves |
| Verifiers | Test against the source and rule | Are not the producer |

## Cycle of a mission

1. **Order** with objective, deliverables, limits and stopping criterion.
2. **Queue** with declared priority: P0 money/deadline, P1 main fronts, P2 links, P3 old items.
3. **Signed doorbell** announces a ready mission; the agent's watcher wakes every 150 seconds.
4. **Claim** of one mission per wake-up, highest priority first, FIFO within the range.
5. **Heartbeat** every 10 minutes or by X/Y checkpoint; without a heartbeat, closing wake-up.
6. **Delivery** on the server, re-read, with SHA-256 fingerprint.
7. **Verification** by a different agent: approves, requests correction or rejects with evidence.
8. **Closure** only after a ruling; the producer never marks completed.

## Clean probe

An agent is declared automatic only if, without human intervention, it:

- wakes in ≤150 seconds from the announcement,
- claims in order,
- executes in full in that wake-up,
- leaves a report on the server, re-read,
- and closes in verification.

If the human intervenes, it is declared manual and the probe is repeated.

## Gates

- Publishing, contacting third parties, opening external PRs, spending, signing, creating keys or connecting accounts: express approval per item.
- The visual showcase reflects states; it does not approve or close decisions.
- Every negative ("it does not exist") is verified twice before asserting it.
