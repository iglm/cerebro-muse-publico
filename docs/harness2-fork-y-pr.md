# harness2: fork y PR — veredicto 2026-12-14

Lucas preguntó si borrar el fork `iglm/harness2` era necesario y propuso un PR a `google-research/harness2`.

- Fork idéntico a upstream: main `6868817518876de8fd170c6a8354daca273b6191`, 1 rama, 0 commits propios, 0 PR/issues/tags/releases propios. Verificado por productor y verificador distinto vía API, compare `identical` en ambos sentidos.
- Borrarlo es técnicamente seguro y no pierde evidencia (la cosecha Propose–Probe–Compose ya vive en casa), pero no es necesario: puede quedar como radar sin costo y reforkearse si algún día hace falta. No se borró: falta palabra expresa de Lucas para borrar un repositorio.
- PR a harness2: no por ahora. Sin uso real ni fricción reproducible propia, upstream con 223 abiertos y PR duplicados (ej. issue #241 ya tiene PR #242), y CONTRIBUTING exige firmar el Google CLA, decisión personal de Lucas.
- Condición para reabrir: uso real, fricción reproducible sin PR abierto y CLA firmado; entonces parche mínimo con pruebas y PR sin insistir.


## Actualización 2026-12-14 — fork borrado

Por orden expresa del dueño, el fork de observación de harness2 fue borrado (DELETE HTTP 204, verificación GET HTTP 404). El método Propose–Probe–Compose ya quedó aplicado en casa con código propio, así que no se perdió evidencia. Si algún día se justifica un PR upstream, se puede volver a forkear.
