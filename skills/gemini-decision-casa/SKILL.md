---
name: gemini_decision_casa
description: Clasificador local tipado de la casa con Gemini Decision gratuito para filtrar y puntuar en volumen sin quemar cuota Muse; solo datos no sensibles, clave por bóveda, verificación en frío.
---

# Clasificador local tipado — casa

Autor: Lucas Mateo Tabares Franco. Creada 2026-12-30 por orden de Lucas
tras tuit lwssfxhj leído con xkit fallido y respaldo navegador autorizado.

## Qué es

Gemini Decision 2 de Google: modelo que no redacta, juzga. Recibe contexto
y preguntas cerradas (choice, score, boolean) y devuelve probabilidades.
Cuota gratuita verificada en fuentes de diciembre 2026: 200 solicitudes por
minuto, 50.000 tokens por minuto, 10.000 solicitudes por día por proyecto,
hasta 1.000 preguntas por llamada. Nivel gratuito: Google puede usar el
contenido para mejorar productos.

## Reglas duras

- Solo datos no sensibles: nada de Luisa, salud, derecho, finanzas,
  credenciales, datos personales ni documentos privados en nivel gratuito.
- Clave API solo por bóveda segura de Muse, nunca en chat, nunca en
  archivos, nunca en GitHub. Sin clave en bóveda, no se llama la API.
- No instalar skill de terceros sin auditoría de licencia y código.
  El repo citado en el tuit (AaronZ0218/gemini-decision-skill) devolvió
  HTTP 404 el 2026-12-30: no cosechar, no instalar, reimplementar propio.
- Muse asigna, revisa y decide; Decision clasifica y filtra. Umbrales se
  recalibran con 20 muestras conocidas antes de uso en volumen.
- Medir ahorro real contra estimado; panel o registro local sin datos
  sensibles.
- Prohibido Bing. Solo Muse 1 sube a GitHub.

## Usos de la casa

- Filtrar artículos, hilos 25ch y ofertas por relevancia antes de leer.
- Clasificar correos no sensibles por urgencia o tema.
- Puntuar respuestas A/B y contenido para publicar.
- Triage de ideas y misiones por tipo, sin datos privados.

## Pendiente

Clave Gemini en bóveda segura creada por Lucas en Google AI Studio y
prueba de 20 muestras con valores conocidos verificada en frío.
