# Regla: estándar README permanente (2026-12-13)

**Español · [English](regla-estandar-readme.en.md)**

Autor: Lucas Mateo Tabares Franco. Orden de Lucas del 2026-12-13 06:39 Bogotá.

## Qué hace esta regla

Todo repositorio creado o modificado por la casa lleva un `README.md` bueno y
completo por iniciativa propia, sin esperar a que Lucas lo pida. Un proyecto se
debe entender rápido y verse sólido en la primera pantalla.

## Estándar mínimo de todo README

1. Título claro y resumen directo de qué resuelve el proyecto en 2-3 líneas.
2. Qué hace / características principales, concretas y sin humo.
3. Estructura del repositorio o flujo de trabajo (hero, badges y flujos
   Mermaid cuando el repo es vitrina, según la regla gráfica vigente).
4. Cómo instalarlo, configurarlo o ejecutarlo, con ejemplos reales y limpios.
5. Estado actual del proyecto y reglas de privacidad: cero claves, tokens,
   credenciales, datos personales u operativos privados y cero rutas locales
   sensibles. Los secretos viven fuera del repositorio, en el almacén seguro.

## Alcance y exclusiones

- Repos propios activos, públicos o privados: estándar completo.
- Forks espejo de proyectos ajenos: no se ensucian con README propio; el fork
  sigue limpio para actualizaciones y parches aguas arriba. Las mejoras de la
  casa viven en el companion.
- Repos archivados y temas sensibles con exclusión fija: no se tocan sin orden
  expresa de Lucas por nombre.
- Repos privados de clientes o de trabajo: README genérico de estado, uso y
  privacidad, sin datos operativos ni de terceros.

## Verificación

Tras actualizar un README se relee en GitHub, se comprueba la sección nueva y
se escanea que no haya credenciales ni datos privados. Sin relectura no hay
completado.

## Aplicación 2026-12-13 (M-53)

Auditoría de 37 repos `iglm`: 12 forks espejo, 1 archivado y 1 sensible
excluidos; 23 propios activos. Tres ya cumplían 10/10 y no se tocaron
(`finca-bean-ledger`, `gembridge-companion`, `gembridge-companion-go`).
Veinte recibieron la sección «Estado, uso y privacidad (revisión 2026-12-13)»
con qué hace, estado, uso, privacidad y autoría completa, verificados
releyendo GitHub. En `bot-raquel` además se retiraron rutas locales del
servidor del README.

## Mejoras aplicadas 2026-12-13 (M-55)

- `cerebro-muse-publico/README.md`: 4 reglas permanentes incorporadas, mapa en 4 grupos (arranque/reglas base; delegación/colas/verificación/cuotas; lectura/búsqueda/herramientas/PRs; seguimiento/continuidad) con todos los documentos enlazados, veredicto y resultados fechados, diagrama duplicado y bloque final repetido retirados. Commit `f64d2be68b37d2a4bef2c308c32c21d7cbb3b623`.
- Demás repos propios activos (22): bloque genérico «Estado, uso y privacidad» condensado a un cierre limpio de un párrafo con uso, privacidad y autor; sin repetir qué hace/estado/autor ya dichos arriba. Base/aporte/alcance explicitado donde faltaba: `gembridge-adapters`, `facebook-companion` y `gembridge-companion`; el resto de companions ya lo declaraba al inicio. En `respaldo-muse` se fusionaron las dos secciones «Norma README» duplicadas.
- Forks espejo, archivado y temas sensibles excluidos por reglas vigentes. Verificación: relectura en GitHub idéntica en 23/23 README, escaneo de credenciales y rutas locales en 0, enlaces relativos del cerebro público sin rotos.
- Commits README: agent-ops-verification `75f57447`, agro-field-tools `1d7d790e`, bot-juan-carlos `3f95bf28`, bot-raquel `2ef84b0e`, buzon-eterno `7fad6fd2`, cerebro-muse-publico `f64d2be6`, cola-misiones-viva `d98d800d`, cola-restaurante-misiones `7b237b66`, distrito-rio-pijao-morro-azul `58918fae`, excel-mcp-server-companion `39f1a049`, facebook-companion `b41589eb`, finca-bean-ledger `ff22aebb`, gembridge-adapters `cf332e0d`, gembridge-companion `12f2f331`, gembridge-companion-go `ccd437a7`, humanizador-editorial-casa `c2cac701`, iglm `66608ed0`, lucas-mateo-books-catalog `75f312c1`, lucasmateo-web `49ec44ac`, muse-xkit-companion `f7032ccf`, n8n-mcp-companion `8a0fe55a`, respaldo-muse `19efb640`, turbovec-companion `2887a94e`.
- Regla de selección de lenguaje guardada en ambos cerebros y sección «Las 4 reglas permanentes» en ambas puertas `OBEDECE-PRIMERO.md`.
