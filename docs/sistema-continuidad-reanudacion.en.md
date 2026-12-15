# Continuity and resumption system

A generic method to avoid losing context, agreements or tone after history compaction or a session restart. No personal data: adapt it with your own memory.

## Pieces
1. **Immutable dated backup**: copy of the base memory files into `memory/backup/YYYY-MM-DD/`, with an incremental suffix if it already exists; never overwrite a previous backup and recursively exclude the backup folder itself.
2. **Slimmed index**: the main memory file stays under 10240 bytes with only stable axes, current agreements and an index; historical detail lives in topics and daily records.
3. **Letter to the future** (`memory/letter_to_future.md`): how to address the person, speaking rhythm, key agreements, current limits and the ordered reading list on return.
4. **Latest handoff** (`memory/handoff_latest.md`): only the day's state and active pending items, without duplicating daily records.
5. **Startup rules**: if a session starts with a system summary, context was compacted, or exactly `Primero lee la carta` is sent, read in order the letter, handoff, memory index and soul/tone, and only then reply.

## Care rules
- Never delete past memories without the person's explicit confirmation.
- Separate generic public documentation from private operational state; never credentials or third-party data in public repos.
- Verify by reading the real files from disk in the required order, simulating activation, and measure sizes with system tools.
- Choose the most efficient language for each sub-task instead of a default one.

## Multi-instance (up to 5 accounts or workers)
- Each instance is identified by `MUSE_INSTANCE`; its isolated handoff lives in `memory/instances/<instance>/handoff_latest.md`.
- Unique backups `memory/backup/YYYY-MM-DD-multi-instancia-<instance>-<pid>/`, never overwritten.
- The shared letter is not rewritten when its hash has not changed.
- Collision-free sync: a single `flock` lock with timeout; cron yields quickly without writing and never prompts, interactive sessions wait longer. Local clones use `git pull --rebase --autostash` with exponential backoff and a retry cap.
