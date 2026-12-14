# muse-auto-approve — auditoría y criterio de uso (2026-12-14)

## Qué es
Extensión de Chrome no oficial (`homieyangg/muse-auto-approve`, MIT, JavaScript, v1.6.0 en el manifiesto) que lee tarjetas de aprobación en muse.ai y hace clic en «Allow» según reglas de confianza. El fork `iglm/muse-auto-approve` estaba idéntico al upstream al auditar (ahead 0, behind 0).

## Hallazgos verificados
- Permisos del manifiesto: solo `storage`; scripts de contenido solo en `https://muse.ai/*` y subdominios, uno en mundo principal (`bridge.js`).
- `guard.js`: no autoaprueba compras salvo «solo esta vez»; si no hay respuesta fresca sobre compra y la tarjeta no es de sitio web, no aprueba; el modo «todo» cubre sitios web y acciones solo con interruptor separado.
- `PRIVACY.md`: sin servidor ni peticiones de red propias; ajustes en `chrome.storage.sync`, registro local de las últimas 200 tarjetas. Eso implica que nombres de chats y sitios aprobados quedan en el navegador y pueden sincronizarse con la cuenta de Chrome.
- Trae pruebas propias en `tests/` y publicación en Chrome Web Store enlazada desde el repo.

## Criterio de la casa: no adoptarla para autoaprobar
Una tarjeta de aprobación es la salvaguarda que pone a la persona a decidir antes de una acción consecuente (enviar, publicar, comprar, compartir datos). Automatizar el clic en «Allow» la vacía: el agente terminaría aprobándose a sí mismo. Por eso no se despliega, no se instala en el flujo de los agentes y no se mejora su capacidad de autoaprobación, aunque traiga frenos parciales para compras.

## Alternativa segura para no truncar delegaciones
1. Preaprobación oficial y acotada cuando la plataforma la ofrece: una acción concreta, con destino y límites, aprobada por la persona antes de delegar.
2. Permisos permanentes solo para operaciones internas, reversibles y de bajo riesgo; lo externo o irreversible sigue con tarjeta.
3. Cola con estado visible y reanudación: si una tarea espera aprobación, queda registrada con qué espera y de quién, y continúa al aprobarse, sin perder el trabajo.
4. Registro auditable de cada aprobación: quién aprobó, qué, cuándo y con qué alcance.

## Lenguajes
La extensión es JavaScript nativo de Chrome; en esta máquina hay Node 24 y Python 3.12, sin Go/Rust/Java instalados. Para herramientas de apoyo de la casa se elige por pieza; nada de esto justifica reescribir la extensión.

## Estado
Fork en observación, sin cambios. Sin PR: mejorar el auto-clic iría contra el criterio anterior, y no se encontró una fricción segura y reproducible que aportar.
