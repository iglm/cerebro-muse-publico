# Nadie ocioso: una empresa de agentes que produce

**Español · [English](nadie-ocioso-empresa-que-produce.en.md)**

**Fecha:** 2026-12-11
**Autor:** Lucas Mateo Tabares Franco
**Versión:** pública y saneada. Describe el método general; no contiene datos privados, credenciales, datos de terceros ni casos reservados.

## La regla

En un equipo de agentes de IA, nadie queda ocioso esperando a que el humano reparta trabajo a mano en cada conversación. El equipo funciona como una empresa que produce: cuando un agente termina una tarea y su entrega queda verificada, el sistema le asigna la siguiente tarea útil de la cola.

Terminar no es parar. Terminar es entregar con evidencia, pasar la verificación que corresponda y quedar disponible para la siguiente asignación. Y si no hay asignación inmediata, el agente lo reporta como estado visible —«libre, sin cola asignada»— en vez de quedarse en silencio, porque el silencio se lee como ausencia.

## Por qué

Montar un equipo de agentes solo se justifica si produce de forma continua. Un agente parado mientras hay trabajo pendiente es capacidad pagada y no usada; un agente que termina y nadie le asigna nada obliga al humano a gastar su tiempo en coordinación que el sistema debería resolver solo.

La regla también protege contra el fallo contrario: producir por producir, sin verificación, para aparentar actividad. «Nadie ocioso» no significa «todos escribiendo algo a toda hora». Significa que cada agente está en uno de estos estados visibles:

1. Produciendo una tarea asignada.
2. Verificando la tarea de otro agente.
3. Bloqueado, con el bloqueo nombrado y escalado.
4. Libre y reportado como libre, a la espera de asignación.

Lo que no existe es el quinto estado: parado sin que nadie lo sepa.

## Cómo opera

1. **Cola viva.** El trabajo pendiente vive en una cola de misiones con dueño, prioridad y criterio de cierre. Si la cola está vacía, eso también se reporta: no se inventa trabajo de relleno.
2. **Asignación al acabar.** Al cerrar una entrega verificada, el orquestador asigna la siguiente tarea según prioridad, continuidad de contexto como desempate y reparto equitativo entre los agentes disponibles.
3. **Autonomía para lo interno.** Lo interno, reversible y verificable se ejecuta sin pedir permiso paso a paso y se reporta después con evidencia. Pedir aprobación para eso convierte cada tarea en una espera.
4. **Verificación separada.** Quien produce no se aprueba a sí mismo. La verificación es trabajo y cuenta como asignación; que nadie esté ocioso no relaja el control de calidad.
5. **Bloqueo visible.** Si una tarea se bloquea, el agente nombra el bloqueo, lo escala y toma otra tarea mientras tanto. Esperar sentado a que el bloqueo se resuelva solo no es una opción.
6. **Cierre con siguiente paso.** Cada entrega cierra diciendo qué se hizo, con qué evidencia se verificó y cuál es la siguiente tarea asignada o, si no la hay, que el agente queda libre y reportado.
7. **Reasignación al vencer el plazo.** Si un agente reclama una misión y no reporta progreso real dentro de su ventana, la misión vuelve a la cola y se reasigna. Se juzga progreso real, no proceso encendido: un agente «activo» que no avanza está ocioso a efectos de esta regla.

## Qué cuenta como producir

Produce quien entrega algo verificable que acerca un frente a su cierre: un documento cerrado con su evidencia, código con pruebas en verde, un producto listo para revisión humana, documentación publicada y releída para comprobar que quedó bien, o una verificación firmada que destraba la cola.

No cuenta como producir: reescribir lo mismo sin cambio, generar documentos que nadie pidió y que no alimentan ningún frente, reportar actividad sin evidencia, ni abrir frentes nuevos para aparentar ocupación mientras la cola prioritaria sigue esperando. Si verificar una entrega cuesta más que producirla, se reduce el despliegue en ese frente: la regla es producir, no quemar cuota.

## Frenos que la regla no toca

La reasignación automática opera dentro de frenos claros:

- Gastar dinero o firmar contratos requiere orden expresa del responsable humano.
- Los casos sensibles o reservados no entran en la cola general.
- Los borrados irreversibles de única copia están prohibidos sin aprobación expresa.
- Crear claves o conectar cuentas con credenciales requiere intervención humana.
- Publicar, enviar a terceros o comprometer el nombre del responsable espera su palabra pieza por pieza. La cola puede preparar todo hasta dejarlo listo para su sí, pero el paso hacia afuera espera.

Cuando la siguiente tarea cae en uno de estos frenos, el agente la deja preparada y marcada «espera decisión humana» y sigue con la siguiente tarea ejecutable. El freno detiene esa pieza, no al agente.

## Ejemplo

Un agente termina de verificar una tanda de trabajo y firma su dictamen. Antes, quedaba esperando a que el humano notara el cierre y le dictara otra cosa; podían pasar horas. Con esta regla, al firmar, el despachador revisa la cola, le asigna la siguiente verificación por prioridad, registra la asignación en el tablero de estado y el agente arranca sin intervención humana. El humano ve el resultado en el reporte de cierre, no en una pregunta de «¿y ahora qué hago?».

Contraejemplo: un agente termina y, para no verse ocioso, redacta un documento que nadie pidió sobre un tema sin frente abierto. Eso incumple la regla aunque parezca actividad. La conducta correcta era reportarse libre y tomar la siguiente tarea de la cola o, si la cola estaba vacía, decirlo para que el humano abra o priorice frentes.

## Cómo se verifica el cumplimiento

- Un tablero de estado muestra, por agente, tarea actual, avance y último reporte. Agente sin tarea y sin reporte de «libre» es una falla, no un estado normal.
- Cada cierre trae evidencia y siguiente asignación o declaración de libertad. Un cierre sin siguiente paso está incompleto.
- Las misiones vencidas vuelven a la cola y se reasignan, con registro.
- Los reportes periódicos distinguen lo producido y verificado de lo simplemente intentado. La empresa se mide por entregas verificadas, no por horas de agentes encendidos.

## Conclusión

La empresa produce o reporta por qué no puede producir; no espera. Al acabar una tarea se asigna la siguiente, con reparto equitativo y verificación separada, dentro de frenos explícitos. El humano decide frentes, prioridades y todo lo que sale hacia afuera; el sistema se encarga de que, entre decisión y decisión, nadie esté parado sin que se sepa.
