# Ingeniería de prompts y de loops

**Español · [English](ingenieria-prompts-y-loops.en.md)**

Autor: Lucas Mateo Tabares Franco.

## La idea en una frase

Un prompt bien diseñado no tiene por qué estarse preguntando nada: trae todo lo necesario para ejecutar entero, y el loop que lleva dentro corrige, verifica y sigue produciendo.

## Ingeniería de prompts

- **Entrega en bloque copiable**, un prompt por mensaje y por agente; explicación fuera del bloque. Nada de documentos que haya que abrir para copiar.
- **Apertura con la orden** de quien manda y misión en grande con cola continua.
- **Autosuficiencia total**: objetivo medible, contexto, alcance y fuera de alcance, fuentes de verdad, orden de platos, criterios de aceptación, evidencia exigida, verificador distinto del productor, frenos duros, qué hacer ante cada bloqueo previsible, formato de salida legible y condición de parada objetiva.
- **Cero preguntas al dueño en el chat del trabajador**: ambigüedad menor se decide con criterio legal, ético, completo y reversible, se registra y se sigue; pregunta real va a un punto visible (buzón de bloqueos con pregunta, opciones y recomendación) donde otro agente la ve y la responde, mientras el trabajador sigue con el siguiente plato.
- **Prueba anti-pregunta**: antes de entregar un prompt, verificar que puede ejecutarse entero sin una sola pregunta; si falta algo, se completa antes.

Errores que corrige: prompt que termina en pregunta abierta, sin fuentes, sin criterios de aceptación, de tarea de un paso, en documento adjunto o sin frenos escritos.

## Ingeniería de loops

```mermaid
flowchart TD
    A[Observar estado real] --> B[Plan con parada objetiva]
    B --> C[Ejecutar plato]
    C --> D[Verificador mecánico]
    D -->|falla| E[Corregir contra la fuente]
    E --> C
    D -->|pasa| F[Verificador distinto dictamina]
    F -->|observaciones| E
    F -->|aprobado| G[Servir y reclamar siguiente plato]
    G --> A
```

Reglas:

1. Parada objetiva declarada antes de empezar, con números.
2. Quien produce no se aprueba; verificador distinto siempre.
3. Verificador mecánico tras cada iteración: pruebas, relectura, hashes, conteos.
4. Correcciones adjudicadas contra la fuente.
5. Latido y checkpoint; estado en archivos, no solo en el chat.
6. TTL por tamaño y tandas acotadas; lo extra grande se parte.
7. Máximo de iteraciones, escalación y reasignación automática si un plato no se reclama o una verificación no se dictamina.
8. Cola continua por prioridad: al terminar, siguiente plato o verificación ajena. Nadie ocioso.
9. Aprendizaje registrado: cada error se vuelve regla el mismo día.

## El loop dentro del prompt

El prompt no describe una tarea: instala un loop. Lleva condición de parada, verificador, evidencia, siguiente plato y qué hacer si falla. Un agente encendido con buen prompt produce horas; uno con prompt débil produce una pregunta y se apaga.

Aplicaciones: contribuir a repos que ya se usan de verdad (uso real → fricción → mejora probada → pull request), compuerta de demanda antes de construir productos, pendientes que nacen y se cierran solo con evidencia, y enlaces externos que se aplican en piloto reversible o van a discusión con el dueño.

## Métricas

- Reclamo prioritario en menos de 60 minutos.
- Varios fogones encendidos en horario diurno.
- Cero verificaciones viejas al cierre.
- Cero duplicados por reasignación.
- Cero preguntas al dueño en chats de trabajadores.
- Cada entrega con evidencia relecta y verificador distinto.
