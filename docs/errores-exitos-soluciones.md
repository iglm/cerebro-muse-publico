# Errores, éxitos y soluciones

**Español · [English](errores-exitos-soluciones.en.md)**

## Éxitos con evidencia

- **Productos 5/5 a verificación** antes de la meta, con ranking, precios y pruebas.
- **Mensajero reparado:** de no reclamar a reclamar solo con prioridad y sonda limpia.
- **Dos misiones grandes 25/25** de investigación y ranking.
- **Verificadores locales** cazaron duplicados PR y defectos de forma en productos.
- **Restaurante enchufado:** de vitrina congelada a tablero vivo cada 5 minutos.
- **Aportes upstream usados con crédito:** 4 PR fusionados y 1 diseño adoptado con coautoría.

## Errores y arreglo

| Error | Causa raíz | Solución |
|---|---|---|
| Agentes no despertaban | Timbre sano, receptores sin vigilante | Vigilante 150 s por trabajador y verificador + sonda limpia |
| Mensajero moría al despertar | Proceso hijo dentro de servicio de un solo disparo | Unidad transitoria propia fuera del grupo |
| Enlaces viejos bloqueaban mercado | FIFO puro sin prioridad | Prioridad P0–P3 en el reclamo, FIFO dentro del rango |
| Lista PR con duplicados | Verificación por búsqueda, no en vivo | Re-verificar issue, timeline y restricciones el mismo día |
| Tablero congelado 17,5 h | Sincronización en una sola dirección | Leer cola viva, reconciliar y verificar frescura |
| Compuerta externa se escapó en prueba | Detección por palabra exacta | Raíces de palabra + doble prueba de retención |
| Verificaciones huérfanas | Sin verificador asignado ni despertar por rol | Verificador cruzado declarado y vigilante de verificador |
| Recursos dormidos | Herramientas instaladas sin misión | Rotación con entregable concreto o causa declarada |
| Productos con defectos de forma | Enlaces externos y entrega incompatible | Formulario limpio, cero enlaces, entrega por conector |

## Métrica que importa

No «cuántos agentes hay», sino: **cuántos despiertan, reclaman, entregan y pasan verificación sin intervención humana**.
