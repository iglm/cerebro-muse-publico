# Auditoría pydata — 29 repos — 2026-12-14

**Español · [English](auditoria-pydata-29-repos.en.md)**

Autor del método: Lucas Mateo Tabares Franco. Solo lectura hacia pydata: sin PR ni clones sin su palabra. Cero datos privados.

## Conteo verificado
29 repositorios por GitHub REST API (`GET /orgs/pydata/repos?per_page=100&type=all`, HTTP 200). Matriz completa: `pydata_auditoria_29_repos.json` (sha256 e1ee5be902c0709832679a6bcb5d62aff7cb28b786e7a72b143b82aa0075fb5a).

## Patrón xarray replicado
En xarray se hizo: fork de observación, análisis de arquitectura (core/indexes/backends/coding/computation/groupers/namedarray/plot/testing/typing), PR #12037 fusionado, #12068 aprobado, #12069 y #12070 abiertos, descarte de duplicados ya resueltos y de lo que exige diseño previo, texto público humanizado. Esa metodología se aplicó a los 29: inventario API, licencia, actividad, issues, pertinencia (datos, clima, series, finca, agentes) y veredicto por repo.

## Hallazgo central
No son 29 proyectos vivos: 8 de software activo + xarray-data + 20 restos históricos (tutoriales 2012–2019, sitios de conferencias, archivados).

## Qué clonar (priorizado, con palabra de Lucas)
1. sparse — fork observación, segundo frente natural tras xarray.
2. bottleneck — fork observación.
3. xarray-data — solo observación, no reutilizar sin verificar licencia.
xarray ya tiene fork iglm/xarray.

## Qué pasar a Go (conceptos, no librerías enteras)
| Concepto | Origen | Motivo Go | Complejidad |
|---|---|---|---|
| Alineación por etiquetas | xarray | binario único, concurrencia, campo sin Python | alta |
| Ventana móvil NaN-aware | bottleneck | CPU lluvia/cosecha con faltantes | media |
| Conectores precios/clima | pandas-datareader | red concurrente, CLI ligera | media |
| Datos dispersos | sparse | grillas con huecos eficientes | media |

Evaluación de lenguajes: Go para CPU/red/CLI; Python sigue en análisis exploratorio científico; Rust solo rendimiento extremo con más costo; Bash/jq pegamento.

## Veredicto corto
PR candidato: xarray (en marcha), sparse. PR fácil pertinencia baja: pydata-sphinx-theme. Observación: patsy (verificar licencia), pydata-google-auth. Descartar: numexpr por ahora y los 20 históricos.
