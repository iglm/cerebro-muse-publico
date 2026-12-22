# Patrón de emparejamiento seguro implementado

Emparejamiento aprobado en el propio dispositivo o cuenta sin copiar tokens, solo lectura por defecto, token limitado revocable con vencimiento y rotación, pausa local, categorías protegidas denegadas, aprobación por acción sensible y auditoría con hash sin secretos. Implementado en un agente Go con OAuth2+PKCE y recurso de solo lectura, y en su puente MCP con emparejamiento readonly por defecto, bloqueo tras intentos fallidos y directorios protegidos. Las concesiones existentes conservan su perfil.
