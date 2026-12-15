# Rule: permanent README standard (2026-12-13)

**Español: [regla-estandar-readme.md](regla-estandar-readme.md) · English**

Author: Lucas Mateo Tabares Franco. Order from Lucas on 2026-12-13 06:39 Bogotá.

## What this rule does

Every repository created or modified by the house carries a good and complete `README.md` on its own initiative, without waiting for Lucas to ask for it. A project must be understood quickly and look solid on the first screen.

## Minimum standard for every README

1. Clear title and direct summary of what the project solves in 2-3 lines.
2. What it does / main features, concrete and without smoke.
3. Repository structure or workflow (hero, badges and Mermaid flows when the repo is a showcase, according to the graphic rule in force).
4. How to install, configure or run it, with real and clean examples.
5. Current state of the project and privacy rules: zero keys, tokens, credentials, personal or private operational data and zero sensitive local paths. Secrets live outside the repository, in the secure vault.

## Scope and exclusions

- Own active repos, public or private: complete standard.
- Mirror forks of other people's projects: they are not dirtied with our own README; the fork remains clean for upstream updates and patches. The house's improvements live in the companion.
- Archived repos and sensitive topics with a fixed exclusion: they are not touched without Lucas's express order by name.
- Private client or work repos: generic README of state, use and privacy, without operational or third-party data.

## Verification

After updating a README it is re-read on GitHub, the new section is checked and it is scanned that there are no credentials or private data. Without re-reading there is no completed.

## Application 2026-12-13 (M-53)

Audit of 37 `iglm` repos: 12 mirror forks, 1 archived and 1 sensitive excluded; 23 own active. Three already met 10/10 and were not touched (`finca-bean-ledger`, `gembridge-companion`, `gembridge-companion-go`). Twenty received the section "Estado, uso y privacidad (revisión 2026-12-13)" with what it does, state, use, privacy and complete authorship, verified by re-reading GitHub. In `bot-raquel` local server paths were also removed from the README.

## Improvements applied 2026-12-13 (M-55)

- `cerebro-muse-publico/README.md`: 4 permanent rules incorporated, map in 4 groups (startup/base rules; delegation/queues/verification/quotas; reading/search/tools/PRs; follow-up/continuity) with all documents linked, verdict and dated results, duplicated diagram and repeated final block removed. Commit `f64d2be68b37d2a4bef2c308c32c21d7cbb3b623`.
- Other own active repos (22): generic block "Estado, uso y privacidad" condensed to a clean one-paragraph closing with use, privacy and author; without repeating what it does/state/author already said above. Base/contribution/scope made explicit where it was missing: `gembridge-adapters`, `facebook-companion` and `gembridge-companion`; the rest of the companions already declared it at the beginning. In `respaldo-muse` the two duplicated "Norma README" sections were merged.
- Mirror forks, archived and sensitive topics excluded by rules in force. Verification: identical re-reading on GitHub in 23/23 READMEs, scan of credentials and local paths at 0, relative links of the public brain without broken ones.
- README commits: agent-ops-verification `75f57447`, agro-field-tools `1d7d790e`, bot-juan-carlos `3f95bf28`, bot-raquel `2ef84b0e`, buzon-eterno `7fad6fd2`, cerebro-muse-publico `f64d2be6`, cola-misiones-viva `d98d800d`, cola-restaurante-misiones `7b237b66`, distrito-rio-pijao-morro-azul `58918fae`, excel-mcp-server-companion `39f1a049`, facebook-companion `b41589eb`, finca-bean-ledger `ff22aebb`, gembridge-adapters `cf332e0d`, gembridge-companion `12f2f331`, gembridge-companion-go `ccd437a7`, humanizador-editorial-casa `c2cac701`, iglm `66608ed0`, lucas-mateo-books-catalog `75f312c1`, lucasmateo-web `49ec44ac`, muse-xkit-companion `f7032ccf`, n8n-mcp-companion `8a0fe55a`, respaldo-muse `19efb640`, turbovec-companion `2887a94e`.
- Language selection rule saved in both brains and section "Las 4 reglas permanentes" in both `OBEDECE-PRIMERO.md` gates.
