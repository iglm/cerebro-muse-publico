# Scoped computer control by an agent

Generic method by Lucas Mateo Tabares Franco, with idea credit to Aenvo/MuseLink (MIT), rody8708/zendrhax-link (Apache-2.0), and darek225/muse-pc-app (MIT).

Principles: a separate token per agent stored only as a hash; explicit folder scope; commands off by default and sandboxed with fail-closed behavior; block/ask/allow permissions; owner approval out of band so the agent cannot self-approve; private network before public exposure; backup before editing with undo; audit logs with secrets redacted; a total pause switch; first test in a disposable folder. An observation fork is not production use: audit before installing and widen scope only after verification.
