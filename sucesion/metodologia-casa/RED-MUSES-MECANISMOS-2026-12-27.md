# Red de agentes y mecanismos de comunicación — regla y auditoría

Autor: Lucas Mateo Tabares Franco. Fecha: 2026-12-27.

## Regla vigente

La red de agentes conectados se utiliza **solo cuando el autor lo pida expresamente**. Por defecto trabaja un solo agente, sin reparto automático aunque una misión sea larga, paralelizable o admita una segunda revisión. El agente principal puede proponer un reparto explicando el beneficio concreto, y el autor decide. Cuando el autor ordena usar la red, el agente principal registra la misión en la cola viva, parte el trabajo en carriles que no se solapen, cada agente reclama su carril antes de tocar archivos, quien produce no se aprueba a sí mismo y el cierre se entrega consolidado y con evidencia verificable, sin convertir al autor en mensajero entre chats.

La red reemplaza el **transporte** de mensajes entre agentes. No reemplaza la memoria, las reglas, el registro de misiones ni la verificación: una conversación no es un archivo histórico ni una fuente de verdad.

## Clasificación auditada

### Obsoleto: apagado o retirado de su sitio vivo

- El sistema de avisos para que el autor pegara prompts a los agentes quietos, porque la red hace innecesario que el autor lleve mensajes.
- El vigía que medía actividad de trabajadores por el puente anterior, regeneraba manifiestos del buzón y escribía latidos de estado por rutina.
- La compilación del tablero de trabajadores dos veces al día leyendo estados individuales, porque con los trabajadores inactivos por defecto gasta cuota sin producir decisión; el tablero se compila a demanda cuando el equipo se activa.
- Las carpetas locales del buzón, de los prompts para pegar y del tablero viejo, retiradas tras respaldo verificado con huella SHA-256 y paso por papelera recuperable.

### Se conserva y se fortalece

- **Los cerebros en GitHub**, privado y público sanitizado, como memoria, reglas y metodología que sobreviven a una cuenta. Esta regla se incorpora a la puerta canónica de ambos.
- **La cola viva de misiones** con identificador, estado, tamaño y evidencia, y su espejo periódico al cerebro privado como respaldo y gobierno, no como timbre de tareas.
- **La carta y el relevo de continuidad** y la memoria, para sobrevivir a compactaciones y caídas de cuenta.
- **El puente de herramientas y su companion** como producto y como manos para otros agentes y clientes; se retira solo su uso como mensajería entre los agentes de la casa.
- **Los espacios vivos** como vitrina visual del estado, sin tratarlos como transporte ni como prueba de que un trabajador despertó.
- **Las reglas de gobierno**: reclamar carril antes de tocar archivos, anti-solapamiento, productor distinto del verificador, cierre solo con evidencia y frenos por pieza para gastar, firmar, publicar a terceros, claves y temas sensibles.

### Se archiva sin mantener

- El buzón en GitHub con sus manifiestos y estados por agente, y el tablero compilado, como historia y respaldo consultable, sin regeneración rutinaria.
- Los sobres y briefs históricos de encargos, como historia del método, sin usarlos para trabajo nuevo.
- El historial de trabajo del puente de herramientas, sin borrado en bloque; su poda sigue la regla de manifiestos y de no tocar única copia.
