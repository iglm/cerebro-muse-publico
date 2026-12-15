# GemBridge companion Go: full parity (M-42, 2026-12-13)

**Español: [gembridge-companion-go-paridad.md](gembridge-companion-go-paridad.md) · English**

- Order from Lucas (2026-12-13 05:39 America/Bogota): import the whole Python companion into `gembridge-companion-go`, now.
- Independent public repo: https://github.com/iglm/gembridge-companion-go
- Commit v0.2.0: `5617ca8cb4df45a210f30a48234a6f6450841580` (parent `905f7c01f76f3bd3b13b756bf7b63a8f5e5eafea`); 68/68 files byte-identical local/remote by blob hash.
- Scope: parity with `iglm/gembridge-companion` Python v0.5.1; MCP JSON-RPC 2.0 server over stdio with 46 `workflow_*` tools, same names/descriptions/schemas/read-write-mixed modes; mission queue schema v2 with delivery gate and a different verifier; zero-wait delegation; quotas; context/checkpoints/CSV; batch/quality/inspector; ops patterns/runtime; templates and blocker inbox; Python companion docs in `docs/companion-python/`.
- Implementation: Go, standard library only, single binary. CLI: MCP server by default with `--state-dir`/`--workspace` (env `GEMBRIDGE_COMPANION_HOME`/`GEMBRIDGE_COMPANION_WORKSPACE`), `version`, synthetic `demo` and `context`.
- Local verification: `gofmt -l` clean, `go vet ./...` OK, `go test -count=1 ./...` OK in 18 packages with tests (102 Test functions), build OK, `version` = 0.2.0, MCP smoke initialize/tools-list=46/synthetic tools-call OK.
- CI GitHub Actions: run `49100339282` completed success on the v0.2.0 commit: https://github.com/iglm/gembridge-companion-go/actions/runs/49100339282
- Credit: GemBridge is the work of mingzi206-gh (MIT); companion by Lucas Mateo Tabares Franco. It is kept up to date with the original branch through review, porting and verification.
- Boundary: GemBridge production and pairings intact; no credentials or private data in the repo; scan for local paths/IPs/emails/token patterns with no findings.
- Safe test: build and run with your own temporary `--state-dir` and `--workspace`; do not point at production without an express order from Lucas.
