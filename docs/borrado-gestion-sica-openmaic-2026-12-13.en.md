# Deletion of gestion-sica and OpenMAIC Fork Update — 2026-12-13

**Español: [borrado-gestion-sica-openmaic-2026-12-13.md](borrado-gestion-sica-openmaic-2026-12-13.md) · English**

Author: Lucas Mateo Tabares Franco. Express order from Lucas 2026-12-13 06:16 America/Bogota. Mission M-48.

## gestion-sica
- `iglm/gestion-sica` was the old, private and archived repo (legacy), distinct from `iglm/distrito-rio-pijao-morro-azul`, which remains intact (GET 200, private, not archived).
- Prior local backup with closed permissions in `~/workspace/respaldo-gestion-sica-borrado-2026-12-13/`: metadata, branches, 21 listed commits, recursive tree and complete content of `main` at `61ea45f460525ac51ed8f10474ab230a4847eea3` (97 blobs, 5153738 bytes, git blob hash verified 97/97, SHA256 manifest `1b04e57afc7a25af83b00ede36674b399c10e87e202edfba96bd262675c52347`). No private content in this document.
- Deletion: DELETE HTTP 204; subsequent verification GET HTTP 404. Account: 29 public, 8 private.
- `buzon-eterno` was not deleted; it remains to review updating separately.

## OpenMAIC
- Fork `iglm/OpenMAIC`, parent `THU-MAIC/OpenMAIC`, it is indeed a fork.
- Upstream was updated: the fork was at `caa5b87eea5b3138db5141f780125910aa737265` and upstream at `7bb9782af9cfac8481d967d2140d5b81f53b9cbf`, 6 new commits, 22 files, without the fork's own commits.
- Commits: f2006d8a fix(chat) #2551, 7ad3f80d docs(changelog) #2547, 05241916 docs(skills) #2555, d0d6d64c fix(agent) #2553, 599620d0 fix(audio) #2556, 7bb9782a feat(audio) #2554.
- Applied at Lucas's request with merge-upstream: fast-forward HTTP 200. Verified: fork main = upstream main = `7bb9782af9cfac8481d967d2140d5b81f53b9cbf`, compare identical ahead 0 behind 0. No deployment to production.
