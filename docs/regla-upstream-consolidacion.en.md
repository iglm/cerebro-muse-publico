# Upstream rule (sanitized) — 2026-12-12

**Español: [regla-upstream-consolidacion.md](regla-upstream-consolidacion.md) · English**

- Fork that depends on upstream: never merge updates from the original automatically over own branches, companion or production without prior review.
- Upstream review on request, in an isolated branch/copy, short report: what changed, contribution, conflicts.
- Single clean source: verified remote main; old/dirty local copies are backup, not source.
