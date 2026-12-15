# Nobody idle: an agent company that produces

**Español: [nadie-ocioso-empresa-que-produce.md](nadie-ocioso-empresa-que-produce.md) · English**

**Date:** 2026-12-11
**Author:** Lucas Mateo Tabares Franco
**Version:** public and sanitized. It describes the general method; it contains no private data, credentials, third-party data or reserved cases.

## The rule

In an AI agent team, nobody stays idle waiting for the human to hand out work manually in each conversation. The team works like a company that produces: when an agent finishes a task and its delivery is verified, the system assigns it the next useful task from the queue.

Finishing is not stopping. Finishing is delivering with evidence, passing the corresponding verification and becoming available for the next assignment. And if there is no immediate assignment, the agent reports it as a visible state —"free, no queue assigned"— instead of staying silent, because silence reads as absence.

## Why

Setting up an agent team is only justified if it produces continuously. An agent standing still while there is pending work is paid-for, unused capacity; an agent that finishes and gets assigned nothing forces the human to spend their time on coordination the system should resolve on its own.

The rule also protects against the opposite failure: producing for the sake of producing, without verification, to feign activity. "Nobody idle" does not mean "everyone writing something at all hours". It means each agent is in one of these visible states:

1. Producing an assigned task.
2. Verifying another agent's task.
3. Blocked, with the block named and escalated.
4. Free and reported as free, awaiting assignment.

What does not exist is the fifth state: standing still without anyone knowing.

## How it operates

1. **Live queue.** Pending work lives in a mission queue with owner, priority and closing criterion. If the queue is empty, that is also reported: filler work is not invented.
2. **Assignment on finishing.** On closing a verified delivery, the orchestrator assigns the next task by priority, context continuity as tiebreaker and equitable distribution among available agents.
3. **Autonomy for the internal.** What is internal, reversible and verifiable is executed without asking permission step by step and reported afterwards with evidence. Asking approval for that turns every task into a wait.
4. **Separate verification.** Whoever produces does not approve themselves. Verification is work and counts as an assignment; nobody being idle does not relax quality control.
5. **Visible block.** If a task gets blocked, the agent names the block, escalates it and takes another task meanwhile. Sitting and waiting for the block to resolve itself is not an option.
6. **Closure with next step.** Every delivery closes saying what was done, with what evidence it was verified and what the next assigned task is or, if there is none, that the agent is free and reported.
7. **Reassignment when the deadline expires.** If an agent claims a mission and does not report real progress within its window, the mission returns to the queue and is reassigned. Real progress is judged, not a process switched on: an "active" agent that does not advance is idle for the purposes of this rule.

## What counts as producing

Whoever delivers something verifiable that brings a front closer to closure produces: a closed document with its evidence, code with green tests, a product ready for human review, documentation published and re-read to check it came out right, or a signed verification that unblocks the queue.

What does not count as producing: rewriting the same thing with no change, generating documents nobody asked for that feed no front, reporting activity without evidence, or opening new fronts to feign occupation while the priority queue keeps waiting. If verifying a delivery costs more than producing it, deployment on that front is reduced: the rule is to produce, not to burn quota.

## Brakes the rule does not touch

Automatic reassignment operates within clear brakes:

- Spending money or signing contracts requires an express order from the responsible human.
- Sensitive or reserved cases do not enter the general queue.
- Irreversible deletions of a sole copy are prohibited without express approval.
- Creating keys or connecting accounts with credentials requires human intervention.
- Publishing, sending to third parties or committing the responsible person's name waits for their word item by item. The queue can prepare everything until it is ready for their yes, but the step outward waits.

When the next task falls under one of these brakes, the agent leaves it prepared and marked "awaiting human decision" and continues with the next executable task. The brake stops that item, not the agent.

## Example

An agent finishes verifying a batch of work and signs its ruling. Before, it stayed waiting for the human to notice the closure and dictate something else; hours could pass. With this rule, on signing, the dispatcher checks the queue, assigns it the next verification by priority, records the assignment on the status board and the agent starts without human intervention. The human sees the result in the closing report, not in a "so what do I do now?" question.

Counterexample: an agent finishes and, so as not to look idle, writes a document nobody asked for about a topic with no open front. That breaks the rule even though it looks like activity. The correct conduct was to report itself free and take the next task from the queue or, if the queue was empty, say so so the human can open or prioritize fronts.

## How compliance is verified

- A status board shows, per agent, current task, progress and last report. An agent with no task and no "free" report is a failure, not a normal state.
- Every closure carries evidence and a next assignment or a declaration of freedom. A closure without a next step is incomplete.
- Expired missions return to the queue and are reassigned, with a record.
- Periodic reports distinguish what was produced and verified from what was merely attempted. The company is measured by verified deliveries, not by hours of agents switched on.

## Conclusion

The company produces or reports why it cannot produce; it does not wait. On finishing a task the next one is assigned, with equitable distribution and separate verification, within explicit brakes. The human decides fronts, priorities and everything that goes outward; the system makes sure that, between decision and decision, nobody is standing still without it being known.
