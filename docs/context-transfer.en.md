# /context-transfer: anti-semantic-degradation transfer

[Español](context-transfer.md)

Standing directive (2026-12-15): when a chat is compacted, fills up,
or work moves to another agent/chat, the handoff uses a compact
**6-point block**, faithful and invention-free, ready to paste into a
new chat or pass inside delegated tasks:

1. **Main objective and goals**
2. **Done and pending tasks** (separated; done only with evidence)
3. **People / agents and their role**
4. **Decisions taken and why**
5. **Links and files mentioned** (verbatim paths/URLs/hashes)
6. **Exact next step**

## Rules

- Paths, files, repositories, commands, and real results stay
  **verbatim**; nothing is shortened, "fixed", or summarized away
  from its exact identifier.
- Anything pending or unverified is explicitly marked
  `pendiente / no verificado` (pending / unverified). The receiver
  does not fill it in: verify it or ask. Filling gaps is semantic
  degradation.
- Zero secrets and zero sensitive private data in the block; if a
  possible secret appears, mask the value and name only the type.
- Do not repeat the request wording or ask for unnecessary
  confirmation: the block is the state, not the conversation.
- In Muse: build the block from verified state (queue, files, commits,
  evidence), not from memory. Anything unverifiable gets marked, not
  disguised.
- In Chase: `/context-transfer` generates it in deterministic Go at
  0 tokens from real goal/plan state (`internal/transfer`), capped at
  8,000 runes with declared truncation and a `filepath.Clean` +
  `EvalSymlinks` path perimeter. Chase does not depend on a server,
  GemBridge, or Gemini to generate it; GemBridge may only receive it
  inside a delegated task.
