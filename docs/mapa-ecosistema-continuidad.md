# Mapa del ecosistema y protocolo de continuidad — 2026-12-12

**Español · [English](mapa-ecosistema-continuidad.en.md)**

Ecosistema de Lucas Mateo Tabares Franco, verificado por API GitHub 2026-12-12: 36 repositorios (27 públicos, 9 privados; 11 forks; 2 archivados). Versión sanitizada: sin datos privados, personales ni secretos.

## Núcleo y cerebros
- `GemBridge` (fork; `main` espejo y `casa` propio; producción v0.11.2): puente MCP, cola/libro de misiones, reclamos, heartbeat/lease y verificación. Producción no se redespliega sin autorización expresa; upstream no se mezcla automático.
- `gembridge-companion`: compuertas de entrega/evidencia/cuota. `gembridge-adapters`: adaptadores de configuración MCP.
- Cerebro privado completo y `cerebro-muse-publico` sanitizado: reglas, método, sucesión y evidencia compacta; primera lectura `OBEDECE-PRIMERO.md`.
- `cola-restaurante-misiones`: modelo FIFO de tickets/turnos. La cola viva de trabajo se verifica en su fuente local antes de actuar; un repo no prueba estado al minuto.

## Productos y companions
- `turbovec-companion` (búsqueda semántica local; `turbovec` fork limpio), `agro-field-tools` (herramientas de campo), `finca-bean-ledger` (libro de finca), `lucas-mateo-books-catalog` (catálogo de libros/artículos), `humanizador-editorial-casa`, `agent-ops-verification` (watchdogs/leases/verificación).
- Companions propios: `excel-mcp-server-companion`, `facebook-companion`, `muse-xkit-companion`, `n8n-mcp-companion`.
- Forks limpios para parches solo con fricción real y compuertas de licencia/contribución: `GemBridge`, `excel-mcp-server`, `muse-xkit`, `humanizer`, `turbovec`, `requests`, `xarray`, `pygments`, `pip-licenses`, `OpenMAIC`, `iglm.github.io`.
- Archivados: `gestion-sica`, `raquel-agente-telefonico`. Repositorios privados se abren solo con autorización y necesidad de la misión.

## Protocolo de arranque en cuenta o sesión nueva
1. Leer `OBEDECE-PRIMERO.md`, este mapa y solo las reglas que la misión necesite; no leer todos los repos.
2. Verificar estado real en GitHub y en la cola viva releyendo antes de actuar; sin evidencia no hay terminado; productor no se aprueba.
3. Arranque liviano ≤40000 bytes; detalle histórico e índices completos bajo demanda fuera del arranque.
4. Cola primero: ID y criterio de cierre antes de ejecutar, verificación releyendo, S→M→L FIFO; idea nueva en 1 línea sin ejecutar.
5. Exclusiones: no borrar ni crear repositorios sin decisión expresa, no publicar ni redesplegar producción sin autorización, no tocar asuntos privados excluidos.
6. GemBridge es libro/cola/verificación, no alarma confiable; ignición humana explícita y verificaciones pendientes marcadas o reasignadas.
7. Cierre con cerebro compacto actualizado, relectura verificada, cola cerrada y hashes reportados; sin volcados ni secretos.
