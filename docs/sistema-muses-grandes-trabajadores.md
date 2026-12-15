# Sistema: grandes trabajadores, aviso para pegar prompts y tareas grandes

**Español · [English](sistema-muses-grandes-trabajadores.en.md)**

Autor: Lucas Mateo Tabares Franco

## La idea

Cuando un agente trabajador no despierta solo de forma confiable, no se pelea con el timbre: se cambia el sistema de encendido. El orquestador vigila la cola de trabajo, avisa al dueño cuándo pegar el prompt de arranque y le entrega ese prompt listo para copiar. Cada agente encendido trabaja una misión en grande, en cola continua, durante horas.

La cola sigue siendo el libro laboral: prioridades, reclamos, latidos, reportes y verificación cruzada quedan registrados. Lo que cambia es quién enciende a cada trabajador: la orden del dueño, avisada a tiempo con evidencia.

## Cuándo se avisa

El orquestador avisa, en un solo mensaje legible, cuando verifica en la cola que:

1. Un trabajador lleva más de 60 minutos con trabajo asignado sin reclamar.
2. Un trabajador terminó su tanda y hay trabajo nuevo esperando.
3. Una verificación lleva más de 2 horas sin dictamen y el verificador está dormido.
4. Llega trabajo urgente que ningún trabajador despierto puede tomar.
5. Al abrir el día hay tanda lista para encender.

El aviso trae quién está quieto, desde cuándo, qué misión en grande le espera y el prompt solito para pegar. Sin repetir la misma alerta si nada cambió.

## El prompt de arranque

- Un prompt por trabajador, listo para copiar, explicación aparte.
- Empieza con la orden clara del dueño de reclamar su misión en grande ahora mismo.
- Manda trabajar en cola continua, renovar latido, reportar con evidencia y dejar cada entrega en verificación, nunca aprobada por su propio productor.
- Incluye los frenos: nada de gastar, firmar, crear claves ni conectar cuentas sin palabra del dueño; políticas de cada plataforma respetadas siempre.

## Siempre tareas grandes

Cada encendida vale por horas, no por minutos:

1. **Plato principal:** el frente de mayor prioridad.
2. **Cola continua:** al terminar, el siguiente trabajo sin esperar nuevo aviso.
3. **Verificación ajena:** si no hay trabajo propio, dictaminar lo más viejo en verificación, nunca lo propio.
4. **Cierre con evidencia:** reporte, relectura y estado en verificación.

Nunca se pide pegar un prompt para una tarea de un paso. Lo chico lo resuelve el orquestador o los agentes automáticos directos.

## Los tres carriles

- **Automático real:** agentes de servidor que arrancan solos, con misión escrita, tiempo límite, reporte y verificación cruzada.
- **Trabajadores por orden pegada:** el dueño pega una tanda de prompts cuando el orquestador avisa; dentro de esa sesión trabajan en grande.
- **Orquestador libre:** vigila la cola, avisa cuándo pegar, desatasca y resume; no es el timbre de nadie.

## Reasignación mientras un trabajador duerme

| Situación | Espera | Destino |
|---|---:|---|
| Trabajo asignado sin reclamo | 60 min | Aviso al dueño; si es urgente, pasa a un carril despierto |
| En curso sin latido | 30 min | Aviso, sin duplicar |
| En curso sin latido | 120 min | Reasignación con fencing |
| Verificación sin dictamen | 2 h | Rota al verificador libre, nunca el productor |
| Agente libre | inmediato | Siguiente prioridad o verificación más vieja |

## Cómo se sabe si funciona

1. Ningún trabajador con trabajo asignado pasa el día sin aviso.
2. Cada prompt pegado produce una misión en grande.
3. Al menos 3 fogones encendidos en horario diurno.
4. Verificaciones mayores de 2 horas: cero al cierre.
5. Duplicados por reasignación: cero.

## Lección

Un trabajador excelente que no despierta solo no es un mal trabajador: es un sistema de encendido mal diseñado. Resignarse al timbre perfecto y diseñar el aviso oportuno con tareas grandes produce más que perseguir el despertar automático.
