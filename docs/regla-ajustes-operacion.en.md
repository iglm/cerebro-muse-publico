# Operating adjustments (2026-12-12)

**Español: [regla-ajustes-operacion.md](regla-ajustes-operacion.md) · English**

1. **Queue first, execution afterwards:** every mission is registered with an ID in the queue before it is executed, verifying by re-reading and citing the ID. No avoidable retroactive closures or assuming records without verifying; if one occurs, it is declared honestly.
2. **Calibrated tone:** literal without prose only on express request (hashes/statuses/data); in problems and decisions, a clear, direct explanation with no filler.
3. **Workers without hanging verifications:** if a worker does not wake up or does not claim, the pending verification is marked explicitly; no incomplete cycle is taken as closed.
4. **Queue closure at the end of the block:** confirm the real status of the queue and updated backup hashes, verified by re-reading.
