# Auditoría de organización del repo — 2026-12-28

Equivalente público y sanitizado de la Fase 1 aplicada al cerebro privado el mismo día. Foto verificada en disco antes de tocar: 321 archivos, 31 archivos y 8 carpetas de contenido en la raíz más `.github/`, 0 PDF rastreados, `OBEDECE-PRIMERO.md` en 22471 bytes (bajo el techo de 40000), `README.md` y `README.en.md` ya con un solo título de nivel 1, sin menciones vigentes a Drive en los documentos de entrada y sin monolitos mayores de 200000 bytes.

## Fase 1 aplicada

- `.gitignore`: añadidos `*.pdf`, `*.PDF`, `.env.local`, `*.bak` y `*.orig`, conservando las protecciones existentes.
- `OBEDECE-PRIMERO.md`: 22471 → 21714 bytes. Fusionadas las secciones duplicadas de cero espejo conservando la frase única del dashboard, el estándar README reducido a puntero a la regla 3 de las 4 permanentes, y la autorización permanente de crear o borrar repositorios suspendida bajo la nota conservadora que manda preguntar antes.
- `MAPA-DE-CARPETAS.md` nuevo: hogar y estado de cada carpeta, con la regla de un solo hogar por tema.
- `.github/workflows/higiene-repo.yml` nuevo en modo aviso: PDF rastreados, patrones de secretos, tamaño de la puerta, un solo H1, archivos fechados nuevos en raíz y frontmatter solo hacia adelante en archivos cambiados. Nunca bloquea.

## Pendiente declarado

- Fase 2 aplicada el mismo día por orden de Lucas de hacer lo técnicamente mejor: las 10 cosechas fechadas de la raíz se movieron con `git mv` a `cosechas/2026-12/` tras verificar 0 referencias internas en el repo, y `metodo/` (1 archivo) se consolidó dentro de `metodologia/`. El emisor externo de cosecha-foro-25ch debe apuntar a `cosechas/AAAA-MM/` desde su próxima corrida; si vuelve a escribir en raíz, el workflow de higiene lo avisa.
- Frontmatter histórico: no se editan en masa los documentos viejos; la compuerta avisa solo sobre archivos cambiados.
