# Regla de calidad — README con flujos de trabajo en gráfico

**Español · [English](regla-readme-flujos-graficos.en.md)**

**Orden de Lucas Mateo Tabares Franco, 2026-12-11:** todo repositorio suyo, ya hecho o por hacer, lleva README gráfico y profesional con flujos de trabajo en diagrama, al nivel visual de los README de referencia del ecosistema MCP (sin copiar texto ni código ajeno).

## Estándar mínimo por repo

1. **Portada:** hero SVG propio, título, descripción en una línea, badges (licencia, estado/CI, lenguaje o versión) y autor completo cuando aplique.
2. **Tres diagramas Mermaid obligatorios** en la sección `## 🔀 Flujos de trabajo`:
   - **Arquitectura:** piezas y cómo se conectan.
   - **Flujo de trabajo / uso:** paso a paso de entrada → proceso → salida, con decisiones y bloqueos.
   - **Verificación y calidad:** quién verifica (distinto del productor), evidencia, pruebas y ruta de corrección.
3. **Tablas claras:** piezas, comandos o rutas, y estado; nada de códigos sin traducir en la cara principal.
4. **Uso real:** instalación/arranque, ejemplo mínimo y límites honestos (`[por verificar]` lo no comprobado).
5. **Enlaces íntegros:** relativos verificados contra el árbol; externos solo a destinos propios o citados con crédito.
6. **Frontera:** sin secretos, sin caso reservado, sin datos de terceros/clientes en repos públicos; forks conservan crédito upstream y no se les contamina el README si son de campaña PR.
7. **Silencio:** notificaciones ignoradas antes del primer cambio en cada repo nuevo.
8. **Verificación de render:** relectura remota byte a byte, conteo de diagramas y apertura de la página para confirmar hero, badges, Mermaid y tablas visibles.

## Plantilla Mermaid base

```mermaid
flowchart LR
  A["📥 Entrada"] --> B["⚙️ Proceso"]
  B --> C{"¿Verificación distinta?"}
  C -->|Aprueba| D["✅ Salida con evidencia"]
  C -->|Corrige| B
  B -->|Bloqueo| E["⛔ Bloqueo declarado"]
```

## Checklist de cierre

- [ ] Hero + badges + autor completo
- [ ] 3 diagramas Mermaid (arquitectura, flujo, verificación)
- [ ] Tablas y ejemplo de uso
- [ ] Enlaces relativos verificados, cero faltantes
- [ ] Render abierto y visto en GitHub
- [ ] Notificaciones silenciadas
- [ ] Sin secretos ni datos privados en público

## Alcance total — orden de Lucas, 2026-12-11 07:36 Bogotá

> «Todos mis repos públicos y privados tienen que tener esos estándares».

- Aplica a **todo repo propio, público o privado**, hecho o por hacer, incluido `lucasmateo-web`.
- En repos privados sensibles (cliente, datos de terceros, archivo restringido) el README lleva el estándar gráfico completo pero con descripción **genérica**: arquitectura y flujos sin datos personales, sin secretos y sin exponer el contenido; el repo sigue privado.
- Única excepción: forks de campaña PR en repos ajenos (`requests`, `servers`, `xarray`), cuyo README upstream no se toca para no contaminar el pull request; quedan silenciados.
- Verificación 2026-12-11: 20 repos propios en estándar (hero SVG, 4 badges, ≥3 Mermaid, sección de flujos, autor completo), 3 forks de campaña intactos, 23/23 notificaciones ignoradas.
