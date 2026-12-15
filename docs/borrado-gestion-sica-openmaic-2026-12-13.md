# Borrado gestion-sica y actualización fork OpenMAIC — 2026-12-13

**Español · [English](borrado-gestion-sica-openmaic-2026-12-13.en.md)**

Autor: Lucas Mateo Tabares Franco. Orden expresa de Lucas 2026-12-13 06:16 America/Bogota. Misión M-48.

## gestion-sica
- `iglm/gestion-sica` era el repo viejo, privado y archivado (legacy), distinto de `iglm/distrito-rio-pijao-morro-azul`, que sigue intacto (GET 200, privado, no archivado).
- Respaldo previo local con permisos cerrados en `~/workspace/respaldo-gestion-sica-borrado-2026-12-13/`: metadatos, ramas, 21 commits listados, árbol recursivo y contenido completo de `main` en `61ea45f460525ac51ed8f10474ab230a4847eea3` (97 blobs, 5153738 bytes, hash git blob verificado 97/97, manifiesto SHA256 `1b04e57afc7a25af83b00ede36674b399c10e87e202edfba96bd262675c52347`). Sin contenido privado en este documento.
- Borrado: DELETE HTTP 204; verificación posterior GET HTTP 404. Cuenta: 29 públicos, 8 privados.
- `buzon-eterno` no se borró; queda para revisar actualización aparte.

## OpenMAIC
- Fork `iglm/OpenMAIC`, padre `THU-MAIC/OpenMAIC`, sí es fork.
- Upstream se actualizó: fork estaba en `caa5b87eea5b3138db5141f780125910aa737265` y upstream en `7bb9782af9cfac8481d967d2140d5b81f53b9cbf`, 6 commits nuevos, 22 archivos, sin commits propios del fork.
- Commits: f2006d8a fix(chat) #2551, 7ad3f80d docs(changelog) #2547, 05241916 docs(skills) #2555, d0d6d64c fix(agent) #2553, 599620d0 fix(audio) #2556, 7bb9782a feat(audio) #2554.
- Aplicado a petición de Lucas con merge-upstream: fast-forward HTTP 200. Verificado: fork main = upstream main = `7bb9782af9cfac8481d967d2140d5b81f53b9cbf`, compare identical ahead 0 behind 0. Sin despliegue a producción.
