# Live queue on GitHub: agent handover

Generic method (no operational data): the task queue lives in a private repo, not in chat, so any agent can take over if the previous one dies or is cut off.

- **Cadence:** mirror immediately on register, state change, checkpoint or close; heartbeat every 30 minutes only if the hash changed (no empty commits); remote verification after each mirror.
- **Artifacts:** full queue (JSON), human handover (Markdown: in progress/paused/blocked/pending + protocol) and manifest (hash, counts, next ID, time).
- **One commit** per mirror (Git tree), never file by file.
- **Handover:** read the queue, claim only pending/paused or in-progress without a recent checkpoint, S→M→L FIFO order, never step on a live lane, verify by re-reading and cite the exact ID.
- **Boundary:** operational data stays private; only the method is public. Abort on any credential pattern.
