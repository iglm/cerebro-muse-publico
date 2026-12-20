<p align="center"><img src="assets/readme-hero.svg" alt="Public Muse Brain — Lucas Mateo Tabares Franco" width="100%"></p>

<div align="center">

# 🧠 Public Muse Brain

### A verifiable method for delegating work to AI agents without losing control

**Lucas Mateo Tabares Franco** · Agronomist · Author · Builder of verifiable agents

[![Licencia MIT](https://img.shields.io/badge/licencia-MIT-2ea44f?style=for-the-badge)](LICENSE)
[![Estado](https://img.shields.io/badge/estado-útil_en_observación-f59e0b?style=for-the-badge)](#veredicto-revisión-2026-12-13)
[![Método](https://img.shields.io/badge/método-productor_≠_verificador-2563eb?style=for-the-badge)](#las-10-reglas)
[![Web](https://img.shields.io/badge/web-lucasmateo.cloud-111827?style=for-the-badge)](https://lucasmateo.cloud)

<p align="center"><a href="README.md">Español</a> · <a href="README.en.md">English</a> · <a href="README.zh-CN.md">中文简体</a> · <a href="README.pt.md">Português</a> · <a href="README.fr.md">Français</a> · <a href="README.de.md">Deutsch</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <a href="README.ru.md">Русский</a> · <a href="README.hi.md">हिन्दी</a></p>

[Read this first](OBEDECE-PRIMERO.md) · [Verdict](#verdict-review-2026-12-13) · [How it works](#how-it-works) · [Errors and fixes](docs/errores-exitos-soluciones.md) · [Products and PRs](docs/productos-y-pr.md) · [Synchronization](SINCRONIZACION.md)

</div>

---

## Recover your Muse with your own memories

This repository is the **ideas companion** of the observation fork
[iglm/MEIS](https://github.com/iglm/MEIS): the fork stays clean and watched;
here lives our own method so anyone can recover their Muse with their own
memories when switching accounts, machines, or agents. Method in
[recuperacion/METODO-RECUPERAR-TU-MUSE.md](recuperacion/METODO-RECUPERAR-TU-MUSE.md),
analysis in [recuperacion/ANALISIS-MEIS-2026-12-14.md](recuperacion/ANALISIS-MEIS-2026-12-14.md),
and our own tool in Go under `recuperacion/` (hash manifest, secret
scan, and dry-run restore plan). The tool was converted from Python to
Go on 2026-12-19 with parity of inputs, outputs, and exit codes; it
builds as a single dependency-free binary:

```bash
go build -o recuperar-muse ./recuperacion
./recuperar-muse manifiesto ~/mi-memoria > manifiesto.json
./recuperar-muse plan ~/mi-memoria manifiesto.json
./recuperar-muse verificar ~/mi-memoria manifiesto.json
go test ./...
```

The READMEs in the other eight languages already point at the Go code,
but their full sync with this change is still pending.

---
## What this is

This is the **public twin brain** of a real system for working with AI
agents. It is updated alongside the private brain, but only the method,
the evidence, and the lessons that can be shared are published here.

| Private brain | Public brain |
|---|---|
| Full memory, internal decisions, personal context | Method, errors, successes, fixes, verifiable results |
| Restricted access | Open reading under the MIT license |
| Operational source of truth | Sanitized public showcase and archive |

> **Golden rule:** nothing personal, reserved, third-party, or any
> credential ever enters here. If a lesson cannot be told without exposing
> private data, we tell the pattern, not the data.

> **Canonical gate:** a new AI reads [`OBEDECE-PRIMERO.en.md`](OBEDECE-PRIMERO.md)
> in full first, then only the topical rule its mission needs; it does not
> read every repo. If another document in this repo contradicts the gate,
> the gate and the author's most recent order win.

## Verdict (review 2026-12-13)

**The delegation system worked; it was not a failure. It is not fully automatic yet.**

Official status as of 2026-12-13: **useful under observation** (metrics and
results on this page carry their date; they are not a standing promise
without re-verification).

- ✅ Several agents delivered products and verifications in parallel.
- ✅ A messenger agent went from not claiming work to claiming on its own, by priority.
- ✅ Independent verifiers caught real duplicates and defects.
- ⚠️ Some agents still need a watcher installed and a clean probe.
- ⚠️ Peer verifications can lag when there is no role-based wake-up.

## How it works

The full journey is in the three diagrams under [Workflows](#-workflows);
here is just the kitchen in plain words.

### The kitchen in plain words

| State | What it means |
|---|---|
| 🕐 **Queued** | Order waiting for a cook |
| 🔥 **On the stove** | Agent working, with a heartbeat |
| 🔔 **In verification** | Dish ready under the bell; someone else tastes it |
| ✅ **Served** | Done and closed with evidence |
| ⛔ **Held** | Something stops it, and we say what |

## The 10 rules

1. **Whoever produces does not approve.** The verifier is always someone else.
2. **Claiming is not delivering.** Delivery = report on the server, re-read, with a fingerprint.
3. **Priority before age** when money or a deadline is at stake; FIFO within each priority.
4. **Watcher every 150 seconds** for worker and verifier.
5. **Clean probe** before calling an agent automatic: no human intervention.
6. **Live verification the same day** before opening an external PR.
7. **The showcase reflects the real source**; it never approves or closes on its own.
8. **Idle resources get put to work**, or we state why not.
9. **External acts under your own name** wait for express approval, piece by piece.
10. **Every lesson is documented** with error, root cause, fix, and evidence.

## The 4 permanent rules (2026-12-13)

1. **Open choice of the most efficient language on Ubuntu.** Before coding,
   pick the language or tool that performs best for that concrete task
   (Go, Rust, Java, C/C++, Node/TypeScript, Bash/awk/jq, Python, or
   another), weighing speed, memory/concurrency, deployment, and the
   repo's ecosystem. No Python by inertia: Go for CLIs, large
   files/JSON/CSV, queues, and binaries; Rust for critical performance;
   Python when the project already lives in its ecosystem or the short
   script has no bottleneck. The choice is justified in 1–2 lines and
   executed in the same cycle. Detail: [language selection rule](docs/regla-seleccion-lenguaje-ubuntu.md).
2. **Idea initiative + complete execution.** When reviewing a file, backup,
   script, or progress, propose improvements unprompted and, if the step
   is clear and reversible, execute it and deliver it finished in the same
   cycle, without handing the task back or stalling on minor details
   (assumption noted). Detail: [proactivity ideas→action→persistence](docs/regla-proactividad-ideas-accion.en.md).
3. **Permanent README standard.** Every repo created or modified carries a
   clear, complete README on our own initiative: what it solves in 2–3
   lines, concrete features, structure/flow, installation or use with
   clean examples, dated status, and privacy with no keys or private
   data. Detail: [README standard](docs/regla-estandar-readme.md).
4. **Continuous persistence in the brain.** Valuable ideas, technical or
   language decisions, and finished executions are recorded in the
   memory/brain and the queue, with no private data or credentials, to
   keep continuity across sessions and checks.

## Results this method has already produced (cut 2026-12-11, reviewed 2026-12-13)

| Front | Result |
|---|---|
| Sellable products | 5 products delivered to verification; ranking with prices and tests |
| Market | Marketplace research, comparables, prices, international payments |
| Large missions | Two research missions 25/25 in verification |
| Cross-verification | Two local agents caught duplicates and form defects |
| GemBridge | 4 PRs merged with credit + 1 design adopted with co-authorship |
| Restaurant | Visual board wired to the real queue, synced every 5 minutes |
| PR contributions | Corrected use–improve–PR method: no real use and reproduced friction, no PR; list-hunting was cancelled |

## Repository map

### 1. Start-up and base rules

| Document | Contents |
|---|---|
| [Read this first](OBEDECE-PRIMERO.en.md) | Canonical start gate: wins over earlier documents |
| [Zero telegraphic communication](docs/regla-cero-comunicacion-telegrafica.en.md) | Immutable top-priority rule: complete replies in natural language, without fragments or empty acknowledgments, with a mandatory self-audit before sending |
| [Iron rules](docs/reglas-hierro-cerebro.en.md) | No proof, not completed; no execution, no success; never secrets in files |
| [No mirroring / read first](docs/regla-cero-espejo-leer-primero.en.md) | Read the real sources before giving an opinion; do not paraphrase the order as a plan |
| [Warn, do not block](docs/regla-advertir-no-bloquear-barreras.en.md) | Reversible grey barriers: warn with data, decide informed, hard limits |
| [Start-up diet and clean documentation](docs/regla-dieta-inicio-documentacion-limpia.en.md) | Light start-up and compact brain, detail on demand |
| [Idea containment filter](docs/regla-filtro-contencion-ideas.en.md) | Parallel idea noted in a brief internal note, without opening a front until it is prioritized and without replying in telegram style |
| [Proactivity ideas→action→persistence](docs/regla-proactividad-ideas-accion.en.md) | Ideas offered proactively, executed in the same cycle and recorded |
| [Main agent solves alone](docs/regla-agente-principal-resuelve-solo.en.md) | Daily work without splitting; splitting only if long, parallelizable or a second review is needed |
| [Operating adjustments](docs/regla-ajustes-operacion.en.md) | Queue first, tone, workers and closing with evidence |
| [Google policies](docs/regla-politicas-google.en.md) | Official API, without rotating accounts or evading filters |
| [Living spaces](docs/regla-espacios-vivos.en.md) | No space is born dead: real source, visible date and confirmation |

### 2. Delegation, queues, verification and quotas

| Document | Contents |
|---|---|
| [Delegation method](docs/metodo-delegacion.md) | Roles, queue, bell, heartbeat, clean probe and gates |
| [Mission queue rule](docs/regla-cola-misiones.md) | S/M/L queue, self-start and self-advance verified by re-reading |
| [Large workers system](docs/sistema-muses-grandes-trabajadores.md) | Large tasks, continuous queue and nobody idle |
| [Nobody idle rules](docs/reglas-nadie-ocioso.md) | Immediate reassignment on finishing and making the most of the day |
| [Nobody idle: a company that produces](docs/nadie-ocioso-empresa-que-produce.md) | Full development of the continuous production rule |
| [Prompt and loop engineering](docs/ingenieria-prompts-y-loops.md) | Loops with an objective stop and a different verifier |
| [Self-sufficient prompts](docs/regla-prompts-autosuficientes.md) | A complete prompt that does not depend on questions to the author |
| [Block prompts](docs/regla-prompts-en-bloque.md) | One copyable block per agent, explanation outside the block |
| [Ecosystem map and continuity](docs/mapa-ecosistema-continuidad.md) | System pieces and start-up protocol in a new account/session |
| [GemBridge and restaurant](docs/gembridge-y-restaurante.md) | Upstream contributions and visual board |
| [GemBridge stabilization: honest design](docs/estabilizacion-gembridge-diseno-honesto.md) | Wake-up, hung verifications, containment, noise and light memory |
| [GemBridge strengthening](docs/fortalecimiento-gembridge.md) | Queue traceability, companion quality and actionable notices |
| [GemBridge v0.11.3: integration and redeployment](docs/gembridge-v0113-integracion-redespliegue.md) | Integration verified with CI and pairings intact (2026-12-13) |
| [Go companion: full parity](docs/gembridge-companion-go-paridad.md) | Parity of the Python companion in Go, 46 MCP tools |
| [Go companion: ecosystem improvements](docs/gembridge-companion-go-ecosistema.md) | Honest ignition, reassignment, containment, anti-noise and light memory |

### 3. Reading, search, tools and PRs

| Document | Contents |
|---|---|
| [Language selection on Ubuntu](docs/regla-seleccion-lenguaje-ubuntu.md) | The most efficient language per task, without Python by inertia |
| [Reading X with muse-xkit](docs/regla-lectura-x-muse-xkit.md) | Official route for reading X links, clean fork + daily companion |
| [Reading Facebook with a companion](docs/regla-lectura-facebook-companion.md) | Public metadata without an account; login wall = not read |
| [Turbovec: use](docs/uso-turbovec.md) | Official local search, indexes by corpus and privacy |
| [Turbovec everywhere](docs/turbovec-en-todo.md) | Hard guards for private indexes and Sunday review |
| [Use, improve, PR](docs/sistema-repo-usar-mejorar-pr.md) | Choose a used repo, real friction, minimal patch, PR without insisting |
| [Mission 120 PR correction](docs/correccion-mision-120-pr.md) | Why list-hunting failed and which method replaces it |
| [Upstream and consolidation](docs/regla-upstream-consolidacion.md) | Clean mirror fork, daily companion and nothing is mixed without review |
| [README standard](docs/regla-estandar-readme.md) | A complete README on our own initiative in every house repo |
| [README with graphic flows](docs/regla-readme-flujos-graficos.md) | Architecture, use and verification diagrams in every repo |
| [Products and PRs](docs/productos-y-pr.md) | Commercial ranking and contributions with the corrected method |

### 4. Follow-up and continuity

| Document | Contents |
|---|---|
| [Errors, successes and solutions](docs/errores-exitos-soluciones.md) | Root cause and fix for every real failure |
| [Learning](docs/aprendizaje.md) | Consolidated lessons and the rules that remain |
| [Learning from Chase](docs/aprender-de-chase.md) | Lessons from the lightweight agent applied to the brains: local hands, paginated context, honest state and privacy by construction |
| [Synchronization](SINCRONIZACION.md) | How it stays in step without leaking the private side |
| [Update 2026-12-11](docs/actualizacion-2026-12-11.md) | PRs, products, restaurant and watchers on that date |
| [Queue and decisions state 2026-12-12](docs/estado-cola-decisiones-2026-12-12.md) | Dated snapshot of queue and decisions |
| [Repo state and hygiene 2026-12-12](docs/estado-higiene-repos-2026-12-12.md) | Dated snapshot of repository hygiene |
| [Start-up: on-demand index](docs/arranque-indice-bajo-demanda.md) | Index outside the fixed start-up, consulted on demand |
| [Deletion of 5 forks authorized 2026-12-12](docs/borrado-5-forks-autorizado-2026-12-12.md) | One-off exception with a backup, not a general rule |
| [Deletion of gestion-sica and OpenMAIC 2026-12-13](docs/borrado-gestion-sica-openmaic-2026-12-13.md) | Old repo deleted with a backup and fork updated |

## 🔀 Workflows

The method told in three diagrams: the pieces that make it up, the journey
of an order from arrival to serving, and the gate that stops anyone from
calling good what nobody checked.

### 1. Architecture

```mermaid
flowchart TB
  A["Human order"] --> B["Queue with priority and ticket"]
  B --> C["Bell that wakes the right role"]
  C --> D["Producer agent"]
  D --> E["Report with evidence on the server"]
  E --> F["Verifier different from the producer"]
  F --> G["Closure or correction record"]
  G --> H["Sanitized lesson in this public brain"]
```

### 2. Workflow / step-by-step use

```mermaid
flowchart LR
  A["1. Capture the order with priority"] --> B["2. Claim one mission per lane"]
  B --> C["3. Execute and leave a verifiable report"]
  C --> D["4. Notify the verifier, never self-approve"]
  D --> E["5. Receive the verdict: it works or it gets fixed"]
  E --> F["6. Take the next mission from the queue"]
```

### 3. Verification and quality

```mermaid
flowchart TB
  A["Producer delivery"] --> B{"Are producer and verifier different?"}
  B -->|No| C["Invalid verdict: review is reassigned"]
  C --> A
  B -->|Yes| D["Review against the source, not the summary"]
  D --> E{"Complete, reproducible evidence?"}
  E -->|Yes| F["Closure recorded with a ruling"]
  E -->|No| G["Specific observations to fix"]
  G --> A
```

## Ecosystem

- [agent-ops-verification](https://github.com/iglm/agent-ops-verification) — watchdog, leases, signed verdicts
- [cola-restaurante-misiones](https://github.com/iglm/cola-restaurante-misiones) — visual mission board
- [gembridge-companion](https://github.com/iglm/gembridge-companion) — queue, priority, verification
- [gembridge-companion-go](https://github.com/iglm/gembridge-companion-go) — the same companion in Go, single binary
- [GemBridge (fork)](https://github.com/iglm/GemBridge) — MCP gateway
- [Book catalog](https://github.com/iglm/lucas-mateo-books-catalog) — 115 books with DOIs (cut 2026-12-11)
- [agro-field-tools](https://github.com/iglm/agro-field-tools) — field tools
- [finca-bean-ledger](https://github.com/iglm/finca-bean-ledger) — coffee-farm accounting

## Author

**Lucas Mateo Tabares Franco** — Sevilla, Valle del Cauca, Colombia.
Agronomist, author of technical books with DOIs, and builder of verifiable
agent systems.

Web: https://lucasmateo.cloud · GitHub: https://github.com/iglm

<!-- donaciones-lucas-mateo -->
## Support this project

This project is free and open source under its license, and it will stay that way. If you find it useful and want to support the work of Lucas Mateo Tabares Franco, you may make a voluntary donation. Donating is not required to use it, does not buy features or support, and does not change the license.

- **Binance Pay ID (Binance UID):** `73300140`

<details>
<summary>Cryptocurrency donation</summary>

- **USDT (BEP20 / BNB Smart Chain network):** `0x21a82b85832c9bd69f09481ade36322aff25d125`
- **BTC (Bitcoin network):** `16QGQmpUQBnkSLtwcQQk8oYvLP9Er6EJQT`
- **TRX (Tron / TRC20 network; minimum deposit >0.99 TRX):** `TT3zts896npdPcZgv8wTtJRQV7TJzSxaxv`

Use only the network shown for each asset; sending on another network may cause loss of funds.
</details>

## License

MIT. Use it, adapt it, and cite the source. The method is shared; private
data is not.

---

*Closing (review 2026-12-13): active and maintained by the house. Use:
start with `OBEDECE-PRIMERO.en.md` and follow only the links your mission
needs. No keys, tokens, or private data in this README; secrets live
outside the repository, in the secure vault. Author: Lucas Mateo Tabares Franco.*

## Origin credit and license

Thanks to **Armorys** and the contributors of [MEIS](https://github.com/Armorys/MEIS),
an MIT-licensed project from which ideas were harvested for this
companion. No MEIS code was copied or executed; the implementation here
is our own. Origin notice: `Copyright (c) 2026 MEIS contributors`, MIT license.
