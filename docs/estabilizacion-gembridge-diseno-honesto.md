# Estabilización GemBridge — diseño honesto (2026-12-12)

**Español · [English](estabilizacion-gembridge-diseno-honesto.en.md)**

Orden de Lucas 2026-12-12 15:50 Bogotá. Diagnóstico base: GemBridge es éxito como libro, cola, verificación y rama `casa` en v0.11.2; falla en despertar autónomo de Muse 6-10, verificaciones colgadas, avalancha de frentes, ruido de alertas y costo de verificar. Exclusiones vigentes: no borrar repos, no publicar, no redesplegar producción/#29, no crear repos nuevos, no tocar temas legales/personales reservados. Cola primero: misión registrada con ID en `cola.json` y verificada releyendo antes de ejecutar (esta: M-30; misión bloqueada previa se respeta).

## 1. Despertar: diseño honesto
- El despertar autónomo de trabajadores NO está garantizado y no se finge autonomía donde no existe.
- GemBridge = libro de labores, cola, reclamo, heartbeat/lease y verificación. No es alarma confiable.
- Flujo explícito: misión en lista → aviso accionable único a Lucas con prompt de ignición listo para pegar (orden suya, autosuficiente, sin preguntas en chat del trabajador) → Lucas pega o autoriza reasignar → trabajador reclama en GemBridge y renueva heartbeat → si no reclama en el umbral diurno (180 min), se marca sin actividad real, sin repetir aviso en 4 h si no empeora.
- Nadie declara «equipo autónomo» sin evidencia de reclamo espontáneo repetible.

## 2. Verificaciones colgadas
- Productor nunca se aprueba; verificador distinto siempre.
- Verificación asignada a trabajador inactivo (>180 min diurnos sin actividad GemBridge): se marca explícitamente `verificación pendiente — verificador sin despertar`, con misión, asignado, última actividad y hora. Ciclo incompleto NO se da por cerrado.
- Reasignación solo a verificador activo distinto del productor, registrada en la cola GemBridge con motivo y hora; la asignación original queda en el historial, no se borra.
- Si no hay verificador activo, queda pendiente explícita y se sigue con otro plato verificable; nadie ocioso, nadie aprueba lo propio.

## 3. Contención de avalancha y desvíos
- Cola primero, ejecución después: ID en `cola.json` antes de ejecutar, verificado releyendo; sin cierres retroactivos evitables.
- Cerrar lo abierto antes de abrir frentes nuevos. Idea nueva = 1 línea en lista de pendientes, sin ejecutar, sin ramas ni tocar repos hasta que Lucas priorice.
- Desvío al paso solo si bloquea directamente terminar lo actual; si no, se anota y se vuelve al foco.
- Con trabajo abierto y tema nuevo: aviso corto de qué sigue abierto y pregunta cerrar o anotar.

## 4. Menos ruido y costo de verificar
- Un solo aviso accionable por trabajador/tema cuando requiera decisión de Lucas: quién, última actividad, qué espera, qué hizo el vigía y decisión concreta (pegar ignición o reasignar). Sin repetición en 4 h si no empeora (empeora = más trabajos esperando o umbral nuevo cruzado).
- Si verificar cuesta más que producir/avanzar, se limita el número de trabajadores activos en ese frente: menos frentes en paralelo, verificación por muestreo mecánico primero y verificador humano/agente solo en el delta.
- Despliegue máximo no es obligación ciega: freno cuando la verificación supera el avance real.

## 5. Memoria liviana
- Arranque ≤40000 bytes, 0 truncamientos; reglas vigentes cortas en archivos fijos, detalle histórico bajo demanda en `~/memory/` y cerebros.
- Cerebros compactos: reglas, estado de cola/decisiones y rutas/hashes de evidencia; nunca logs gigantes ni volcados.
- Cada cierre relevante: estado real de `cola.json` + hashes de respaldo actualizados y verificados releyendo.

## Plan de acción en 3 pasos
1. Hoy: aplicar este diseño (ignición explícita, verificación pendiente marcada, aviso único accionable); no abrir frentes nuevos con verificaciones colgadas sin marcar.
2. En espera/verificación: verificaciones de trabajadores inactivos marcadas pendientes o reasignadas a verificador activo distinto; misión bloqueada previa hasta confirmación de Lucas; upstream GemBridge solo revisión en rama aislada a pedido, sin aplicar automático.
3. No se toca: producción/#29 sin redespliegue, `caso-luisa`, #26, #27, repos (no borrar, no crear), nada publicado a terceros sin palabra de Lucas.
