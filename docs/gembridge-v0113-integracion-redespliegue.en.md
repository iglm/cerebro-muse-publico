# GemBridge v0.11.3 integrated and redeployed — 2026-12-13

**Español: [gembridge-v0113-integracion-redespliegue.md](gembridge-v0113-integracion-redespliegue.md) · English**

Lucas ordered on 2026-12-13 05:23 Bogotá: "integrate and redeploy". Mission M-40 registered before executing in `~/workspace/cola-misiones-viva-2026-12-12/cola.json`.

## Integration
- Upstream `mingzi206-gh/GemBridge` v0.11.3, HEAD `69f9eb529a9d4c34e604169e7fb841a64c5d4661`: own domain/reverse proxy (`--public-url`, doctor --live), stateless project grounding and Git/rg boundary, Gemini Web coalescing and OAuth identity, incremental cursors.
- Isolated local merge: single conflict `README.md` (Quickstart line), resolved by taking the upstream text with links to the `iglm` fork. Trees verified identical local/GitHub.
- Fork `iglm/GemBridge` main: `ac67da7c1bc06f56b87feeebb3a3f62731b4d4bb`. Casa: `46091615a391a90e6e88ec7b1f7b49c9a7f2ae67` + synchronization with main `0b5063dbd0d566233c896379db99563aa47e4f94` (final casa HEAD).
- Compares: `main...casa` ahead 23, behind 0; upstream `main...iglm:casa` behind 0.
- Green CI: CI main run 49098251006 success (Unit & Lint 3.11/3.12/3.13, E2E ubuntu/windows/macos, office); casa-ci run 49098383487 success on final casa HEAD. Local: casa suites 45/45 OK; new upstream suites 33/36, 3 `git.is_repo` failures only in the local test environment (upstream CI green on the same HEAD).

## Production
- Before: release `20261211T171525Z`, casa `ccd6409`, v0.11.2. After: release `20261213T103225Z`, casa `0b5063d`, `gembridge 0.11.3`, restart 2026-12-13 10:32:36 UTC (05:32 Bogotá), OAuth health 200 on the second attempt.
- Reversible prior backup: `/srv/gembridge-fork/backup-pre-redeploy-20261213T103225Z` (4.8 MB): full control, previous unit, companion queue/quota, hashes and baseline. Script with automatic rollback; not needed.
- Flags preserved exactly: 127.0.0.1:8788, `--no-ui-lan`, `--standard`, `--tunnel none`, readonly-hints OFF. Only the release path changed.
- Local verification: `/mcp` 401, `/mcp/ro` 401, OAuth 200, `/ui` 200 loopback, `/v1/` 404. Public `gembridge.lucasmateo.cloud`: `/mcp` 401, `/mcp/ro` 401, OAuth 200, `/ui` 404.
- Authenticated MCP verified on the server without exposing the token: initialize 200, `serverInfo.version=0.11.3`, tools/list 200 with 65 tools.
- Pairings intact before=after: 13 OAuth clients, 11 grants, 18 tokens, 0 pairing codes. Queue intact: revision 1317, 84 missions. Nobody re-pairs; Gemini/Muse remain connected.
- Rollback ready: restore the unit from the backup (release `20261211T171525Z`), daemon-reload and restart.
