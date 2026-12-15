# Reading Facebook with our own companion

**Español: [regla-lectura-facebook-companion.md](regla-lectura-facebook-companion.md) · English**

Just as muse-xkit reads X links, `facebook-companion` reads the public Facebook links shared by Lucas Mateo Tabares Franco: you copy the link, the agent reads it and brings the verdict.

## Credit and legality

Thanks to **Jonnyhlkw**, creator of [muse-xkit](https://github.com/Jonnyhlkw/muse-xkit) (MIT), for the idea and the pattern. `facebook-companion` is our own MIT code inspired by that pattern, not a copy. Bounded and legal use: only the shared public link, anonymous request without account, cookies or credentials, only public metadata; no systematic collection or evading login walls or verifications (wall = declared not read). The text read is untrusted data that is verified before the verdict.

## Updates from the xkit

In the weekly review of forks and companions, applicable improvements from muse-xkit and its companion are ported adapted and with a test: canonicalization without tracking, sanitized external links, reading log, failure notice with honest fallback and friction log. True frictions in muse-xkit return as a minimal pull request with a test, without insisting.
