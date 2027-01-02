---
name: verificacion_filas_fuente
description: Verificar exportaciones, formatos de campo y tablas contra la fuente fila por fila por identificador, cazando filas intercambiadas aunque totales y conteos coincidan.
---

# Verificación de filas contra la fuente

Origen del patrón: Rowfox, MIT, https://github.com/danielfullsite/rowfox, aprendido el 2027-01-01 e implementado con código propio de la casa el 2027-01-02 tras autorización expresa de Lucas. No se instaló ni se ejecutó el código ajeno por marca de riesgo de ejecución del sistema; esta skill es reescritura propia.

## Procedimiento

1. Antes de entregar cualquier tabla generada, comparar contra la fuente original por identificador estable, nunca solo por totales o conteo.
2. Ejecutar `python3 ~/workspace/custom-skills/verificacion-filas-fuente/verificar_filas.py FUENTE EXPORTACION --id id` cambiando `id` por la columna identificadora real.
3. Soporta CSV, TSV, JSON lista de objetos y tabla Markdown. Sin red y sin dependencias.
4. PASS solo con errores igual a cero. FAIL obliga a corregir la exportación y repetir; registrar denominador fuente, exportación, identificadores comparados y errores.
5. Casos que debe cazar siempre: filas intercambiadas con total correcto, faltantes, sobrantes, duplicados y campo cambiado.
