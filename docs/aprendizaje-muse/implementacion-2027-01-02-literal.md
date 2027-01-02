# Instalación literal código ajeno — 2027-01-02

Lucas confirmó expresamente el 2027-01-02 01:07 America/Bogota: «Confirmado ejecuta código ajeno», tras autorización de las 00:55.

## Auditoría previa (texto plano)
- Rowfox `danielfullsite/rowfox` commit `44df44517fe9a7b3ba7b475721002f4dbebb2a91`, licencia MIT, versión 0.7.8, dependencias obligatorias ninguna (opcionales openpyxl/mcp no instaladas), núcleo sin llamadas de red (grep urllib/requests/socket/subprocess/eval/exec sin hallazgos; solo namespace XML).
- agent-self-files en `mossen/muse-skills` commit `076a80601d68561f8640decaa3a9936fe69a2ff1`, licencia MIT, solo SKILL.md + skill.yaml, sin código ejecutable.

## Ejecución literal aislada
Rowfox se ejecutó literal dentro de caja Bubblewrap sin red (`run-sandboxed`), solo con repo y CSV de prueba declarados:
- Tabla buena: `Rowfox PASS`, 3/3 matched, changed 0, salida 0.
- Tabla intercambiada (total correcto 60): `Rowfox FAIL`, changed 2, F-1 hectareas 10→20, F-2 20→10, salida 1.
- Lanzador reversible propio `~/workspace/aprendizaje-muse/instaladas-2027-01-02/bin/rowfox-aislado` reproduce el FAIL con salida 1. Borrar esa carpeta desinstala todo; nada quedó en PATH ni config.
- Freno honesto: `pip install` en la caja falló por setuptools viejo contra `project.license` del pyproject (metadata-generation-failed). No se forzó; la vía literal probada es ejecución aislada desde el clon auditado.

## agent-self-files literal
Skill externa instalada sin pisar la propia en `~/workspace/custom-skills/agent-self-files-externa/` (SKILL.md + LICENSE), SHA-256 idéntico al origen `33c78df6553ded9922cc436868cb7914377e90436de2d3ce586d6b1fa6ea5ac7`.
Auditoría solo lectura de los 7 archivos: IDENTITY 476 B/6 líneas, SOUL 2664/14, USER 4197/19, MEMORY 10240/34, AGENTS 27001/86, TOOLS 4438/22, HEARTBEAT 1386/6. Total 50402 bytes. Sin editar nada.

## Denominador
Herramientas ajenas ejecutadas/instaladas literalmente: 2 de 2 (Rowfox ejecutado aislado probado; agent-self-files instalado como skill documental). Pruebas con resultado esperado: 3 de 3. Instalación pip global: 0, por freno setuptools registrado.
