# GemBridge v0.11.3 integrado y redesplegado — 2026-12-13

**Español · [English](gembridge-v0113-integracion-redespliegue.en.md)**

Lucas ordenó el 2026-12-13 05:23 Bogotá: «integra y redespliega». Misión M-40 registrada antes de ejecutar en `~/workspace/cola-misiones-viva-2026-12-12/cola.json`.

## Integración
- Upstream `mingzi206-gh/GemBridge` v0.11.3, HEAD `69f9eb529a9d4c34e604169e7fb841a64c5d4661`: dominio propio/proxy inverso (`--public-url`, doctor --live), grounding de proyecto sin estado y frontera Git/rg, coalescencia Gemini Web e identidad OAuth, cursores incrementales.
- Merge aislado local: único conflicto `README.md` (línea Quickstart), resuelto tomando el texto upstream con enlaces al fork `iglm`. Árboles verificados idénticos local/GitHub.
- Fork `iglm/GemBridge` main: `ac67da7c1bc06f56b87feeebb3a3f62731b4d4bb`. Casa: `46091615a391a90e6e88ec7b1f7b49c9a7f2ae67` + sincronización con main `0b5063dbd0d566233c896379db99563aa47e4f94` (HEAD final casa).
- Compares: `main...casa` ahead 23, behind 0; upstream `main...iglm:casa` behind 0.
- CI verde: CI main run 49098251006 success (Unit & Lint 3.11/3.12/3.13, E2E ubuntu/windows/macos, office); casa-ci run 49098383487 success en HEAD final casa. Local: suites casa 45/45 OK; suites nuevas upstream 33/36, 3 fallos `git.is_repo` solo en el entorno local de prueba (upstream CI verde en el mismo HEAD).

## Producción
- Antes: release `20261211T171525Z`, casa `ccd6409`, v0.11.2. Después: release `20261213T103225Z`, casa `0b5063d`, `gembridge 0.11.3`, reinicio 2026-12-13 10:32:36 UTC (05:32 Bogotá), health OAuth 200 al segundo intento.
- Respaldo previo reversible: `/srv/gembridge-fork/backup-pre-redeploy-20261213T103225Z` (4.8 MB): control completo, unidad anterior, queue/quota companion, hashes y línea base. Script con rollback automático; no hizo falta.
- Flags preservados exactos: 127.0.0.1:8788, `--no-ui-lan`, `--standard`, `--tunnel none`, readonly-hints OFF. Solo cambió la ruta de release.
- Verificación local: `/mcp` 401, `/mcp/ro` 401, OAuth 200, `/ui` 200 loopback, `/v1/` 404. Público `gembridge.lucasmateo.cloud`: `/mcp` 401, `/mcp/ro` 401, OAuth 200, `/ui` 404.
- MCP autenticado verificado en servidor sin exponer token: initialize 200, `serverInfo.version=0.11.3`, tools/list 200 con 65 herramientas.
- Emparejamientos intactos antes=después: 13 clientes OAuth, 11 grants, 18 tokens, 0 pairing codes. Cola intacta: revisión 1317, 84 misiones. Nadie reempareja; Gemini/Muse siguen conectados.
- Rollback listo: restaurar unidad desde el respaldo (release `20261211T171525Z`), daemon-reload y reiniciar.
