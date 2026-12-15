# Permanent rule: open selection of the most efficient language on Ubuntu (2026-12-13)

**Español: [regla-seleccion-lenguaje-ubuntu.md](regla-seleccion-lenguaje-ubuntu.md) · English**

Author: Lucas Mateo Tabares Franco.

Before programming or rewriting a tool, script or process, choose the
language or tool available on Ubuntu that is most efficient for that specific
task, without choosing Python out of inertia. Measure execution speed,
memory/concurrency, ease of deployment and ecosystem already present in the
project. The choice is justified in 1-2 lines and executed in the same
cycle, without asking the author to choose or making long dissertations.

## Practical criteria

- **Go:** fast CLIs, processing of large files/folders/JSON/CSV,
  local queues and workers, automations on Ubuntu and simple-to-deploy
  binaries when Python falls short on speed or weight.
- **Rust:** maximum performance, fine memory/concurrency handling or
  critical tools where the compilation cost is worth it.
- **Python:** the project already lives in Python (PyPI packages, scientific
  or text libraries) or it is a short script with no relevant bottleneck.
- **Java, C/C++, Node/TypeScript, Bash/awk/jq or another:** when the repo's
  ecosystem, the platform or the task make it the most efficient option.

## Accompanying rules

1. Initiative for ideas + complete execution in the same cycle.
2. Permanent README standard in every repo created or modified.
3. Continuous persistence: idea, language decision and execution are recorded
   in the brain/memory and in the queue, without private data or credentials.

Per-piece brakes intact: spending, signing, sensitive topics, irreversible
deletion, keys/accounts, publishing to third parties and new repos still
need the author's express word.
