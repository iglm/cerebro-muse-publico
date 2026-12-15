# Regla: todos los repos propios bilingües ES/EN

**Español · [English](regla-repos-bilingues.en.md)**
Autor: Lucas Mateo Tabares Franco. Vigente desde el 2026-12-15.

## La regla

1. Todo repo propio, ya creado o por crear, es bilingüe español/inglés en su documentación.
2. Un repo nuevo nace bilingüe desde el primer commit: README en español e inglés con selector de idioma visible, y cada documento nuevo con su par en el otro idioma en el mismo cambio. Ningún repo propio se declara terminado con documentación en un solo idioma.
3. Convención de pares: `foo.md` (español) + `foo.en.md` (inglés); se acepta `README.md` + `README.es.md` cuando el README principal ya está en inglés. También vale un README bilingüe completo en un solo archivo con selector, si ambas versiones están completas y no es un resumen.
4. Los forks de proyectos ajenos quedan fuera: no se traducen ni se tocan por esta regla. En repos ajenos manda el idioma y el estilo del proyecto.
5. Excepciones con criterio escrito, no por olvido: el texto legal de las licencias se conserva en su idioma original, y el contenido editorial puede quedar en un solo idioma si el autor lo decide por pieza.

## Por qué

La documentación bilingüe hace que el método y las herramientas se puedan leer, reutilizar y auditar fuera del círculo hispanohablante, sin perder la versión en español que es la de trabajo diario. Es el mismo criterio de este cerebro público: cada documento con su par, selector visible y cero documentos huérfanos de idioma.

## Gatillo verificable

Antes de cerrar cualquier trabajo que cree o toque un repo propio: contar los pares ES/EN de los Markdown tocados. Si falta un par y no hay excepción escrita, el trabajo no está terminado.
