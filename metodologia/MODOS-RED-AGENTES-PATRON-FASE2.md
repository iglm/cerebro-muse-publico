# Modos de red de agentes, patrón fase 2: cableado vivo

Patrón saneado para equipos de agentes con un coordinador que se volvió cuello de botella. Sin cuentas, cifras ni rutas privadas: solo el mecanismo, reutilizable en cualquier red de agentes.

## La idea

Cuando todo pasa por un solo coordinador, su capacidad limita a todo el equipo aunque los demás tengan capacidad libre. La salida es que cada misión entre por el modo que le corresponde, decidido por un selector determinista según los rasgos de la misión, con comandante rotativo entre los agentes trabajadores y carriles directos entre pares. El coordinador conserva solo integración final, decisiones sensibles y reporte al dueño.

## Selector automático

Reglas en orden: misión sensible o de un paso, solo coordinador; cadena con dependencias, relevo agente a agente con límite de saltos y devolución obligatoria si las huellas no cuadran; debate o verificación en frío, revisión con verificador de cuenta distinta, quórum y disenso registrado; pieza que mezcla producir, verificar y cerrar, comandante rotativo; trabajo paralelizable, carriles disjuntos con manifiesto por carril y fusión por el comandante. El comandante sale por peso de capacidad libre entre tiempo para renovarla, con penalización anti-repetición y anti-acaparamiento leída de un libro de rotación persistente. La urgencia de vencimiento de capacidad manda sobre la rotación y se declara en el motivo.

## Cableado vivo

El selector no vive en un documento: vive en el despachador de la cola de misiones. Al importar o reclamar una misión, el asignador escribe modo, comandante, verificador, límite de saltos y motivo en un campo aditivo del registro, sin romper el esquema. Antes de escribir hay respaldo con huella; después se relee y se verifica. Si el asignador falla, la misión sigue y el error queda registrado en la propia misión, nunca en silencio.

## Mecanismos por modo

- Paralelo: partición en rangos disjuntos, manifiesto y huellas por carril, fusión verificada por el comandante; carril caído se reasigna sin detener los demás.
- Revisión: quórum de 3 a 5 en debate, voto con motivo, disenso registrado, empate resuelto por criterio declarado; dictamen sin evidencia contra la fuente es inválido.
- Relevo en cadena: huellas verificadas en cada salto, delta declarado, devolución con freno exacto ante cualquier duda, límite de saltos y corte de bucles cuando el paquete rebota sin avance.
- Comandante: partición, latido, paquete único de cierre con dictamen incluido; si el comandante cae, asciende el siguiente en peso heredando manifiesto verificado.
- Contexto entre agentes: viaja solo el contexto de la misión; jamás credenciales ni datos sensibles innecesarios, con redacción antes de entregar.
- Solo coordinador: lo sensible nunca sale de este modo por voto ni por selector; si una misión se vuelve sensible a mitad de camino, vuelve al coordinador en el acto.

## Verificación

Simulaciones deterministas de escenarios completos (pieza grande, cadena, cosecha, dictamen, misión sensible, comandante caído) corridas contra el selector antes de adoptar, con salida guardada. Adopción por cada agente con evidencia de lectura y contradicciones declaradas. Lo declarado y lo vivo se separan siempre en el reporte de cierre.
