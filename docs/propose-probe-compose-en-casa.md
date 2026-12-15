# Propose–Probe–Compose en casa

[English](propose-probe-compose-en-casa.en.md)

Método adoptado el 2026-12-14. Crédito: ideas cosechadas de
google-research/harness2 (Apache 2.0); código y textos propios, sin
instalar ni ejecutar código ajeno.

1. **Propose**: toda mejora de método se escribe como propuesta con
   componente, hipótesis y métrica con línea base, antes de tocar nada.
2. **Probe**: la forma nueva se prueba en la misma tarea, en lote
   chiquito y reversible, contra la forma anterior, con evidencia
   obligatoria y presupuesto de sondas por tamaño (S=1, M=3, L=5),
   porque cada sonda cuesta cuota.
3. **Compose**: solo entra lo que superó la línea base, verificado por
   alguien distinto del proponente. Lo que no gana se descarta con
   motivo y queda la lección registrada.

Guardarraíles y memoria nunca son autoeditables: ni con sonda
ganadora se componen sin verificador distinto y aprobación explícita.

Checklist diagnóstico de 8 componentes: prompt del sistema,
guardarraíles, memoria, guía de herramientas, subagentes, skills,
scripts y plugins, cada uno con su pregunta antes de proponer el
cambio.

Registro de lecciones con evidencia obligatoria y cadena de hashes:
editar una lección vieja rompe la cadena y se nota.

Ejemplo de finca: proponer es decir "probemos esta semilla"; probar
es sembrarla en un lote chiquito al lado del de siempre y pesar las
dos cosechas; componer es sembrarla en toda la finca solo si pesó
más, con otro que verifique la báscula.
