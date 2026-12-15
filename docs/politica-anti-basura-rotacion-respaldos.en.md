# Anti-garbage policy: backup rotation and budget

**Español: [politica-anti-basura-rotacion-respaldos.md](politica-anti-basura-rotacion-respaldos.md) · English**

Timestamped backups without pruning grow infinitely: in a
real case they reached 428 files and ~347 MB against a live queue
of ~1.2 MB. Rule: keep 20 recent + 1 daily for 14 days +
1 weekly for 8 weeks; the excess is archived compressed with a
SHA-256 manifest re-read and verified before retiring
originals. Pruning runs after each save and is configurable by
environment. A weekly size check with thresholds warns only if
something is exceeded; within budget, silence. The sole copy and
the live file are never deleted.
