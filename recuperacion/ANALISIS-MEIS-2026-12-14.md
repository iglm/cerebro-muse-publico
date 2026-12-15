# Análisis MEIS ↔ cerebro Muse — 2026-12-14

**Español · [English](ANALISIS-MEIS-2026-12-14.en.md)**

Análisis propio, sin ejecutar código de MEIS y sin copiarlo. El fork
`iglm/MEIS` queda limpio en observación: vigilancia de upstream, sin
sincronización automática, como manda la regla de la casa.

## Qué es MEIS

Capa de evolución local para agentes: memoria larga en SQLite con escenas,
etiquetas, confianza y caducidad; propuestas de habilidades con
verificación independiente, aprobación e instalación reversible; biblioteca
de métodos que exige 5 usos y 2 mejoras antes de graduarse a habilidad;
manual de errores con cuarentena; registro de revisiones; descubrimiento
de habilidades con auditoría previa; curaduría que archiva y no borra;
doctor de solo lectura. Python, cero dependencias, MIT.

## Dónde coincide con este cerebro

- Memoria como activo de la persona, local primero.
- Nada se instala ni se aprueba sin verificación independiente.
- Errores registrados con causa y solución, no escondidos.
- Secretos escaneados antes de escribir; nunca en el almacén.
- Archivo con retención en vez de borrado silencioso.
- Honestidad sobre límites: su README declara lo que no garantiza.

## Dónde este cerebro ya va más lejos

- Cola de misiones viva con estados, tamaños y auto-avance verificable.
- Evidencia obligatoria al cerrar: hashes, CI y relectura.
- Reglas de trato y comunicación de la persona como memoria de primera clase.
- Método de recuperación entre cuentas y agentes, que es justo el hueco
  que este companion llena.

## Veredicto

MEIS confirma que la idea original del cerebro público era correcta: un
método para que cada persona recupere su Muse con sus propias memorias.
No se adopta MEIS entero ni se instala: se cosechan ideas, se implementan
con código propio y el fork queda en observación para aprender de sus
actualizaciones y, si aparece fricción real, aportar un PR con método casa.

## Crédito y licencia de origen

Gracias a **Armorys** y a los contribuidores de [MEIS](https://github.com/Armorys/MEIS), proyecto bajo licencia MIT, del que se cosecharon ideas para este companion. No se copió ni se ejecutó código de MEIS; la implementación aquí es propia. Aviso de origen: `Copyright (c) 2026 MEIS contributors`, licencia MIT.
