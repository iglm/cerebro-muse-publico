# Modos de red de agentes: patrón antibotella

Patrón saneado para equipos de agentes con cuentas separadas, inspirado en los modos de orquestación multicuenta (Parallel, Review, A2A Relay, Commander, hop limit, Allow Return, Cross-AI Context). La idea central: que el agente coordinador no sea la báscula por la que pasa todo el trabajo. Cada misión entra por el modo que le corresponde, el comandante rota entre los agentes trabajadores según cuota libre y velocidad de reinicio, los pares se entregan directo entre sí, y el coordinador conserva solo la integración final, los frenos sensibles, los desempates y el reporte al dueño.

## Los cinco modos

**Solo coordinador.** Misiones sensibles (gastar, firmar, publicar, credenciales, borrado irreversible, temas legales o de salud) y datos cortos o urgentes. Sin saltos entre agentes.

**Parallel.** Trabajo paralelizable en carriles disjuntos: cada agente su surco al mismo tiempo, rangos de escritura que no se pisan, entrega de paquete único con manifiesto y huellas al comandante. Hop limit 1.

**Review.** Debate real o verificación en frío: quien produce no se aprueba, el verificador es una cuenta distinta y dictamina contra la fuente. Hop limit 2, con devolución de bloqueantes al productor.

**A2A Relay.** Cadena con dependencias donde la salida de uno es la entrada del siguiente: entrega directa agente a agente con manifiesto y huellas, devolución obligatoria si la integridad no cuadra. Hop limit 4; cadenas más largas se parten o pasan a Commander.

**Commander.** Misión grande que mezcla producción, verificación y cierre: un agente trabajador comanda la ronda, parte, reparte, manda verificar y cierra con un solo paquete de integración. Hop limit 3.

## Comandante rotativo por cuota

El comandante sale de los agentes trabajadores, nunca del coordinador salvo misión sensible. La elección usa el peso raíz cuadrada de la cuota libre dividida entre las horas que faltan para el reinicio: comanda quien más cuota libre tiene y más pronto se le vence, que es la cuota que se perdería sin uso. El verificador es el siguiente en peso, siempre distinto. Cuenta llena o sin cifra medida queda fuera del reparto, nunca cuenta como cero.

## Contexto que viaja y contexto que jamás

Viaja el contexto de la misión: la orden original, la parada objetiva, los rangos de escritura, rutas y huellas de paquetes, dictámenes anteriores y las reglas que apliquen a la pieza. Jamás viajan credenciales, datos de salud o legales, finanzas personales ni datos de terceros que la pieza no necesite.

## Selector automático

Nadie escoge el modo a mano: un selector determinista recibe los rasgos de la misión (tamaño, paralelizable, debate, verificación en frío, secuencial, sensible, tipo de pieza y cuotas por cuenta) y devuelve modo, comandante, verificador, hop limit y motivo, en este orden de reglas: lo sensible va solo al coordinador; la cadena de dependencias va a A2A Relay; el debate o la verificación van a Review; la pieza que mezcla producir, verificar y cerrar va a Commander; lo paralelizable va a Parallel; la misión grande o mediana restante va a Commander; la pequeña de un paso queda con el coordinador. La decisión se registra con su motivo, y si el selector se equivoca se corrige la regla para todos, no se improvisa por misión.
