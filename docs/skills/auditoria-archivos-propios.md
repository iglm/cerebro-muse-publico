---
name: auditoria_archivos_propios
description: Auditar archivos propios de Muse antes de podar o comprimir, con bytes reales, tabla de disposición por hecho e identificadores que sobreviven, sin derogar reglas en silencio.
---

# Auditoría de archivos propios

Origen del patrón: agent-self-files, MIT, https://github.com/mossen/muse-skills, aprendido el 2027-01-01 e implementado con código propio el 2027-01-02 tras autorización expresa de Lucas. No se instaló ni se ejecutó el contenido ajeno por marca de riesgo de ejecución del sistema.

## Procedimiento

1. Medir antes de tocar: `python3 ~/workspace/custom-skills/auditoria-archivos-propios/auditar_archivos.py ARCHIVOS --salida tabla.csv`.
2. Tabla de disposición línea por línea y, en líneas largas, hecho por hecho: conservar, comprimir, mover o retirar, con razón.
3. Cada regla se queda donde la lee quien debe obedecerla, incluido el archivo de chequeos periódicos; moverla a un archivo que ese lector no abre equivale a derogarla.
4. Identificadores, nombres, fechas, enlaces, hashes y marcadores de vigencia sobreviven a la compresión o se declara su retiro.
5. Pruebas pareadas antes y después con preguntas reales; guarda contra recrecimiento midiendo bytes en cada poda. Nunca podar sin respaldo fechado.
