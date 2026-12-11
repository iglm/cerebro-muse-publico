<p align="center"><img src="assets/readme-hero.svg" alt="Cerebro Muse Público — Lucas Mateo Tabares Franco" width="100%"></p>

<div align="center">

# 🧠 Cerebro Muse Público

### Método verificable para delegar trabajo a agentes de IA sin perder control

**Lucas Mateo Tabares Franco** · Ingeniero Agrónomo · Autor · Constructor de agentes verificables

[![Licencia MIT](https://img.shields.io/badge/licencia-MIT-2ea44f?style=for-the-badge)](LICENSE)
[![Estado](https://img.shields.io/badge/estado-útil_en_observación-f59e0b?style=for-the-badge)](#veredicto)
[![Método](https://img.shields.io/badge/método-productor_≠_verificador-2563eb?style=for-the-badge)](#las-10-reglas)
[![Web](https://img.shields.io/badge/web-lucasmateo.cloud-111827?style=for-the-badge)](https://lucasmateo.cloud)

[Veredicto](#veredicto) · [Cómo funciona](#cómo-funciona) · [Errores y soluciones](docs/errores-exitos-soluciones.md) · [Productos y PR](docs/productos-y-pr.md) · [Sincronización](SINCRONIZACION.md)

</div>

---

## Qué es esto

Este es el **cerebro público alterno** de un sistema real de trabajo con agentes de IA. Se actualiza a la par del cerebro privado, pero solo publica el método, la evidencia y las lecciones que pueden compartirse.

| Cerebro privado | Cerebro público |
|---|---|
| Memoria completa, decisiones internas y contexto personal | Método, errores, éxitos, soluciones y resultados verificables |
| Acceso restringido | Lectura abierta bajo licencia MIT |
| Fuente de verdad operativa | Vitrina y archivo público saneado |

> **Regla de oro:** nada personal, reservado, de terceros ni credencial alguna entra aquí. Si una lección no puede contarse sin exponer datos privados, se cuenta el patrón, no el dato.

## Veredicto

**El sistema de delegación sirvió; no fue un fracaso. Todavía no es automático completo.**

Estado oficial: **útil en observación**.

- ✅ Varios agentes entregaron productos y verificaciones en paralelo.
- ✅ Un agente mensajero pasó de no reclamar a reclamar solo con prioridad.
- ✅ Verificadores independientes cazaron duplicados y defectos reales.
- ⚠️ Algunos agentes aún requieren vigilante instalado y sonda limpia.
- ⚠️ Las verificaciones pares pueden atrasarse si no hay despertar por rol.

## Cómo funciona

```mermaid
flowchart LR
    A[Orden humana] --> B[Cola con prioridad]
    B --> C[Timbre / beacon firmado]
    C --> D[Agente productor]
    D --> E[Reporte en servidor]
    E --> F[Verificador distinto]
    F -->|Aprueba| G[Servida]
    F -->|Corrige| D
    B --> H[Restaurante visual]
    E --> H
    F --> H
    G --> I[GitHub: cerebro y archivo]
```

### La cocina en palabras llanas

| Estado | Qué significa |
|---|---|
| 🕐 **En cola** | Pedido esperando cocinero |
| 🔥 **En el fogón** | Agente trabajando, con latido |
| 🔔 **En verificación** | Plato listo bajo la campana; lo prueba otro |
| ✅ **Servida** | Terminado y cerrado con evidencia |
| ⛔ **Frenada** | Algo lo detiene y se dice qué |

## Las 10 reglas

1. **Quien produce no se aprueba.** Verificador siempre distinto.
2. **Reclamar no es entregar.** Entrega = reporte en servidor, re-leído, con huella.
3. **Prioridad antes que antigüedad** cuando hay dinero o plazo; FIFO dentro de cada prioridad.
4. **Vigilante cada 150 segundos** para trabajador y verificador.
5. **Sonda limpia** antes de declarar automático a un agente: sin intervención humana.
6. **Verificación en vivo el mismo día** antes de abrir un PR externo.
7. **La vitrina refleja la fuente real**; nunca aprueba ni cierra por su cuenta.
8. **Recurso dormido se pone a trabajar** o se declara por qué no.
9. **Acto externo con nombre propio** espera aprobación expresa por pieza.
10. **Todo aprendizaje se documenta** con error, causa raíz, solución y evidencia.

## Resultados que este método ya produjo

| Frente | Resultado |
|---|---|
| Productos vendibles | 5 productos entregados a verificación; ranking con precios y pruebas |
| Mercado | Investigación de marketplace, comparables, precios y cobro internacional |
| Misiones grandes | Dos misiones de investigación 25/25 en verificación |
| Verificación cruzada | Dos agentes locales cazaron duplicados y defectos de forma |
| GemBridge | 4 PR fusionados con crédito + 1 diseño adoptado con coautoría |
| Restaurante | Tablero visual enchufado a la cola real, sincronizado cada 5 minutos |
| Campaña PR | Meta 120 PR fusionados, sin spam, con re-verificación en vivo |

## Mapa del repositorio

| Documento | Contenido |
|---|---|
| [Método de delegación](docs/metodo-delegacion.md) | Roles, cola, timbre, latido, sonda limpia y compuertas |
| [Errores, éxitos y soluciones](docs/errores-exitos-soluciones.md) | Causa raíz y arreglo de cada falla real |
| [Aprendizaje](docs/aprendizaje.md) | Lecciones consolidadas y reglas que quedan |
| [Productos y PR](docs/productos-y-pr.md) | Ranking comercial y campaña 120 PR |
| [GemBridge y restaurante](docs/gembridge-y-restaurante.md) | Aportes upstream y tablero visual |
| [Sincronización](SINCRONIZACION.md) | Cómo se mantiene a la par sin filtrar lo privado |
| [Actualización 2026-12-11](docs/actualizacion-2026-12-11.md) | PR #34, productos, restaurante y vigilantes |
| [Reglas nadie ocioso](docs/reglas-nadie-ocioso.md) | Nadie ocioso, reasignación inmediata al acabar y aprovechar el día al máximo |
| [Nadie ocioso: empresa que produce](docs/nadie-ocioso-empresa-que-produce.md) | Desarrollo completo de la regla de producción continua |

## Ecosistema

- [agent-ops-verification](https://github.com/iglm/agent-ops-verification) — watchdog, leases y veredictos firmados
- [cola-restaurante-misiones](https://github.com/iglm/cola-restaurante-misiones) — tablero visual de misiones
- [gembridge-companion](https://github.com/iglm/gembridge-companion) — cola, prioridad y verificación
- [GemBridge (fork)](https://github.com/iglm/GemBridge) — gateway MCP
- [Catálogo de libros](https://github.com/iglm/lucas-mateo-books-catalog) — 115 libros con DOI
- [agro-field-tools](https://github.com/iglm/agro-field-tools) — herramientas de campo
- [finca-bean-ledger](https://github.com/iglm/finca-bean-ledger) — contabilidad de finca cafetera

## Autor

**Lucas Mateo Tabares Franco** — Sevilla, Valle del Cauca, Colombia.  
Ingeniero Agrónomo, autor de libros técnicos con DOI y constructor de sistemas de agentes verificables.

Web: https://lucasmateo.cloud · GitHub: https://github.com/iglm

## Licencia

MIT. Úsalo, adáptalo y cita la fuente. El método se comparte; los datos privados no.
