# Sistema dinámico de cuotas y enrutamiento del enjambre

Orden de Lucas, 2026-12-27 09:46 America/Bogota. Misión M-750.

## Regla de enrutamiento

1. TODO el trabajo desviable se REPARTE entre varias cuentas, nunca todo a una sola (corrección de Lucas 2026-12-27 09:52). Nivel 1: quemar primero la cuota gratuita libre, repartiendo en proporción al porcentaje libre de cada cuenta verde o amarilla, con máximo dos misiones en curso por Muse y carriles que no se pisen. Nivel 2: solo cuando la cuota gratuita de todas esté llena o en rojo, quemar los tokens adicionales, también repartidos en proporción a los adicionales libres. Así ninguna cuenta se quema sola mientras otra está fresca.
2. Ejemplo con la medición 2026-12-27: cuota libre Muse 6 99 %, Muse 8 91 %, Muse 9 82 %, Muse 7 28 %; reparto aproximado del trabajo nuevo 33 % / 30 % / 27 % / 9 %, Muse 1 en 0 % por estar al 100 % y Muse 10 fuera hasta entregar cifra. El reparto se recalcula en cada medición de 12 horas.
3. El enjambre completo (Muse 6-10 a la vez) solo se activa en ocasiones especiales que de verdad lo necesiten: misiones grandes paralelizable, verificación en frío, libros, debate real. Lo demás lo lleva una o dos cuentas con margen.
4. Muse 1 coordina, integra y es el único que sube a GitHub; si su cuota gratuita está agotada, no carga trabajo desviable y solo conversa, decide e integra paquetes. Lo único que no se desvía es lo que por regla es de Muse 1: conversación personal con Lucas, Luisa/salud/derecho, gastar/firmar, claves, borrado irreversible, publicar a terceros fuera de encargo y la subida a GitHub.
5. Frenos intactos: Luisa/salud/derecho, gastar/firmar, publicar a terceros fuera de encargo, claves y borrado irreversible siguen en Muse 1 con palabra de Lucas por pieza, sin importar la cuota.

## Medición

- La herramienta de cuota solo responde en el chat principal de cada cuenta, no en la conversación de red. Cada Muse consulta la suya y reporta por la red en texto: plan, porcentaje semanal usado, reinicio en hora de Bogotá y porcentaje de tokens adicionales usados. Nunca se estima ni se completa de memoria; fila sin cifra se marca sin cifra.
- Cadencia: medición completa cada 3 horas la cuota gratuita de 5:00 a. m. a 10:00 p. m. Bogotá, con descanso nocturno, y cada 24 horas los tokens adicionales y además antes de lanzar una misión pesada o un sprint, y tras cada reinicio conocido. Medir también consume un poco, por eso no se mide a cada rato.
- Estado canónico: `estado-cuotas.json` en esta carpeta, con fecha y fuente. El espacio vivo muestra ese estado y se actualiza con cada medición; si el espacio y el archivo difieren, manda el archivo con fecha más reciente.

## Umbrales prácticos

- Verde: uso semanal menor de 50 %. Recibe trabajo pesado.
- Amarillo: 50 % a 85 %. Recibe trabajo mediano o verificación.
- Rojo: más de 85 %. Solo reportes cortos y cierre de lo empezado; lo nuevo va a otra cuenta.
- Si todas están en rojo, se ordena por tokens adicionales libres y se avisa a Lucas antes de quemar ese bolsillo en algo grande.

## Velocidad de renovación (Lucas 2026-12-27)

El reparto tiene en cuenta cuáles cuotas se renuevan más rápido que otras. Una cuota que reinicia pronto y queda sin usar se pierde, así que se quema primero la que vence antes, ponderando por tiempo al reinicio además de por porcentaje libre. Orden práctico con la medición de las 11:00: Muse 7 reinicia hoy 19:28, Muse 9 mañana 07:01, Muse 10 el 29 a las 07:17, Muse 8 el 1 de enero a las 07:28, Muse 1 el 2 de enero a las 15:10 y Muse 6 el 3 de enero a las 02:05. Trabajo desviable va primero a quien reinicia antes si su semáforo lo permite, sin pasar de dos misiones por Muse ni cargar zona roja.
