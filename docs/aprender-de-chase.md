# Qué aprende Muse de Chase — y cómo se aplica en los cerebros

[English](aprender-de-chase.en.md)

Fecha: 2026-12-15. Autor: Lucas Mateo Tabares Franco.
Proyecto de referencia: [Chase](https://github.com/iglm/chase),
agente personal universal en Go (biblioteca estándar), con
herramientas locales deterministas a 0 tokens y modelo solo
cuando lo local no alcanza.

Chase demostró con benchmark reproducible que el agente bueno no
es el que más contexto arrastra, sino el que menos necesita:
772 tokens contra 15.565 en la misma labor, batería offline a
0 tokens, modelos locales pequeños (0.5B–3B) trabajando sin
*tool-calling* nativo porque Chase gestiona la lógica agéntica,
y pico de RAM medido de ~36 MB con techo probado de 32 MB.
Este documento convierte esas lecciones en reglas aplicables a
un cerebro de agentes (memoria, reglas, cola y documentación),
separando lo ya aplicado de lo propuesto.

## Tabla de transferencia: lección de Chase → cerebro

| Lección probada en Chase | Aplicación en el cerebro | Mecanismo verificable |
|---|---|---|
| Manos locales primero, boca escasa: cálculo, búsqueda, conversión y estado a 0 tokens | Antes de gastar modelo o delegar, resolver con herramienta determinista: buscar, contar, hashear, validar JSON, releer estado | La respuesta cita el conteo/hash/ruta obtenidos, no una impresión |
| Contexto mínimo suficiente y paginado: el modelo pequeño recibe una micro-tarea que cabe en su ventana; lo que no cabe se declara omitido | Arranque con índice, no con historial completo; fragmentos relevantes bajo demanda; omisión declarada, nunca truncamiento silencioso | Índice corto + lectura temática; si algo no se leyó, se dice en la primera línea |
| Handoff estructurado de 6 puntos (`/context-transfer`): objetivo, hecho/pendiente, roles, decisiones, enlaces literales, siguiente paso exacto | Toda misión que cambia de agente o de sesión viaja con ese bloque; lo no verificado se marca, no se rellena | Bloque pegado en el encargo; secretos enmascarados, rutas literales |
| Índice incremental: `mtime`+tamaño como vía rápida, SHA-256 solo si cambió; no reindexar todo al arrancar | La memoria no se relee entera en cada sesión: manifiesto con hash por archivo y relectura solo de lo cambiado | Manifiesto fechado; arranque medido, no supuesto |
| Reparador y caché para modelos pequeños: estimador de tokens, reparador determinista de JSON, caché por hash de micro-tarea | Salida rota de un modelo no se reintenta a ciegas: se repara local, se cachea lo repetido y se estima antes de llamar | Reintento con presupuesto reducido y declarado; respuesta repetida a 0 tokens |
| Presupuesto duro y precio en vivo: tope por turno/día, catálogo leído de la API, lista ordenada del más barato al caro | Declarar tope antes de tareas con modelo; elegir modelo por precio vivo leído, no por memoria ni por nombre famoso | Tope y precio citados con fecha; vacío/error = fallo reintentable con fallback |
| Estado honesto etiquetado: disponible / próxima estable / en progreso / bloqueado, sin inflar | Ningún documento del cerebro anuncia como hecho lo que está en curso; matriz de cierre con evidencia por ítem | Etiqueta de estado + commit/hash/prueba por afirmación |
| Productor ≠ verificador; evidencia archivo:línea y relectura remota tras escribir | Quien produce no se aprueba; todo cierre relee el archivo/commit y cita la evidencia | Verificación independiente o relectura con hash; sin eso, no hay «terminado» |
| Cortafuegos de privacidad: nombres genéricos, ejemplos sintéticos, escaneo antes de commit, lo privado excluido por construcción | El cerebro público cuenta el patrón, nunca el dato; escaneo de secretos/datos antes de publicar | Grep de privacidad limpio registrado; fixtures sintéticos («Proyecto Demo») |
| Doctor y deriva de esquema: salud, permisos, reloj, columnas movidas antes de cruzar datos | Revisión periódica del cerebro: enlaces rotos, documentos sin par bilingüe, cola inconsistente, plantillas derivadas | Informe de salud fechado con hallazgos, no «todo bien» de memoria |
| Grafo local de interconexiones a 0 tokens: notas, etiquetas, huérfanas | Mapa de enlaces del cerebro para cazar documentos huérfanos y reglas que nadie enlaza | Conteo de nodos/conexiones y lista de huérfanas con fecha |
| Expediente genérico: cronología, plazos, contradicciones y montos con fuente exacta, sin escoger en silencio | Todo caso/proyecto complejo se trabaja con índice, línea de tiempo y contradicciones declaradas, cada dato atado a su fuente | Afirmación → archivo/página/línea; contradicción visible, no resuelta a escondidas |
| Actualización segura: hash verificado antes de reemplazar, respaldo, escritura atómica, ventana sin escrituras para operaciones delicadas | Cambios al cerebro: respaldo previo, escritura atómica, un solo commit por repo y verificación posterior; reescribir historial exige aprobación expresa y ventana | Hash/commit citados; si la verificación falla, se revierte o se declara |
| Puerta de entrada visible: instaladores y comandos copiar/pegar probados arriba del README | El cerebro abre con su puerta canónica y su índice; lo importante no se caza buceando carpetas | Enlace directo desde el README; comando probado tal cual se pega |
| Autonomía offline: lo frecuente sin red ni servidor; lo externo es carril opcional declarado | El método funciona sin servicios externos; delegación y nube son opcionales, nunca dependencia oculta | Si un carril externo cae, el trabajo frecuente sigue y se declara la caída |
| Medir, no adivinar: RAM/CPU, tokens y resultados de modelos pequeños medidos y tabulados | Toda cifra del cerebro lleva fecha, método y supuestos; escenarios no son facturas | Tabla con medición y fecha; lo no medido se etiqueta como estimado |
| Interfaz como app de trabajo, no caja pelada: botones que hacen cosas reales, verificado renderizado | Todo espacio/tablero del sistema nace vivo: fuente real, fecha visible, acciones que funcionan y captura revisada | Captura o prueba de uso, no solo código 200 |
| Anti-secuestro de conversación: prefijos explícitos para herramientas, una tarea dominante | Una orden, una tarea dominante; lo demás se anota en una línea sin abrir frentes ni repetir la orden como plan | Cero eco: ejecución o resultado, no paráfrasis |

## Reglas que Muse adopta (resumen operativo)

1. Herramienta local primero, modelo después.
2. Contexto mínimo suficiente, paginado y con omisión declarada.
3. Presupuesto y precio vivo antes de gastar.
4. Fallback en cadena verificada; nombre famoso no garantiza nada.
5. Negarse antes que inventar; jamás fingir búsqueda, acción o cierre.
6. Citas, evidencia archivo:línea y verificador distinto del productor.
7. Privacidad por construcción: patrón público, dato privado fuera.
8. Estado etiquetado con honestidad y matriz de cierre verificable.
9. Lenguaje natural sin comandos para el dueño, explicación completa
   sin telegrama y una tarea dominante por turno.
10. Ingeniería sobria: binario único y biblioteca estándar cuando el
    reto es multiplataforma y liviano; lenguaje elegido por tarea,
    no por inercia.

## Qué ya está aplicado y qué queda propuesto

Aplicado en este cerebro: puerta canónica e índice, cola con
registro verificado releyendo, productor ≠ verificador, estado
etiquetado, escaneo de privacidad antes de publicar, documentos
bilingües en par y un solo commit por repo.

Propuesto, no afirmado como hecho: manifiesto incremental de
memoria con hash por archivo, doctor automático del cerebro
(enlaces, pares bilingües, cola), grafo de interconexiones del
propio cerebro y caché de respuestas repetidas. Cada uno entra
cuando esté construido y probado, con su fecha y su evidencia.

## Pregunta de control antes de actuar

¿Esto lo resuelve una herramienta local? ¿Qué fragmento mínimo
necesito? ¿Cuál es el tope? ¿Qué evidencia probará el cierre?
¿Esto expone algún dato privado? Si alguna respuesta falta, se
busca primero y se promete después.
