# pydata Audit — 29 Repos — 2026-12-14

**Español: [auditoria-pydata-29-repos.md](auditoria-pydata-29-repos.md) · English**

Method author: Lucas Mateo Tabares Franco. Read-only toward pydata: no PRs or clones without his word. Zero private data.

## Verified count
29 repositories via the GitHub REST API (`GET /orgs/pydata/repos?per_page=100&type=all`, HTTP 200). Complete matrix: `pydata_auditoria_29_repos.json` (sha256 e1ee5be902c0709832679a6bcb5d62aff7cb28b786e7a72b143b82aa0075fb5a).

## Replicated xarray pattern
In xarray this was done: observation fork, architecture analysis (core/indexes/backends/coding/computation/groupers/namedarray/plot/testing/typing), PR #12037 merged, #12068 approved, #12069 and #12070 open, discarding duplicates already resolved and what requires prior design, humanized public text. That methodology was applied to the 29: API inventory, license, activity, issues, relevance (data, climate, series, farm, agents) and a verdict per repo.

## Central finding
They are not 29 living projects: 8 active software projects + xarray-data + 20 historical remnants (tutorials 2012–2019, conference sites, archived).

## What to clone (prioritized, with Lucas's word)
1. sparse — observation fork, natural second front after xarray.
2. bottleneck — observation fork.
3. xarray-data — observation only, do not reuse without verifying the license.
xarray already has the iglm/xarray fork.

## What to move to Go (concepts, not whole libraries)
| Concept | Origin | Reason for Go | Complexity |
|---|---|---|---|
| Label alignment | xarray | single binary, concurrency, field without Python | high |
| NaN-aware rolling window | bottleneck | CPU rain/harvest with missing values | medium |
| Price/climate connectors | pandas-datareader | concurrent network, lightweight CLI | medium |
| Sparse data | sparse | efficient grids with gaps | medium |

Language evaluation: Go for CPU/network/CLI; Python remains in scientific exploratory analysis; Rust only for extreme performance at higher cost; Bash/jq as glue.

## Short verdict
PR candidate: xarray (underway), sparse. Easy PR, low relevance: pydata-sphinx-theme. Observation: patsy (verify license), pydata-google-auth. Discard: numexpr for now and the 20 historical ones.
