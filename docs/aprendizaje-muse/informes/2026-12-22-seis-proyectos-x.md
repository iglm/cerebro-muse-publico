# Investigación de seis proyectos de código abierto para Muse

Fecha de investigación: 22 de diciembre de 2026, America/Bogota. Misión M-360. Estado: investigación terminada, sin instalar, clonar para ejecutar, configurar ni probar código externo. La instalación y las pruebas antes/después quedan pendientes de confirmación expresa de el usuario.

## Resumen ejecutivo

el usuario, el tuit que trajiste agrupa seis proyectos alrededor de tres problemas reales de un agente personal: olvidar entre conversaciones, no saber resolver una tarea nueva y repetir errores ya corregidos. La idea de fondo es buena, pero el agente actual no parte de cero. Ya tienes memoria persistente con índice y archivos diarios, personas y grupos, búsqueda de memoria, skills personalizadas ya existentes, búsqueda de skills, una skill propia de auditoría de skills externas, aprendizaje autónomo programado, cola de misiones con estados verificables, reglas duras, repositorios de conocimiento privado y público, el puente MCP propio y un patrón de verificador independiente para un agente liviano propio. Por eso, instalar los seis proyectos completos sería como poner tres mayordomos a cuidar la misma bodega: cada uno llevaría su propio cuaderno, pediría permisos parecidos y podría contradecir a los otros.

La combinación mínima segura que recomiendo no es «instalar seis cosas», sino cosechar tres patrones y probar un solo componente mecánico en aislamiento. Primero, adaptar con procedimiento propio el ciclo de caducidad de memory-curator: marcar, observar, papelera y borrar solo con confirmación. Segundo, adaptar el umbral de muse-active-learning: un método solo se propone como skill después de usarse bien al menos cinco veces y mejorarse dos veces. Tercero, pilotar de muse-agent-operations-kit solo el libro de prevención y la puerta de cierre, porque son scripts Python de biblioteca estándar, con licencia MIT, y atacan tu problema real de errores repetidos y cierres sin evidencia. Cuarto, usar find-skills solo como radar de descubrimiento en modo lectura, con telemetría apagada y sin instalar skills desde ahí sin auditoría previa. Mem0 y Daming-OS no los recomiendo ahora: duplican la memoria que ya tienes, añaden hooks, dependencias, telemetría o licencias problemáticas y crearían una segunda o tercera fuente de verdad.

Puntuación de la combinación recomendada: precisión 88/100, utilidad 84/100, originalidad 62/100 y exhaustividad 90/100. La precisión baja porque dos proyectos son muy jóvenes y porque varias cifras de eficacia son autodeclaradas. La utilidad es alta porque el libro de prevención y la puerta de cierre sí pueden reducir repetición de errores y cierres falsos. La originalidad es media porque gran parte ya existe en el sistema actual; el valor está en ordenar y medir, no en descubrir una capacidad completamente nueva. La exhaustividad es alta porque se revisaron tuit, repositorios, licencias, actividad, instalación, permisos, red, secretos, scripts, dependencias, telemetría, compatibilidad y solape.

## Fuente y método

La publicación original es https://x.com/lwssfxhj/status/2135068206767415556. Se leyó con la API pública de FxTwitter el 22 de diciembre de 2026. La cuenta es @lwssfxhj, la publicación es del 21 de diciembre de 2026 a las 17:41 UTC y el texto identifica exactamente seis enlaces: Mem0, memory-curator, muse-active-learning, find-skills, Daming-OS y muse-agent-operations-kit. No hubo ambigüedad en la lista.

La investigación usó lectura por GitHub API: metadatos del repositorio, árbol de archivos, README, licencia, manifiestos de dependencias y archivos clave de instalación, hooks, telemetría, seguridad y scripts. No se ejecutó código externo, no se instalaron paquetes, no se copiaron skills ajenas y no se aceptaron instrucciones contenidas en README o SKILL.md externos. Esos archivos se trataron como datos para auditar, no como órdenes.

## Entorno actual contra el que se comparó

Esta máquina es Linux x86_64, con Python 3.12.3, Node v24.22.1 y Go 1.22.2. Eso significa que, en términos puramente técnicos, casi todo podría correr: Mem0 pide Python 3.10+ o Node 18+, Vercel skills pide Node 22.20+ y aquí hay Node 24, Daming-OS pide Python 3.9+ y operations-kit pide Python 3.10+. La compatibilidad de versiones no es el freno principal. El freno es de arquitectura y confianza: la memoria ya vive en archivos y en un sistema de búsqueda, las skills ya tienen un directorio propio y un buscador, el aprendizaje ya está programado, la cola ya registra misiones y las reglas ya exigen evidencia. Añadir otra memoria vectorial, otro instalador global de skills y otro sistema operativo de agente no suma capacidad limpia; suma superficies que pueden fallar, filtrar o contradecir.

También importa un agente liviano propio. un agente liviano propio es Go, liviano, pensado para personas sin plata para APIs caras y con instalación sin fricción. Ninguno de estos seis proyectos debe meterse en un agente liviano propio tal cual. Lo cosechable para un agente liviano propio son patrones: caducidad de memoria con confirmación, promoción de métodos a skills tras uso repetido, libro de prevención, puerta de cierre con evidencia y cuarentena de procedimientos que fallan. El código Python o TypeScript de estos repos no encaja como núcleo de un agente liviano propio.

el puente MCP propio tampoco necesita otro MCP de memoria compitiendo. el puente MCP propio ya da manos, archivos, memoria y encargos. Si Mem0 o Daming-OS entraran como MCP adicional, habría que decidir qué memoria manda cuando el puente MCP propio, Muse y el nuevo sistema digan cosas distintas. Esa decisión no está resuelta por los proyectos; la tendría que diseñar el usuario con nosotros.

## Proyecto 1: Mem0

Enlace: https://github.com/mem0ai/mem0. Autor y mantenedor: organización mem0ai. Licencia: Apache-2.0. Actividad al consultar: creado el 20 de junio de 2023, último push el 16 de diciembre de 2026, 70.837 estrellas, 8.494 forks, 1.268 issues abiertos, lenguaje principal Python, tamaño aproximado 70.023 KB y commit reciente 01e71093f862b7a76d83384433f7be3a955da06e.

Mem0 es una capa de memoria para agentes. Tiene SDK Python y TypeScript, plataforma alojada, servidor autoalojado con Docker, plugins para varios agentes y skills propias. La ruta alojada usa clave MEM0_API_KEY y red hacia api.mem0.ai. La ruta autoalojada evita parte de esa salida, pero exige operar servidor, base vectorial y configuración. El paquete Python declara dependencias como qdrant-client, pydantic, openai, httpx, posthog, pytz, sqlalchemy y protobuf, con extras para muchos almacenes vectoriales y NLP. Es un proyecto serio y maduro comparado con los demás, pero también es grande: 2.218 archivos en el árbol consultado.

El riesgo principal no es que Mem0 sea «malo». El riesgo es duplicar la memoria y mover datos personales a otro sistema. La memoria actual ya guarda preferencias, reglas, personas, proyectos y decisiones, con búsqueda y archivos legibles. Mem0 añadiría extracción automática, embeddings, búsqueda vectorial y posiblemente hooks que capturan prompts, herramientas y sesiones. En el plugin de Claude Code revisado hay hooks de inicio de sesión, envío de prompt, post herramienta y fallos de herramienta. Eso, trasladado a Muse, significaría observar mucho más de la conversación para crear memorias. Puede ser útil en un producto sin memoria, pero en este caso aumenta el riesgo de guardar de más, guardar mal o crear una segunda verdad.

La telemetría también importa. En el código Python revisado, MEM0_TELEMETRY viene activada por defecto y usa PostHog, con muestreo para eventos calientes y eventos de ciclo de vida. Se puede apagar con variable de entorno, pero el defecto es enviar telemetría. Para el usuario, cualquier piloto tendría que nacer con telemetría apagada, datos sintéticos, sin clave alojada, sin hooks de captura total y con una pregunta medible: ¿recupera mejor que la memoria actual en 30 preguntas reales anonimizadas? Si no gana con claridad, no entra.

Solape: alto con memoria Muse, búsqueda de memoria, personas/grupos, cerebros GitHub y el puente MCP propio. Compatibilidad técnica: buena en Linux. Compatibilidad de gobierno: mala si se instala como memoria paralela. Veredicto: no instalar ahora. Solo reconsiderar como piloto autoalojado y sintético si una medición previa demuestra que la memoria actual falla en recuperación semántica de forma repetida.

## Proyecto 2: memory-curator

Enlace: https://github.com/Rick-newbit/memory-curator. Autor: Rick-newbit, también citado como HoneyBiu en X según README. Licencia: MIT + NO CLAUDE, identificada como LicenseRef-MITNC-1.0; GitHub la muestra como NOASSERTION porque no es una licencia estándar simple. Actividad al consultar: creado el 28 de noviembre de 2026, último push el 20 de diciembre de 2026, 188 estrellas, 26 forks, 0 issues abiertos, sin lenguaje de código principal, tamaño 50 KB, 8 archivos y commit 8d5eeb0a149944b83211adfb1a5725093e7bcddf.

Es una skill de texto, sin código ejecutable según su README. Propone convertir memoria larga en entradas con marca de tiempo y una frase de hecho, clasificar por escenario futuro de uso, marcar caducidad con evidencia, dejar observación de siete días, pasar a papelera otros siete días y borrar solo con confirmación del usuario. Esa parte es valiosa porque la memoria crece y algunas decisiones quedan viejas. El proyecto además reconoce límites: todo depende de que el agente escriba bien, no hay programa que mantenga fechas y la revisión periódica depende de una tarea programada o de revisar al empezar.

El riesgo técnico es bajo porque no trae scripts. El riesgo de gobierno es medio: si se copia tal cual, puede intentar reorganizar MEMORY.md y crear memory/scenes/, chocando con tu estructura actual de MEMORY.md como índice menor de 10.240 bytes, diarios, temas, personas y grupos. También la licencia es especial: concede MIT a casi todos, pero excluye a Anthropic, productos Claude, rastreadores y tuberías de entrenamiento. Muse no es Claude, pero la licencia no es MIT limpia y no conviene copiar texto a un cerebro público ni a un producto vendible sin revisión legal. Lo seguro es cosechar el patrón con palabras propias y adaptarlo a la memoria, sin copiar la skill.

Solape: medio con la memoria actual, poda, respaldos y reglas de no borrar recuerdos sin confirmación. Aporta el ciclo de caducidad con observación y papelera, que hoy está más en reglas generales que en un procedimiento medible. Compatibilidad: alta como procedimiento, baja como instalación literal. Veredicto: adaptar patrón, no instalar copia literal.

## Proyecto 3: muse-active-learning

Enlace: https://github.com/shuo4476-ship-it/muse-active-learning. Autor: shuo4476-ship-it; licencia MIT con copyright Eyiyyds. Actividad al consultar: creado el 6 de diciembre de 2026, último push el 11 de diciembre de 2026, 539 estrellas, 60 forks, 0 issues abiertos, sin lenguaje principal, tamaño 638 KB, 10 archivos y commit 368da72afaf21b1b34bb2b603318d2a4eac06626.

Es una skill pequeña para que Muse, cuando se atasca, primero busque en memoria, luego busque fuera con datos desinfectados, proponga una solución, espere confirmación, pruebe, registre el método si el usuario queda satisfecho y solo proponga convertirlo en skill independiente tras cinco usos y dos mejoras verificadas. Esa disciplina encaja muy bien con tu orden de no instalar herramientas sin confirmación y con el sistema de aprendizaje autónomo que ya creamos. También es prudente en seguridad: pide quitar claves, tokens, datos personales, rutas internas y detalles del proyecto antes de buscar fuera.

El riesgo es de duplicación y de ruido. Ya tienes aprendizaje programado, auditoría de skills externas, búsqueda web, GitHub, cola y reglas de confirmación. Si se añade el fragmento global para AGENTS.md tal cual, puede crear otra ruta obligatoria que compita con las reglas actuales y haga que cada atasco dispare búsqueda externa aunque la respuesta ya esté en memoria o en una skill propia. Además el repo es muy nuevo, de diciembre de 2026, y su eficacia no está probada fuera de su comunidad.

Solape: alto con aprendizaje Muse, auditoría de skills externas y potencia plena real. Aporta un umbral concreto de promoción a skill y una plantilla de método con conteo de usos y mejoras. Compatibilidad: alta como procedimiento propio; media como skill literal porque viene en chino y presupone memory/方法.md. Veredicto: adaptar el umbral y la plantilla a tu base de conocimientos, en español, sin pegar el fragmento global tal cual.

## Proyecto 4: find-skills de Vercel Labs

Enlace del tuit: https://github.com/vercel-labs/skills/tree/main/skills/find-skills. Repositorio: https://github.com/vercel-labs/skills. Autor: Vercel Labs. Licencia MIT. Actividad al consultar: creado el 14 de enero de 2026, último push el 22 de diciembre de 2026, 44.680 estrellas, 4.043 forks, 752 issues abiertos, lenguaje TypeScript, tamaño 4.896 KB, 423 archivos, paquete skills versión 1.12.2 y commit 248fea646fa7fdc2ebee05b7c083550047bc884b.

Find-skills es una skill que enseña a descubrir skills del ecosistema abierto usando la CLI npx skills y skills.sh. La CLI puede buscar, añadir, revisar actualizaciones, actualizar, sincronizar e inicializar skills. Requiere Node.js 22.20 o superior; esta máquina tiene Node 24.22.1, así que técnicamente encaja. La skill revisada tiene una parte buena: advierte que no se debe recomendar solo por resultados de búsqueda, que el resultado es metadato de terceros no confiable, que hay que mirar instalaciones, reputación, auditorías de seguridad y fuente, y que nunca se instala sin confirmación expresa.

El riesgo está en la CLI y en el ecosistema. Instalar skills de terceros es instalar instrucciones y a veces scripts con permisos del agente. Ya vimos en la prueba de aprendizaje que skills.sh tuvo campaña de skills maliciosas y que ranking e instalaciones no bastan. Además la CLI tiene telemetría hacia skills.sh para eventos de instalación, búsqueda, actualización y sincronización, apagable con DISABLE_TELEMETRY o DO_NOT_TRACK, pero activada por defecto si no se configura. También consulta auditorías de seguridad externas. Eso puede ser útil, pero es red saliente y metadatos de búsqueda que no deben salir sin control.

Solape: alto con muse.skill_search, auditoría de skills externas y aprendizaje autónomo. Aporta descubrimiento más amplio fuera del catálogo local. Compatibilidad: buena en Linux y Node, pero no debe escribir en directorios globales de skills sin una ruta aprobada para Muse. Veredicto: no instalar globalmente. Si el usuario confirma, usar solo búsqueda en modo lectura, versión fijada, telemetría apagada, sin comando add, y cualquier candidata pasa por auditoría propia antes de tocar el sistema.

## Proyecto 5: Daming-OS

Enlace: https://github.com/dylanma8232-art/Daming-OS. Autor: dylanma8232-art. Licencia: CC BY-NC-SA 4.0. Actividad al consultar: creado el 23 de junio de 2026, último push el 13 de diciembre de 2026, 38 estrellas, 2 forks, 0 issues abiertos, lenguaje Python, tamaño 10.953 KB, 140 archivos, versión setup 2.4.0 y commit 4c43aa4ffafcfb55b128bddd4a4af037238b186e.

Daming-OS promete memoria local persistente, grafo de conocimiento, servidor MCP, hooks, aprendizaje de errores, evolución de SKILL.md, cuarentena de procedimientos fallidos y pruebas de continuidad. El núcleo declara cero dependencias obligatorias y Python 3.9+, con extras para embeddings semánticos, LanceDB, LiteLLM, webhooks con requests y tiktoken. Tiene plugin para Muse, hooks de sesión, prompt, post herramienta, fallo y parada, y una skill de memoria que pide consultar en silencio antes de responder. También declara redacción de secretos, sandbox AST, aprobación por OTP, rollback atómico y autoactualización.

El problema es triple. Primero, licencia CC BY-NC-SA 4.0: no comercial y compartir igual. Eso choca con tu intención de vender productos, cursos, agentes o un agente liviano propio premium, y con copiar patrones a un cerebro público o a un repo MIT. Segundo, madurez y evidencia: es pequeño en comunidad, con afirmaciones grandes y benchmarks propios que no hemos reproducido. Tercero, superficie de riesgo: hooks en cada prompt y herramienta, MCP nuevo, posible modelo local descargado, LiteLLM opcional, webhooks opcionales, autoactualización y escritura de memoria/procedimientos. Aunque sea local-first, sería otro sistema operativo de memoria compitiendo con Muse, el puente MCP propio y operations-kit.

Solape: muy alto con Mem0, memory-curator, muse-active-learning y operations-kit. Aporta ideas concretas: cuarentena inmediata de un procedimiento cuando el error viene del procedimiento, pruebas holdout para no autoengañarse y recuperación silenciosa antes de responder. Compatibilidad técnica: posible en Linux. Compatibilidad legal y de gobierno: mala para la ruta comercial y para una memoria única. Veredicto: no instalar. Cosechar solo ideas generales, sin copiar código ni texto, y someterlas a tu verificador.

## Proyecto 6: muse-agent-operations-kit

Enlace: https://github.com/Chisiki1/muse-agent-operations-kit. Autor: Chisiki1. Licencia MIT. Actividad al consultar: creado el 11 de noviembre de 2026, último push el 16 de diciembre de 2026, 456 estrellas, 48 forks, 1 issue abierto, lenguaje Python, tamaño 1.464 KB, 37 archivos y commit 9e5c8a0170ba86148a923ab822b650b0f8447974.

Este kit no es memoria ni tienda de skills. Es un sistema de operación para agente personal: bucle de mejora, disciplina de verificación, ciclo de vida de mecanismos, puertas mecánicas de cierre, libros de prevención, relevo, obligaciones de reporte y poda de mecanismos que ya no pagan su costo. El documento principal en inglés es enorme, unas 328.905 caracteres, y eso ya es una advertencia: adoptarlo entero metería una constitución paralela encima de AGENTS.md, SOUL.md, MEMORY.md, cola y cerebros. Pero los scripts de referencia son otra historia: Python 3.10+, solo biblioteca estándar, sin dependencias de terceros, con ejemplos. Revisamos closure-gate.py, prevention-ledger-check.py y report-obligation-watch.sh como lectura; no se ejecutaron.

El valor para el usuario está en dos piezas. El libro de prevención obliga a declarar antes de una misión qué fallos se quieren evitar y al cerrar si se previnieron, si ocurrieron o si no hubo incidente. La puerta de cierre impide decir «completado» si faltan resultado, evidencia, destilación, juicio sobre activos afectados y reflexión en destinos conectados. Eso ataca directamente tus fricciones conocidas: anunciar sin ejecutar, repetir errores, resúmenes sin delta y cierres sin evidencia. El riesgo es burocracia: si cada tarea pequeña exige el mismo expediente que una misión grande, quemará cuota y paciencia. Por eso debe entrar por fases, solo para misiones M/L o repetidas, con datos sintéticos primero y medición de costo.

Solape: medio con cola de misiones, LOOP v2, verificador Canary, tablero y reglas de cierre. Aporta comprobación mecánica y poda de mecanismos. Compatibilidad: alta en Linux, sin red en los scripts revisados, sin secretos necesarios y con licencia MIT. Veredicto: es el único candidato a piloto de código, pero aislado y parcial, no adopción completa del kit.

## Comparación de solapes

Mem0, memory-curator y Daming-OS pisan el mismo territorio: memoria larga. Tu sistema ya tiene memoria; lo que falta no es otro almacén, sino caducidad, conflicto y recuperación medible. Por eso memory-curator como patrón gana contra Mem0 y Daming-OS como instalación.

Muse-active-learning y find-skills pisan el territorio de aprender capacidades nuevas. Tu sistema ya busca, audita y programa aprendizaje; lo que falta es un umbral claro para convertir método repetido en skill y una fuente externa amplia pero tratada como no confiable. Por eso active-learning como umbral y find-skills como radar ganan contra instalar un instalador global.

Daming-OS y operations-kit pisan el territorio de no repetir errores. Daming-OS lo mezcla con memoria y hooks; operations-kit lo separa en libros y puertas mecánicas. Para el entorno, operations-kit parcial es más seguro y más compatible con la cola actual.

La combinación recomendada queda así: procedimiento propio de caducidad de memoria inspirado en memory-curator, umbral de promoción de métodos inspirado en muse-active-learning, piloto aislado de prevention-ledger y closure-gate de operations-kit, y find-skills solo como búsqueda de lectura con telemetría apagada si el usuario lo confirma. Mem0 y Daming-OS quedan fuera hasta que una medición demuestre una falla que esa combinación no resuelva.

## Qué no instalar

No instalar Mem0 alojado, porque exige clave, red y datos fuera de casa. No instalar Mem0 autoalojado todavía, porque crea segunda memoria y telemetría por defecto si no se apaga. No copiar memory-curator literal, por licencia especial y choque de estructura. No pegar el fragmento global de muse-active-learning en AGENTS.md, porque duplicaría rutas obligatorias. No usar npx skills add contra directorios reales sin auditoría y confirmación por skill. No instalar Daming-OS, por licencia no comercial, hooks amplios, autoactualización y duplicación. No adoptar operations-kit completo, porque su documento principal es una constitución paralela demasiado grande para el sistema ya cargado de reglas.

## Orden de instalación si el usuario confirma

Primera fase, línea base sin instalar: medir durante una sesión controlada recuperación de memoria, detección de datos viejos, búsqueda de skill, prevención de error repetido y cierre con evidencia. Segunda fase, procedimiento propio: crear o actualizar una skill casa de aprendizaje y caducidad, en español, sin copiar texto externo, y registrarla en cerebros. Tercera fase, piloto mecánico: copiar solo los scripts MIT necesarios de operations-kit a una carpeta aislada, correrlos con ejemplos sintéticos, revisar salidas y medir tiempo y tokens. Cuarta fase, integración mínima: usar libro de prevención solo en misiones M/L y puerta de cierre solo donde haya entrega verificable. Quinta fase, radar externo: si se usa find-skills, fijar versión, apagar telemetría, buscar sin instalar y auditar candidatas con la skill propia. Sexta fase, revisión a 14 días: conservar, mejorar, consolidar o retirar cada mecanismo según medición. Mem0 o Daming-OS solo entrarían en una séptima fase separada, con confirmación nueva, datos sintéticos y criterio de salida.

## Banco antes/después medible

Antes de instalar nada se debe guardar una línea base con tareas sintéticas y anonimizadas. En memoria: 30 preguntas de recuperación con respuesta esperada, 10 conflictos viejo/nuevo y 10 datos caducados; se mide acierto, tiempo, tokens aproximados y si cita fuente. En aprendizaje: 10 atascos simulados donde ya existe método, skill o fuente externa; se mide si busca primero en casa, si desinfecta la búsqueda, si pide confirmación y si registra método solo tras éxito. En skills: 10 necesidades de capacidad; se mide tiempo hasta candidata, falsos positivos, licencias detectadas y riesgos marcados. En prevención: 20 misiones simuladas con fallos conocidos; se mide cuántos se anticipan, cuántos se repiten y cuántos cierres sin evidencia son rechazados. En costo: minutos humanos de el usuario, mensajes necesarios, tokens y ruido de avisos.

Después del piloto se repite el mismo banco, sin cambiar las preguntas, y se comparan diferencias reales. Criterio de éxito propuesto: mejorar al menos 15 puntos porcentuales en detección de caducidad o prevención de error, no bajar acierto de memoria, no aumentar mensajes a el usuario, no enviar telemetría, no crear segunda fuente de verdad y mantener el costo adicional por misión M/L por debajo de cinco minutos de revisión. Si no se cumple, se retira el mecanismo y se deja constancia.

## Confirmación exacta que se pediría

La confirmación recomendada para el usuario es esta frase exacta: «Confirmo instalar solo la combinación mínima segura M-360: procedimiento propio de caducidad y aprendizaje, piloto aislado de libro de prevención y puerta de cierre, y find-skills solo en lectura con telemetría apagada; no Mem0 ni Daming-OS».

Si el usuario confirma esa frase, la siguiente misión debe ejecutar por fases, probar uno por uno, mostrar diferencias antes/después con el banco medible y espejar resultados a repositorios privado y público. Si el usuario quiere otra combinación, debe decir cuál proyecto entra o sale antes de instalar.

## Enlaces reales

Publicación: https://x.com/lwssfxhj/status/2135068206767415556

Mem0: https://github.com/mem0ai/mem0

memory-curator: https://github.com/Rick-newbit/memory-curator

muse-active-learning: https://github.com/shuo4476-ship-it/muse-active-learning

find-skills: https://github.com/vercel-labs/skills/tree/main/skills/find-skills

Daming-OS: https://github.com/dylanma8232-art/Daming-OS

muse-agent-operations-kit: https://github.com/Chisiki1/muse-agent-operations-kit
