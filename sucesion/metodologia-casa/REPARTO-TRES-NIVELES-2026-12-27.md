# Reparto en tres niveles y enjambre al máximo

Autor: Lucas Mateo Tabares Franco. Orden 2026-12-27.

No queremos ahorrar tokens, queremos gestionarlos inteligentemente.

## Tres niveles

Nivel 1, velocidad de renovación: peso por porcentaje libre dividido entre horas al reinicio. Se quema primero la cuota que vence antes para que nada se pierda.
Nivel 2, cuota libre: dentro de la ventana, reparte proporcional a la cuota gratuita libre entre varias cuentas, nunca todo a una sola.
Nivel 3, tokens adicionales libres: solo cuando la gratuita esté llena o en rojo, proporcional a adicionales libres.

## Enjambre

En la medida de lo posible el trabajo se reparte siempre para funcionar como enjambre. Cada Muse despliega todos los subagentes posibles que su cuota y su velocidad de cierre sostengan, cada Muse al máximo posible sin techo fijo de misiones, priorizando cerrar con evidencia sobre abrir frentes. Frenos intactos: zona roja solo cierra, productor distinto de verificador, un paquete por sprint, Muse 1 integra y sube a GitHub, tarjetas avisadas al momento, gastar firmar publicar claves borrado irreversible y Luisa salud derecho con palabra de Lucas por pieza.

## Aportes cosechados implementados

- Control de calidad de trabajadores baratos sin quemar cuota propia: verificación en frío con muestreo estratificado y denominador declarado, cien por ciento solo en irreversible, dinero, salud, derecho y publicación.
- Nivel de modelo por tarea: mecánico a modelo barato, criterio a modelo fuerte, límite de salida progresivo según tamaño de tarea.
- Monitoreo sin giro en vacío: latido verificable, silencio verdadero distinguido de tarea que no corrió, sin quemar cuota esperando.
- Supervisión de costo por velocidad de quema: alarma si una cuenta quema más rápido que su ventana de renovación, antes de llegar a rojo.
- Salidas de comandos comprimidas y medidas: salidas crudas grandes prohibidas al contexto, ahorro medido antes y después.
- Subagente caliente: carriles reclamados con contexto listo para despertar sin arranque frío cuando llega materia.

## Modelo estadístico y automejora

Script modelo-estadistico-reparto.py simula Monte Carlo la quema y compara reparto por presión de vencimiento contra proporcional simple e igualitario, midiendo cuota desperdiciada por vencimiento y cierres esperados. Entra al sistema de automejora: en cada medición se registra reparto aplicado, desperdicio real al reinicio y cierres, y con mínimo 14 mediciones y 3 días el aprendizaje ajusta exponente de presión y cadencia. Decir que el reparto es el indicado exige desperdicio menor y cierres mayores que las alternativas, no intuición.

Resultado Monte Carlo 2026-12-27: presión pura exponente 1 desperdicia menos, 85,7 puntos, pero cierra menos, 108,5, porque satura la capacidad de quien vence pronto. Proporcional simple cierra 120 pero desperdicia 119,9. Exponente 0,5 equilibra: desperdicio 94,1 y cierre 119,8, reparto Muse 9 34,0, Muse 10 19,4, Muse 7 16,8, Muse 8 15,5, Muse 6 14,4. El aprendizaje de automejora ajustará el exponente con datos reales, mínimo 14 mediciones y 3 días.
