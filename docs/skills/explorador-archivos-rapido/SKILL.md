---
name: explorador-archivos-rapido
description: Diseña y verifica operaciones de archivos rápidas y seguras para agentes: carpetas enormes sin congelar, vista previa acotada, comprimidos como ubicación de solo lectura, copia/movimiento con plan y recibo, papelera/cuarentena, búsqueda por nombre con cobertura declarada y transferencia local emparejada. Usar al cosechar exploradores tipo RustyFiles para un agente liviano, un sistema operativo liviano o Muse, o al auditar herramientas de archivos.
---

# Explorador de archivos rápido y seguro

La velocidad no autoriza perder archivos. Todo explorador o módulo de archivos para un agente se juzga primero por no dañar originales, segundo por no congelarse y tercero por explicar qué hizo con evidencia.

## Patrones que sí se cosechan

1. Enumeración paginada y cancelable, con progreso y resultados parciales; nunca cargar una carpeta enorme completa en memoria ni bloquear la conversación.
2. Vista previa acotada por tamaño, tiempo y memoria, en proceso separado cuando el formato sea complejo; nunca ejecutar contenido previsualizado.
3. Archivos comprimidos primero como ubicación de solo lectura; extracción explícita con defensa contra rutas `../`, enlaces simbólicos peligrosos, bombas de descompresión y sobrescritura.
4. Operaciones con plan y recibo: origen, destino, conflictos, hash cuando importe, papelera o cuarentena, deshacer cuando sea posible y verificación final en destino.
5. Búsqueda por nombre con índice local opcional, invalidación por cambios y cobertura declarada; no prometer que se indexó todo el disco si no ocurrió.
6. Transferencia local solo con emparejamiento visible, identidad por huella, cifrado, reanudación, hash final, carpeta de recepción separada y aprobación por dispositivo.

## Lo que no se copia por entusiasmo

No meter un explorador gráfico completo dentro de un agente liviano, no activar shell alternativo, explorador predeterminado, diálogos del sistema, elevación, Dock, complementos ni actualización automática en la primera prueba. No descargar desde sitios imitadores. No desactivar antivirus ni crear exclusiones para forzar una prueba. No probar borrado, renombrado masivo o conversión sobre originales únicos.

## Pruebas mínimas

Carpeta sintética de 100.000 archivos, nombres Unicode y largos, rutas con espacios, archivos bloqueados, disco lento o USB, ZIP con `../`, ZIP bomba, enlaces simbólicos, conflictos de nombre, cancelación a mitad de copia, reanudación, borrado a cuarentena y restauración. Medir en la máquina real del usuario; un benchmark ajeno en NVMe potente no promete el mismo resultado en disco mecánico, red o carpeta fría.

## Ejemplo de veredicto

En una auditoría de 2026, un explorador Rust joven obtuvo cosecha selectiva: patrones sí, código gráfico dentro del agente no, paquete glibc dentro de un sistema Alpine no. En Windows, prueba portable aislada con hash oficial y funciones invasivas apagadas. En el sistema liviano, híbrido opcional solo tras paquete reproducible y prueba de arranque/hardware.
