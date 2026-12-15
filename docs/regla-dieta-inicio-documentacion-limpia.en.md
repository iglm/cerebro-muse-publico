# Startup diet and clean documentation

**Español: [regla-dieta-inicio-documentacion-limpia.md](regla-dieta-inicio-documentacion-limpia.md) · English**

## Startup diet
- Fixed startup files: maximum 40000 bytes in total and 0 truncations when injecting.
- They must always enter complete: S/M/L queue, auto-start/auto-advance, zero mirror/read first and anti-false-record.
- If a fixed file grows, history passes to on-demand query memory and a brief pointer remains.

## Automatic clean documentation
At each mission closure, decision change or operating adjustment, update the brain compactly: only rules in force, queue/decision state and evidence paths/hashes. Never giant logs, raw JSONL or massive dumps. Report verified file and commit; without an updated brain, the task is not closed.

## Weekly routine every 7 days
- Fixed interval: every 7 days, defined by the user; do not change it without his order.
- Trigger: existing native checklist; without external scripts or new crons. The date of the last audit lives in the checklist line.
- Read-only audit in one pass: state of the mission queue, dirty or unpushed clones, size of fixed startup files (goal ≤40000 bytes, 0 truncations) and clean synchronization with both brains.
- Fixed exclusions: do not delete repos, do not publish, do not redeploy production, do not touch legal/personal topics without an order, do not create new repos.
- Approval only for decisions, deployments or changes outside exclusions.
