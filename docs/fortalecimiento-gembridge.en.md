# GemBridge Strengthening — 2026-12-12

**Español: [fortalecimiento-gembridge.md](fortalecimiento-gembridge.md) · English**

Base: GemBridge `casa` v0.11.2, companion/adapters, local queue and both brains. Exclusions: do not create/delete repos, do not publish, do not redeploy production/#29, do not touch reserved topics.

1. **Queue traceability:** prior registration in `cola.json` with ID, size, reason and closure criterion before executing; avoidable retroactive closures and assuming registration without re-reading are prohibited. Separate states: completed, in progress, paused, blocked (the blocked mission) and pending/reassigned verifications explicitly marked without closing an incomplete cycle. Report only after re-reading.
2. **Lightweight memory:** startup target ≤40000 bytes, short rules in force, history on demand, compact commits with hash, sanitized public version. Measurement 2026-12-12: 80075 bytes in 10 fixed files due to re-inflation of `memory/people/INDEX.md` (42751) and growth of `MEMORY.md` (9674); the derived generator was not touched without review: it remains as a declared pending verification, not as a met goal.
3. **Python companions quality:** explicit input/output contracts, reproducible tests, metrics with unit/source, one canonical active copy per project (remote main), local copies = backup not source. Canonical ones: gembridge-companion `b3beca30d5b78c14326ea46e2aa97eaa0e7b3067`; gembridge-adapters `7e43d3d6a26821eac17609fdf9646bb066e02e85`; turbovec-companion `dc75961357a8cd682a488a74e6fb4c8c09adffbb`; agro-field-tools remote `50f15f744f3510d3087a3a6e5e7665241028d41a` (local ahead without push). Without push or packages without express authorization.
4. **Notices/containment:** a single actionable notice when a decision/ignition is needed, without repetition if it does not worsen; new idea in 1 line without executing; detour only if it blocks closure; close what is open before opening fronts.
