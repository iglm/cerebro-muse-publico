# Dieta de inicio y documentación limpia

## Dieta de inicio
- Archivos fijos de inicio: máximo 40000 bytes en total y 0 truncamientos al inyectar.
- Deben entrar completas siempre: cola S/M/L, auto-arranque/auto-avance, cero espejo/leer primero y anti-falso-registro.
- Si un archivo fijo crece, la historia pasa a memoria de consulta bajo demanda y queda un puntero breve.

## Documentación limpia automática
En cada cierre de misión, cambio de decisión o ajuste operativo, actualizar el cerebro de forma compacta: solo reglas vigentes, estado de cola/decisiones y rutas/hashes de evidencia. Nunca logs gigantes, JSONL crudos ni volcados masivos. Reportar archivo y commit verificado; sin cerebro actualizado, la tarea no está cerrada.
