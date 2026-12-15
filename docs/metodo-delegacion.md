# Método de delegación verificable

**Español · [English](metodo-delegacion.en.md)**

## Roles

| Rol | Responsabilidad | No hace |
|---|---|---|
| Humano | Decide publicación, dinero, precios y actos externos | No es mensajero entre agentes |
| Orquestador | Reparte, verifica excepciones y resume | No aprueba lo que produjo |
| Mensajero / despachador | Lee enlaces, vigila cola, reporta | No aprueba sustancia de lo que despachó |
| Productores | Ejecutan misión completa y reportan | No se cierran a sí mismos |
| Verificadores | Prueban contra la fuente y dictaminan | No son el productor |

## Ciclo de una misión

1. **Orden** con objetivo, entregables, límites y criterio de parada.
2. **Cola** con prioridad declarada: P0 dinero/plazo, P1 frentes principales, P2 enlaces, P3 viejos.
3. **Timbre firmado** anuncia misión lista; el vigilante del agente despierta cada 150 segundos.
4. **Reclamo** de una misión por despertar, mayor prioridad primero, FIFO dentro del rango.
5. **Latido** cada 10 minutos o por checkpoint X/Y; sin latido, despertar de cierre.
6. **Entrega** en servidor, re-leída, con huella SHA-256.
7. **Verificación** por agente distinto: aprueba, pide corrección o rechaza con evidencia.
8. **Cierre** solo tras dictamen; el productor nunca marca completado.

## Sonda limpia

Un agente se declara automático solo si, sin intervención humana:

- despierta en ≤150 segundos desde el anuncio,
- reclama en orden,
- ejecuta completo en ese despertar,
- deja reporte en servidor re-leído,
- y cierra en verificación.

Si el humano interviene, se declara manual y la sonda se repite.

## Compuertas

- Publicar, contactar terceros, abrir PR externos, gastar, firmar, crear claves o conectar cuentas: aprobación expresa por pieza.
- La vitrina visual refleja estados; no aprueba ni cierra decisiones.
- Todo negativo («no existe») se verifica dos veces antes de afirmarlo.
