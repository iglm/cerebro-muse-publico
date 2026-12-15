# GemBridge companion Go: paridad completa (M-42, 2026-12-13)

**Español · [English](gembridge-companion-go-paridad.en.md)**

- Orden de Lucas (2026-12-13 05:39 America/Bogota): importar todo el companion Python a `gembridge-companion-go`, ya.
- Repo publico independiente: https://github.com/iglm/gembridge-companion-go
- Commit v0.2.0: `5617ca8cb4df45a210f30a48234a6f6450841580` (padre `905f7c01f76f3bd3b13b756bf7b63a8f5e5eafea`); 68/68 archivos byte-identicos local/remoto por hash de blob.
- Alcance: paridad con `iglm/gembridge-companion` Python v0.5.1; servidor MCP JSON-RPC 2.0 por stdio con 46 herramientas `workflow_*`, mismos nombres/descripciones/esquemas/modos read-write-mixed; cola de misiones schema v2 con compuerta de entrega y verificador distinto; delegacion zero-wait; cuotas; contexto/checkpoints/CSV; batch/quality/inspector; ops patterns/runtime; plantillas e inbox de bloqueos; docs del companion Python en `docs/companion-python/`.
- Implementacion: Go, solo biblioteca estandar, binario unico. CLI: servidor MCP por defecto con `--state-dir`/`--workspace` (env `GEMBRIDGE_COMPANION_HOME`/`GEMBRIDGE_COMPANION_WORKSPACE`), `version`, `demo` sintetico y `context`.
- Verificacion local: `gofmt -l` limpio, `go vet ./...` OK, `go test -count=1 ./...` OK en 18 paquetes con pruebas (102 funciones Test), build OK, `version` = 0.2.0, smoke MCP initialize/tools-list=46/tools-call sintetico OK.
- CI GitHub Actions: run `49100339282` completed success sobre el commit v0.2.0: https://github.com/iglm/gembridge-companion-go/actions/runs/49100339282
- Credito: GemBridge es obra de mingzi206-gh (MIT); companion de Lucas Mateo Tabares Franco. Se actualiza a la par con la rama original mediante revision, portado y verificacion.
- Frontera: produccion GemBridge y emparejamientos intactos; sin credenciales ni datos privados en el repo; escaneo de rutas locales/IP/correos/patrones de token sin hallazgos.
- Prueba segura: compilar y correr con `--state-dir` y `--workspace` temporales propios; no apuntar a produccion sin orden expresa de Lucas.
