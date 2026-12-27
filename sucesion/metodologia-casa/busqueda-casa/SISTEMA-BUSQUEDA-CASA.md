# Sistema de búsqueda de la casa — 2026-12-27

Autor: Lucas Mateo Tabares Franco. Orden de Lucas: implementar todo, eficiente y mucho mejor, sin tarjetas de Bing.

## Rutas en orden

1. Herramienta de búsqueda de Muse para investigación general: sin tarjeta, consultas genéricas públicas agrupadas por carril.
2. SearXNG propio del servidor, `optimizacion-searxng:8080` desde contenedores, con el cliente `buscar.py`: caché de 6 horas, deduplicación por URL, salida corta en JSON, código 2 inconcluso distinto de fallido. Licencia AGPL-3.0: servicio propio, código no mezclado en repos MIT.
3. Navegador vivo solo para entrar a sitios, iniciar sesión o actuar. Prohibido buscar en Bing o Google con navegador vivo y prohibido meter frases de conversación o datos personales en URLs.

## Alternativas auditadas en GitHub

- searxng/searxng, 40.883 estrellas, AGPL-3.0: ya corre en el servidor, es la base.
- Ethos6/free-search-api, MIT, joven de 2026: API autoalojada sin claves, motores en paralelo, MCP y extracción a Markdown. Auditoría sin instalar asignada por cuota antes de cualquier piloto.
- drmikecrypto/WebSearchFree, MIT, joven de 2026: similar, auditoría sin instalar.
- benbusby/whoogle-search, 11.539 estrellas, MIT: simple y viejo, respaldo conceptual.

## Piloto si la auditoría pasa

Aislado en el servidor, mismas consultas contra SearXNG y contra el piloto, midiendo tiempo, calidad de resultados y tokens de salida. Se queda el mejor; el otro se retira. Nada se instala en producción sin auditoría de licencia, dependencias y términos de los motores consultados.

## Instalado con autorización de Lucas 2026-12-27 11:00

Lucas autorizó instalar lo que sea necesario. Verificado en el servidor srv1825270: SearXNG responde en 127.0.0.1:18080 con resultados reales en español. Piloto free-search-api instalado aislado como contenedor `busqueda-casa-api`, imagen ghcr.io/ethos6/free-search-api:latest digest sha256:97628759b05e2a7d1d3647be9442ce59d1de33fcef14de9a52f17bf39d96a029, solo en 127.0.0.1:18081, reinicio unless-stopped, probado con consulta real y resultados de DuckDuckGo y Yahoo. Nada expuesto a internet público. Auditoría de Muse 6 sigue para decidir adopción definitiva o retiro tras comparar tiempo, calidad y tokens contra SearXNG.
