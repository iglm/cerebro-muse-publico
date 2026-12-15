# Audit of young AI-agent repositories (2026-12-15)

Reusable method for finding useful PRs without spam:

1. Search via API: agent/MCP topics, created in the last ~6 months,
   pushed in the last week, 50-5000 stars, permissive license.
2. Filter by approachable size and a domain the house masters
   (Go/Python/TypeScript, CLI/MCP, agent memory, data).
3. Check duplicates live before touching code: in this pass, 4 of 6
   attractive issues already had a PR opened the same day.
4. Reproduce the flaw with a test that fails before the fix; change only
   the scoped file the issue allows; add hermetic tests.
5. Prepare the full PR package (title, humanized description, files,
   reproduction, verification) and open it only with express approval
   per piece.

Pass result: 59 unique candidates, 8 evaluated in depth, 2 PRs prepared
and verified locally in a Go agent-memory repo (BOM in JSON readers,
undecoded file:// URIs, ignored string timestamps, unnormalized env
paths). One pre-existing suite failure when running as root was
documented, not hidden.
