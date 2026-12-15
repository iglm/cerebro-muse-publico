# Approved plan M-64 — security and backup (2026-12-13)

**Español: [plan-seguridad-respaldo-m64.md](plan-seguridad-respaldo-m64.md) · English**

Author: Lucas Mateo Tabares Franco. Approved by Lucas 2026-12-13
08:10 Bogotá. No key values in this document or in chat.

## Security — what only Lucas can do (his accounts)

Revoke/confirm revocation, in this order, and report "revoked"
without pasting any value:

1. Broad GitHub token pasted in Raquel's Telegram on
   2026-12-08: github.com/settings/tokens → revoke. (Lucas had
   said he would not revoke it; the approved plan reverses that.)
2. Real pypi.org token pasted in chat on 2026-12-12, marked
   burned with no confirmed revocation: pypi.org/manage/account/token
   → revoke. For M-39 generate a test.pypi.org-only token,
   literal user `__token__`, stored only on a secure page.
3. Consensus key exposed on 2026-12-10: burned, never use.
4. Shared Obsidian/web terminals password (2026-12-06):
   separate, one per service, stored in Vaultwarden.
5. Telegram bot token (2026-10-31): rotate with BotFather if the
   same one is still alive.

Permanent rule: chat = transparent glass. Keys only via
Vaultwarden, a secure page or `.env` loaded directly over SSH.
2026-12-13 scan for secret patterns in
gembridge-companion-go and respaldo-externo: 0 findings.

## External backup — outside Drive

- Cause: Drive quota exceeded since 2026-12-09 (~124 GiB used
  against 15 GiB); last healthy package in Drive 2026-12-08.
- Current package verified locally: respaldo-datos-servidor-
  2026-12-13.tar.gz, 1.139.105.357 bytes, sha256
  079d2d6154392135d4f577c02414cac742d5f38c0f5670c801422da7d6c62986
  (re-verified 2026-12-13 in a dry-run).
- Script ready: `subir-respaldo-externo.sh` (rclone or aws-cli,
  S3-compatible, checksum, verified dry-run). Credentials only
  via environment variables loaded over SSH/.env.
- Lucas's decision is missing (spending/credentials = brake per item):
  concrete destination — a cheap R2/S3 bucket or storage from the
  already-paid Hostinger plan — and loading its credentials via a secure path.
  With that, one run uploads the package and sincronia-cerebro-diaria
  is repointed: Drive only for light final deliverables.
- Nothing was deleted: local copies 09–13/12 kept.
