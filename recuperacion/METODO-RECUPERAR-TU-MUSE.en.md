# Recover your Muse with your own memories

**Español: [METODO-RECUPERAR-TU-MUSE.md](METODO-RECUPERAR-TU-MUSE.md) · English**

Public method by **Lucas Mateo Tabares Franco**. This repository is the
ideas companion of the observation fork
[iglm/MEIS](https://github.com/iglm/MEIS) (upstream
[Armorys/MEIS](https://github.com/Armorys/MEIS), MIT): the fork stays clean
and watched; here lives our own method, with our own code and text.

## The idea

A Muse is not just the model: it is the model **plus your memory** — who
you are, how you want to be spoken to, what you decided together, which
errors not to repeat. If you switch accounts, machines, or agents, you do
not start from zero: you carry your memory with you and the new Muse
adopts it with verification.

## The 6 phases

1. **Back up before touching.** The new Muse is backed up exactly as it
   is. Without a verifiable backup there is no restore.
2. **Hash manifest.** The whole memory folder is inventoried with SHA-256
   per file (`recuperar-muse manifiesto`). What is not in the manifest
   does not get restored.
3. **Secrets stay out.** The scan flags key and token patterns. Secrets
   **never** travel inside the memory: they are reconnected through each
   service's secure route.
4. **Identity first.** First who the person is and how they want to be
   treated; then memory, decisions, and working rules.
5. **Hash-by-hash verification** against the manifest
   (`recuperar-muse verificar`). A different hash stops the process.
6. **Control test.** Three questions whose answers exist only in the
   restored memory. Three correct answers = Muse recovered. One failure =
   revert to the phase 1 backup and diagnose, without faking success.

## What was taken from each house

| From MEIS (idea, not code) | From this brain (our own method) |
|---|---|
| Local memory first, nothing leaves without consent | Producer ≠ verifier at every closure |
| Proposals with approval and reversal | Mission queue with states and evidence |
| Error manual and quarantine after repeated failures | Rule: never announce without launching |
| Secret scan before writing | Zero private data in anything public |
| Archive instead of silent deletion | Anti-junk with rotation and manifest |
| Read-only doctor | Verification by re-reading before claiming |

## Use

```bash
go build -o recuperar-muse ./recuperacion
./recuperar-muse manifiesto ~/mi-memoria > manifiesto.json
./recuperar-muse plan ~/mi-memoria manifiesto.json
./recuperar-muse verificar ~/mi-memoria manifiesto.json
```

Go tool, standard library only, converted from Python on 2026-12-19
with parity of inputs, outputs, and exit codes (tests: `go test ./...`).
It installs nothing, sends nothing to the network, and never
overwrites: the plan is a dry run and the person approves.
