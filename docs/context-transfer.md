# /context-transfer: transferencia anti-degradación semántica

[English](context-transfer.en.md)

Directiva vigente (2026-12-15): cuando un chat se compacta, se llena o
el trabajo pasa a otro agente/chat, el handoff se hace con un bloque
compacto de **6 puntos fijos**, fiel y sin invenciones, listo para
pegar en un chat nuevo o pasar en encargos:

1. **Objetivo principal y metas**
2. **Tareas hechas y pendientes** (separadas; hechas solo con evidencia)
3. **Personas / agentes y su rol**
4. **Decisiones tomadas y por qué**
5. **Links y archivos mencionados** (rutas/URLs/hashes literales)
6. **Siguiente paso exacto**

## Reglas

- Rutas, archivos, repositorios, comandos y resultados reales se
  conservan **literales**; nada se acorta, se «corrige» ni se resume
  perdiendo el identificador exacto.
- Todo dato pendiente o no verificado se marca explícitamente
  `pendiente / no verificado`. Quien recibe el bloque no lo rellena:
  lo verifica o lo pregunta. Rellenar huecos es degradación semántica.
- Cero secretos y cero datos privados sensibles en el bloque; si un
  posible secreto aparece, se enmascara el valor y se nombra el tipo.
- Sin repetir el enunciado del pedido ni pedir confirmación
  innecesaria: el bloque es el estado, no la conversación.
- En Muse: generar el bloque desde estado verificado (cola, archivos,
  commits, evidencia), no de memoria. Si algo no se pudo verificar,
  va marcado, no disimulado.
- En Chase: `/context-transfer` lo genera en Go determinista a
  0 tokens desde meta/plan reales (`internal/transfer`), con tope de
  8.000 runas, truncamiento declarado y perímetro de rutas
  `filepath.Clean` + `EvalSymlinks`. Chase no depende de servidor,
  GemBridge ni Gemini para generarlo; GemBridge solo puede recibirlo
  dentro de un encargo.
