# Cosecha de herramientas de tokens para el trabajo propio (2026-12-22)

Orden de Lucas Mateo Tabares Franco del 2026-12-22: lo que de la lista
de herramientas de tokens se pudiera cosechar para el propio trabajo
del agente, guardado en los cerebros. Cada repo se verificó en la
fuente el mismo día; las cifras de ahorro son afirmaciones de cada
proyecto, no mediciones de la casa, y se citan como tales.

## Evaluación verificada

- **RTK** (github.com/rtk-ai/rtk, Apache-2.0 el compresor; el proxy
  aparte es BUSL-1.1 y no se adopta): proxy CLI que comprime la salida
  de comandos antes de que la lea el modelo; afirma 60–90 % menos
  salida. Su propio README advierte que 90 % menos salida de comandos
  no es 90 % menos costo, porque la salida es solo una parte de los
  tokens de entrada, y estima tokens como bytes/4. Promesas útiles:
  nunca bloquea, nunca imprime más que el comando, nada oculto sin
  decir dónde está el completo, código de salida intacto.
- **Headroom** (github.com/headroomlabs-ai/headroom, Apache-2.0):
  comprime salidas de herramientas, logs, JSON y RAG antes del modelo,
  en local. Su medición sembrada declara 21–57 % menos tokens de
  entrada en cuatro escenarios de agente y 90 % o más en arreglos
  JSON y líneas de log repetidas, poco en prosa. Ideas cosechables:
  enrutar por tipo de contenido, preservar errores, anomalías y
  fronteras, y original recuperable bajo demanda (CCR).
- **Caveman** (github.com/JuliusBrussee/caveman, Apache-2.0): skill de
  concisión más CLI local. El 65 % famoso es solo tokens de salida
  contra una base sin instrucción; contra «responde conciso» su propio
  conteo baja a un dígito, y sus reglas cuestan tokens de entrada.
  Cosechable: respuesta primero, una idea por oración, código y
  errores intactos, y volver a prosa completa en seguridad e
  irreversibles. No cosechable hacia Lucas: su regla inmutable es
  oraciones completas y cero telegráfico; la concisión es interna.
- **Context Mode** (github.com/mksglu/context-mode, Elastic License
  2.0, no se copia código): procesa salidas grandes en un entorno
  aislado e indexa el original localmente, devolviendo solo el
  resumen o las secciones que coinciden; afirma ~98 % fuera del
  contexto en sus bancos. Cosechable como práctica, no como código:
  lo grande se procesa fuera del contexto y entra solo la respuesta.
- **TOON** (github.com/toon-format/toon, MIT, especificación v4.4):
  codificación compacta del modelo de datos JSON para prompts, forma
  tabular para objetos uniformes, ida y vuelta sin pérdida; su banco
  declara ~42,6 % menos tokens que JSON con precisión similar, y
  advierte que en datos muy anidados JSON compacto puede ganar.
- **Rustyard** (github.com/iglm/rustyard, MIT, fork): tienda y gestor
  de aplicaciones Rust con MCP para agentes y registro abierto.
  Cosechable: buscar la alternativa adecuada antes de instalar,
  verificar checksum y instalar solo con confirmación del dueño.

## Prácticas adoptadas desde ya

1. Salida grande de comando o herramienta: se filtra antes de leerla
   (errores y anomalías siempre, cabeza y cola, repetidas con conteo),
   con puntero al original y bytes antes/después declarados. Filtro
   propio en `~/workspace/cosecha-tokens-muse6/resumir-salida.py`,
   probado el 2026-12-22: 701 líneas y 15.024 bytes resumidos a 787
   bytes conservando el error real; salidas cortas pasan intactas.
2. Lo muy grande se procesa fuera del contexto (grep, conteos,
   agregaciones en la terminal) y entra solo el resultado con su
   evidencia; el original queda en disco y se relee por tramos.
3. Tablas uniformes que vayan al modelo o entre agentes: forma
   tabular compacta tipo TOON cuando ahorre de verdad; JSON sigue
   mandando en APIs, almacenamiento y contratos.
4. Concisión interna: informes entre agentes con respuesta primero y
   sin relleno; con Lucas, oraciones completas siempre.
5. Toda cifra de ahorro se mide en casa antes de afirmarla, y se
   declara qué parte del costo toca: menos salida no es igual a
   menos factura.

## Queda como propuesta

Instalar RTK o Headroom como binarios de terceros, un índice local
tipo Context Mode y un codificador TOON completo: solo si una
medición en trabajo real muestra que la práctica propia se queda
corta, con licencia y checksum verificados y sin tocar credenciales.
