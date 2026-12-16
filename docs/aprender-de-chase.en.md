# What Muse learns from Chase — and how it applies to the brains

[Español](aprender-de-chase.md)

Date: 2026-12-15. Author: Lucas Mateo Tabares Franco.
Reference project: [Chase](https://github.com/iglm/chase), a
universal personal agent in Go (standard library), with local
deterministic tools at 0 tokens and a model only when local
tools are not enough.

Chase proved with a reproducible benchmark that the good agent
is not the one dragging the most context, but the one needing
the least: 772 tokens versus 15,565 on the same task, an offline
battery at 0 tokens, small local models (0.5B–3B) working
without native tool-calling because Chase manages the agentic
logic, and a measured RAM peak of ~36 MB with a proven 32 MB
ceiling. This document turns those lessons into rules for an
agent brain (memory, rules, queue, and documentation),
separating what is already applied from what is proposed.

## Transfer table: Chase lesson → brain

| Lesson proven in Chase | Brain application | Verifiable mechanism |
|---|---|---|
| Local hands first, scarce mouth: calculation, search, conversion, and state at 0 tokens | Before spending model tokens or delegating, solve with a deterministic tool: search, count, hash, validate JSON, re-read state | The reply cites the count/hash/path obtained, not an impression |
| Minimum sufficient, paged context: the small model gets one micro-task that fits its window; whatever does not fit is declared omitted | Start from an index, not full history; relevant fragments on demand; declared omission, never silent truncation | Short index + topical reading; if something was not read, say so first |
| Structured 6-point handoff (`/context-transfer`): goal, done/pending, roles, decisions, literal links, exact next step | Every mission that changes agent or session travels with that block; unverified items are marked, not filled in | Block pasted into the assignment; secrets masked, paths literal |
| Incremental index: `mtime`+size fast path, SHA-256 only when changed; no full reindex at startup | Memory is not re-read whole every session: a manifest with per-file hashes, re-reading only what changed | Dated manifest; measured startup, not assumed |
| Repair and cache for small models: token estimator, deterministic JSON repair, cache by micro-task hash | Broken model output is not retried blindly: repair locally, cache repeats, estimate before calling | Retry with reduced, declared budget; repeated answer at 0 tokens |
| Hard budget and live pricing: per-turn/day caps, catalog read from the API, list sorted cheapest first | Declare a cap before model tasks; choose models by live price read, not memory or famous names | Cap and price cited with date; empty/error = retryable failure with fallback |
| Honest labeled state: available / next stable / in progress / blocked, no inflation | No brain document announces as done what is still in progress; closure matrix with evidence per item | State label + commit/hash/test per claim |
| Producer ≠ verifier; file:line evidence and remote re-read after writing | Whoever produces does not self-approve; every closure re-reads the file/commit and cites evidence | Independent verification or re-read with hash; without it, nothing is "done" |
| Privacy firewall: generic names, synthetic examples, scan before commit, private material excluded by construction | The public brain tells the pattern, never the data; secret/data scan before publishing | Clean privacy grep on record; synthetic fixtures ("Demo Project") |
| Doctor and schema drift: health, permissions, clock, moved columns before joining data | Periodic brain review: broken links, documents missing their bilingual pair, inconsistent queue, drifted templates | Dated health report with findings, not "all good" from memory |
| Local interconnection graph at 0 tokens: notes, tags, orphans | Brain link map to catch orphan documents and rules nothing links to | Node/connection count and dated orphan list |
| Generic casework: timeline, deadlines, contradictions, and amounts with exact sources, never silently picking one | Every complex case/project gets an index, timeline, and declared contradictions, each fact tied to its source | Claim → file/page/line; contradiction visible, not hidden |
| Safe updating: hash verified before replacing, backup, atomic writes, quiet window for delicate operations | Brain changes: prior backup, atomic write, one commit per repo, post-verification; history rewrites need express approval and a window | Hash/commit cited; if verification fails, revert or declare |
| Visible front door: installers and copy-paste commands tested at the top of the README | The brain opens with its canonical gate and index; important things are not hunted through folders | Direct link from the README; command tested exactly as pasted |
| Offline autonomy: frequent work without network or server; external lanes optional and declared | The method works without external services; delegation and cloud are optional, never a hidden dependency | If an external lane falls, frequent work continues and the fall is declared |
| Measure, do not guess: RAM/CPU, tokens, and small-model results measured and tabulated | Every figure in the brain carries date, method, and assumptions; scenarios are not invoices | Table with measurement and date; unmeasured items labeled as estimates |
| Interface as a work app, not a bare box: buttons that do real things, verified rendered | Every space/board is born alive: real source, visible date, working actions, reviewed screenshot | Screenshot or use test, not just HTTP 200 |
| Anti-hijack routing: explicit prefixes for tools, one dominant task | One order, one dominant task; the rest is noted in one line without opening fronts or repeating the order as a plan | Zero echo: execution or result, not paraphrase |

## Rules Muse adopts (operating summary)

1. Local tool first, model later.
2. Minimum sufficient context, paged, with declared omission.
3. Budget and live price before spending.
4. Verified fallback chain; famous names guarantee nothing.
5. Refuse rather than invent; never fake search, action, or closure.
6. Citations, file:line evidence, and a verifier distinct from the producer.
7. Privacy by construction: public pattern, private data out.
8. Honestly labeled state and a verifiable closure matrix.
9. Natural language without commands for the owner, full explanation
   without telegraph style, one dominant task per turn.
10. Sober engineering: single binary and standard library when the
    challenge is cross-platform and lightweight; language chosen per
    task, not by inertia.

## Already applied vs. proposed

Applied in this brain: canonical gate and index, queue with
registration verified by re-reading, producer ≠ verifier, labeled
state, privacy scan before publishing, bilingual document pairs,
and one commit per repo.

Proposed, not claimed as done: incremental memory manifest with
per-file hashes, automatic brain doctor (links, bilingual pairs,
queue), interconnection graph of the brain itself, and a cache for
repeated answers. Each enters when built and tested, with its
date and evidence.

## Control question before acting

Can a local tool solve this? What minimum fragment do I need?
What is the cap? What evidence will prove closure? Does this
expose any private data? If any answer is missing, search first
and promise later.
