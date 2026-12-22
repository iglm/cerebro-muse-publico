# Emparejamiento seguro de agentes y apps protegidas

Cosecha de patrones de SecondPhone (sweetheart-dev/secondphone, MIT, auditoría 2026-12-22, 68/100) para agentes personales. Patrón sí, instalación en teléfono principal no. Ninguna IA aprobada actúa como el dueño sin frenos visibles, revocables y auditables.

## Emparejamiento sin copiar tokens
- La persona aprueba en su propio dispositivo o cuenta, nunca pegando códigos ni tokens en chat.
- Ventana corta de emparejamiento, código de un solo uso, bloqueo tras errores, confirmación con identidad del cliente y alcance pedido en pantalla.
- Token por dispositivo y por cliente, limitado por alcance, revocable de inmediato, con vencimiento y rotación; token de refresco que no vence ni rota es defecto, no comodidad.
- Solo lectura por defecto; control, escritura o envío exigen aprobación separada y alcance mayor explícito.
- Pausa física visible y kill switch en el dispositivo: pausar corta acciones nuevas sin depender de la red ni del servidor.
- Revocación por cliente y revocación total, probadas antes de dar control.

## Apps protegidas y acciones sensibles
- Lista protegida por defecto: banca, pagos, billeteras, salud, gobierno, correo principal, mensajería principal, autenticadores y gestores de contraseñas. Desbloquear una app protegida es decisión expresa por app, nunca global.
- Aprobación por acción sensible aunque la app no esté protegida: enviar mensajes, llamar, comprar, cambiar ajustes, instalar o borrar apps, compartir ubicación o archivos.
- Pantalla, portapapeles y campos de contraseña se tratan como secretos: no registrarlos, no enviarlos a modelos sin necesidad, redactar antes de guardar evidencia.
- Una IA con manos en un teléfono actúa como el dueño en apps no bloqueadas; por eso el alcance se diseña como permiso de finca: potrero por potrero, no toda la finca de una vez.

## Relay y red
- Relay público ve metadatos y puede ser punto de interceptación si controla DNS o certificados; nunca para datos sensibles continuos.
- Uso serio exige relay propio con dominio propio, TLS verificable, registro mínimo y revocación desde el dispositivo.
- Cifrado de extremo a extremo no basta si el emparejamiento, el token o el relay están mal gobernados.

## Auditoría y recibos
- Registro de actividad por cliente: quién, cuándo, qué app, qué acción, aprobación dada, resultado y recibo verificable sin secretos.
- Cierre con evidencia: acción externa sin recibo no se declara hecha; efecto parcial se relee en destino y pasa a la persona.
- Pruebas de aceptación antes de control: pausa corta, revocación corta, app protegida bloquea, solo lectura no escribe, token vencido no sirve, relay caído no deja acciones colgadas.

## Aplicación agentes personales
- Agente local: emparejamiento GemBridge de un toque en cuenta propia, token limitado revocable guardado por Chase sin copiarlo, solo lectura primero, aprobación por efecto externo.
- Puente MCP: clientes por dispositivo con alcance, vencimiento, rotación, pausa y revocación; apps y carpetas protegidas por defecto; auditoría con recibos.
- No pisar carril de otro carril en Chase real sin orden; este patrón es diseño y skill hasta integrarlo con versión e instaladores.
