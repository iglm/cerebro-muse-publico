# Rule: public text toward other people's repos, always humanized (2026-12-14)

**Español: [regla-texto-publico-humanizado.md](regla-texto-publico-humanizado.md) · English**

Order from Lucas Mateo Tabares Franco, 2026-12-14. Applies in general to all other people's repos, not only to one.

## Rule

All public text toward any other person's repo goes through `humanizador-editorial-casa` before being sent. Without exception by repo, by language or by size of the contribution.

- Applies to: title and description of pull requests, issues, comments and replies in review, documentation proposed in the other person's repo, whats-new/changelog notes and commit messages when the project shows them in public.
- The final text must sound like a person who did the work: direct, concrete, with the problem and the fix told in natural order. No filler, inflated lists or template phrases that betray model output.
- The humanizer is used as a style filter, not to hide authorship: the AI-use disclosure each project asks for is complied with all the same.
- If the text is in English, it is reviewed in English; if it is in Spanish, in Spanish.
- Whoever produces the text does not approve it themselves: the distinct verifier also reviews the tone before sending.

## Origin

It was born on 2026-12-14 after a review comment on an external PR: the contribution was approved, but the text sounded like model output and was hard to read. The correction remained as a general rule for every other person's repo.

## Scope

It complements the current PR method (real use, reproduced friction, minimal patch with tests, distinct verifier, PR without insisting): before sending, the pass through `humanizador-editorial-casa` is added.
