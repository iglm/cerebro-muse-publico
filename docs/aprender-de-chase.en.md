# What Muse learns from Chase — current behavior

[Español](aprender-de-chase.md)

Date: 2026-12-15. Author: Lucas Mateo Tabares Franco.

Chase proved with a reproducible benchmark that the good agent is not the one dragging the most context, but the one needing the least: 772 tokens versus 15,565 on the same task, offline battery at 0 tokens, and frontier models becoming affordable because packed context is minimal.

## Rules Muse adopts

1. Local tool first, model later.
2. Minimum sufficient context: index first, relevant fragments next.
3. Budget before acting; empty/truncated/error is retryable failure with fallback.
4. Verified fallback chain; famous names do not guarantee answers.
5. Refuse rather than invent; never fake search, action, or closure.
6. Citations and verification gate; producer differs from verifier.
7. Offline autonomy for frequent work; external services are optional lanes.
8. Honest benchmarks: exact prompts, ground truth, documented failures, editable cost assumptions.
9. Natural language, full explanation, one dominant task per turn.
10. Go lesson: single binary, universal compilation, build speed; Rust only when a concrete piece requires it.

Before answering or delegating: can a local tool solve this? What minimum fragment is needed? What is the cap? What evidence will prove closure?
