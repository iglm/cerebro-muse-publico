# Rule: respect Google policies in all work

**Español: [regla-politicas-google.md](regla-politicas-google.md) · English**

Date: 2026-12-11. Author: Lucas Mateo Tabares Franco.

From now on, all work by this house that has to do with Google respects all its policies. Missions keep producing; this rule changes how, it does not stop the work.

Context: an account used with Gemini was restricted and restored the same day after the official device security review with QR. The audit concluded that the risk was the usage pattern taught in texts, not code that called Google, and it was corrected with documented guards.

## Scope

Every Google/Alphabet service: Gemini, Gmail, Drive/Workspace, YouTube, Kaggle, Search, Maps, Android/Google Play, Google Cloud/Firebase, .edu accounts and student discounts. It also applies to any agent or third party acting for the house.

## Rules

1. **Official channel always.** Programmatic work goes through the official API, with our own credential and project quota. The consumer interface is for interactive human use.
2. **Without automating the consumer UI.** No agent operating the consumer web/app as a backend; no prohibited scraping; no shared cookies or sessions.
3. **Without evading limits.** No rotating accounts, keys or projects to add quota or dodge a 429/restriction; no new accounts to evade sanctions.
4. **Without evading protections.** No bypassing filters, CAPTCHA, identity verification or anti-abuse controls.
5. **Benefits only with real eligibility.** .edu and student discounts only if eligibility is legitimate and verifiable; never other people's educational credentials.
6. **When faced with a 429 or restriction: stop.** Pause, backoff, report with evidence and appeal only through the official channel. Never reroute to another identity.
7. **Protected credentials.** Outside repos, chats and logs; least privilege; review of third parties before reconnecting after an incident.
8. **Review before connecting.** Every new integration first reads the terms in force, with a written opinion and a verifier distinct from the producer. Ambiguity = conservative reading.
9. **Gradual reactivation** after any restored restriction, supervised.
10. **Document** each decision with date, official source and verdict.

## Verification

Whoever proposes an integration with Google does not approve it. Each delivery that touches Google declares service, channel used (human or official API), policy consulted and absence of UI automation, rotation or evasion. Without that declaration, it is not closed.
