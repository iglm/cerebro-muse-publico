# Using turbovec: local semantic search with fork + companion

**Español: [uso-turbovec.md](uso-turbovec.md) · English**

turbovec is a local vector index (Rust, Python bindings, MIT)
for searching embeddings compressed to 2 or 4 bits per dimension without
sending the data to an external service. With a farm example: if
you have thousands of index cards in a storeroom, turbovec is the fast index
at the door to find similar cards without opening box by box.
It does not get new documents; it searches within what you already keep.

## Fork + companion strategy

- The fork is the clean mirror of the original project, to receive
  updates and prepare patches that return as a pull request.
- The own companion is the one used daily, because it has the
  house improvements: metadata with DOI, filters by topic and language,
  separate indexes per corpus, privacy guards, real local
  embeddings, exact reranking after quantized preselection and
  recall auditing against exact search.
- Every Sunday night the forks with companion are reviewed so as
  not to fall behind: update, integrate what is useful, verify tests.

## Use

One index per corpus, never mixed: catalog of books and
articles with DOI, rules and methodology of an agent brain,
field records of an agricultural district and work reports.
Results measured on a real catalog of 14.842 articles:
recall@10 of 0,9667 against exact search, mean latency of
0,39 ms and index of 3,47 MB against 22,80 MB in float32. With
real local embeddings and exact reranking, a deterministic
sample reached recall@10 of 1,0000.

```python
from turbovec_companion.catalog import load_catalog, CatalogIndex
rows = load_catalog("articulos.csv")
idx = CatalogIndex(rows, dim=384, bit_width=4)  # solo 2 o 4 bits
idx.search("ácidos húmicos en café", k=10, tema="cafe")
idx.audit(["sigatoka negra en plátano"])
```

## Rules

| Rule | How it is complied with |
|---|---|
| Without proof there is no completed | Recall, latency and sizes measured against exact search |
| Producer ≠ verifier | Independent review before publishing |
| Clean fork, living companion | Fork for updates; companion for daily use |
| Issue before PR | Each upstream's CONTRIBUTING is respected |
| Privacy by design | Private corpora only local, without embedded personal data |
| No secrets in files | Only public metadata in what is published |

Author: **Lucas Mateo Tabares Franco**. MIT license.
