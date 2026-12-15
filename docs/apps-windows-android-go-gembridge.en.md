# Windows and Android Apps in Go + GemBridge Possibilities

**Español: [apps-windows-android-go-gembridge.md](apps-windows-android-go-gembridge.md) · English**

**Author:** Lucas Mateo Tabares Franco · **Date:** 2026-12-13 · **Status:** capability proven on Windows and Android (signed APK M-84)

## What was proven

- **Windows in Go, without suffering compiling:** `gembridge-companion-go` v0.6.0 was cross-compiled from Linux/CI to a single-file Windows amd64 binary, without dependencies, and published as a downloadable Release: https://github.com/iglm/gembridge-companion-go/releases/download/v0.6.0/gembridge-companion-go-v0.6.0-windows-amd64.zip
- The ZIP includes the `.exe`, instructions, MIT license and SHA256. Gmail blocks executables/compressed files with an executable: the delivery route is a **GitHub Release with a direct link**, not an email attachment.
- Approved Windows developer account: it enables signing/publishing apps and reducing SmartScreen blocks. The account data is not stored in repos.
- **Catalog:** PDF with 100 Windows programs in Go that leverage the house's books and repos (10 families of 10), each with an existing base, user, functions, possible income and S/M/L effort. First recommended: Instalador Firmado Casa, GemBridge Companion Desktop, Biblioteca Lucas Mateo, Ácidos Húmicos Formulador and Café Costos Pro.

## Why Go for this

1. **Native cross-compilation:** `GOOS=windows GOARCH=amd64 go build` produces the `.exe` from Ubuntu or CI, without a Windows machine.
2. **Single binary:** no interpreter, no installing dependencies on the user's PC; copy and run.
3. **Standard library only when possible:** less attack surface, reproducible builds, simple CI (vet + tests + build + Release by `v*` tag).
4. **Same code, several outputs:** CLI, MCP server over stdio, always-on service and reusable core for Android.
5. **Iteration speed:** a book/repo idea becomes an installable program in the same cycle, with tests before publishing.

## Android (APK) with the same base

- The same Go logic can be packaged as an APK installable directly on the phone (sideload signed with one's own key) and, if decided, published later in a store.
- Routes depending on the app: Go core + thin native interface, or a cross-platform Go framework for shared Windows/Android UI.
- Rules: own keystore outside repos, always sign with the same key to be able to update, minimum permissions, private data never inside the APK or on GitHub.
- Status 2026-12-13: first companion APK (queue + library with search) created and signed v2/v3, verified with apksigner/aapt2 (M-84); only installing it on the phone and testing it in real use remains.

## Possibilities with GemBridge

GemBridge (work of mingzi206-gh, MIT license) is the main bridge; `gembridge-companion-go` (Lucas Mateo Tabares Franco, MIT) is the queue/missions companion. They are not the same and they complement each other:

| Piece | What it gives |
|---|---|
| Main local GemBridge (`uvx --refresh gembridge up`) | Files, terminal and PC tools; local interface and MCP Hub |
| Go companion registered in the MCP Hub | 47 `workflow_*` tools: queue, missions, leases, heartbeat, verification, queue summary and route health |
| Gemini Web connected via MCP | Manages the PC/server from the browser, without copy and paste, invoking the connector with `@` in a new chat |
| House server | GemBridge v0.12.0 + Go companion v0.6.0 in production, pairings intact |

Registering the companion on the PC: open GemBridge's local interface → MCP Hub → Add manually → Paste JSON, pointing to the `.exe` with its `--state-dir` and `--workspace`. Verification: the companion appears in the Hub with its 47 tools.

## What can be built on top

- **Signed Windows desktop:** desktop companion, offline book library, formulators and field calculators, house installer.
- **Field Android:** queue/missions in your pocket, library, technical sheets, visit capture and synchronization when back in signal range.
- **Agents with local hands:** Gemini or another MCP client operating PC files/terminal and the mission queue in the same session, with a verification gate and permissions by profile.
- **Sellable products:** each mature book/repo can come out as a signed Windows/Android program, with a GitHub Release and update by version.

## House rules for this route

1. Go by default for installable Windows/Android programs and services; Python remains for books, data, agronomy and PyPI packages.
2. No credentials, personal data or keystores in repos; signing and accounts outside the code.
3. Every publication with green tests, SHA256 and release notes; GemBridge credit and MIT license always visible.
4. Each GemBridge update is ported to the Go companion on par and verified before adopting.
5. Delivery of executables by Release/direct link, never by email attachment.

## Privacy

This document contains no emails, keys, tokens or third-party data. The developer account and signing keys are managed outside the repositories.
