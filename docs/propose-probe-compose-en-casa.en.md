# Propose–Probe–Compose at home

[Español](propose-probe-compose-en-casa.md)

Method adopted on 2026-12-14. Credit: ideas harvested from
google-research/harness2 (Apache 2.0); own code and texts, without
installing or running foreign code.

1. **Propose**: every method improvement is written as a proposal
   with component, hypothesis and metric with a baseline, before
   touching anything.
2. **Probe**: the new way is tested on the same task, in a small
   reversible batch, against the previous way, with mandatory
   evidence and a probe budget by size (S=1, M=3, L=5), because
   every probe costs quota.
3. **Compose**: only what beat the baseline gets in, verified by
   someone other than the proposer. What does not win is discarded
   with a recorded reason and the lesson stays registered.

Guardrails and memory are never self-editable: not even with a
winning probe do they get composed without a distinct verifier and
explicit approval.

Diagnostic checklist of 8 components: system prompt, guardrails,
memory, tool guidance, subagents, skills, scripts and plugins, each
with its question before proposing the change.

Lesson registry with mandatory evidence and a hash chain: editing an
old lesson breaks the chain and shows.

Farm example: proposing is saying "let us try this seed"; probing is
planting it in a small plot next to the usual one and weighing both
harvests; composing is planting it across the whole farm only if it
weighed more, with someone else checking the scale.
