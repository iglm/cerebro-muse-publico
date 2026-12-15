# Turbovec everywhere — local search by corpus (2026-12-12)

**Español: [turbovec-en-todo.md](turbovec-en-todo.md) · English**

Lucas's order: implement it everywhere, always. Companion: iglm/turbovec-companion (clean fork iglm/turbovec for updates).

One index per corpus, never mixed: public books (14.911 docs, recall@10 0,9333); private brain (1.321, 0,90); private district (1.082, 0,80); private GemBridge (2.631, 0,9333). Latencies 0,21–0,56 ms, ES/EN hashing embeddings without external service.

Hard guards: private index only on the machine, directory 0700, never to GitHub or to third parties; personal columns are never embedded; fragments that look like secrets are rejected; export_guard rejects publishing a private corpus. Use: before re-reading hundreds of documents, search first in the corpus index and verify against the source. Rebuild when the corpus changes significantly; update fork/companion on Sunday nights.
