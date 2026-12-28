# Cosecha de AetherHub: pasarela multiprotocolo y guardián de contexto

AetherHub (mingzi206-gh/AetherHub, Apache-2.0) es un orquestador de cómputo
de IA con pasarela local compatible a la vez con OpenAI Chat Completions,
OpenAI Responses y Anthropic Messages, servidor MCP local, planificador de
despliegue de modelos desde Hugging Face con presupuesto de memoria KV/MoE
y guardián de contexto que limpia pensamientos históricos y salidas viejas
de herramientas antes de reventar la ventana del modelo.

Conceptos cosechados con crédito y reimplementados desde cero en Go puro:
guardián de contexto con nivel alto del 85 por ciento, cortacircuitos de
salida repetida, redacción recursiva de secretos en respuestas MCP, claves
acotadas por despliegue verificadas en tiempo constante, pasarela local
multiprotocolo con autenticación obligatoria fuera de loopback, telemetría
de TTFT y tokens por segundo, y relevo entre modelos con drenaje de
peticiones en vuelo.

Rechazado: fondos de cuentas múltiples para agarrar cómputo gratis,
sincronización de cookies de plataformas y depender de nubes gratuitas como
base del producto. La ruta de la casa es cómputo propio, SSH propio, API
propia o modelo local según el equipo, con controladores y complementos
solo bajo demanda.
