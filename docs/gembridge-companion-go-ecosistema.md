# GemBridge companion Go v0.3.0 — mejoras de ecosistema (2026-12-13)

**Español · [English](gembridge-companion-go-ecosistema.en.md)**

Orden de Lucas 2026-12-13 06:04 Bogotá: implementar en el companion de Go las 5 mejoras del ecosistema.

- Repo: https://github.com/iglm/gembridge-companion-go (público, MIT, autor Lucas Mateo Tabares Franco; crédito a mingzi206-gh por GemBridge).
- Commit: 4ef8b56b8ad2363a80ee3e95608da1b92c6a9fc5 (padre 5617ca8cb4df45a210f30a48234a6f6450841580), 71/71 archivos byte-idénticos local/remoto.
- Paquete `internal/ecosystem`: 1) ignición honesta, un aviso accionable con prompt, Autonomous=false siempre; 2) reasignación de verificaciones colgadas a agente activo distinto del productor, o Pending explícito; 3) contención de avalancha S/M/L FIFO con WIP y máximo una decisión humana; 4) anti-ruido: mismo hash = silencio, ventana de supresión y horario silencioso que difiere; 5) memoria liviana: pack de arranque bajo presupuesto de bytes con punteros y recorte declarado.
- CLI `ecosystem` sintética + docs/mejoras-ecosistema.md + smoke en CI. Paridad MCP 46 herramientas intacta; producción GemBridge y emparejamientos intactos.
- Pruebas locales Go 1.22: gofmt limpio, go vet OK, go test -count=1 ./... OK 19 paquetes / 109 Test, build/version 0.3.0/demo/ecosystem OK.
- CI GitHub Actions run 49101797769 completed success.
- Cola: M-47 completada verificada releyendo cola.json.
