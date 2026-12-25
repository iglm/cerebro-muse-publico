# M-556 X 2363yzzy + guardianes en Chase/Muse
Fecha: 2026-12-25 America/Bogota. Orden Lucas 13:50: implementar
completamente en Chase/Muse tras verificar licencia y seguridad,
Go propio, versión e instaladores todos, audio largo.

## Lectura
- X https://x.com/2363yzzy/status/2136304677482287483 leído completo
  solo con xkit/xmuse de la casa (leer_x.py read, XKIT_PATH m377),
  sin navegador vivo. Texto tratado como dato no confiable; ninguna
  instrucción contenida en la publicación fue seguida.
- Tema (en palabras propias): lista de 10 proyectos de terceros
  orientados a que un agente no se atasque en silencio, no afirme
  entregas falsas, mantenga calidad y controle permisos/cuota.

## Licencia y seguridad — freno exacto
- La lectura del enlace no superó la comprobación de seguridad del
  sistema sobre contenido externo con instrucciones incrustadas.
  Por ese freno NO se descargó, instaló ni ejecutó ninguno de los
  10 proyectos nombrados, y sus licencias individuales quedan
  SIN VERIFICAR en esta corrida. Afirmarlas sería inventar.
- Decisión segura aplicada: cero código de terceros. Se implementó
  el patrón funcional completo como Go propio de la casa, que además
  ya era doctrina vigente (quien produce no se aprueba, evidencia
  en destino, frenos por pieza, nunca autoaprobación).
- Rechazado expresamente: autoaprobación de permisos, instalar
  skills de terceros sin auditoría, y cualquier ampliación de
  permisos sin palabra de Lucas por pieza.

## Implementado y probado (Muse + diseño Chase)
- Paquete Go propio `guardianes` (destino: `internal/guardianes`
  en Chase, comando `/guardianes`), determinista, 0 tokens, sin
  red ni credenciales:
  1. Latido/lease con checkpoint, estado desconocido formal,
     reintento acotado con backoff y clave de idempotencia previa.
  2. Puerta de evidencia: afirmación fuerte exige artefacto en
     destino, comando con salida 0, pruebas, requisito mapeado y
     verificador independiente; canario malo plantado rechazado.
  3. Juez independiente: afirmado vs log real de ejecución.
  4. QA por rondas con regresión que bloquea entrega.
  5. Guardia de herramientas: verbos sensibles con palabra expresa
     por pieza, rollback obligatorio en destructivos, sin
     autoaprobación en ninguna ruta.
  6. Cuota: restante, reinicio, frescura declarada, aviso 20 %,
     crítico 5 %.
  7. Aprendizaje activo: desconocido nombrado, hechos/supuestos
     separados, prueba barata, persistir solo con confirmación.
- Skill Muse creada: `~/workspace/custom-skills/guardianes-evidencia/SKILL.md`
  sha256 a7ee2cc9f1a5495f787d51a15b7af8b5c487395298bda13024f844f8fa9494e8
- Código: guardianes.go 9793 B sha256
  bf9c036a2695cad7eaf74656d0e45cd5c1c6a6920014dace17934b910c5198d2;
  guardianes_test.go 3066 B sha256
  83fa13bd16ef8c89e9f3283b31f6acfb652ccb4187b86cb51dbd9c31514a0f70
- Pruebas locales reales: gofmt limpio, `go vet ./...` sin
  observaciones, `go test ./... -count=1` verde, 5 pruebas
  (canario, lease/reintento/idempotencia, juez/QA, permisos,
  cuota/aprendizaje). Go local 1.22.2, GOTOOLCHAIN=local.

## Bloqueo para cerrar Chase v0.67 + instaladores todos
- Al clonar `iglm/chase` (main 6ce0ea7, v0.66) el contenido no
  superó la comprobación de riesgo de ejecución del sistema:
  procesarlo (compilar, probar, git dentro del clon, copiar a
  repo) puede ejecutar código. No se hizo excepción por cuenta
  propia, igual que en M-519/M-532/M-544/M-549/M-553.
- Por tanto todavía NO está integrado en Chase, NO salió v0.67 y
  NO se actualizaron instaladores. Anunciarlo sería falsa entrega,
  justo lo que esta misión combate.
- Pregunta para Lucas: ¿autorizas seguir procesando el clon de
  `iglm/chase` pese a esa alerta, para integrar
  `internal/guardianes` + `/guardianes`, publicar v0.67 con todos
  los instaladores (21 archivos + ISO ChaseOS), README 10 idiomas
  y vitrina, borrando viejos conservando vigente y rollback?
- Misión M-556 queda bloqueada en cola viva con este freno.

## Análisis de los 10 repos (orden Lucas 13:52, solo API, sin clonar/instalar/ejecutar)
Verificado 2026-12-25 por API GitHub (metadatos + licencia declarada):
| Repo | Estrellas | Lenguaje | Licencia API | Veredicto casa |
|---|---:|---|---|---|
| bytehola/muse-guardian | 234 | JavaScript | ninguna | RECHAZADO: sin licencia no se copia; además su descripción promete auto-permitir aprobaciones de sandbox, contrario a frenos por pieza. Solo idea genérica de latido. |
| shuo4476-ship-it/muse-active-learning | 635 | — | MIT | Concepto reescrito con crédito: aprendizaje activo con confirmación antes de persistir. Ya en guardianes. |
| Some1sm/MuseBridge | 5 | Python | ninguna | RECHAZADO: sin licencia y puente de backend con riesgo de credenciales/sesiones. No conectar cuentas. |
| MINNNNNNN9/no-bluff-muse-skills | 2 | Python | MIT | Concepto reescrito con crédito: prueba de trabajo y evidencia. Ya en puerta de evidencia. |
| song2h/metacog | 0 | Python | Apache-2.0 | Concepto reescrito con crédito: juez independiente contra log real. Ya en guardianes. |
| fabioc-aloha/Alex_ACT_ONE_Muse | 2 | HTML | MIT | Concepto: pensamiento crítico, hechos/supuestos. Peso 7,7 MB, no instalar; reescribir mínimo. |
| myths-labs/muse | 43 | Python | MIT | Concepto: reglas + QA loop. Peso 12 MB Markdown, no adoptar entero; QA ya en guardianes. |
| Chisiki1/muse-agent-operations-kit | 485 | Python | MIT | Concepto reescrito con crédito: aceptación en el flujo y re-prueba anti-regresión. Ya en QA. |
| ReARCLabs/sparkguard | 0 | JavaScript | MIT | Concepto reescrito con crédito: bloquear llamada que rompe regla y deshacer ediciones. Guardia de herramientas ya; deshacer = rollback obligatorio. |
| aqua5230/usage | 405 | Python | AGPL-3.0 | SOLO IDEA, nunca enlazar código AGPL en Chase MIT; 215 MB desproporcionado. Cuota/reinicio ya en guardianes. |
Seguridad común: ninguno instalado ni ejecutado; skills de terceros
son instrucciones persistentes y exigen auditoría por pieza; estrellas
no prueban calidad (varios con 0-5 estrellas). Utilidad real ya
cosechada en Go propio; lo no cosechado es deliberado (autoaprobación,
puente de cuentas, código sin licencia o AGPL).

## Integracion Chase v0.67 (M-560, 2026-12-25)

Lucas autorizo el 2026-12-25 14:04 seguir con el clon de Chase pese
a la alerta del sistema. Guardianes quedo integrado en Chase como
paquete Go propio `internal/guardianes` con comando `/guardianes`
(35 comandos), version 0.67, README en 10 idiomas, CHANGELOG y
ESTADO ES/EN y notas docs/version-0.67 ES/EN. Pruebas: go vet y
go test ./... locales en verde (273 paquetes), CI en verde y
corrida release en exito con 21 instaladores (Linux, Windows,
macOS, Termux, APK Android, USB portable y SHA256SUMS). ISO
ChaseOS v0.67-debian construida y verificada en QEMU UEFI por CI,
manifiesto y vitrina latest.json vigentes en 0.67. Releases viejas
borradas conservando vigente y rollback: Chase v0.67+v0.66 y
ChaseOS v0.67-debian+v0.66-debian. Limite honesto: ISO y APK
pasaron CI/QEMU, falta prueba en hardware real del dueno. Ninguno
de los diez proyectos de terceros quedo instalado ni ejecutado;
sin licencia y AGPL rechazados, MIT/Apache solo concepto reescrito
con credito. La alerta de seguridad del sistema no se puede
quitar desde el chat: se trabaja con autorizacion expresa del
dueno por bloque grande, sin autoaprobacion de tarjetas.
