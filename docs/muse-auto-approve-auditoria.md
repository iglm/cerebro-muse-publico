# muse-auto-approve — auditoría, veredicto y alternativa segura (2026-12-14)

**Español · [English](muse-auto-approve-auditoria.en.md)**

> Documento de criterio. No se instaló ni se ejecutó la extensión para esta actualización, y nada de lo aquí escrito autoriza automatizar ni mejorar el clic de aprobación. Las ideas cosechadas se acreditan a su proyecto de origen bajo licencia MIT; no se copia código en este documento.

## Qué es y qué se verificó

`homieyangg/muse-auto-approve` es una extensión de Chrome no oficial, con licencia MIT, versión 1.6.0 en el manifiesto al auditar. Lee tarjetas de aprobación en muse.ai y puede hacer clic en «Allow» según reglas de confianza configuradas por la persona usuaria. El fork `iglm/muse-auto-approve` estaba idéntico al upstream al auditar (ahead 0, behind 0). Al revisar hoy, 2026-12-14, el upstream tenía 0 issues abiertos y 0 pull requests abiertos.

Hallazgos verificados en la auditoría:

- **Permisos mínimos en el manifiesto:** solo `storage`, con scripts de contenido limitados a `https://muse.ai/*` y sus subdominios. Uno de esos scripts corre en el mundo principal de la página (`bridge.js`), detalle que eleva el cuidado exigible aunque el alcance de sitios sea estrecho.
- **Guard fail-closed:** la lógica de guardia no autoaprueba compras salvo en modalidad «solo esta vez»; si no hay una respuesta fresca sobre si la tarjeta implica compra y la tarjeta no es de un sitio web, no aprueba. Es decir, ante lo desconocido, la respuesta por defecto es no aprobar. El modo amplio («todo») separa sitios web y acciones con interruptores distintos.
- **Sin servidor propio:** según su `PRIVACY.md`, la extensión no hace peticiones de red propias ni envía datos a un servidor del autor.
- **Pruebas propias:** el repositorio trae pruebas en `tests/` y enlace a su publicación en Chrome Web Store.

## Corrección de privacidad: qué se sincroniza y qué no

Este matiz importa y queda corregido de forma expresa, porque una redacción anterior podía leerse como si todo el historial viajara con la cuenta de Chrome:

- **En `chrome.storage.sync`:** los ajustes y las listas de confianza (qué sitios o categorías la persona marcó como confiables). Al vivir en el área sincronizada de Chrome, esos ajustes pueden propagarse entre los navegadores donde la persona inicie sesión con la misma cuenta de Chrome, sujetos a las políticas y límites de esa sincronización.
- **En almacenamiento local:** el registro de actividad de las últimas 200 tarjetas. Es un registro local del navegador.
- **Lo que no se afirma:** no se afirma que el registro de actividad se sincronice. Con la evidencia auditada, el log de las últimas 200 es local; quien necesite otra cosa debe verificarlo en el código de la versión exacta que vaya a usar, no darlo por hecho desde este documento.

Consecuencia práctica: aun sin servidor del autor, las listas de confianza dicen algo sobre los hábitos de aprobación de una persona y pueden aparecer en otro equipo con la misma cuenta de Chrome. En equipos compartidos o perfiles ajenos, eso es una razón más para no desplegarla en flujos de agentes.

## El problema real de fondo: que la noche no trunque el trabajo

La motivación de Lucas es legítima y se toma en serio: las tareas nocturnas y las delegaciones largas no deberían truncarse porque una tarjeta de aprobación quedó esperando mientras nadie mira la pantalla. El error sería resolver ese problema vaciando la salvaguarda. Una tarjeta de aprobación existe para que una persona decida antes de una acción consecuente: enviar, publicar, comprar, compartir datos, borrar o conceder un permiso. Si un programa hace clic en «Allow» por ella, el agente termina aprobándose a sí mismo y la tarjeta se convierte en teatro.

Por eso el criterio de la casa se mantiene: **no se adopta la extensión para autoaprobar, no se instala en el flujo de los agentes y no se mejora su capacidad de autoaprobación**, aunque traiga frenos parciales sensatos para compras. El problema de la noche se resuelve por la vía segura descrita abajo, no con un clic automático más listo.

## Alternativa segura para que las tareas nocturnas no se trunquen

1. **Preaprobación oficial y acotada.** Cuando la plataforma la ofrece, la persona aprueba antes de delegar una acción concreta, con destino, alcance y límites nombrados: qué se puede hacer, sobre qué, hasta cuándo y con qué tope. Lo que se salga de ese cerco vuelve a tarjeta. Es la diferencia entre «dejo firmada esta orden específica» y «dejo firmado un cheque en blanco».
2. **Permisos permanentes solo internos y reversibles.** Lecturas, trabajo en el propio espacio, operaciones que se pueden deshacer sin daño: ahí un permiso permanente ahorra fricción sin regalar la decisión. Lo externo, lo irreversible, lo que gasta dinero, publica, envía a terceros o toca datos de otras personas sigue necesitando tarjeta o preaprobación acotada por pieza.
3. **Cola visible y reanudable.** Si una tarea llega a un punto que exige aprobación, no muere ni finge seguir: queda registrada en la cola con estado visible, qué está esperando, de quién depende y qué ya quedó hecho. Al aprobarse, continúa desde ahí sin perder el trabajo ni repetir pasos. La mañana empieza con una lista corta de decisiones, no con tareas truncadas en silencio.
4. **Auditoría de cada aprobación.** Cada aprobación queda registrada: quién aprobó, qué exactamente, cuándo, con qué alcance y con qué evidencia de resultado. Sin ese registro, ni la preaprobación ni el permiso permanente son defendibles.
5. **Aviso oportuno, no clic automático.** Si algo urgente espera, el sistema avisa por el canal acordado con el resumen necesario para decidir en segundos. Avisar respeta a la persona; autoaprobar la sustituye.

Ejemplo de finca: es como dejarle al encargado la orden escrita de regar el lote 3 esta noche si no llueve, con la llave del tanque y el registro en el cuaderno. Muy distinto a dejarle la firma en blanco para vender café, comprar insumos o entregar la finca. La primera orden deja dormir tranquilo; la segunda no debería existir.

## Veredicto sobre pull request al upstream: no por ahora

**Veredicto: no abrir PR por ahora.** Razones, en orden:

- No hay una fricción segura y reproducible que aportar: al revisar hoy no había issues ni PR abiertos que señalaran un problema concreto, y la auditoría no encontró un defecto demostrable cuya corrección fuera puramente de seguridad o documentación sin tocar la capacidad de auto-clic.
- Mejorar el auto-clic —más categorías autoaprobables, detección más agresiva de tarjetas, menos fricción para aprobar— iría contra el criterio de la casa, aunque el parche fuera técnicamente limpio.
- Un PR de «buenas intenciones» sin fricción real consume tiempo de mantenedores ajenos y puede leerse como respaldo de la casa a la autoaprobación, respaldo que no existe.

Gatillos que reabrirían la decisión, todos a la vez: aparece una fricción segura y reproducible (por ejemplo, un defecto fail-open demostrable con una prueba, o una ambigüedad de privacidad en su documentación que induzca a error); la corrección es mínima, no amplía qué se puede autoaprobar ni reduce la intervención humana; licencia y normas de contribución del proyecto lo permiten; y Lucas autoriza esa pieza concreta. Mientras tanto, el fork queda en observación.

## Mejoras seguras del fork: rama documental `casa-seguridad`

Si el fork se trabaja, será solo en una rama documental llamada `casa-seguridad`, sin instalar ni ejecutar la extensión en flujos de agentes y sin mejorar el auto-clic. Alcance permitido de esa rama, todo documental o de freno:

- Aclarar en la documentación del fork el matiz sync vs. local: ajustes y listas de confianza en `chrome.storage.sync`; registro de actividad de las últimas 200 tarjetas en almacenamiento local; sin afirmar que el log se sincroniza.
- Añadir una advertencia visible de que es una extensión no oficial, que automatizar aprobaciones vacía una salvaguarda y que la alternativa recomendada es preaprobación acotada más cola reanudable.
- Documentar el comportamiento fail-closed esperado como contrato: compra o desconocido no se autoaprueba; cualquier cambio que lo debilite queda fuera de la rama.
- Dejar una lista de verificación de auditoría para futuras versiones: permisos del manifiesto, sitios alcanzados, scripts en mundo principal, áreas de almacenamiento usadas, red saliente, y diferencias contra el upstream antes de cualquier juicio.
- Registrar en esa rama el backlog de abajo con su estado, para que «en observación» no dependa de la memoria de nadie.

Fuera de alcance de `casa-seguridad`, sin excepción: nuevas categorías autoaprobables, detección más amplia de tarjetas, atajos para saltarse confirmaciones, ampliación de permisos o de sitios, y cualquier cambio que haga el clic automático más rápido, más frecuente o menos visible.

## Ideas cosechadas para companion, cola y cerebros

Del diseño auditado se cosechan ideas —no código— aplicables a las herramientas de la casa. Crédito: proyecto `homieyangg/muse-auto-approve`, licencia MIT.

- **Fail-closed ante lo desconocido.** Para el companion y la cola: si no se sabe si una acción gasta, publica, envía o borra, se trata como si lo hiciera y se pide decisión. Lo desconocido nunca hereda confianza.
- **Confianza por categoría con interruptores separados.** Sitios, acciones internas, acciones externas y compras no comparten un solo interruptor. En la cola, cada clase de permiso se concede y se revoca por separado.
- **«Solo esta vez» como modalidad de primera clase.** Una aprobación de un solo uso, que caduca al ejecutarse o al vencer un plazo corto, vale más que un permiso eterno disfrazado de comodidad.
- **Listas de confianza con caducidad y revisión.** Toda confianza guardada debería poder listarse, revisarse y expirar. Una lista que nadie revisa se convierte en permiso permanente por olvido.
- **Registro corto y auditable.** El log local de las últimas 200 tarjetas sugiere un patrón útil: un registro acotado, legible y exportable de aprobaciones recientes en la cola, con quién, qué, cuándo y alcance, sin acumular historial infinito.
- **Manifiesto mínimo como disciplina.** Pedir solo el permiso indispensable y limitar el alcance a los sitios o rutas necesarios es una regla trasladable a cualquier companion: si una herramienta pide más alcance del que su tarea necesita, eso ya es un hallazgo.
- **Pruebas del guardián, no solo del camino feliz.** Las pruebas que importan son las que demuestran que lo peligroso no pasa: compra sin respuesta fresca, tarjeta desconocida, categoría sin interruptor. Ese estilo de prueba se adopta para cualquier pieza de la casa que filtre acciones.
- **Privacidad declarada por área de almacenamiento.** Documentar qué vive en sincronizado, qué en local y qué no sale de la máquina, con la misma precisión exigida en la corrección de arriba, debería ser estándar en los cerebros y en cada herramienta nueva.

## Matriz de decisión

| Opción | ¿Resuelve la noche? | Seguridad | Reversibilidad | Costo de mantener | Veredicto |
|---|---|---|---|---|---|
| Instalar la extensión y autoaprobar | Sí, a corto plazo | Baja: el agente se aprueba a sí mismo | El clic ya ocurrió; deshacer la acción puede ser imposible | Bajo al inicio, alto tras un incidente | Rechazada |
| PR al upstream mejorando el auto-clic | No para la casa | Empeora el patrón que se critica | N/A | Tiempo propio y de mantenedores | No por ahora |
| Fork en rama documental `casa-seguridad` | No directamente; ordena el criterio | Alta: solo documentación y frenos | Total: es documentación | Bajo | Permitida, sin instalar ni ejecutar |
| Preaprobación oficial acotada por pieza | Sí, dentro del cerco aprobado | Alta: decide la persona, con límites | El cerco caduca; lo hecho queda auditado | Medio: exige nombrar alcance | Recomendada |
| Permisos permanentes internos/reversibles | Sí para el trabajo interno | Alta si el cerco es interno y reversible | Alta | Bajo | Recomendada |
| Cola visible y reanudable con auditoría | Sí: nada se trunca en silencio | Alta: espera decisión sin fingir avance | Total | Medio: es la pieza a cuidar | Recomendada, es la base |

Lectura de la matriz: la noche se resuelve combinando las tres últimas filas. La extensión promete lo mismo por la vía contraria: en vez de que la tarea espere bien, elimina la espera eliminando la decisión. Esa es exactamente la parte que no se compra.

## Backlog

En orden, con gatillo de arranque. Nada de esto autoriza instalar o ejecutar la extensión.

1. **Cola: estado «esperando aprobación» de primera clase.** Cada misión bloqueada por tarjeta muestra qué espera, desde cuándo y qué ya quedó hecho; al aprobarse, reanuda sin repetir. Gatillo: ya, es la base de la alternativa segura.
2. **Registro auditable de aprobaciones en la cola.** Quién, qué, cuándo, alcance y evidencia, con retención acotada y exportable. Gatillo: junto con el punto 1.
3. **Catálogo de permisos permanentes internos/reversibles.** Lista explícita de operaciones que pueden quedar preautorizadas por ser internas y reversibles, y lista explícita de las que jamás: gastar, publicar, enviar a terceros, borrar única copia, credenciales, temas legales o de salud. Gatillo: revisión con Lucas de ambas listas.
4. **Preaprobación acotada como plantilla.** Formato reutilizable para delegaciones nocturnas: acción, destino, límites, caducidad y evidencia esperada. Gatillo: primera delegación nocturna real que la necesite.
5. **Rama documental `casa-seguridad` en el fork.** Solo el alcance documental descrito arriba. Gatillo: cuando haya que tocar el fork por otra razón o Lucas lo pida; no es urgente porque el criterio ya vive en los cerebros.
6. **Revisión periódica del upstream.** Si aparece una versión nueva, repetir la lista de verificación (permisos, sitios, almacenamiento, red, guard fail-closed) antes de actualizar cualquier juicio. Gatillo: nueva versión o cambio de permisos.
7. **PR al upstream.** Solo si se cumplen a la vez los gatillos del veredicto: fricción segura reproducible, parche mínimo que no amplíe el auto-clic, normas del proyecto cumplidas y autorización de Lucas por pieza.

## Estado al 2026-12-14

Fork idéntico al upstream al auditar y en observación, sin cambios. Upstream MIT v1.6.0, con 0 issues y 0 PR abiertos al revisar hoy. Sin instalación, sin ejecución en flujos de agentes y sin PR. La respuesta de la casa al problema de las tareas nocturnas es preaprobación acotada, permisos permanentes solo internos y reversibles, cola visible y reanudable, y auditoría de cada aprobación.
