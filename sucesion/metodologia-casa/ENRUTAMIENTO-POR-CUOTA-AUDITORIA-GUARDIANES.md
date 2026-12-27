# Enrutamiento por cuota y auditoría de guardianes — método

Autor: Lucas Mateo Tabares Franco. Versión pública sanitizada: solo método, sin cifras de cuentas, nombres de conexiones ni datos operativos privados.

## Enrutamiento por cuota

Cuando un equipo de agentes trabaja con varias cuentas, todo el trabajo desviable se reparte entre varias cuentas, nunca todo a una sola, y no solo el trabajo pesado. Nivel 1: quemar primero la cuota gratuita libre, en proporción al porcentaje libre de cada cuenta disponible, con un máximo de misiones en curso por agente. Nivel 2: solo cuando la cuota gratuita de todas esté llena, quemar los tokens adicionales, también repartidos en proporción a los libres. El equipo completo solo se activa en ocasiones especiales que de verdad lo necesiten: misiones grandes paralelizables, verificación en frío o debate real.

La cuota de cada cuenta se mide desde su propio chat principal, porque la herramienta de estado puede no responder en conversaciones de red, y cada agente reporta sus cifras exactas en texto, sin estimar. Una fila sin cifra se marca sin cifra, nunca cero. La medición se repite cada 3 horas para la cuota gratuita de 5:00 a. m. a 10:00 p. m., con descanso nocturno, y cada 24 horas para los tokens adicionales, que se mueven lento, y antes de misiones pesadas; medir también consume, por eso no se mide a cada rato.

Semáforo práctico: verde por debajo de 50 % de uso semanal recibe trabajo; amarillo entre 50 % y 85 % recibe trabajo mediano o verificación; rojo por encima de 85 % solo cierra lo empezado. Un panel vivo muestra barras, semáforo, fecha de última medición, orden recomendado e historial, y se actualiza con cada medición.

Lo que no se desvía: conversación personal con el dueño, temas de salud o derecho, gastar o firmar, claves, borrado irreversible, publicar a terceros fuera de encargo y la subida al repositorio, que hace un solo integrador.

## Auditoría de repositorios guardianes sin instalar

Antes de instalar plugins de memoria, sandbox, sesión o calidad, se auditan sin instalar, sin clonar para ejecutar y sin correr código de terceros: identificar el repositorio exacto sin adivinar enlaces truncados, leer README, licencia y dependencias, y cruzar contra lo que ya existe en casa.

Veredictos de la auditoría del 2026-12-27 sobre diez repositorios: ninguno se instala tal cual; siete se cosechan como concepto, dos se descartan y uno quedó sin identificar. Descartados: un guardián sin licencia que empaquetaba aprobación automática de tarjetas, y un plugin de memoria sin archivo de licencia recuperado que leía transcripciones y duplicaba la memoria existente. Cosechas útiles: código de salida «no concluyente» distinto de fallido, clave desconocida en configuración como error, escaneo de secretos sobre líneas añadidas, nota de traspaso con estado y lo no comprobado, definición de terminado antes de modificar, máquina de estados con fallo cerrado para pasos de riesgo, propuesta de memoria con caducidad y redacción antes de archivar, y envío exactamente una vez sin reintento ciego.

Regla: ninguna pieza de terceros pasa a instalación sin licencia clara, prueba mínima segura en repositorio sintético propio y verificación de que no duplica ni compite con las reglas rectoras de la casa. Los conceptos se reescriben en versión propia con crédito.

## Aprendizaje del horario de consulta

El horario de medición no queda fijo: cada medición se registra en un historial y un análisis estadístico diario calcula la velocidad de consumo de cuota por hora y por franja del día, detecta franjas pico y ajusta el intervalo de consulta dentro de la ventana diurna. Con evidencia mínima de 14 mediciones y 3 días: consumo rápido acorta el intervalo, consumo lento lo alarga, y sin evidencia suficiente no se toca nada. De noche no se consulta, pero el reparto sigue con la última medición.
