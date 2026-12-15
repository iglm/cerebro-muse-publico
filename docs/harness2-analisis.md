**Español** · [English](harness2-analisis.en.md)

# Harness² — análisis y cosecha de ideas

Fuente: https://github.com/google-research/harness2 (Apache 2.0; no es producto oficial soportado por Google). Fork de observación, sin instalar ni ejecutar nada.

Harness² mejora el sistema alrededor del modelo —prompt, guardarraíles, memoria, guía de herramientas, subagentes, skills, scripts y plugins— sin tocar pesos, con un ciclo Propose–Probe–Compose: proponer ediciones, probarlas en la misma tarea y componer desde contrastes de comportamiento, guardando lecciones con evidencia para tareas futuras.

Ideas aplicables con código propio: probar cada mejora de método contra la forma anterior antes de adoptarla; registro de lecciones con evidencia separado de reglas vigentes; checklist de 8 componentes para diagnosticar fallos; presupuesto explícito de iteraciones según tamaño de misión; paralelo para explorar y secuencial para refinar; y guardarraíles nunca autoeditables sin verificador distinto. Riesgo principal: cada sonda cuesta cuota, así que el presupuesto se declara antes.
