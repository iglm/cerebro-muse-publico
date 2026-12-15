# Prompt engineering and loop engineering

**Español: [ingenieria-prompts-y-loops.md](ingenieria-prompts-y-loops.md) · English**

Author: Lucas Mateo Tabares Franco.

## The idea in one sentence

A well-designed prompt has no need to ask itself anything: it carries everything needed to execute in full, and the loop inside it corrects, verifies and keeps producing.

## Prompt engineering

- **Delivery in a copyable block**, one prompt per message and per agent; explanation outside the block. No documents that have to be opened in order to copy.
- **Opening with the order** from whoever is in charge and a big mission with a continuous queue.
- **Total self-sufficiency**: measurable objective, context, scope and out of scope, sources of truth, dish order, acceptance criteria, required evidence, a verifier different from the producer, hard brakes, what to do for each foreseeable blocker, readable output format and objective stopping condition.
- **Zero questions to the owner in the worker's chat**: minor ambiguity is decided with legal, ethical, complete and reversible criteria, recorded, and work continues; a real question goes to a visible point (blocker inbox with question, options and recommendation) where another agent sees it and answers it, while the worker continues with the next dish.
- **Anti-question test**: before delivering a prompt, verify that it can be executed in full without a single question; if something is missing, it is completed first.

Errors it corrects: a prompt that ends in an open question, without sources, without acceptance criteria, for a one-step task, in an attached document or without written brakes.

## Loop engineering

```mermaid
flowchart TD
    A[Observe real state] --> B[Plan with objective stop]
    B --> C[Execute dish]
    C --> D[Mechanical verifier]
    D -->|fails| E[Correct against the source]
    E --> C
    D -->|passes| F[Different verifier rules]
    F -->|observations| E
    F -->|approved| G[Serve and claim next dish]
    G --> A
```

Rules:

1. Objective stop declared before starting, with numbers.
2. Whoever produces does not approve themselves; a different verifier always.
3. Mechanical verifier after each iteration: tests, re-reading, hashes, counts.
4. Corrections adjudicated against the source.
5. Heartbeat and checkpoint; state in files, not only in the chat.
6. TTL by size and bounded batches; anything extra large is split.
7. Maximum iterations, escalation and automatic reassignment if a dish is not claimed or a verification is not ruled on.
8. Continuous queue by priority: when done, next dish or someone else's verification. Nobody idle.
9. Learning recorded: every error becomes a rule the same day.

## The loop inside the prompt

The prompt does not describe a task: it installs a loop. It carries a stopping condition, verifier, evidence, next dish and what to do if it fails. An agent switched on with a good prompt produces for hours; one with a weak prompt produces a question and switches off.

Applications: contributing to repos already genuinely used (real use → friction → proven improvement → pull request), demand gate before building products, pending items that are born and close only with evidence, and external links that are applied in a reversible pilot or go to discussion with the owner.

## Metrics

- Priority claim in under 60 minutes.
- Several stoves lit during daytime hours.
- Zero old verifications at closing.
- Zero duplicates from reassignment.
- Zero questions to the owner in worker chats.
- Every delivery with re-read evidence and a different verifier.
