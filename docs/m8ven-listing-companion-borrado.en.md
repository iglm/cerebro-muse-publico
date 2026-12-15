# M8ven indexed the already-deleted Python companion (2026-12-13)

**Español: [m8ven-listing-companion-borrado.md](m8ven-listing-companion-borrado.md) · English**

## Verified fact

- M8ven Trust Index published the `iglm/gembridge-companion` listing (grade C,
  "Emerging", no worrying findings) from the Python code read on
  2026-12-09.
- That repository was deleted by order of Lucas Mateo Tabares Franco on
  2026-12-13 and GitHub's public API returns 404 for
  `iglm/gembridge-companion`.
- The current successor is `iglm/gembridge-companion-go` (Go, MIT), in production
  v0.9.0 on 2026-12-13, with 48 `workflow_*` tools.

## Correction path at M8ven

- Disputing findings requires claiming the listing (publisher claim/login);
  no account was connected and no credentials were given.
- The public no-login path the site itself announces for repos that no longer
  exist is to write to `support@m8ven.ai`.
- Text ready to send (draft in Gmail, not sent without Lucas's approval
  of the exact text):

> Subject: Please remove/update listing iglm/gembridge-companion — repository deleted, successor is iglm/gembridge-companion-go
>
> Hi M8ven team,
>
> Your Trust Index listing for iglm/gembridge-companion
> (https://m8ven.ai/mcp/iglm/gembridge-companion) is based on the old Python
> repository, which I deleted on 2026-12-13. GitHub's public API now returns
> 404 for that repository.
>
> The maintained successor is iglm/gembridge-companion-go
> (https://github.com/iglm/gembridge-companion-go), a Go MCP server with 48
> workflow_* tools, currently v0.9.1.
>
> Please remove the stale listing or update it to point to the successor
> repository. I am not claiming the listing or connecting any account at this
> time.
>
> Thanks,
> Lucas Mateo Tabares Franco (github.com/iglm)

## Improvement applied in the Go companion (v0.9.1)

M8ven's suggestion was valid: tool annotations were missing.
Since v0.9.1 the 48 tools declare `readOnlyHint`,
`destructiveHint`, `idempotentHint` and `openWorldHint` as explicit booleans
according to their real behavior (32 read, 5 destructive,
only `workflow_queue_brief` can go out to the network with its optional route probe).
The `TestToolAnnotationsComplete` test enforces this in CI. Production remains on
v0.9.0 until the next verified redeploy.

## Update M-110 (2026-12-13)

Email sent to support@m8ven.ai on 2026-12-13 14:55:49 America/Bogota by Lucas's order, verified in Sent and with no immediate bounce found. Subject: Please remove/update listing iglm/gembridge-companion — repository deleted, successor is iglm/gembridge-companion-go. A reply from M8ven is awaited.
Complementary email M-111 sent on 2026-12-13 14:56:24 America/Bogota explaining the move to Go: single binary with no dependencies, simple server/Windows deployment, concurrency/performance, typing/tests/CI, safe persistence and rotation, functional parity and v0.9.1 with MCP annotations.
