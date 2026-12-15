# Regla permanente: selección abierta del lenguaje más eficiente en Ubuntu (2026-12-13)

**Español · [English](regla-seleccion-lenguaje-ubuntu.en.md)**

Autor: Lucas Mateo Tabares Franco.

Antes de programar o reescribir una herramienta, script o proceso, se elige el
lenguaje o herramienta disponible en Ubuntu más eficiente para esa tarea
concreta, sin elegir Python por inercia. Se mide velocidad de ejecución,
memoria/concurrencia, facilidad de despliegue y ecosistema ya presente en el
proyecto. La elección se justifica en 1-2 líneas y se ejecuta en el mismo
ciclo, sin pedirle al autor que elija ni hacer disertaciones largas.

## Criterios prácticos

- **Go:** CLIs rápidos, procesamiento de archivos/carpetas/JSON/CSV grandes,
  colas y trabajadores locales, automatizaciones en Ubuntu y binarios
  sencillos de desplegar cuando Python se queda lento o pesado.
- **Rust:** rendimiento máximo, manejo fino de memoria/concurrencia o
  herramientas críticas donde el costo de compilación vale la pena.
- **Python:** el proyecto ya vive en Python (paquetes PyPI, librerías
  científicas o de texto) o es un script corto sin cuello de botella relevante.
- **Java, C/C++, Node/TypeScript, Bash/awk/jq u otro:** cuando el ecosistema
  del repo, la plataforma o la tarea lo hacen la opción más eficiente.

## Reglas que la acompañan

1. Iniciativa de ideas + ejecución completa en el mismo ciclo.
2. Estándar permanente de README en todo repo creado o modificado.
3. Persistencia continua: idea, decisión de lenguaje y ejecución se registran
   en el cerebro/memoria y en la cola, sin datos privados ni credenciales.

Frenos por pieza intactos: gastar, firmar, temas sensibles, borrado
irreversible, claves/cuentas, publicar a terceros y repos nuevos siguen
necesitando la palabra expresa del autor.
