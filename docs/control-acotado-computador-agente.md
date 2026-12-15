# Control acotado de un computador por un agente

Método genérico de Lucas Mateo Tabares Franco, con crédito de ideas a Aenvo/MuseLink (MIT), rody8708/zendrhax-link (Apache-2.0) y darek225/muse-pc-app (MIT).

Principios: token independiente por agente guardado solo como hash; alcance por carpetas explícitas; comandos apagados por defecto y en sandbox con fallo cerrado; permisos bloquear/preguntar/permitir; aprobación del dueño fuera de banda para que el agente no se autoapruebe; red privada antes que exposición pública; respaldo antes de editar con deshacer; auditoría con secretos redactados; pausa total; primera prueba en carpeta desechable. Fork de observación no equivale a uso en producción: auditar antes de instalar y ampliar alcance solo tras verificar.


## Cierre 2026-12-14 — fork de observación borrado

El fork de observación de MuseLink fue borrado por decisión del dueño tras no ejecutarse la prueba acotada. Verificación por API: borrado HTTP 204 y lectura posterior HTTP 404. La cosecha de ideas de permisos acotados permanece aplicada con código y texto propios; el proyecto original sigue disponible en su repositorio upstream si algún día se retoma.
