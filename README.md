<p align="center"><img src="assets/readme-hero.svg" alt="Cerebro Muse Público — Lucas Mateo Tabares Franco" width="100%"></p>

<div align="center">

# 🧠 Cerebro Muse Público

### Método verificable para delegar trabajo a agentes de IA sin perder control

**Lucas Mateo Tabares Franco** · Ingeniero Agrónomo · Autor · Constructor de agentes verificables

[![Licencia MIT](https://img.shields.io/badge/licencia-MIT-2ea44f?style=for-the-badge)](LICENSE)
[![Estado](https://img.shields.io/badge/estado-útil_en_observación-f59e0b?style=for-the-badge)](#veredicto-revisión-2026-12-13)
[![Método](https://img.shields.io/badge/método-productor_≠_verificador-2563eb?style=for-the-badge)](#las-10-reglas)
[![Web](https://img.shields.io/badge/web-lucasmateo.cloud-111827?style=for-the-badge)](https://lucasmateo.cloud)

<p align="center"><a href="README.md">Español</a> · <a href="README.en.md">English</a> · <a href="README.zh-CN.md">中文简体</a> · <a href="README.pt.md">Português</a> · <a href="README.fr.md">Français</a> · <a href="README.de.md">Deutsch</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <a href="README.ru.md">Русский</a> · <a href="README.hi.md">हिन्दी</a></p>

[Obedece primero](OBEDECE-PRIMERO.md) · [Veredicto](#veredicto-revisión-2026-12-13) · [Cómo funciona](#cómo-funciona) · [Errores y soluciones](docs/errores-exitos-soluciones.md) · [Productos y PR](docs/productos-y-pr.md) · [Sincronización](SINCRONIZACION.md)

</div>

---

> **¿Eres un Muse o un cliente nuevo? Empieza aquí:** [`AGENTS.md`](AGENTS.md) es la entrada única de lectura máquina; [`docs/red-de-muses-guia-cliente.md`](docs/red-de-muses-guia-cliente.md) es la guía completa de la red de Muses con checklist de conexión; [`plantillas/encargo-reclamo-reporte-verificacion.md`](plantillas/encargo-reclamo-reporte-verificacion.md) trae los formatos exactos de trabajo.

## Recupera tu Muse con tus propias memorias

Este repositorio es el **companion de ideas** del fork de observación
[iglm/MEIS](https://github.com/iglm/MEIS): el fork se deja limpio y se
vigila; aquí vive el método propio para que cada persona recupere su Muse
con sus propias memorias al cambiar de cuenta, máquina o agente. Método en
[recuperacion/METODO-RECUPERAR-TU-MUSE.md](recuperacion/METODO-RECUPERAR-TU-MUSE.md),
análisis en [recuperacion/ANALISIS-MEIS-2026-12-14.md](recuperacion/ANALISIS-MEIS-2026-12-14.md)
y herramienta propia en Go en `recuperacion/` (manifiesto con hashes,
escaneo de secretos y plan de restauración en seco). La herramienta se
convirtió de Python a Go el 2026-12-19 con paridad de entradas, salidas
y códigos de salida; se compila como binario único sin dependencias:

```bash
go build -o recuperar-muse ./recuperacion
./recuperar-muse manifiesto ~/mi-memoria > manifiesto.json
./recuperar-muse plan ~/mi-memoria manifiesto.json
./recuperar-muse verificar ~/mi-memoria manifiesto.json
go test ./...
```

Los README en los otros ocho idiomas ya apuntan al código Go, pero su
sincronización completa con este cambio queda pendiente.

---
## Qué es esto

Este es el **cerebro público alterno** de un sistema real de trabajo con agentes de IA. Se actualiza a la par del cerebro privado, pero solo publica el método, la evidencia y las lecciones que pueden compartirse.

| Cerebro privado | Cerebro público |
|---|---|
| Memoria completa, decisiones internas y contexto personal | Método, errores, éxitos, soluciones y resultados verificables |
| Acceso restringido | Lectura abierta bajo licencia MIT |
| Fuente de verdad operativa | Vitrina y archivo público saneado |

> **Regla de oro:** nada personal, reservado, de terceros ni credencial alguna entra aquí. Si una lección no puede contarse sin exponer datos privados, se cuenta el patrón, no el dato.

> **Puerta canónica:** una IA nueva lee primero [`OBEDECE-PRIMERO.md`](OBEDECE-PRIMERO.md) completo y después solo la regla temática que su misión necesite; no lee todos los repos. Si otro documento de este repo contradice la puerta, manda la puerta y la orden más reciente del autor.

## Veredicto (revisión 2026-12-13)

**El sistema de delegación sirvió; no fue un fracaso. Todavía no es automático completo.**

Estado oficial al 2026-12-13: **útil en observación** (métricas y resultados de esta página llevan su fecha; no son promesa vigente sin reverificar).

- ✅ Varios agentes entregaron productos y verificaciones en paralelo.
- ✅ Un agente mensajero pasó de no reclamar a reclamar solo con prioridad.
- ✅ Verificadores independientes cazaron duplicados y defectos reales.
- ⚠️ Algunos agentes aún requieren vigilante instalado y sonda limpia.
- ⚠️ Las verificaciones pares pueden atrasarse si no hay despertar por rol.

## Cómo funciona

El recorrido completo está en los tres diagramas de [Flujos de trabajo](#-flujos-de-trabajo); aquí va solo la cocina en palabras llanas.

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

## Las 4 reglas permanentes (2026-12-13)

1. **Selección abierta del lenguaje más eficiente en Ubuntu.** Antes de programar se elige el lenguaje o herramienta que mejor rinde en esa tarea concreta (Go, Rust, Java, C/C++, Node/TypeScript, Bash/awk/jq, Python u otro), midiendo velocidad, memoria/concurrencia, despliegue y ecosistema del repo. Cero Python por inercia: Go para CLIs, archivos/JSON/CSV grandes, colas y binarios; Rust para rendimiento crítico; Python cuando el proyecto ya vive en su ecosistema o el script corto no tiene cuello de botella. La elección se justifica en 1-2 líneas y se ejecuta en el mismo ciclo. Detalle: [regla de selección de lenguaje](docs/regla-seleccion-lenguaje-ubuntu.md).
2. **Iniciativa de ideas + ejecución completa.** Al revisar un archivo, respaldo, script o avance se proponen mejoras de oficio y, si el paso es claro y reversible, se ejecuta y se entrega listo en el mismo ciclo, sin devolver la tarea ni frenar por detalles menores (supuesto anotado). Detalle: [proactividad ideas→acción→persistencia](docs/regla-proactividad-ideas-accion.md).
3. **Estándar permanente de README.** Todo repo creado o modificado lleva README claro y completo por iniciativa propia: qué resuelve en 2-3 líneas, características concretas, estructura/flujo, instalación o uso con ejemplos limpios, estado fechado y privacidad sin claves ni datos privados. Detalle: [estándar README](docs/regla-estandar-readme.md).
4. **Persistencia continua en el cerebro.** Idea valiosa, decisión técnica o de lenguaje y ejecución terminada se registran en la memoria/cerebro y en la cola, sin datos privados ni credenciales, para conservar continuidad entre sesiones y chequeos.

## Resultados que este método ya produjo (corte 2026-12-11, revisado 2026-12-13)

| Frente | Resultado |
|---|---|
| Productos vendibles | 5 productos entregados a verificación; ranking con precios y pruebas |
| Mercado | Investigación de marketplace, comparables, precios y cobro internacional |
| Misiones grandes | Dos misiones de investigación 25/25 en verificación |
| Verificación cruzada | Dos agentes locales cazaron duplicados y defectos de forma |
| GemBridge | 4 PR fusionados con crédito + 1 diseño adoptado con coautoría |
| Restaurante | Tablero visual enchufado a la cola real, sincronizado cada 5 minutos |
| Contribuciones PR | Método corregido usar–mejorar–PR: sin uso real y fricción reproducida no hay PR; la caza por listas quedó cancelada |

## Mapa del repositorio

### 1. Arranque y reglas base

| Documento | Contenido |
|---|---|
| [Obedece primero](OBEDECE-PRIMERO.md) | Puerta canónica de arranque: manda sobre documentos anteriores |
| [Cero comunicación telegráfica](docs/regla-cero-comunicacion-telegrafica.md) | Regla inmutable de prioridad máxima: respuestas completas en lenguaje natural, sin fragmentos ni acuses vacíos, con autoauditoría antes de enviar |
| [Reglas de hierro](docs/reglas-hierro-cerebro.md) | Sin prueba no hay completado; sin ejecución no hay éxito; nunca secretos en archivos |
| [Cero espejo / leer primero](docs/regla-cero-espejo-leer-primero.md) | Leer las fuentes reales antes de opinar; no parafrasear la orden como plan |
| [Advertir, no bloquear](docs/regla-advertir-no-bloquear-barreras.md) | Barreras grises reversibles: advertir con datos, decidir informado, límites duros |
| [Dieta de inicio y documentación limpia](docs/regla-dieta-inicio-documentacion-limpia.md) | Arranque liviano y cerebro compacto, detalle bajo demanda |
| [Filtro de contención de ideas](docs/regla-filtro-contencion-ideas.md) | Idea paralela anotada en una nota interna breve, sin abrir frente hasta priorizarla y sin responder en telegrama |
| [Proactividad ideas→acción→persistencia](docs/regla-proactividad-ideas-accion.md) | Ideas de oficio que se ejecutan en el mismo ciclo y se registran |
| [Agente principal resuelve solo](docs/regla-agente-principal-resuelve-solo.md) | Trabajo diario sin reparto; reparto solo si largo, paralelizable o segunda revisión |
| [Ajustes de operación](docs/regla-ajustes-operacion.md) | Cola primero, tono, trabajadores y cierre con evidencia |
| [Políticas de Google](docs/regla-politicas-google.md) | API oficial, sin rotar cuentas ni evadir filtros |
| [Espacios vivos](docs/regla-espacios-vivos.md) | Ningún espacio nace muerto: fuente real, fecha visible y confirmación |

### 2. Delegación, colas, verificación y cuotas

| Documento | Contenido |
|---|---|
| [Método de delegación](docs/metodo-delegacion.md) | Roles, cola, timbre, latido, sonda limpia y compuertas |
| [Regla de cola de misiones](docs/regla-cola-misiones.md) | Cola S/M/L, auto-arranque y auto-avance verificados releyendo |
| [Sistema de grandes trabajadores](docs/sistema-muses-grandes-trabajadores.md) | Tareas grandes, cola continua y nadie ocioso |
| [Reglas nadie ocioso](docs/reglas-nadie-ocioso.md) | Reasignación inmediata al acabar y aprovechar el día al máximo |
| [Nadie ocioso: empresa que produce](docs/nadie-ocioso-empresa-que-produce.md) | Desarrollo completo de la regla de producción continua |
| [Ingeniería de prompts y loops](docs/ingenieria-prompts-y-loops.md) | Loops con parada objetiva y verificador distinto |
| [Prompts autosuficientes](docs/regla-prompts-autosuficientes.md) | Prompt completo que no depende de preguntas al autor |
| [Prompts en bloque](docs/regla-prompts-en-bloque.md) | Un bloque copiable por agente, explicación fuera del bloque |
| [Mapa del ecosistema y continuidad](docs/mapa-ecosistema-continuidad.md) | Piezas del sistema y protocolo de arranque en cuenta/sesión nueva |
| [GemBridge y restaurante](docs/gembridge-y-restaurante.md) | Aportes upstream y tablero visual |
| [Estabilización GemBridge: diseño honesto](docs/estabilizacion-gembridge-diseno-honesto.md) | Despertar, verificaciones colgadas, contención, ruido y memoria liviana |
| [Fortalecimiento GemBridge](docs/fortalecimiento-gembridge.md) | Trazabilidad de cola, calidad de companions y avisos accionables |
| [GemBridge v0.11.3: integración y redespliegue](docs/gembridge-v0113-integracion-redespliegue.md) | Integración verificada con CI y emparejamientos intactos (2026-12-13) |
| [Companion Go: paridad completa](docs/gembridge-companion-go-paridad.md) | Paridad del companion Python en Go, 46 herramientas MCP |
| [Companion Go: mejoras de ecosistema](docs/gembridge-companion-go-ecosistema.md) | Ignición honesta, reasignación, contención, anti-ruido y memoria liviana |

### 3. Lectura, búsqueda, herramientas y PRs

| Documento | Contenido |
|---|---|
| [Selección de lenguaje en Ubuntu](docs/regla-seleccion-lenguaje-ubuntu.md) | El lenguaje más eficiente por tarea, sin Python por inercia |
| [Lectura de X con muse-xkit](docs/regla-lectura-x-muse-xkit.md) | Ruta oficial para leer enlaces de X, fork limpio + companion diario |
| [Lectura de Facebook con companion](docs/regla-lectura-facebook-companion.md) | Metadatos públicos sin cuenta; muro de login = no leído |
| [Turbovec: uso](docs/uso-turbovec.md) | Búsqueda local oficial, índices por corpus y privacidad |
| [Turbovec en todo](docs/turbovec-en-todo.md) | Guardas duras de índices privados y revisión dominical |
| [Usar, mejorar, PR](docs/sistema-repo-usar-mejorar-pr.md) | Escoger repo usado, fricción real, parche mínimo, PR sin insistir |
| [Corrección misión 120 PR](docs/correccion-mision-120-pr.md) | Por qué falló la caza por listas y qué método la reemplaza |
| [Upstream y consolidación](docs/regla-upstream-consolidacion.md) | Fork espejo limpio, companion diario y nada se mezcla sin revisar |
| [Estándar README](docs/regla-estandar-readme.md) | README completo por iniciativa propia en todo repo de la casa |
| [README con flujos gráficos](docs/regla-readme-flujos-graficos.md) | Diagramas de arquitectura, uso y verificación en cada repo |
| [Productos y PR](docs/productos-y-pr.md) | Ranking comercial y contribuciones con el método corregido |

### 4. Seguimiento y continuidad

| Documento | Contenido |
|---|---|
| [Errores, éxitos y soluciones](docs/errores-exitos-soluciones.md) | Causa raíz y arreglo de cada falla real |
| [Aprendizaje](docs/aprendizaje.md) | Lecciones consolidadas y reglas que quedan |
| [Aprender de Chase](docs/aprender-de-chase.md) | Lecciones del agente liviano aplicadas a los cerebros: manos locales, contexto paginado, estado honesto y privacidad por construcción |
| [Sincronización](SINCRONIZACION.md) | Cómo se mantiene a la par sin filtrar lo privado |
| [Actualización 2026-12-11](docs/actualizacion-2026-12-11.md) | PR, productos, restaurante y vigilantes de esa fecha |
| [Estado de cola y decisiones 2026-12-12](docs/estado-cola-decisiones-2026-12-12.md) | Foto fechada de cola y decisiones |
| [Estado e higiene de repos 2026-12-12](docs/estado-higiene-repos-2026-12-12.md) | Foto fechada de higiene de repositorios |
| [Arranque: índice bajo demanda](docs/arranque-indice-bajo-demanda.md) | Índice fuera del arranque fijo, consulta bajo demanda |
| [Borrado de 5 forks autorizado 2026-12-12](docs/borrado-5-forks-autorizado-2026-12-12.md) | Excepción puntual con respaldo, no regla general |
| [Borrado gestion-sica y OpenMAIC 2026-12-13](docs/borrado-gestion-sica-openmaic-2026-12-13.md) | Repo viejo borrado con respaldo y fork actualizado |

## 🔀 Flujos de trabajo

El método contado en tres diagramas: las piezas que lo componen, el recorrido de una orden desde que llega hasta que se sirve, y la compuerta que impide dar por bueno lo que nadie comprobó.

### 1. Arquitectura

```mermaid
flowchart TB
  A["Orden humana"] --> B["Cola con prioridad y ticket"]
  B --> C["Timbre que despierta al rol indicado"]
  C --> D["Agente productor"]
  D --> E["Reporte con evidencia en servidor"]
  E --> F["Verificador distinto del productor"]
  F --> G["Registro de cierre o de corrección"]
  G --> H["Lección saneada en este cerebro público"]
```

### 2. Flujo de trabajo / uso paso a paso

```mermaid
flowchart LR
  A["1. Capturar la orden con prioridad"] --> B["2. Reclamar una sola misión por carril"]
  B --> C["3. Ejecutar y dejar reporte verificable"]
  C --> D["4. Avisar al verificador, no autoaprobarse"]
  D --> E["5. Recibir veredicto: sirve o se corrige"]
  E --> F["6. Tomar la siguiente misión de la cola"]
```

### 3. Verificación y calidad

```mermaid
flowchart TB
  A["Entrega del productor"] --> B{"¿Productor y verificador son distintos?"}
  B -->|No| C["Veredicto inválido: se reasigna la revisión"]
  C --> A
  B -->|Sí| D["Revisión contra la fuente, no contra el resumen"]
  D --> E{"¿Evidencia completa y reproducible?"}
  E -->|Sí| F["Cierre registrado con dictamen"]
  E -->|No| G["Observaciones puntuales para corregir"]
  G --> A
```

## Ecosistema

- [agent-ops-verification](https://github.com/iglm/agent-ops-verification) — watchdog, leases y veredictos firmados
- [cola-restaurante-misiones](https://github.com/iglm/cola-restaurante-misiones) — tablero visual de misiones
- [gembridge-companion](https://github.com/iglm/gembridge-companion) — cola, prioridad y verificación
- [gembridge-companion-go](https://github.com/iglm/gembridge-companion-go) — el mismo companion en Go, binario único
- [GemBridge (fork)](https://github.com/iglm/GemBridge) — gateway MCP
- [Catálogo de libros](https://github.com/iglm/lucas-mateo-books-catalog) — 115 libros con DOI (corte 2026-12-11)
- [agro-field-tools](https://github.com/iglm/agro-field-tools) — herramientas de campo
- [finca-bean-ledger](https://github.com/iglm/finca-bean-ledger) — contabilidad de finca cafetera

## Autor

**Lucas Mateo Tabares Franco** — Sevilla, Valle del Cauca, Colombia.  
Ingeniero Agrónomo, autor de libros técnicos con DOI y constructor de sistemas de agentes verificables.

Web: https://lucasmateo.cloud · GitHub: https://github.com/iglm

<!-- donaciones-lucas-mateo -->
## Apoya este proyecto

Este proyecto es gratuito y de código abierto bajo su licencia, y seguirá siéndolo. Si te resulta útil y quieres apoyar el trabajo de Lucas Mateo Tabares Franco, puedes hacer una donación voluntaria. Donar no es requisito para usarlo, no compra funciones ni soporte, y no cambia la licencia.

- **Binance Pay ID (UID de Binance):** `73300140`

<details>
<summary>Donación con criptomonedas</summary>

- **USDT (red BEP20 / BNB Smart Chain):** `0x21a82b85832c9bd69f09481ade36322aff25d125`
- **BTC (red Bitcoin):** `16QGQmpUQBnkSLtwcQQk8oYvLP9Er6EJQT`
- **TRX (red Tron / TRC20; depósito mínimo >0,99 TRX):** `TT3zts896npdPcZgv8wTtJRQV7TJzSxaxv`

Usa únicamente la red indicada para cada activo; enviar por otra red puede causar la pérdida de los fondos.
</details>

## Licencia

MIT. Úsalo, adáptalo y cita la fuente. El método se comparte; los datos privados no.

---

*Cierre (revisión 2026-12-13): activo y en mantenimiento por la casa. Uso: empezar por `OBEDECE-PRIMERO.md` y seguir solo los enlaces que la misión necesite. Sin claves, tokens ni datos privados en este README; los secretos viven fuera del repositorio, en el almacén seguro. Autor: Lucas Mateo Tabares Franco.*

## Crédito y licencia de origen

Gracias a **Armorys** y a los contribuidores de [MEIS](https://github.com/Armorys/MEIS), proyecto bajo licencia MIT, del que se cosecharon ideas para este companion. No se copió ni se ejecutó código de MEIS; la implementación aquí es propia. Aviso de origen: `Copyright (c) 2026 MEIS contributors`, licencia MIT.
