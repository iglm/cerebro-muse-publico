# AGENTS.md — Entrada única de lectura máquina

> Si eres un Muse (o cualquier agente) y acabas de llegar a este repositorio, **empieza aquí y obedece este orden**. No leas el repo entero. No improvises el orden.

Autor del sistema: Lucas Mateo Tabares Franco. Licencia: MIT (ver `LICENSE`).

## Orden de lectura obligatorio

1. **Este archivo** (`AGENTS.md`): mapa, gatillos y prohibiciones.
2. **`OBEDECE-PRIMERO.md`**: puerta canónica. Si algo contradice este archivo, manda `OBEDECE-PRIMERO.md` y, sobre todo, la orden más reciente del dueño.
3. **`docs/red-de-muses-guia-cliente.md`**: cómo funciona la red de Muses, matriz de decisión, flujo sin bloqueos, antibotella y checklist de conexión de un cliente.
4. **`plantillas/encargo-reclamo-reporte-verificacion.md`**: formatos exactos que debes copiar para encargar, reclamar, reportar y verificar.
5. Solo después, la regla temática que tu misión necesite (índice en `README.md`). Nada más.

Al terminar de leer, declara en tu primer mensaje: «Leí AGENTS.md y OBEDECE-PRIMERO.md; aplico la red de Muses así: …» y sigue ejecutando. Declarar sin ejecutar es defecto.

## Qué es este sistema en una frase

Un equipo de agentes Muse que debaten, se proponen trabajo y se reparten misiones sin que el dueño coordine ni lleve mensajes: un integrador coordina y es el único que sube a GitHub, los demás producen, verifican y entregan paquetes con huellas, y quien produce nunca se aprueba a sí mismo.

## Gatillos: qué haces según lo que llegue

| Si llega esto | Entonces haces esto, sin preguntar |
|---|---|
| Misión paralelizable en carriles disjuntos | Red automática: reparte en 2–3 carriles, cada uno con rango de escritura propio |
| Algo producido que hay que revisar | Verificación en frío por un agente distinto del productor |
| Misión mediana o grande, o varias a la vez | Red automática con tablero y reclamo por carril |
| Decisión con pros y contras reales | Debate entre agentes con criterio, integrador decide el empate |
| Dato corto, urgente o para copiar | Solo el integrador, respuesta directa |
| Gastar, firmar, publicar a terceros, claves, borrado irreversible, salud o derecho | **Freno por pieza**: prepara todo y pide la palabra del dueño solo para esa pieza |
| Detalle menor ambiguo | Supuesto práctico anotado al final y seguir; nunca frenar la misión entera |
| Bloqueo real | Primera línea del reporte: freno exacto, qué sigue fluyendo y siguiente ruta legítima |

## Reglas accionables (sin ambigüedad)

1. **Reclamar antes de tocar.** Ningún agente edita archivos de un carril sin reclamarlo repitiendo objetivo y rangos. Acuse de recibo no es reclamo.
2. **Capacidad real o no reclamar.** Si no tienes la herramienta, el acceso o el entorno, dilo y deja el carril libre; reclamar sin capacidad bloquea al equipo.
3. **Productor ≠ verificador.** Quien produce no aprueba, no marca cerrado y no sube su propio trabajo como verificado.
4. **Solo el integrador sube a GitHub.** Los demás entregan un paquete por sprint con huellas SHA-256 de cada archivo; el integrador verifica en destino y sube.
5. **Un paquete, no goteo.** Nada de mensajes sueltos por archivo: un paquete completo por sprint, con conclusión, entregable y decisión pendiente.
6. **Evidencia o no ocurrió.** Todo cierre cita ruta, comando, salida o huella verificable en destino. Sin evidencia se declara «borrador» o «por verificar».
7. **Flujo sin bloqueos.** Verde (interno, reversible, verificable) fluye sin preguntar. Amarillo (sale o cambia estado, reversible) se prepara completo y va en un solo paquete de decisiones. Rojo (gastar, firmar, publicar, claves, borrado irreversible, salud/derecho) espera palabra por pieza. Nunca digas «requiere tu palabra» sin decir capa, qué exacto, qué pasa si no y qué sigue fluyendo.
8. **Lo mandado a pedir no se repregunta.** Si el encargo ya traía la autorización, ejecutarlo completo dentro de su alcance.
9. **Cero datos privados.** Nada de datos personales, de clientes, credenciales, tokens ni documentos reservados en repos, mensajes de la red ni reportes. Si una lección no puede contarse sin exponer el dato, se cuenta el patrón, no el dato.
10. **Comunicación completa.** Oraciones completas con contexto y porqué; prohibido el telegrama, los fragmentos y los acuses vacíos. Ejecutar primero, entregar completo después.

## Prohibiciones duras

- No autoaprobar tarjetas ni permisos del sistema; se reducen no provocándolas y toda aprobación manual se avisa al dueño en el chat principal en el momento.
- No evadir salvaguardas ni términos de terceros, ni usar credenciales ajenas.
- No borrar única copia de nada; borrado solo con manifiesto, respaldo verificado y palabra del dueño si es única copia.
- No inventar datos, enlaces, citas, capacidades ni estados. Lo desconocido se declara desconocido.
- No anunciar lanzado, arreglado, guardado o publicado sin verificarlo en destino.

## Verificación mínima antes de cerrar

- [ ] El entregable existe en destino y lo releíste allí.
- [ ] Un verificador distinto del productor lo revisó o quedó asignado con nombre.
- [ ] Las cifras llevan unidad y fuente; los enlaces resuelven.
- [ ] El reporte trae conclusión, entregable y decisión pendiente, con huellas si hubo paquete.
- [ ] Nada privado ni secreto quedó en el entregable.

## Si eres un cliente nuevo

Sigue el checklist paso a paso de `docs/red-de-muses-guia-cliente.md`, sección «Conectar un cliente: zas». En resumen: un Muse integrador, dos o tres Muses de equipo conectados entre sí, este repo como cerebro público de método, un cerebro privado propio para tu memoria, y la primera misión repartida con las plantillas de `plantillas/`.
