# Quality rule — README with workflow diagrams

**Español: [regla-readme-flujos-graficos.md](regla-readme-flujos-graficos.md) · English**

**Order from Lucas Mateo Tabares Franco, 2026-12-11:** every repository of his, already made or yet to be made, carries a graphical and professional README with workflow diagrams, at the visual level of the reference READMEs of the MCP ecosystem (without copying anyone else's text or code).

## Minimum standard per repo

1. **Cover:** own hero SVG, title, one-line description, badges (license, status/CI, language or version) and full author when applicable.
2. **Three mandatory Mermaid diagrams** in the `## 🔀 Flujos de trabajo` section:
   - **Architecture:** pieces and how they connect.
   - **Workflow / use:** step by step from input → process → output, with decisions and blockages.
   - **Verification and quality:** who verifies (distinct from the producer), evidence, tests and correction path.
3. **Clear tables:** pieces, commands or paths, and status; no untranslated codes on the main face.
4. **Real use:** installation/startup, minimal example and honest limits (`[por verificar]` for what is not checked).
5. **Intact links:** relative links verified against the tree; external ones only to own destinations or cited with credit.
6. **Boundary:** no secrets, no reserved case, no third-party/client data in public repos; forks keep upstream credit and their README is not contaminated if they are PR campaign forks.
7. **Silence:** notifications ignored before the first change in each new repo.
8. **Render verification:** remote byte-by-byte re-reading, diagram count and opening the page to confirm hero, badges, Mermaid and tables are visible.

## Base Mermaid template

```mermaid
flowchart LR
  A["📥 Input"] --> B["⚙️ Process"]
  B --> C{"Separate verification?"}
  C -->|Approves| D["✅ Output with evidence"]
  C -->|Corrects| B
  B -->|Blockage| E["⛔ Declared blockage"]
```

## Closing checklist

- [ ] Hero + badges + full author
- [ ] 3 Mermaid diagrams (architecture, flow, verification)
- [ ] Tables and usage example
- [ ] Relative links verified, zero missing
- [ ] Render opened and seen on GitHub
- [ ] Notifications silenced
- [ ] No secrets or private data in public

## Total scope — Lucas's order, 2026-12-11 07:36 Bogotá

> "All my public and private repos have to have those standards."

- Applies to **every own repo, public or private**, made or yet to be made, including `lucasmateo-web`.
- In sensitive private repos (client, third-party data, restricted archive) the README carries the full graphical standard but with a **generic** description: architecture and flows without personal data, without secrets and without exposing the content; the repo stays private.
- Sole exception: PR campaign forks in other people's repos (`requests`, `servers`, `xarray`), whose upstream README is not touched so as not to contaminate the pull request; they remain silenced.
- Verification 2026-12-11: 20 own repos up to standard (hero SVG, 4 badges, ≥3 Mermaid, workflows section, full author), 3 campaign forks intact, 23/23 notifications ignored.
