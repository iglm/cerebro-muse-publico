# Regla: estándar README permanente (2026-12-13)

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
