# Dieta de inicio y documentación limpia

**Español · [English](regla-dieta-inicio-documentacion-limpia.en.md)**

## Dieta de inicio
- Archivos fijos de inicio: máximo 40000 bytes en total y 0 truncamientos al inyectar.
- Deben entrar completas siempre: cola S/M/L, auto-arranque/auto-avance, cero espejo/leer primero y anti-falso-registro.
- Si un archivo fijo crece, la historia pasa a memoria de consulta bajo demanda y queda un puntero breve.

## Documentación limpia automática
En cada cierre de misión, cambio de decisión o ajuste operativo, actualizar el cerebro de forma compacta: solo reglas vigentes, estado de cola/decisiones y rutas/hashes de evidencia. Nunca logs gigantes, JSONL crudos ni volcados masivos. Reportar archivo y commit verificado; sin cerebro actualizado, la tarea no está cerrada.

## Rutina semanal cada 7 días
- Intervalo fijo: cada 7 días, definido por el usuario; no cambiarlo sin su orden.
- Disparador: checklist nativo existente; sin scripts externos ni cron nuevos. La fecha de la última auditoría vive en la línea del checklist.
- Auditoría de solo lectura en una pasada: estado de la cola de misiones, clones sucios o sin subir, tamaño de archivos fijos de inicio (meta ≤40000 bytes, 0 truncamientos) y sincronización limpia con ambos cerebros.
- Exclusiones fijas: no borrar repos, no publicar, no redesplegar producción, no tocar temas legales/personales sin orden, no crear repos nuevos.
- Aprobación solo para decisiones, despliegues o cambios fuera de exclusiones.
