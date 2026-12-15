# Mandatory S/M/L queue mission management system

**Español: [regla-cola-misiones.md](regla-cola-misiones.md) · English**

Author: Lucas Mateo Tabares Franco.

When many missions arrive in an avalanche, some are completed and others are lost or left half-done if there is no order. The house rule is to work in a queue, always from smallest to largest, one by one, without losing pending items. This document is the complete and verifiable system.

## 1. Registration and ordering from smallest to largest

1. **Every mission received is registered in the queue before being executed.** No mission lives only in chat memory.
2. **Each mission is classified by estimated size/effort on a single scale: S, M or L.**
   - **S — quick/trivial:** a reading, a link, a confirmation, a message, a fact, a file, a documented rule, a verdict with a source. A single front, it is closed with evidence in minutes.
   - **M — medium:** several files or repos, an improvement with tests, a bounded tool, a bounded evaluation. It needs verification distinct from whoever produces it.
   - **L — large/complex:** production, a complete system, evaluation with data, several coordinated fronts, a book, a migration. An L is decomposed into S/M pieces when possible; the pieces enter as their own missions in the queue.
   Size is estimated by time, number of fronts, risk and dependencies, not by how short the message is. No other size labels are used: the single scale is S/M/L.
3. **Execution is always from smallest to largest: S → M → L.** In case of a size tie, arrival order is respected (FIFO).
4. **One by one until completed or blocked with a cause.** Parallel work serves the queue, it does not disorder it: each agent works on a piece with a known place and reports in order.
5. **If a mission grows, it is relocated and notice is given**; if an L is split into pieces, the pieces enter ordered S → M → L.

## 2. New missions while working

1. **A new mission is never ignored, overwritten or mixed with the current one.** Upon receiving it, it is immediately entered in the queue and its size is evaluated against the mission in progress.
2. **If it is clearly smaller (Quick Win)** and it is safe to pause the current one —without leaving broken files or inconsistent state—: a checkpoint of the mission in progress is saved, that mission moves to `pausada`, the small one is resolved right away and then the paused one is resumed from its checkpoint.
3. **If it is equal or larger in size, or pausing generates risk:** it remains in the queue in the position corresponding to it by size and FIFO, and work continues with the current one. An irreversible step in progress is never abandoned to attend to the new one: the small one waits for the first safe point.
4. **The agent has autonomy to decide the final position in the queue**, as long as it briefly indicates the criterion.

## 3. Anti-abandonment rule and checkpoints

1. **An M or L mission in progress cannot be interrupted more than 2 times in a row by small tasks.** Upon reaching that limit, the mission is closed or a deliverable and verifiable milestone is completed before taking another interruption. The third small mission waits in the queue as `pendiente`, even if it is S.
2. The interruption counter is reset when the M/L mission completes a deliverable milestone or is completed.
3. **Mandatory checkpoint before pausing:** ID and description, state, last verified step with its evidence, exact next step upon resuming, risks or pending irreversible steps and interruption counter. Without a checkpoint there is no safe pause.

## 4. Valid states and life cycle

Exclusively these five states are used, without inventing others:

- `pendiente`: registered in the queue, waiting its turn by size and FIFO.
- `en_progreso`: it is being worked on now. Verification with a distinct verifier remains `en_progreso`; it is not a separate state.
- `pausada`: interrupted with a saved checkpoint and reserved place.
- `completada`: closed with named and verifiable evidence.
- `bloqueada`: it cannot advance, with a concrete cause and next step.

Typical life cycle: `pendiente` → `en_progreso` → `completada`. With interruption: `en_progreso` → `pausada` → `en_progreso` → `completada`. With an external cause: `en_progreso` → `bloqueada` → `pendiente` → `en_progreso` → `completada`.

## 5. Status report

Each time a mission is added, reordered or completed, a brief summary is shown with the mission in progress and its state, the updated and ordered queue in a table `ID | Size | State | Description`, and the brief reason if the order was changed or the mission in progress was paused. The ID is stable within the batch and is not reused. When closing an avalanche, received is checked against closed: each mission appears `completada` with evidence, in the queue with a place, or `bloqueada` with a cause. If one is missing, the avalanche is not closed.

## 6. Exceptions that do not break the rule

Real urgency or an expiring deadline jumps the queue declaring the jump, and the displaced mission keeps its next place. The author's brakes —spending, signing, creating keys, connecting accounts, deleting the only copy or publishing outward— still need his word per piece wherever they are in the queue. The queue orders the work; it does not authorize what is not authorized.

## 7. Practical step-by-step example

They arrive in an avalanche: improve the website in production, read a link and document a rule. The queue is registered before executing, ordered S → M → L with FIFO in ties:

| ID | Size | State | Description |
|---|---|---|---|
| M-01 | S | pendiente | Read the link and give a verdict |
| M-02 | S | pendiente | Document the rule |
| M-03 | L | pendiente | Improve the website and deploy to production |

M-01 is worked on, then M-02, each `completada` with evidence, and afterwards M-03 moves to `en_progreso`. In the middle of the website a new mission arrives: "send a thank-you message" (S, Quick Win). Since it is clearly smaller than the L in progress and there is a safe point, the checkpoint of M-03 is saved with its interruption counter at 1, M-03 moves to `pausada`, the message is resolved right away and remains `completada` with evidence, and M-03 is resumed from its checkpoint.

| ID | Size | State | Description |
|---|---|---|---|
| M-03 | L | en_progreso | Improve the website (resumed, interruptions: 1) |
| M-04 | S | completada | Thank-you message sent |

If another S mission arrives and is resolved the same way, M-03's counter rises to 2. If a third S mission arrives in a row, the anti-abandonment rule commands: M-03 is not interrupted again; the new one remains `pendiente` and first M-03 or a deliverable milestone is completed. Only then is the next one in the queue taken, in order S → M → L.

## Zero mirror answers: read first, talk afterwards
It is forbidden to paraphrase the user's instructions passing them off as a technical plan. Before giving an opinion or promising changes about code, the real files are inspected with tools. Zero disguise: if there is no access to the repo, something could not be read or a fact is not known, it is said in the first line, never covered up with "if it exists" or generic phrases. Every plan carries exact paths, real commands and verifiable concrete values. The living queue is visualized with a local SVG/CSS dashboard, polling every 2 s with `cache: 'no-store'` and a single source `cola.json` with atomic writing.

## Mandatory auto-start and auto-advance

The queue is for working in order, not a parking lot. The agent takes the next mission in line, not the user.

1. **Forbidden to enqueue and stop in a vacuum:** if a mission arrives and there is none `en_progreso`, it is registered, marked `en_progreso` immediately and executed in that same turn. It is never answered only "it was queued".
2. **Auto-advance upon finishing:** as soon as a mission is `completada` or `bloqueada`, the queue is read immediately. If there is any `pausada` or `pendiente`, the next one is taken (paused first; then S → M → L, FIFO), marked `en_progreso` and executed without asking permission.
3. **When stopping is allowed:** only if (a) the queue was left without `pendiente` or `pausada`, (b) all remaining ones are `bloqueada` waiting for a specific fact from the user, or (c) a real technical limit of the turn or tools was reached, saying exactly which one.
4. **Capacity between messages:** if there is no worker, heartbeat or cron that reviews the queue between messages, that is declared honestly; auto-advance within the turn is mandatory and is not delegated to a supposed background process.

## Anti-false-record and connected heartbeat

1. **Anti-false-record:** it is never claimed that a mission was saved or completed in the queue without verifying the writing by re-reading the file and citing its exact ID. Claiming a record without that verification is a serious error: it is admitted first, corrected by truly registering it and the ID is cited.
2. **Heartbeat connected to the queue:** the native heartbeat checklist includes reading the queue: empty or mission in progress recent (< 25 min) = do nothing; in progress frozen ≥ 25 min = mark blocked by timeout; without an active one and with paused/pending = take the next one (paused first; then S → M → L, FIFO), mark it in progress and execute it.
