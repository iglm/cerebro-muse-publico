---
id: patron-manual-compuertas
tipo: metodo
estado: vigente
proyecto: patron-sistemas-casa
actualizado: 2026-12-28
retencion: permanente
---

# Patrón de manual canónico de compuertas

Todo proyecto con automatizaciones termina teniendo varias comprobaciones mecánicas repartidas entre comandos locales, integración continua y revisiones de pieza, y con el tiempo nadie sabe con certeza cuáles bloquean de verdad y cuáles solo avisan. Este patrón lo resuelve con un manual único donde cada compuerta aparece una sola vez con tres datos: el comando que la corre, el significado de su código de salida y qué bloquea en la práctica.

La distinción central del manual es entre bloquear y avisar. Una compuerta que corre en integración continua y detiene la fusión bloquea; una que deja un aviso y termina en verde no bloquea, aunque su nombre suene severo. Tratar un aviso como bloqueo detiene trabajo sin motivo, y tratar un bloqueo como aviso deja pasar errores creyendo que alguien los atajó, así que el manual lo escribe compuerta por compuerta y sin ambigüedad.

El manual también es el lugar donde se asientan las discrepancias entre compuertas, como dos umbrales distintos para el mismo archivo o un comentario de automatización que ya no coincide con el árbol real. Esas discrepancias se escriben con su cifra y su fecha, se decide cuál manda y se corrige la otra, porque una compuerta que discrepa de su hermana sin que nadie lo anote termina ignorada por todos.
