# GemBridge Stabilization — Honest Design (2026-12-12)

**Español: [estabilizacion-gembridge-diseno-honesto.md](estabilizacion-gembridge-diseno-honesto.md) · English**

Order from Lucas 2026-12-12 15:50 Bogotá. Base diagnosis: GemBridge is a success as a book, queue, verification and `casa` branch at v0.11.2; it fails at autonomous waking of Muse 6-10, hung verifications, avalanche of fronts, alert noise and verification cost. Exclusions in force: do not delete repos, do not publish, do not redeploy production/#29, do not create new repos, do not touch reserved legal/personal topics. Queue first: mission registered with an ID in `cola.json` and verified by re-reading before executing (this one: M-30; prior blocked mission is respected).

## 1. Waking: honest design
- Autonomous waking of workers is NOT guaranteed and autonomy is not faked where it does not exist.
- GemBridge = work book, queue, claiming, heartbeat/lease and verification. It is not a reliable alarm.
- Explicit flow: mission on the list → single actionable notice to Lucas with an ignition prompt ready to paste (his order, self-sufficient, without questions in the worker's chat) → Lucas pastes or authorizes reassignment → worker claims in GemBridge and renews heartbeat → if it does not claim within the daytime threshold (180 min), it is marked without real activity, without repeating the notice for 4 h if it does not worsen.
- Nobody declares an "autonomous team" without evidence of repeatable spontaneous claiming.

## 2. Hung verifications
- The producer never approves itself; a different verifier always.
- Verification assigned to an inactive worker (>180 daytime min without GemBridge activity): it is explicitly marked `verification pending — verifier not awakened`, with mission, assignee, last activity and time. An incomplete cycle is NOT taken as closed.
- Reassignment only to an active verifier different from the producer, recorded in the GemBridge queue with reason and time; the original assignment remains in the history, it is not deleted.
- If there is no active verifier, it remains explicitly pending and work continues with another verifiable plate; nobody idle, nobody approves their own work.

## 3. Avalanche and detour containment
- Queue first, execution after: ID in `cola.json` before executing, verified by re-reading; without avoidable retroactive closures.
- Close what is open before opening new fronts. New idea = 1 line on the pending list, without executing, without branches or touching repos until Lucas prioritizes.
- A detour along the way only if it directly blocks finishing the current work; if not, it is noted and focus returns.
- With open work and a new topic: a short notice of what remains open and a question to close or note it.

## 4. Less noise and verification cost
- A single actionable notice per worker/topic when it requires Lucas's decision: who, last activity, what it waits for, what the watcher did and a concrete decision (paste ignition or reassign). Without repetition for 4 h if it does not worsen (worsening = more jobs waiting or a new threshold crossed).
- If verifying costs more than producing/advancing, the number of active workers on that front is limited: fewer fronts in parallel, mechanical sampling verification first and a human/agent verifier only on the delta.
- Maximum deployment is not a blind obligation: a brake when verification exceeds real progress.

## 5. Lightweight memory
- Startup ≤40000 bytes, 0 truncations; short rules in force in fixed files, historical detail on demand in `~/memory/` and brains.
- Compact brains: rules, queue/decisions status and evidence paths/hashes; never giant logs or dumps.
- Each relevant closure: real status of `cola.json` + backup hashes updated and verified by re-reading.

## 3-step action plan
1. Today: apply this design (explicit ignition, pending verification marked, single actionable notice); do not open new fronts with unmarked hung verifications.
2. Waiting/verification: verifications of inactive workers marked pending or reassigned to a different active verifier; prior blocked mission until Lucas's confirmation; GemBridge upstream only review in an isolated branch on request, without applying automatically.
3. Not touched: production/#29 without redeployment, `caso-luisa`, #26, #27, repos (do not delete, do not create), nothing published to third parties without Lucas's word.
