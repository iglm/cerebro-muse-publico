# harness2: fork and PR — verdict 2026-12-14

Lucas asked whether deleting the `iglm/harness2` fork was necessary and suggested a PR to `google-research/harness2`.

- Fork identical to upstream: main `6868817518876de8fd170c6a8354daca273b6191`, 1 branch, 0 own commits, 0 own PRs/issues/tags/releases. Verified by producer and a separate verifier via API, compare `identical` both ways.
- Deleting it is technically safe and loses no evidence (the Propose–Probe–Compose harvest already lives at home), but it is not necessary: it can stay as a cost-free radar and be re-forked if ever needed. It was not deleted: deleting a repository needs Lucas's express word.
- PR to harness2: not for now. No real use or own reproducible friction, upstream has 223 open items with duplicate PRs (e.g. issue #241 already has PR #242), and CONTRIBUTING requires signing the Google CLA, Lucas's personal decision.
- Reopen condition: real use, reproducible friction with no open PR, and CLA signed; then a minimal patch with tests and a PR without insisting.


## Update 2026-12-14 — fork deleted

At the owner's express order, the harness2 observation fork was deleted (DELETE HTTP 204, verification GET HTTP 404). The Propose–Probe–Compose method is already applied at home with our own code, so no evidence was lost. If an upstream PR is ever justified, it can be forked again.
