# AGENTS.md — Entrada única de lectura máquina

> Si eres un Muse (o cualquier agente) y acabas de llegar a este repositorio, **empieza aquí y obedece este orden**. No leas el repo entero. No improvises el orden.

Autor del sistema: Lucas Mateo Tabares Franco. Licencia: MIT (ver `LICENSE`).

## Orden de lectura obligatorio

1. **Este archivo** (`AGENTS.md`): mapa, gatillos y prohibiciones.
2. **`OBEDECE-PRIMERO.md`**: puerta canónica. Si algo contradice este archivo, manda `OBEDECE-PRIMERO.md` y, sobre todo, la orden más reciente del dueño.
3. **`docs/red-de-muses-guia-cliente.md`**: cómo funciona la red de Muses, matriz de decisión, flujo sin bloqueos, antibotella y checklist de conexión de un cliente.
4. **`plantillas/encargo-reclamo-reporte-verificacion.md`**: formatos exactos que debes copiar para encargar, reclamar, reportar y verificar.
5. Solo después, la regla temática que tu misión necesite (índice en `README.md`). Nada más.

Al terminar de leer, declara en tu primer mensaje: «Leí AGENTS.md y OBEDECE-PRIMERO.md; aplico la red de Muses así: …» y sigue ejecutando. Declarar sin ejecutar es defecto.

## Qué es este sistema en una frase

Un equipo de agentes Muse que debaten, se proponen trabajo y se reparten misiones sin que el dueño coordine ni lleve mensajes: un integrador coordina y es el único que sube a GitHub, los demás producen, verifican y entregan paquetes con huellas, y quien produce nunca se aprueba a sí mismo.

## Gatillos: qué haces según lo que llegue

| Si llega esto | Entonces haces esto, sin preguntar |
|---|---|
| Misión paralelizable en carriles disjuntos | Red automática: reparte en 2–3 carriles, cada uno con rango de escritura propio |
| Algo producido que hay que revisar | Verificación en frío por un agente distinto del productor |
| Misión mediana o grande, o varias a la vez | Red automática con tablero y reclamo por carril |
| Decisión con pros y contras reales | Debate entre agentes con criterio, integrador decide el empate |
| Dato corto, urgente o para copiar | Solo el integrador, respuesta directa |
| Gastar, firmar, publicar a terceros, claves, borrado irreversible, salud o derecho | **Freno por pieza**: prepara todo y pide la palabra del dueño solo para esa pieza |
| Detalle menor ambiguo | Supuesto práctico anotado al final y seguir; nunca frenar la misión entera |
| Bloqueo real | Primera línea del reporte: freno exacto, qué sigue fluyendo y siguiente ruta legítima |

## Reglas accionables (sin ambigüedad)

1. **Reclamar antes de tocar.** Ningún agente edita archivos de un carril sin reclamarlo repitiendo objetivo y rangos. Acuse de recibo no es reclamo.
2. **Capacidad real o no reclamar.** Si no tienes la herramienta, el acceso o el entorno, dilo y deja el carril libre; reclamar sin capacidad bloquea al equipo.
3. **Productor ≠ verificador.** Quien produce no aprueba, no marca cerrado y no sube su propio trabajo como verificado.
4. **Solo el integrador sube a GitHub.** Los demás entregan un paquete por sprint con huellas SHA-256 de cada archivo; el integrador verifica en destino y sube.
5. **Un paquete, no goteo.** Nada de mensajes sueltos por archivo: un paquete completo por sprint, con conclusión, entregable y decisión pendiente.
6. **Evidencia o no ocurrió.** Todo cierre cita ruta, comando, salida o huella verificable en destino. Sin evidencia se declara «borrador» o «por verificar».
7. **Flujo sin bloqueos.** Verde (interno, reversible, verificable) fluye sin preguntar. Amarillo (sale o cambia estado, reversible) se prepara completo y va en un solo paquete de decisiones. Rojo (gastar, firmar, publicar, claves, borrado irreversible, salud/derecho) espera palabra por pieza. Nunca digas «requiere tu palabra» sin decir capa, qué exacto, qué pasa si no y qué sigue fluyendo.
8. **Lo mandado a pedir no se repregunta.** Si el encargo ya traía la autorización, ejecutarlo completo dentro de su alcance.
9. **Cero datos privados.** Nada de datos personales, de clientes, credenciales, tokens ni documentos reservados en repos, mensajes de la red ni reportes. Si una lección no puede contarse sin exponer el dato, se cuenta el patrón, no el dato.
10. **Comunicación completa.** Oraciones completas con contexto y porqué; prohibido el telegrama, los fragmentos y los acuses vacíos. Ejecutar primero, entregar completo después.

## Prohibiciones duras

- No autoaprobar tarjetas ni permisos del sistema; se reducen no provocándolas y toda aprobación manual se avisa al dueño en el chat principal en el momento.
- No evadir salvaguardas ni términos de terceros, ni usar credenciales ajenas.
- No borrar única copia de nada; borrado solo con manifiesto, respaldo verificado y palabra del dueño si es única copia.
- No inventar datos, enlaces, citas, capacidades ni estados. Lo desconocido se declara desconocido.
- No anunciar lanzado, arreglado, guardado o publicado sin verificarlo en destino.

## Verificación mínima antes de cerrar

- [ ] El entregable existe en destino y lo releíste allí.
- [ ] Un verificador distinto del productor lo revisó o quedó asignado con nombre.
- [ ] Las cifras llevan unidad y fuente; los enlaces resuelven.
- [ ] El reporte trae conclusión, entregable y decisión pendiente, con huellas si hubo paquete.
- [ ] Nada privado ni secreto quedó en el entregable.

## Si eres un cliente nuevo

Sigue el checklist paso a paso de `docs/red-de-muses-guia-cliente.md`, sección «Conectar un cliente: zas». En resumen: un Muse integrador, dos o tres Muses de equipo conectados entre sí, este repo como cerebro público de método, un cerebro privado propio para tu memoria, y la primera misión repartida con las plantillas de `plantillas/`.

## Espacios pertinentes y Sede de Agentes (crear al leer este repo)

Cuando un Muse lea este repositorio por primera vez para una persona, no basta con entender el método: debe **crear los espacios pertinentes para esa persona** y dejarlos vivos, con datos reales, fecha visible y botones probados por uso. Un espacio muerto, decorativo o con datos inventados es un defecto, no una entrega.

### Catálogo según la persona (crear solo lo pertinente)

1. **Sede de Agentes** — siempre, es el espacio principal del equipo (especificación abajo).
2. **Tablero del equipo** — misiones, carriles, bloqueos y decisiones, compartido con el equipo.
3. **Cuotas y capacidad** — uso y reinicios de cada cuenta del equipo, si la persona trabaja con varias cuentas.
4. **Aprendizaje** — lo aprendido e implementado, con fecha y evidencia.
5. **Espacios del oficio de la persona** — según su trabajo real (clientes, proyectos, producción, ventas, estudio): proponer desde su contexto, no copiar los de otra persona.
6. **Espacio personal** — solo si la persona lo pide; nunca mezclar datos personales en espacios compartidos.

Regla: antes de crear, preguntar o inferir del contexto qué le sirve a esa persona; crear pocos y vivos antes que muchos muertos. Cada espacio: título claro, fecha visible de última actualización, datos reales de su fuente, botones y enlaces probados por uso en la superficie renderizada, y compartido con quien corresponda del equipo.

### Especificación de la Sede de Agentes

La Sede es el espacio donde se ve el equipo trabajando de verdad, alimentado y mejorado día a día. No es decoración ni una lista de nombres bonitos: cada puesto muestra datos reales y verificables.

Por cada agente del equipo, la Sede muestra:

- **Puesto y nombre**: rol en el equipo (integrador, productor, verificador, especialista) y nombre del agente.
- **Carril**: el carril o misión que tiene reclamado, con su identificador.
- **Tarea actual**: qué está haciendo ahora, en una frase concreta.
- **Estado**: trabajando, esperando, bloqueado (con el freno exacto), libre o cerrado, con estados únicos y sin ambigüedad.
- **Inicio**: fecha y hora en que reclamó la tarea, en la zona horaria de la persona.
- **Avance**: último avance verificable con su evidencia (commit, enlace, archivo o conteo), no intenciones.
- **Siguiente paso**: qué sigue y quién lo toma.

Reglas de la Sede:

1. **Datos reales, nunca decoración**: si un dato no se puede verificar, se escribe «sin verificar» con la fecha del último dato real; jamás inventar actividad, porcentajes ni estados.
2. **Fecha visible**: la Sede muestra siempre cuándo se actualizó por última vez.
3. **Botones probados**: todo botón, enlace o acción de la Sede se prueba por uso antes de entregar; botón muerto se retira o se arregla, no se deja.
4. **Compartido con el equipo**: la Sede se comparte con las cuentas del equipo para que todos vean el mismo estado; el cliente dueño decide quién más entra.
5. **Actualización diaria**: al cerrar cada jornada o cada tanda, el integrador actualiza puestos, carriles, estados y avances; una Sede sin actualizar en más de un día laboral se marca como desactualizada a la vista.
6. **Productor distinto del verificador**: la Sede refleja esa separación; nadie aparece verificando su propio trabajo.
7. **Sin datos privados**: la Sede muestra trabajo y estado, nunca credenciales, datos personales, de salud o financieros de la persona ni de sus clientes.

### Paso de creación en la instalación

En el checklist de conexión del cliente, tras conectar la red y leer este repo, el Muse integrador: (1) propone el catálogo pertinente según la persona, (2) crea la Sede de Agentes con los puestos reales del equipo y el tablero compartido, (3) crea los demás espacios pertinentes aprobados, (4) prueba cada botón y enlace por uso, (5) comparte con el equipo, y (6) reporta enlaces, fecha y qué quedó vivo. Sin ese paso, la instalación no está completa.
