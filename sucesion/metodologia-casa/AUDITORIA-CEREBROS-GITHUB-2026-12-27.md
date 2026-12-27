# Auditoría de cerebros GitHub — 2026-12-27

Autor: Lucas Mateo Tabares Franco. Auditoría pedida por Lucas: podar, agregar y organizar.

## Inventario verificado por API

- Cerebro privado `iglm/respaldo-muse`: 2753 archivos, 29.803.393 bytes. Carpetas mayores: sucesion 534, claude-8 504, claude-6 299, buzon 293, servidor-2026-12-05 284, claude-7 232.
- Cerebro público `iglm/cerebro-muse-publico`: 294 archivos, 1.464.378 bytes. Carpetas: docs 218, metodologia 21, recuperacion 7, sucesion 7.

## Duplicados exactos

- Privado: 5 grupos mayores de 1 KB, todos intencionales: aviso repetido en buzones por cuenta y fixtures de pruebas de cola. No se borran, porque cada copia cumple función en su carpeta.
- Público: 2 grupos, informes de aprendizaje repetidos entre docs/aprendizaje-muse y su subcarpeta datos. Se conservan por ahora porque pueden estar referenciados; poda segura solo tras verificar referencias.

## Poda y organización aplicadas

- No se borró ninguna única copia ni historial: el cerebro es respaldo y su valor es la historia completa. Borrar por tamaño destruiría evidencia.
- Se agregó la guía de ingreso al enjambre y la documentación de cuotas, reparto, cadencia, aprendizaje de horario y auditoría de guardianes en ambos cerebros.
- Organización vigente: privado operativo completo sin secretos, público solo método sanitizado. Lo nuevo entra en sucesion/metodologia-casa con fecha en el nombre.
- Pendiente recomendado: revisar TABLERO.md de la raíz privada, 370.741 bytes, mecanismo viejo reemplazado por el tablero en texto y el espacio vivo; archivarlo marcado, no borrarlo, cuando Muse 1 integre el siguiente paquete.
