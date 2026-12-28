---
id: patron-vigia-obsolescencia
tipo: metodo
estado: vigente
proyecto: patron-sistemas-casa
actualizado: 2026-12-28
retencion: permanente
---

# Patrón de vigía de obsolescencia determinista

Un repositorio de conocimiento envejece en silencio: documentos vencidos, estados sin tocar, duplicados, enlaces rotos y tareas estancadas se acumulan hasta que nadie sabe qué sigue vigente. Este patrón propone un vigía determinista, sin ningún modelo de lenguaje, que revisa el árbol y reporta hallazgos con las mismas entradas y el mismo resultado siempre.

El vigía revisa fechas de vencimiento declaradas en los documentos, archivos de estado sin tocar más allá de un umbral, registros viejos, duplicados de contenido fuera de las carpetas de prueba, marcas de trabajos programados fallidos, tareas bloqueadas o pausadas más allá de un umbral, archivos demasiado grandes para su papel, binarios que no deben vivir en el repositorio, archivos fechados en la raíz, enlaces relativos rotos y documentos huérfanos sin referencias. Excluye siempre las carpetas de prueba y cualquier contenido sensible que no deba entrar en barridos automáticos.

Tres decisiones de diseño lo hacen seguro. La primera es que jamás borra ni edita lo vigilado: su único borrado es su propio archivo de bloqueo, y cada hallazgo espera una decisión humana en un lote pequeño y aprobable. La segunda es el anti-ruido por huella: si el conjunto de hallazgos no cambió desde la corrida anterior, el vigía calla, para que el aviso siga significando algo cuando llegue. La tercera es la operación aburrida y comprobable: bloqueo contra corridas simultáneas, límite de tiempo, registro de cada corrida y marca de vida, con cadencias diaria, semanal y mensual probadas en seco antes de activarlas, y activación solo con decisión expresa de la persona responsable.
