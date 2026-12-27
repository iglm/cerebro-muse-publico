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
