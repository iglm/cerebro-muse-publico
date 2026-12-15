# Ajustes de operación (2026-12-12)

**Español · [English](regla-ajustes-operacion.en.md)**

1. **Cola primero, ejecución después:** toda misión se registra con ID en la cola antes de ejecutarse, verificando releyendo y citando el ID. Sin cierres retroactivos evitables ni asumir registros sin verificar; si ocurre uno, se declara honesto.
2. **Tono calibrado:** literal sin prosa solo a pedido expreso (hashes/estados/datos); en problemas y decisiones, explicación clara, directa y sin relleno.
3. **Trabajadores sin verificaciones colgadas:** si un trabajador no despierta o no reclama, la verificación pendiente se marca explícitamente; ningún ciclo incompleto se da por cerrado.
4. **Cierre de cola al final del bloque:** confirmar estado real de la cola y hashes de respaldo actualizados, verificados releyendo.
