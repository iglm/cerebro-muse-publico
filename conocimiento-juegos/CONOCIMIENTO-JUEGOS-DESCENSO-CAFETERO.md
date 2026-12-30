# Conocimiento de juegos — Descenso Cafetero

Autor: Lucas Mateo Tabares Franco. Fecha: 2026-12-30. Documento de método, sin datos privados, sin credenciales y sin código ajeno.

## Origen y regla de licencia
- Lucas vio Descenso de kalaanakonda (GitHub Pages). Repo sin licencia declarada: no copiar, no forkear para publicar sin permiso. Ideas generales no tienen dueño; código sí.
- Construcción desde cero: Three.js/WebGL, pista procedural, bicicleta geometría básica, física simple, controles táctiles y teclado, ambientación cafetera Sevilla, Valle del Cauca.

## Producto v1 verificado
- Espacio Descenso Cafetero: bajada 3D 2.254 m, cafetales con cerezas, plátano, guadua, casas de finca, montañas.
- Controles táctiles izquierda/derecha/freno/pedal y teclado. 42 cerezas, 6 rampas, piedras, troncos, charcos de lodo. Meta vereda: tiempo, cerezas, velocidad máxima, calificación cafetera. Pausa, reinicio, sonido sintetizado viento y campanillas.
- Verificación celular: bajar, cuenta regresiva, velocidad subiendo, pausa y reanudación OK, sin errores ni controles inalcanzables. No verificado por sonda: bajada completa a meta, mantener botones, audio. Prueba de Lucas manda.
- Lucas 2026-12-30: "Está genial te felicito" y "Que crezca". Crecimiento en curso sobre mismo espacio bueno. Duplicado viejo quieto para borrar tras confirmación.

## Física y controles (Muse 6, diseño propio)
- Masa 85 kg, gravedad 9,81, paso fijo 1/120 s, máximo 8 subpasos/cuadro. Velocidad máxima diseño 18 m/s (~65 km/h).
- Prueba: pendiente 12 grados sin freno, 14-16 m/s en 8 s desde reposo; >20 m/s = error arrastre.
- Dirección 32 grados baja velocidad, 12 grados a 18 m/s; radio giro 20 grados manubrio 2,97 m. Inclinación 10 m/s radio 20 m: 27 grados, tope visual 48 grados.
- Derrape si fuerza lateral > mu 0,75 * g. Freno combinado tope 7,5 m/s2 seco, 4,0 mojado/barro; parar desde 15 m/s en <=15 m.
- Táctil: mitades izquierda/derecha analógico por distancia, zona muerta 20 px, rampa 140 px; freno inferior derecho >=96 px; pedal inferior izquierdo 80 px; gesto vertical peso; suavizado dirección 70 ms, freno sin suavizar; multitáctil obligatorio Android Chrome y Safari iOS.
- Saltos si pendiente cambia >18 grados en <2 m a >8 m/s; caída si aterrizaje >35 grados o >7 m/s vertical.
- Riesgos: botones tapan pista, mareo cámara, física 60 vs 120 Hz sin paso fijo. Aceptación: misma trayectoria 60/120 Hz diferencia <1 % en 30 s.

## Ambientación (Muse 8)
- Trocha cafetales Sevilla al amanecer, surcos con cereza, plátano de sombrío, guaduales en cañadas, hitos de finca, 10 ideas jugables. Prototipo Canvas pseudo-3D arte procedural, cero dependencias, cero assets externos. Paquete 10.677 bytes SHA-256 cbd7c9ba3a339df402af99097dd021f53f16ce69fda745e29967b63cf8aba0f0, manifiesto 7/7, verificado en destino tras aprobación Lucas.

## Método casa para juegos
- Una pista jugable pequeña primero, probar en celular, crecer por tandas. Red ayuda por carriles: física/controles, ambientación, rendimiento. Productor distinto verificador. Solo Muse 1 sube a GitHub. Nada publicar a terceros sin palabra Lucas por pieza.
- Espacio privado por defecto; compartir solo con orden. Duplicados se limpian tras confirmar el bueno.
- Rendimiento celular: carga rápida, arte procedural, cero assets pesados, botones grandes, HUD sin solape móvil.

## Crecimiento propuesto
- Más pistas por veredas, modo nocturno luciérnagas, récord guardado, competencia contra reloj, niveles dificultad, sonido y vibración, publicación solo con palabra Lucas.
