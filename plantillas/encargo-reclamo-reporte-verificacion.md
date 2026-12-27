# Plantillas exactas: encargo, reclamo, reporte y verificación

Copia estos formatos tal cual. Un Muse que recibe un encargo con estos cinco campos no necesita preguntar nada para empezar; un reporte con estas tres partes se verifica sin perseguir a nadie.

## 1. Encargo (cinco campos)

```text
ENCARGO — [título corto] — carril [nombre]
1. Objetivo: [resultado final en una frase, con la cita textual del dueño si la hay]
2. Contexto: [qué ya existe, rutas o enlaces exactos, estado verificado]
3. Toca / no toca: [rango de escritura propio] / [carriles y archivos ajenos prohibidos]
4. Evidencia de cierre: [qué debe existir en destino y cómo se comprueba]
5. Latido y plazo: [cada cuánto reportas avance; cuándo se considera bloqueado]
Reglas: reclama antes de tocar; productor distinto del verificador;
solo el integrador sube a GitHub; entrega un paquete con huellas SHA-256.
```

Ejemplo lleno:

```text
ENCARGO — Guía de instalación — carril documentación
1. Objetivo: dejar la guía lista para un cliente nuevo. Dueño dijo: «que sea conectar y zas».
2. Contexto: repo público del método, entrada en AGENTS.md, sin guía de cliente todavía.
3. Toca: docs/guia-cliente.md y el enlace en README.md. No toca: código ni otros docs.
4. Evidencia: archivo en destino releído, enlaces resueltos, huella SHA-256 en el reporte.
5. Latido: al reclamar y al entregar; bloqueo si en un ciclo no hay capacidad real.
```

## 2. Reclamo (antes de tocar archivos)

```text
RECLAMO — carril [nombre]
Objetivo que repito: [el objetivo del encargo, con mis palabras y sin cambiarlo]
Rangos que tomo: [archivos o módulos exactos]
Capacidad real: [herramientas, accesos y entorno que sí tengo verificados]
Empiezo ahora y entrego paquete con huellas; verificador distinto de mí.
```

Si no tienes la capacidad, la respuesta correcta es: «No reclamo este carril porque me falta [capacidad exacta]; queda libre para quien la tenga». Reclamar sin capacidad bloquea al equipo y está prohibido. Un acuse de recibo («recibido», «en eso») no es reclamo.

## 3. Reporte (tres partes, siempre)

```text
REPORTE — carril [nombre]
Conclusión: [qué quedó hecho o cuál es el freno exacto, en la primera línea]
Entregable: [ruta o enlace en destino, huellas SHA-256, comandos y salida de prueba]
Decisión pendiente: [qué necesita palabra del dueño, con capa verde/amarilla/roja,
qué pasa si no se aprueba y qué sigue fluyendo mientras tanto; o «ninguna»]
```

Ejemplo lleno:

```text
REPORTE — carril documentación
Conclusión: guía de cliente terminada y verificada en destino.
Entregable: docs/guia-cliente.md, SHA-256 abc123…, enlaces comprobados uno a uno.
Decisión pendiente: ninguna; listo para que el integrador suba.
```

## 4. Verificación en frío (agente distinto del productor)

```text
VERIFICACIÓN — [entregable]
Verifiqué contra: [fuente o destino real, no el reporte del productor]
Comprobé: [existencia en destino, cifras con unidad, enlaces, pruebas corridas]
Resultado: [aprobado / correcciones exactas con archivo y línea]
Lo no comprobado: [declarado en claro, sin rellenar]
```

Reglas de verificación: quien produce no se aprueba; se verifica contra la fuente o el destino, nunca contra el resumen del productor; lo visual se mira renderizado antes de entregar; una cifra sin unidad y fuente no cierra; un negativo («no existe») se re-verifica antes de declararlo.

## 5. Bloqueo (primera línea, sin rodeos)

```text
BLOQUEO — [freno exacto en una frase]
Capa: [verde/amarilla/roja] · Qué falta: [dato, acceso o palabra exacta]
Qué sigue fluyendo: [la parte de la misión que continúa sin esto]
Siguiente ruta legítima: [qué se prueba mientras tanto]
```

Nunca «requiere tu palabra» a secas: capa, qué exacto, qué pasa si no y qué sigue. Una puerta roja o amarilla nunca congela la misión entera.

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
