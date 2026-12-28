---
id: patron-tablero-sistemas
tipo: metodo
estado: vigente
proyecto: patron-sistemas-casa
actualizado: 2026-12-28
retencion: permanente
---

# Patrón de tablero de sistemas con semáforo

Cuando un proyecto crece hasta tener una docena de sistemas vivos, el estado de cada uno tiende a vivir en la cabeza de quien lo opera, y el conjunto solo se descubre cuando algo se rompe. Este patrón lo resuelve con un tablero único, fechado, donde cada sistema aparece una sola vez con su semáforo y con la prueba que sostiene ese color.

Cada fila lleva el sistema, su semáforo, la fecha del corte, la persona o agente responsable, la dependencia externa que lo puede detener, la prueba concreta revisada en ese corte y el riesgo visible que no debe perderse de vista. Verde significa ordenado y probado en lo revisado, amarillo significa funcionando o documentado con un riesgo o una verificación pendiente, y rojo se reserva para lo roto o detenido esperando una decisión, que además vive en un paquete de decisiones separado y no se disfraza de color.

La regla que hace útil el tablero es que ningún color se afirma sin su prueba en la misma fila: un inventario contado desde los archivos, una prueba automática en verde o una auditoría fechada. Y la regla que lo mantiene honesto es que lo que no se pudo verificar se escribe como no verificado, con la fuente que falta, en vez de rellenarse con una cifra plausible. El detalle de cada sistema vive en su propia carpeta y el tablero solo enlaza, porque mover la documentación a un índice nuevo rompe las referencias que ya la citan.
