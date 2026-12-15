# v0.9.0 Evidence Contract in Production — Notice to Gemini and Workers

**Español: [contrato-evidencia-v090-redespliegue.md](contrato-evidencia-v090-redespliegue.md) · English**

Since the redeployment of 2026-12-13, the companion serving production is `gembridge-companion-go` v0.9.0 (48 `workflow_*` tools, including `workflow_package_preflight`). Main GemBridge remains v0.12.0. Credit: GemBridge is the work of mingzi206-gh, MIT license; companion by Lucas Mateo Tabares Franco.

## What changes when submitting a mission

- Submitting requires existing deliverables with a matching hash, `report` linked as a deliverable, `report_sha256` re-hashed on the server and `test_evidence` with at least one executed test `{command, exit_code: 0, log_path?, output_sha256?}`.
- The old format without `report_sha256`/`test_evidence` will be rejected.
- The verifier must differ from the producer, the lease owner and whoever submitted. Finding exemptions are per finding, with a reason.
- Claim files before editing (leases), handoff with files/tests/risks/next step and blockers with cause, who unblocks and what keeps advancing.

## Retention and backups

- Finished missions are archived outside the live queue after 90 days or upon exceeding 200 completed, with a compact index and evidence hash.
- `queue.json.bak-*` backups rotate automatically after each save: 20 recent + 1 daily/14 days + 1 weekly/8 weeks, with a compressed archive and SHA-256 manifest verified before removal. The live queue is never deleted by rotation.

## Redeployment verification (M-100)

- Served binary v0.9.0, hub with 48 cached tools.
- Public: `/mcp` 401 without auth, OAuth 200, `/ui` 404.
- Pairings intact: 13 clients, 11 grants, 18 tokens, 0 codes. Queue intact: 84 missions, revision 1442→1443 due to the tool refresh.
- Prior reversible backup on the server (`backup-pre-companion-v090-20261213T182353Z`).
