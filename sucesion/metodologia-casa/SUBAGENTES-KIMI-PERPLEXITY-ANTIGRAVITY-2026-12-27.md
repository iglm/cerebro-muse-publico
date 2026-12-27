# Subagentes: Kimi, Perplexity y Antigravity

Autor: Lucas Mateo Tabares Franco. Investigación 2026-12-27, fuentes abiertas en sesión.

## Kimi Agent Swarm
Hasta 300 subagentes simultáneos y más de 4000 llamadas a herramientas por tarea, sin roles predefinidos ni flujos manuales: el agente principal aprende a dirigir el enjambre con PARL. Recompensa tridimensional: calidad del resultado, paralelismo verdadero y tasa de cierre de subtareas, contra el colapso serial de delegar todo a uno solo. Modelo fuerte orquesta y revisa, modelo rápido y barato explora e implementa en paralelo. Fan-out con plantilla e ítems, contexto aislado por subagente, fan-in con un solo reporte agregado.

## Perplexity Computer e Hydra
Orquestador fuerte que descompone en subtareas y enruta cada una al modelo mejor para esa tarea, subagentes asíncronos en entorno aislado con sistema de archivos y navegador reales. Hydra: pares con tablero de mensajes compartido, se reparten, detectan duplicados, desafían fuentes dudosas y coordinan la respuesta; objetivo de entrenamiento cuenta costo y tiempo del par más lento, penalizar solo costo hacía que se turnaran, penalizar tiempo total los puso en paralelo.

## Google Antigravity
Subagentes dinámicos padre-hijo con contexto limpio aislado, modos de espacio heredar, rama en worktree aislado o compartido, relevos con resumen estructurado, especialistas de investigación, navegador y clon de sí mismo, subagentes propios en Markdown. Orquestadores swarm con tablero compartido, boost para un problema duro y teamwork para proyectos largos. Artefactos con evidencia: listas de tareas, planes y grabaciones de navegador.

## Cosecha para la casa
Recompensa tridimensional calidad paralelismo cierre, modelo fuerte orquesta barato ejecuta, tablero compartido con duplicados y fuentes desafiadas, penalizar tiempo total no solo costo, contexto aislado con resumen destilado, worktree por carril que escribe, artefactos con evidencia antes de aterrizar cambios.
