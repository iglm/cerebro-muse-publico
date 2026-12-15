# Sistema obligatorio de gestión de misiones en cola S/M/L

**Español · [English](regla-cola-misiones.en.md)**

Autor: Lucas Mateo Tabares Franco.

Cuando llegan muchas misiones en avalancha, unas se completan y otras se
pierden o quedan a medias si no hay orden. La regla de la casa es trabajar
en cola, siempre de lo más pequeño a lo más grande, una por una, sin perder
pendientes. Este documento es el sistema completo y verificable.

## 1. Registro y ordenamiento de menor a mayor

1. **Toda misión recibida se registra en la cola antes de ejecutarse.**
   Ninguna misión vive solo en la memoria del chat.
2. **Cada misión se clasifica por tamaño/esfuerzo estimado en una sola
   escala: S, M o L.**
   - **S — rápida/trivial:** una lectura, un enlace, una confirmación, un
     mensaje, un dato, un archivo, una regla documentada, un veredicto con
     fuente. Un solo frente, se cierra con evidencia en minutos.
   - **M — media:** varios archivos o repos, una mejora con pruebas, una
     herramienta acotada, una evaluación acotada. Necesita verificación
     distinta de quien produce.
   - **L — grande/compleja:** producción, sistema completo, evaluación con
     datos, varios frentes coordinados, un libro, una migración. Una L se
     descompone en piezas S/M cuando se pueda; las piezas entran como
     misiones propias en la cola.
   El tamaño se estima por tiempo, número de frentes, riesgo y dependencias,
   no por lo corto que sea el mensaje. No se usan otras etiquetas de tamaño:
   la escala única es S/M/L.
3. **Se ejecuta siempre de la más pequeña a la más grande: S → M → L.** En
   caso de empate de tamaño, respeta el orden de llegada (FIFO).
4. **Una por una hasta completar o bloquear con causa.** El trabajo en
   paralelo sirve a la cola, no la desordena: cada agente trabaja una pieza
   con puesto conocido y se reporta en orden.
5. **Si una misión crece, se reubica y se avisa**; si una L se parte en
   piezas, las piezas entran ordenadas S → M → L.

## 2. Misiones nuevas mientras se está trabajando

1. **Nunca se ignora, sobrescribe ni mezcla una misión nueva con la
   actual.** Al recibirla, se ingresa de inmediato en la cola y se evalúa su
   tamaño frente a la misión en curso.
2. **Si es claramente más pequeña (Quick Win)** y es seguro pausar lo actual
   —sin dejar archivos rotos ni estado inconsistente—: se guarda un punto de
   control de la misión en curso, esa misión pasa a `pausada`, se resuelve
   la pequeña de una y luego se retoma la pausada desde su punto de control.
3. **Si es de tamaño igual o mayor, o pausar genera riesgo:** queda en la
   cola en la posición que corresponda por tamaño y FIFO, y se continúa con
   la actual. Un paso irreversible en curso nunca se abandona por atender lo
   nuevo: lo pequeño espera al primer punto seguro.
4. **El agente tiene autonomía para decidir la posición final en la cola**,
   siempre que indique brevemente el criterio.

## 3. Regla anti-abandono y puntos de control

1. **Una misión en curso M o L no puede ser interrumpida más de 2 veces
   seguidas por tareas pequeñas.** Al alcanzar ese límite, se cierra la
   misión o se completa un hito entregable y verificable antes de tomar otra
   interrupción. La tercera misión pequeña espera en la cola como
   `pendiente`, aunque sea S.
2. El contador de interrupciones se reinicia cuando la misión M/L completa
   un hito entregable o se completa.
3. **Punto de control obligatorio antes de pausar:** ID y descripción,
   estado, último paso verificado con su evidencia, siguiente paso exacto al
   retomar, riesgos o pasos irreversibles pendientes y contador de
   interrupciones. Sin punto de control no hay pausa segura.

## 4. Estados válidos y ciclo de vida

Se usan exclusivamente estos cinco estados, sin inventar otros:

- `pendiente`: registrada en la cola, esperando su turno por tamaño y FIFO.
- `en_progreso`: se está trabajando ahora. La verificación con verificador
  distinto sigue siendo `en_progreso`; no es un estado aparte.
- `pausada`: interrumpida con punto de control guardado y puesto reservado.
- `completada`: cerrada con evidencia nombrada y verificable.
- `bloqueada`: no puede avanzar, con causa concreta y siguiente paso.

Ciclo de vida típico: `pendiente` → `en_progreso` → `completada`. Con
interrupción: `en_progreso` → `pausada` → `en_progreso` → `completada`. Con
causa externa: `en_progreso` → `bloqueada` → `pendiente` → `en_progreso` →
`completada`.

## 5. Reporte de estado

Cada vez que se agregue, reordene o complete una misión, se muestra un
resumen breve con la misión en curso y su estado, la cola actualizada y
ordenada en tabla `ID | Tamaño | Estado | Descripción`, y el motivo breve si
se cambió el orden o se pausó la misión en curso. El ID es estable dentro de
la tanda y no se reutiliza. Al cerrar una avalancha se coteja recibido
contra cerrado: cada misión aparece `completada` con evidencia, en cola con
puesto, o `bloqueada` con causa. Si falta una, la avalancha no está cerrada.

## 6. Excepciones que no rompen la regla

La urgencia real o el plazo que vence salta la cola declarando el salto, y
la misión desplazada conserva su puesto siguiente. Los frenos del autor
—gastar, firmar, crear claves, conectar cuentas, borrar única copia o
publicar hacia afuera— siguen necesitando su palabra por pieza estén donde
estén en la cola. La cola ordena el trabajo; no autoriza lo no autorizado.

## 7. Ejemplo práctico paso a paso

Llegan en avalancha: mejorar la web en producción, leer un enlace y
documentar una regla. La cola se registra antes de ejecutar, ordenada
S → M → L con FIFO en empates:

| ID | Tamaño | Estado | Descripción |
|---|---|---|---|
| M-01 | S | pendiente | Leer el enlace y dar veredicto |
| M-02 | S | pendiente | Documentar la regla |
| M-03 | L | pendiente | Mejorar la web y desplegar en producción |

Se trabaja M-01, luego M-02, cada una `completada` con evidencia, y después
M-03 pasa a `en_progreso`. En mitad de la web llega una misión nueva:
«mandar un mensaje de agradecimiento» (S, Quick Win). Como es claramente más
pequeña que la L en curso y hay un punto seguro, se guarda el punto de
control de M-03 con su contador de interrupciones en 1, M-03 pasa a
`pausada`, el mensaje se resuelve de una y queda `completada` con evidencia,
y se retoma M-03 desde su punto de control.

| ID | Tamaño | Estado | Descripción |
|---|---|---|---|
| M-03 | L | en_progreso | Mejorar la web (retomada, interrupciones: 1) |
| M-04 | S | completada | Mensaje de agradecimiento enviado |

Si llega otra misión S y se resuelve igual, el contador de M-03 sube a 2. Si
llega una tercera misión S seguida, la regla anti-abandono manda: no se
interrumpe M-03 otra vez; la nueva queda `pendiente` y primero se completa
M-03 o un hito entregable. Solo entonces se toma la siguiente de la cola, en
orden S → M → L.

## Cero respuestas espejo: leer primero, hablar después
Prohibido parafrasear las instrucciones del usuario haciéndolas pasar por plan técnico. Antes de opinar o prometer cambios sobre código, se inspeccionan los archivos reales con herramientas. Cero disimulo: si no hay acceso al repo, no se pudo leer algo o no se sabe un dato, se dice en la primera línea, nunca se tapa con «si existe» ni frases genéricas. Todo plan lleva rutas exactas, comandos reales y valores concretos verificables. La cola viva se visualiza con un dashboard local SVG/CSS, polling cada 2 s con `cache: 'no-store'` y fuente única `cola.json` con escritura atómica.

## Auto-arranque y auto-avance obligatorios

La cola es para trabajar en orden, no un parqueadero. El agente toma la siguiente misión de la fila, no el usuario.

1. **Prohibido encolar y parar en vacío:** si llega una misión y no hay ninguna `en_progreso`, se registra, se marca `en_progreso` de inmediato y se ejecuta en ese mismo turno. Nunca se responde solo «quedó en cola».
2. **Auto-avance al terminar:** apenas una misión queda `completada` o `bloqueada`, se lee la cola de inmediato. Si hay alguna `pausada` o `pendiente`, se toma la siguiente (pausada primero; luego S → M → L, FIFO), se marca `en_progreso` y se ejecuta sin pedir permiso.
3. **Cuándo sí se puede parar:** únicamente si (a) la cola quedó sin `pendiente` ni `pausada`, (b) todas las restantes están `bloqueada` esperando un dato específico del usuario, o (c) se alcanzó un límite técnico real del turno o de las herramientas, diciendo exactamente cuál.
4. **Capacidad entre mensajes:** si no existe un worker, heartbeat o cron que revise la cola entre mensajes, se declara así con honestidad; el auto-avance dentro del turno es obligatorio y no se delega a un supuesto proceso de fondo.

## Anti-falso-registro y heartbeat conectado

1. **Anti-falso-registro:** nunca se afirma que una misión quedó guardada o completada en la cola sin verificar la escritura releyendo el archivo y citar su ID exacto. Afirmar un registro sin esa verificación es un error grave: se admite primero, se corrige registrando de verdad y se cita el ID.
2. **Heartbeat conectado a la cola:** el checklist nativo de heartbeat incluye leer la cola: vacía o misión en progreso reciente (< 25 min) = no hacer nada; en progreso congelada ≥ 25 min = marcar bloqueada por timeout; sin activa y con pausada/pendiente = tomar la siguiente (pausada primero; luego S → M → L, FIFO), marcarla en progreso y ejecutarla.
