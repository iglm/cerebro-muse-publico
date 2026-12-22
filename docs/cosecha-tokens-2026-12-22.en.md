# Harvesting token tools for our own work (2026-12-22)

Lucas Mateo Tabares Franco's order of 2026-12-22: whatever could be
harvested from the token-tool list for the agent's own work, stored in
the brains. Each repository was verified at the source the same day;
savings figures are each project's own claims, not house measurements,
and are cited as such.

## Verified evaluation

- **RTK** (github.com/rtk-ai/rtk, Apache-2.0 for the compressor; the
  separate proxy is BUSL-1.1 and is not adopted): a CLI proxy that
  compresses command output before the model reads it, claiming
  60–90% less output. Its own README warns that 90% less command
  output is not 90% less cost, because output is only part of input
  tokens, and estimates tokens as bytes/4. Useful promises: never
  blocks, never prints more than the command did, nothing hidden
  without saying where the full version is, exit code unchanged.
- **Headroom** (github.com/headroomlabs-ai/headroom, Apache-2.0):
  compresses tool outputs, logs, JSON and RAG chunks before the
  model, locally. Its seeded measurement declares 21–57% fewer input
  tokens across four agent scenarios and 90% or more on repeated
  JSON arrays and log lines, little on prose. Harvestable ideas:
  route by content type, preserve errors, anomalies and boundaries,
  and keep the original retrievable on demand (CCR).
- **Caveman** (github.com/JuliusBrussee/caveman, Apache-2.0): a
  concision skill plus a local CLI. The famous 65% covers output
  tokens only against an uninstructed baseline; against "answer
  concisely" its own count drops to single digits, and its rules cost
  input tokens. Harvestable: answer first, one idea per sentence,
  code and errors untouched, full prose back for safety and
  irreversible actions. Not harvestable toward Lucas: his immutable
  rule is complete sentences and zero telegraphic style; concision
  stays internal.
- **Context Mode** (github.com/mksglu/context-mode, Elastic License
  2.0, no code copied): processes large outputs in an isolated
  sandbox and indexes the original locally, returning only the
  summary or matching sections; it claims ~98% kept out of context
  in its benchmarks. Harvestable as practice, not code: big things
  are processed outside the context and only the answer enters.
- **TOON** (github.com/toon-format/toon, MIT, specification v4.4): a
  compact encoding of the JSON data model for prompts, tabular form
  for uniform objects, lossless round-trips; its benchmark declares
  ~42.6% fewer tokens than JSON at similar accuracy, and warns that
  compact JSON can win on deeply nested data.
- **Rustyard** (github.com/iglm/rustyard, MIT, fork): an app store and
  package manager for Rust applications with an MCP server for agents
  and an open registry. Harvestable: look for the right alternative
  before installing, verify checksums, and install only with the
  owner's confirmation.

## Practices adopted now

1. Large command or tool output is filtered before being read
   (errors and anomalies always, head and tail, repeats with counts),
   with a pointer to the original and before/after bytes declared.
   House filter at `~/workspace/cosecha-tokens-muse6/resumir-salida.py`,
   tested on 2026-12-22: 701 lines and 15,024 bytes summarized to 787
   bytes while keeping the real error; short outputs pass untouched.
2. Very large material is processed outside the context (grep,
   counts, aggregations in the terminal) and only the result with its
   evidence enters; the original stays on disk, re-read in slices.
3. Uniform tables sent to a model or between agents use a compact
   TOON-like tabular form when it truly saves; JSON still rules APIs,
   storage and contracts.
4. Internal concision: agent-to-agent reports lead with the answer
   and no filler; with Lucas, complete sentences always.
5. Every savings figure is measured at home before being claimed,
   declaring which part of the cost it touches: less output is not
   the same as a smaller bill.

## Left as a proposal

Installing RTK or Headroom as third-party binaries, a Context
Mode-style local index and a full TOON encoder: only if measurement
on real work shows the house practice falling short, with licence and
checksum verified and credentials untouched.
