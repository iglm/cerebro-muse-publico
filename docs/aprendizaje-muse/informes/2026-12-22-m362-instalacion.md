# Instalación combinación mínima segura M-362

Fecha: 22 de diciembre de 2026, America/Bogota. Confirmación expresa de la persona usuaria recibida para instalar solo la combinación mínima segura M-360, sin Mem0 ni Daming-OS.

## Qué quedó instalado
1. Skill propia `~/workspace/custom-skills/caducidad-aprendizaje-muse/SKILL.md`: caducidad con observación 7 días, papelera 7 días y borrado solo con confirmación; conflicto viejo/nuevo por evidencia reciente; aprendizaje buscando primero en casa, desinfectando búsqueda externa y promoviendo método a skill solo tras 5 usos buenos y 2 mejoras verificadas.
2. Piloto aislado `~/workspace/aprendizaje-muse/piloto-operaciones/`: `operaciones.py`, `test_operaciones.py`, `banco_antes_despues.py` y README. Python biblioteca estándar, sin red, sin secretos, sin constitución paralela. Código propio inspirado en patrones MIT de operations-kit; no se copiaron scripts externos ni licencias dudosas.
3. Find-skills solo como radar de lectura dentro del piloto: acción permitida search/read, telemetría apagada con DISABLE_TELEMETRY=1 y DO_NOT_TRACK=1, comando planificado con versión fijada skills@1.12.2 y prohibición mecánica de add/install. No se ejecutó npx ni se instalaron skills de terceros en esta fase, para no descargar CLI externa sin necesidad; cualquier candidata futura pasa auditoría propia y confirmación por skill.

## Qué no se instaló
No Mem0, no Daming-OS, no memory-curator literal, no fragmento global de muse-active-learning, no operations-kit completo y ninguna skill de terceros desde find-skills.

## Pruebas uno por uno
- Caducidad: observar, papelera, borrar_con_confirmacion y vigente probados en unittest.
- Promoción: 5 usos + 2 mejoras pasa; 4 usos no pasa; cuarentena bloquea.
- Prevención: misión con riesgos y plan de evidencia pasa; efecto externo sin aprobación falla.
- Cierre: resultado con evidencia/verificación/siguiente paso pasa; cierre reclamado sin evidencia falla.
- Radar: search con telemetría apagada pasa; add falla por solo lectura.
Resultado: 5 tests unittest OK.

## Antes/después
Banco sintético reproducible de 50 casos: 10 caducidad, 10 promoción, 10 prevención, 10 cierre y 10 radar. Antes, sin mecanismo nuevo, 20/50 aciertos, 40 %. Después, con piloto, 50/50 aciertos, 100 %. Mejora mecánica: +60 puntos porcentuales en este banco sintético. Límite honesto: esto prueba que las reglas mecánicas clasifican los casos etiquetados; no prueba mejora de memoria real, calidad conversacional ni ahorro de tokens. La revisión útil será a 14 días con misiones reales M/L: errores repetidos, cierres rechazados con razón, falsos positivos y costo en minutos.

## Integración
Queda integrado como procedimiento de aprendizaje y piloto reversible. No se cambió la memoria principal ni se creó segunda fuente de verdad. El informe diario debe mencionar usos reales, falsos positivos y si el piloto merece seguir, consolidarse o retirarse.
