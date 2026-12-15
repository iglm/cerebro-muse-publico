# muse-auto-approve — audit, verdict and safe alternative (2026-12-14)

**Español: [muse-auto-approve-auditoria.md](muse-auto-approve-auditoria.md) · English**

> Criterion document. The extension was not installed or run for this update, and nothing written here authorizes automating or improving the approval click. The harvested ideas are credited to their project of origin under the MIT license; no code is copied in this document.

## What it is and what was verified

`homieyangg/muse-auto-approve` is an unofficial Chrome extension, MIT-licensed, version 1.6.0 in the manifest at audit time. It reads approval cards on muse.ai and can click "Allow" according to trust rules configured by the user. The `iglm/muse-auto-approve` fork was identical to upstream at audit time (ahead 0, behind 0). When checked today, 2026-12-14, upstream had 0 open issues and 0 open pull requests.

Verified findings in the audit:

- **Minimal permissions in the manifest:** only `storage`, with content scripts limited to `https://muse.ai/*` and its subdomains. One of those scripts runs in the page's main world (`bridge.js`), a detail that raises the care required even though the site scope is narrow.
- **Fail-closed guard:** the guard logic does not auto-approve purchases except in "just this once" mode; if there is no fresh answer on whether the card involves a purchase and the card is not from a website, it does not approve. That is, faced with the unknown, the default answer is not to approve. The broad mode ("everything") separates websites and actions with distinct switches.
- **No own server:** according to its `PRIVACY.md`, the extension makes no network requests of its own and sends no data to an author server.
- **Own tests:** the repository includes tests in `tests/` and a link to its Chrome Web Store listing.

## Privacy correction: what syncs and what does not

This nuance matters and is expressly corrected, because an earlier wording could be read as if the whole history traveled with the Chrome account:

- **In `chrome.storage.sync`:** the settings and trust lists (which sites or categories the person marked as trusted). Living in Chrome's synced area, those settings can propagate between browsers where the person signs in with the same Chrome account, subject to that synchronization's policies and limits.
- **In local storage:** the activity log of the last 200 cards. It is a local browser log.
- **What is not claimed:** it is not claimed that the activity log syncs. With the audited evidence, the log of the last 200 is local; whoever needs anything else must verify it in the code of the exact version they are going to use, not take it for granted from this document.

Practical consequence: even without an author server, trust lists say something about a person's approval habits and can appear on another machine with the same Chrome account. On shared machines or other people's profiles, that is one more reason not to deploy it in agent workflows.

## The real underlying problem: that the night does not truncate work

Lucas's motivation is legitimate and is taken seriously: night tasks and long delegations should not be truncated because an approval card was left waiting while nobody looks at the screen. The error would be solving that problem by emptying the safeguard. An approval card exists so a person decides before a consequential action: send, publish, buy, share data, delete or grant a permission. If a program clicks "Allow" for them, the agent ends up approving itself and the card becomes theater.

That is why the house criterion stands: **the extension is not adopted for auto-approval, it is not installed in the agents' workflow and its auto-approval capability is not improved**, even though it carries sensible partial brakes for purchases. The night problem is solved by the safe route described below, not with a smarter automatic click.

## Safe alternative so night tasks are not truncated

1. **Official, bounded pre-approval.** When the platform offers it, the person approves before delegating a concrete action, with destination, scope and limits named: what can be done, on what, until when and with what cap. Anything outside that fence goes back to a card. It is the difference between "I leave this specific order signed" and "I leave a blank check signed".
2. **Permanent permissions only internal and reversible.** Reads, work in one's own space, operations that can be undone without harm: there a permanent permission saves friction without giving away the decision. The external, the irreversible, what spends money, publishes, sends to third parties or touches other people's data still needs a card or bounded pre-approval per item.
3. **Visible, resumable queue.** If a task reaches a point requiring approval, it does not die or pretend to continue: it stays recorded in the queue with visible status, what it is waiting for, whom it depends on and what is already done. Once approved, it continues from there without losing work or repeating steps. The morning starts with a short list of decisions, not with silently truncated tasks.
4. **Audit of every approval.** Every approval is recorded: who approved, what exactly, when, with what scope and with what evidence of result. Without that record, neither pre-approval nor permanent permission is defensible.
5. **Timely notice, not automatic click.** If something urgent is waiting, the system notifies through the agreed channel with the summary needed to decide in seconds. Notifying respects the person; auto-approving replaces them.

Farm example: it is like leaving the farmhand the written order to water lot 3 tonight if it does not rain, with the tank key and the record in the notebook. Very different from leaving them a blank signature to sell coffee, buy inputs or hand over the farm. The first order lets you sleep peacefully; the second should not exist.

## Verdict on a pull request to upstream: not for now

**Verdict: do not open a PR for now.** Reasons, in order:

- There is no safe, reproducible friction to contribute: when checked today there were no open issues or PRs pointing to a concrete problem, and the audit found no demonstrable defect whose fix would be purely security or documentation without touching the auto-click capability.
- Improving the auto-click —more auto-approvable categories, more aggressive card detection, less friction to approve— would go against the house criterion, even if the patch were technically clean.
- A "good intentions" PR without real friction consumes other maintainers' time and can be read as the house endorsing auto-approval, an endorsement that does not exist.

Triggers that would reopen the decision, all at once: a safe, reproducible friction appears (for example, a demonstrable fail-open defect with a test, or a privacy ambiguity in its documentation that misleads); the fix is minimal, does not expand what can be auto-approved nor reduce human intervention; the project's license and contribution rules allow it; and Lucas authorizes that concrete item. Meanwhile, the fork stays under observation.

## Safe fork improvements: documentary branch `casa-seguridad`

If the fork is worked on, it will be only on a documentary branch called `casa-seguridad`, without installing or running the extension in agent workflows and without improving the auto-click. Allowed scope of that branch, all documentary or braking:

- Clarify in the fork's documentation the sync vs. local nuance: settings and trust lists in `chrome.storage.sync`; activity log of the last 200 cards in local storage; without claiming the log syncs.
- Add a visible warning that it is an unofficial extension, that automating approvals empties a safeguard and that the recommended alternative is bounded pre-approval plus a resumable queue.
- Document the expected fail-closed behavior as a contract: purchase or unknown is not auto-approved; any change weakening it stays out of the branch.
- Leave an audit checklist for future versions: manifest permissions, sites reached, main-world scripts, storage areas used, outbound network, and differences against upstream before any judgment.
- Record in that branch the backlog below with its status, so "under observation" does not depend on anyone's memory.

Out of scope for `casa-seguridad`, without exception: new auto-approvable categories, broader card detection, shortcuts to skip confirmations, expansion of permissions or sites, and any change making the automatic click faster, more frequent or less visible.

## Ideas harvested for companion, queue and brains

From the audited design, ideas —not code— applicable to the house tools are harvested. Credit: `homieyangg/muse-auto-approve` project, MIT license.

- **Fail-closed faced with the unknown.** For the companion and the queue: if it is not known whether an action spends, publishes, sends or deletes, it is treated as if it did and a decision is requested. The unknown never inherits trust.
- **Trust by category with separate switches.** Sites, internal actions, external actions and purchases do not share a single switch. In the queue, each permission class is granted and revoked separately.
- **"Just this once" as a first-class mode.** A single-use approval, expiring when executed or when a short deadline passes, is worth more than an eternal permission disguised as convenience.
- **Trust lists with expiry and review.** All stored trust should be listable, reviewable and expirable. A list nobody reviews becomes a permanent permission by forgetfulness.
- **Short, auditable log.** The local log of the last 200 cards suggests a useful pattern: a bounded, readable, exportable record of recent approvals in the queue, with who, what, when and scope, without accumulating infinite history.
- **Minimal manifest as discipline.** Asking only for the indispensable permission and limiting scope to the necessary sites or paths is a rule transferable to any companion: if a tool asks for more scope than its task needs, that is already a finding.
- **Tests of the guardian, not only of the happy path.** The tests that matter are those proving the dangerous thing does not happen: purchase without a fresh answer, unknown card, category without a switch. That test style is adopted for any house piece that filters actions.
- **Privacy declared by storage area.** Documenting what lives in synced, what in local and what does not leave the machine, with the same precision required in the correction above, should be standard in the brains and in every new tool.

## Decision matrix

| Option | Solves the night? | Security | Reversibility | Maintenance cost | Verdict |
|---|---|---|---|---|---|
| Install the extension and auto-approve | Yes, short term | Low: the agent approves itself | The click already happened; undoing the action may be impossible | Low at first, high after an incident | Rejected |
| PR to upstream improving the auto-click | No for the house | Worsens the criticized pattern | N/A | Own and maintainers' time | Not for now |
| Fork on documentary branch `casa-seguridad` | Not directly; orders the criterion | High: only documentation and brakes | Total: it is documentation | Low | Allowed, without installing or running |
| Official bounded pre-approval per item | Yes, within the approved fence | High: the person decides, with limits | The fence expires; what was done stays audited | Medium: requires naming scope | Recommended |
| Permanent internal/reversible permissions | Yes for internal work | High if the fence is internal and reversible | High | Low | Recommended |
| Visible, resumable queue with audit | Yes: nothing is truncated in silence | High: waits for a decision without faking progress | Total | Medium: it is the piece to care for | Recommended, it is the base |

Reading of the matrix: the night is solved by combining the last three rows. The extension promises the same by the opposite route: instead of the task waiting well, it eliminates the wait by eliminating the decision. That is exactly the part that is not bought.

## Backlog

In order, with a start trigger. None of this authorizes installing or running the extension.

1. **Queue: first-class "waiting for approval" state.** Every mission blocked by a card shows what it is waiting for, since when and what is already done; once approved, it resumes without repeating. Trigger: now, it is the base of the safe alternative.
2. **Auditable approval log in the queue.** Who, what, when, scope and evidence, with bounded, exportable retention. Trigger: together with point 1.
3. **Catalog of permanent internal/reversible permissions.** Explicit list of operations that can stay pre-authorized for being internal and reversible, and explicit list of those that never can: spend, publish, send to third parties, delete a sole copy, credentials, legal or health topics. Trigger: review of both lists with Lucas.
4. **Bounded pre-approval as a template.** Reusable format for night delegations: action, destination, limits, expiry and expected evidence. Trigger: first real night delegation that needs it.
5. **Documentary branch `casa-seguridad` in the fork.** Only the documentary scope described above. Trigger: when the fork has to be touched for another reason or Lucas asks for it; it is not urgent because the criterion already lives in the brains.
6. **Periodic upstream review.** If a new version appears, repeat the checklist (permissions, sites, storage, network, fail-closed guard) before updating any judgment. Trigger: new version or permission change.
7. **PR to upstream.** Only if the verdict triggers are met at once: reproducible safe friction, minimal patch that does not expand the auto-click, project rules met and Lucas's authorization per item.

## Status as of 2026-12-14

Fork identical to upstream at audit time and under observation, unchanged. Upstream MIT v1.6.0, with 0 open issues and 0 open PRs when checked today. No installation, no running in agent workflows and no PR. The house answer to the night-task problem is bounded pre-approval, permanent permissions only internal and reversible, a visible resumable queue, and audit of every approval.
