# Fortalecimiento GemBridge — 2026-12-12

**Español · [English](fortalecimiento-gembridge.en.md)**

Base: GemBridge `casa` v0.11.2, companion/adapters, cola local y ambos cerebros. Exclusiones: no crear/borrar repos, no publicar, no redesplegar producción/#29, no tocar temas reservados.

1. **Trazabilidad cola:** registro previo en `cola.json` con ID, tamaño, motivo y criterio de cierre antes de ejecutar; prohibidos cierres retroactivos evitables y asumir registro sin releer. Estados separados: completadas, en progreso, pausadas, bloqueadas (la misión bloqueada) y verificaciones pendientes/reasignadas marcadas explícitamente sin cerrar ciclo incompleto. Reporte solo tras relectura.
2. **Memoria liviana:** arranque objetivo ≤40000 bytes, reglas vigentes cortas, historia bajo demanda, commits compactos con hash, público sanitizado. Medición 2026-12-12: 80075 bytes en 10 archivos fijos por re-inflado de `memory/people/INDEX.md` (42751) y crecimiento de `MEMORY.md` (9674); no se tocó el generador derivado sin revisión: queda como verificación pendiente declarada, no como meta cumplida.
3. **Calidad companions Python:** contratos entrada/salida explícitos, pruebas reproducibles, métricas con unidad/fuente, una copia activa canónica por proyecto (remoto main), copias locales = respaldo no fuente. Canónicos: gembridge-companion `b3beca30d5b78c14326ea46e2aa97eaa0e7b3067`; gembridge-adapters `7e43d3d6a26821eac17609fdf9646bb066e02e85`; turbovec-companion `dc75961357a8cd682a488a74e6fb4c8c09adffbb`; agro-field-tools remoto `50f15f744f3510d3087a3a6e5e7665241028d41a` (local ahead sin push). Sin push ni paquetes sin autorización expresa.
4. **Avisos/contención:** un aviso accionable único cuando haga falta decisión/ignición, sin repetición si no empeora; idea nueva en 1 línea sin ejecutar; desvío solo si bloquea el cierre; cerrar lo abierto antes de abrir frentes.
