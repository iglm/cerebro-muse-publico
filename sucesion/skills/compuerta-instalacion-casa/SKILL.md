---
name: compuerta_instalacion_casa
description: Compuerta previa de la casa antes de instalar o adoptar cualquier skill, repo, MCP, script o servicio que llegue por enlace. Veredicto BLOQUEAR, REVISAR o PASA con evidencia archivo y línea, sin ejecutar código de terceros.
---

# Compuerta de instalación de la casa

Origen: patrón cosechado el 2026-12-31 de `muse-noonpage/link-vet` (MIT), uno de los 12 repos del tuit de JasperDai999 que Lucas ordenó implementar con la red. Skill propia, no copia del código ajeno.

## Procedimiento

1. Clasificar el enlace: skill, repo, MCP, script, servicio o pago. Registrar autor, licencia, fecha de último cambio y tamaño antes de leer promesas.
2. Leer README y archivos reales en solo lectura. Nunca ejecutar, compilar ni instalar código de terceros durante la auditoría.
3. Escaneo estático buscando: acceso a credenciales o memoria del agente, exfiltración, descargar y ejecutar, código ofuscado, inyección de prompt, instrucciones de ocultar al usuario, evasión de salvaguardas, comandos destructivos, ganchos al cargar, enlaces simbólicos que escapan, persistencia innecesaria, autoaprobación de tarjetas y rotación de cuentas.
4. Revisar alcance contra propósito: qué permisos pide, qué red toca, qué archivos escribe, si el beneficio medido supera lo que la casa ya tiene.
5. Veredicto con evidencia: BLOQUEAR si hay credenciales, exfiltración, autoaprobación o evasión; REVISAR si hay red a servidor del autor, shell amplio, instalación de paquetes o claves; PASA solo con licencia clara, alcance estrecho y prueba de uso propia.
6. Adoptar como skill propia reescrita, nunca instalar tal cual. Registrar ficha de cosecha con origen, licencia, veredicto y qué se descartó. Al actualizar, reauditar solo el cambio.
