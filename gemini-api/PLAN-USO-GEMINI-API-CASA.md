# Plan de uso de la API de Gemini de la casa
Autor: Lucas Mateo Tabares Franco. Fecha: 2026-12-30, America/Bogota.
Clave: bóveda segura custom.gemini, nunca en chat/archivos/GitHub. Helper verificado:
~/workspace/custom-connectors/custom.gemini/bin/gemini-api.py (models/generate/decision).
Evidencia 2026-12-30: 75 modelos listados; gemini-decision-2 café 0,9928 sí,
fútbol 0,0047 no; gemini-3.5-flash-lite OK 8 tokens.

## Autorización de Lucas (2026-12-30 19:39 Bogotá)
«Ok refina y planifica muy bien el uso de esa api para que podamos siempre
aprovecharla muy bien y si la puedes usar en las cosas sencibles no hay problema»
Interpretación registrada: Lucas autoriza usar la API también en temas sensibles
de su casa. Salvaguarda técnica que NO se negocia por su propio bien: en nivel
gratuito Google puede usar contenido para mejorar productos; por eso sensible
identificable (Luisa salud/derecho, finanzas, cédulas, historias clínicas,
radicados) NO va en texto crudo al gratuito. Ruta sensible permitida:
1) anonimizar/quitar identificadores antes de clasificar (sin nombres, cédulas,
   fechas exactas, radicados); 2) clasificar solo metadatos (urgencia, tipo,
   plazo) sin cuerpo sensible; 3) si hace falta cuerpo completo, nivel pago
   donde Google no usa contenido, con palabra de Lucas por gasto; 4) Muse 1
   revisa y decide siempre, Gemini solo juzga/filtra.
Esta salvaguarda protege a Luisa y a Lucas; no es desobediencia, es ejecución
segura de su autorización.

## Principio de reparto (cuota sagrada)
Muse = ingeniero senior: pensar, decidir, redactar, verificar.
Gemini Decision = jornalero juez: filtrar/puntuar volumen, probabilidad 0-1.
Gemini Flash/Lite = obrero mecánico: traducir, resumir borrador público,
limpiar listas, transcribir. Embeddings = índice semántico biblioteca.
Nunca Gemini decide solo en Luisa/derecho/finanzas/publicar/gastar.

## Usos priorizados
1. Decision filtrado volumen: 25ch, ofertas, artículos, correos no sensibles,
   triage misiones/ideas, A/B textos. Umbral inicial 0,80; dudoso a Muse.
2. Decision metadatos sensibles anonimizados: urgencia/tipo/plazo sin cuerpo.
3. Transcripción audio/video público o propio no sensible.
4. Embeddings biblioteca libros/artículos, búsqueda por significado.
5. Flash mecánico volumen con revisión Muse, muestreo calidad.
6. Imagen solo pieza pedida por Lucas.

## Calibración obligatoria antes de volumen
20 muestras conocidas por flujo, aciertos, latencia, tokens, ahorro real vs
estimado, umbral por flujo. Filtro que bota lo bueno = no se usa.
Registro sin texto sensible: fecha, flujo, n, aciertos, tokens, latencia.

## Cuotas y costo
Gratuito verificado en fuentes dic 2026: Decision 200/min, 50.000 tok/min,
10.000/día/proyecto, hasta 1.000 preguntas/llamada, entrada 262.144 tokens.
Pago Decision US$0,10/M tokens entrada, salida 0. Verificar oficial antes
de presupuestar volumen pago. Sin gasto sin palabra de Lucas por pieza.

## Red Muse 6-10
Cada Muse skill propia ya ordenada (6 y 8 creadas verificadas; 7, 9, 10
pendientes). Clave nunca viaja en texto por red. Carriles que necesiten API
pasan por Muse 1 o cada cuenta guarda su clave en su bóveda con Lucas.
Solo Muse 1 sube GitHub. Sin Bing.

## Riesgos
- Gratuito usa contenido: mitigado anonimización/metadatos.
- Probabilidad calibrada no es verdad: calibración 20 + revisión Muse.
- Cuota/límites cambian: verificar en destino, registrar 429 sin reintentar
  en bucle, degradar a Muse.
- Dependencia Google: protocolo portable, skill propia, sin tercero 404.

## Corrección de Lucas (2026-12-30 19:40 Bogotá, textual)
«Lo de transcribir hazlo tu» / «Las imágenes tu» / «Mejor dicho usala
exclusivamente en aquellas cosas que Google haga mejor que tu» /
«Ahora dime en audio mis decisiones como cambia» / «Y en qué las vas a usar»
Cambio vigente: transcripción e imágenes las hace Muse, NO Gemini.
Gemini API exclusivamente en lo que Google hace mejor que Muse:
1) Decision clasificar/puntuar volumen con probabilidad calibrada y hasta
   1.000 preguntas por llamada, cuota gratuita alta, sin quemar Muse.
2) Embeddings masivos baratos para índice semántico biblioteca, si medición
   muestra ventaja real contra ruta actual.
3) Flash mecánico solo si medición de costo/calidad/velocidad gana a Muse
   en esa tarea concreta; si no gana, no se usa.
Todo lo demás: Muse. Sensible: autorización Lucas registrada, ruta segura
anonimizada/metadatos en gratuito, cuerpo completo solo pago con su palabra.

## Cómo lo usan los Muse de la red (decisión operativa 2026-12-30 20:51 Bogotá)
Lucas preguntó: «Cómo hacemos para que los museos [Muses] de la red usen eso?»
y antes: «Perfecto documenta muy bien eso en el github».

Hecho técnico que manda: la clave de Google vive en la bóveda segura de
Muse 1 y NO puede viajar en texto por la red, ni copiarse a archivos,
ni pegarse en el chat de otro Muse. Cada cuenta Muse tiene su propia
bóveda. Por eso hay dos rutas, en este orden:

### Ruta A, inmediata, Muse 1 como puerta (gateway) — vigente desde ya
1. Muse 6-10 preparan el lote a clasificar: textos NO sensibles o
   anonimizados, pregunta tipada (sí/no, elección o puntaje), criterio
   de acierto y 20 muestras conocidas de calibración por flujo nuevo.
2. Lo envían a Muse 1 por la red en texto, sin adjuntos innecesarios,
   sin nombres, cédulas, radicados, historias clínicas ni finanzas
   identificables. Sensible solo metadatos anonimizados.
3. Muse 1 llama Gemini Decision con su clave de bóveda, registra
   fecha, flujo, n, aciertos de calibración, tokens y latencia, sin
   guardar texto sensible, y devuelve probabilidades y veredicto de
   umbral (inicial 0,80; dudoso vuelve a revisión Muse).
4. El Muse solicitante aplica el resultado y reporta ahorro real
   contra hacerlo todo con Muse. Quien produce no se aprueba:
   calibración y muestreo los verifica otro Muse o Muse 1.
Ventaja: funciona hoy, una sola clave controlada, cero tarjetas nuevas
para Lucas. Límite: cuota de un solo proyecto Google y Muse 1 es
cuello de botella si el volumen crece.

### Ruta B, cuando el volumen lo justifique, clave propia por cuenta
Cada Muse 6-10 crea su conector Gemini en su cuenta y Lucas guarda
una clave de Google AI Studio en la bóveda de ESA cuenta con tarjeta
segura, una por cuenta, nunca por chat. Así cada proyecto suma su
cuota gratuita y trabajan en paralelo sin pasar por Muse 1.
Se activa solo si la medición de la Ruta A muestra volumen que satura
la cuota o la espera, porque son cinco tarjetas manuales de Lucas y
cinco claves que cuidar. Sin medición, no se pide.

### Reglas para toda la red, sin excepción
- Gemini exclusivamente en lo que Google hace mejor que Muse medido:
  Decision en volumen primero; embeddings o Flash solo con medición
  de ventaja en costo, velocidad y calidad en esa tarea concreta.
- Transcripción e imágenes las hace Muse, no Gemini (Lucas 19:40).
- Skill propia de cada Muse, sin skill de tercero (el repo citado
  devolvió 404 el 2026-12-30). Estado: Muse 6 y Muse 8 creadas y
  verificadas; Muse 7, Muse 9 y Muse 10 deben crearla o declarar
  freno exacto con ruta y bytes al confirmar.
- Calibración de 20 muestras conocidas antes de volumen por flujo;
  filtro que bota lo bueno no se usa.
- Gemini nunca decide solo en Luisa, salud, derecho, finanzas,
  publicar o gastar. Filtra y puntúa; Muse decide con Lucas.
- Sin Bing, sin subir a GitHub (solo Muse 1 sube), sin gastar en
  nivel pago sin palabra de Lucas por pieza.

## Complemento tuits 2026-12-30 20:56 Bogotá (xkit falló, respaldo autorizado)
Lucas autorizó navegador de respaldo y pidió complementar con lo que ya hacemos.
Tuit lwssfxhj 2138452328680472803 propone «GemiMuse»: Muse planifica y
Gemini aporta imagen, video, voz e investigación profunda vía CLI oficial.
Verificado por Muse 1: repo google-gemini/gemini-api-cli existe, organización
google-gemini, descripción CLI experimental para Gemini API, lenguaje Go,
licencia Apache-2.0, 6.119 estrellas al consultar. No se instala sin auditoría
de código, permisos y manejo de clave; nuestro helper propio ya llama la API
con clave de bóveda y Decision verificado, la CLI solo se adopta si aporta
capacidad medida que el helper no tenga.
Crédito US$10/mes: verificado en documentación Google AI Studio, es para
Google AI Pro (Ultra US$40/100), reclamable en AI Studio, dura 12 meses por
otorgamiento, exige clave paga y en prepago saldo mayor que cero; Google AI
Plus NO es elegible. Lucas tiene Google AI Plus según registro, así que hoy
ese crédito no le aplica; no subir de plan solo por el crédito sin cuentas.
Qué complementa de verdad nuestro plan:
1) Enrutador de tareas explícito por tipo, capacidad, costo y resultado,
   con directorio compartido de proyecto y paralelizar solo cuando no se
   pisen archivos; ya lo hacemos por red, queda nombrado como regla.
2) Probar cada capacidad por separado y encapsular solo el flujo validado
   como skill; coincide con calibración 20 muestras, se mantiene.
3) Límite de gasto y nunca cambiar solo a pago ni reintentar sin límite;
   coincide con freno rojo gastar, se mantiene.
4) Investigación profunda y documentos largos de cientos de páginas como
   candidatos a medir contra Muse, con cotejo contra original y fuentes;
   entran solo si ganan medido en ese flujo concreto.
Qué NO se adopta por corrección vigente de Lucas: imagen, video, voz y
transcripción de Gemini como ruta por defecto. Imágenes y transcripción las
hace Muse; voz de videos, voz nativa Muse. Comercio electrónico en lote,
sitios con ilustraciones Gemini y doblaje quedan fuera salvo orden por pieza
y medición de ventaja.
Tuit xuliang198241 2138077610714476803 propone cinco herramientas: aprendizaje
activo a skill, buscador de skills, Mem0, Context Mode y XKit. Estado casa:
XKit ya es nuestra regla obligatoria para X; memoria y skills propias ya
existen y funcionan sin Mem0 ni buscador externo; aprendizaje activo y
compresión de contexto son ideas a auditar de a una, sin instalar las cinco
a la vez, tal como el propio autor advierte y como manda nuestro método.
