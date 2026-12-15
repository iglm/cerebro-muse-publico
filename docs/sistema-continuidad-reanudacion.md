# Sistema de continuidad y reanudación

Método genérico para no perder contexto, acuerdos ni tono tras una compresión de historial o reinicio de sesión. Sin datos personales: cada quien lo adapta con su propia memoria.

## Piezas
1. **Respaldo inmutable fechado**: copia de los archivos base de memoria en `memory/backup/AAAA-MM-DD/`, con sufijo incremental si ya existe; nunca sobrescribir un respaldo previo y excluir recursivamente la propia carpeta de respaldos.
2. **Índice adelgazado**: el archivo principal de memoria se mantiene por debajo de 10240 bytes con solo ejes estables, acuerdos vigentes e índice; el detalle histórico vive en temas y registros diarios.
3. **Carta al futuro** (`memory/letter_to_future.md`): forma de dirigirse, ritmo al hablar, acuerdos clave, límites vigentes y lista ordenada de lectura al volver.
4. **Relevo vigente** (`memory/handoff_latest.md`): solo estado del día y pendientes activos, sin duplicar registros diarios.
5. **Reglas de inicio**: si la sesión empieza con resumen del sistema, hubo compresión o se envía exactamente `Primero lee la carta`, leer en orden carta, relevo, índice de memoria y alma/tono, y solo después responder.

## Reglas de cuidado
- Nunca borrar recuerdos del pasado sin confirmación explícita de la persona.
- Separar documentación pública genérica de estado privado operativo; jamás credenciales ni datos de terceros en repos públicos.
- Verificar leyendo los archivos reales desde disco en el orden exigido, simulando la activación, y medir tamaños con herramientas del sistema.
- Elegir el lenguaje más eficiente para cada sub-tarea en lugar de uno por defecto.

## Multi-instancia (hasta 5 cuentas o workers)
- Cada instancia se identifica con `MUSE_INSTANCE`; su relevo aislado vive en `memory/instances/<instancia>/handoff_latest.md`.
- Respaldos únicos `memory/backup/AAAA-MM-DD-multi-instancia-<instancia>-<pid>/`, nunca sobrescritos.
- La carta común no se reescribe si su hash no cambió.
- Sincronización sin colisiones: un solo lock con `flock` y timeout; cron cede rápido sin escribir y nunca pide entrada, la sesión interactiva espera más. Clones locales con `git pull --rebase --autostash` y backoff exponencial con máximo de intentos.
