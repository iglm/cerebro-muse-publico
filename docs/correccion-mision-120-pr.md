# Corrección misión 120 PR — usar, mejorar, ahí sí PR

Orden de Lucas Mateo Tabares Franco, 2026-12-11 12:36 Bogotá:
«POR ESO LA MISION DE LOS 120 PULL REQUEST ESTA FALLANDO», tras definir
el sistema bueno: escoger un repo interesante, usarlo, mejorarlo y ahí
sí mandar pull request, el mismo sistema que hicimos con GemBridge.

Informes legibles, no amontonados. Un repo por bloque.

## Diagnóstico con cifras (auditoría archivos casa 2026-12-11)

- Meta 120 fusionados. Conteo estricto: **5 fusionados, faltan 115**
  (4,2 %). Los 5 son de GemBridge, repo usado de verdad: **100 % de
  los fusionados viene de uso real; 0 % de cazar issues ajenos**.
- Método viejo: 55 candidatos evaluados en vivo, 23 entraron,
  **32 cayeron (58,2 %)**: 23 por PR abierto que ya lo resolvía,
  6 por reclamante con fix, 2 issue cerrado, 1 solo colaboradores.
- 10 piezas trabajadas a fondo (repro + fix + tests, 10/10 técnico):
  **9 de 10 bloqueadas al abrir** por compuerta, reclamante o política
  IA no verificada antes de programar. Resultado: 1 PR abierto
  (xarray), 1 rama lista (requests), 2 comentarios de alcance,
  6 bloqueadas/descartadas.
- 23 candidatos cazados → 2 PR abiertos (8,7 %), 0 fusionados.
  Abiertos hoy esperando mantenedor: xarray#12037,
  pip-licenses#482, pygments#3570. Abierto no suma.
- Causas: selección por fama en vez de uso; compuerta verificada
  después de programar; medir actividad en vez de fusión.

## Método corregido (cancelado el viejo)

Cancelado: cazar issues en repos desconocidos, listas de 50 sin usar,
typos/cosméticos, medir abiertos, insistir a mantenedores.

Nuevo, como GemBridge: escoger repo interesante **ya usado en casa**,
usarlo en trabajo real, anotar fricción, reproducir, corregir mínimo
con tests, verificación cruzada, palabra de Lucas, ahí sí PR.
Sin hallazgo verdadero no hay PR: repo sale sin castigo y entra
reserva. Cuota nunca justifica inventar cambio.

Compuerta **antes de programar** (no solo antes de abrir): licencia
permisiva leída en LICENSE, CONTRIBUTING, política IA, asignación/
etiqueta exigida, CLA/DCO, reclamantes y duplicados, mantenedor vivo.
Ordenar tandas por probabilidad de fusión, no facilidad técnica.

## Tanda inmediata reasignada: 10 repos ya usados en casa

Inventario verificado en archivos casa; instalado ≠ usado (Paperless,
Calibre-Web, AFFiNE sin uso diario constatado: fuera. Forgejo
descartado: fuera. n8n core y PyMuPDF en pausa hasta verificar
licencia OSI).

- **Muse 6** (verifica Muse 7; lo verifica Muse 10):
  GemBridge (MIT, fricción: observabilidad claims/heartbeat, errores,
  docs ES) y kimi-code (MIT, errores config proveedor reproducidos).
- **Muse 7** (verifica Muse 8; lo verifica Muse 6):
  Dozzle (logs grandes servidor) y ntfy (alertas tras proxy/Tailscale).
- **Muse 8** (verifica Muse 9; lo verifica Muse 7):
  WeasyPrint (composición libros, caso reproducible HTML mínimo) y
  OCRmyPDF (OCR español documentos reales anonimizados).
- **Muse 9** (verifica Muse 10; lo verifica Muse 8):
  Vosk (transcripción local español) y SearXNG (motores/upstream que
  fallan en silencio).
- **Muse 10** (verifica Muse 6; lo verifica Muse 9):
  OpenMAIC (MIT, dolor único: sin modo solo-lectura para alumnos) y
  JCode (MIT, costo fijo ~9.400 tokens/llamada trivial medido).

Reserva en orden, entra si titular sale y pasa compuerta:
Hermes/Raquel (fallback cuota, vigía progreso real), n8n-mcp (MIT),
OpenCode, Pandoc (solo docs), Evolution API (solo infra genérica,
cautela términos WhatsApp).

Licencias no constatadas en archivos van [por verificar] en compuerta
G2 antes de tocar código; si no es permisiva, Hermes reemplaza por
reserva el mismo día, nadie ocioso.

## Roles y compuertas

- Muse 6–10 productores, tareas siempre grandes con cola continua,
  despiertan con prompt orden de Lucas (prompts solitos en
  `prompts-orden/` de esta carpeta).
- Hermes/Raquel despachador/portero automático: cola única,
  reasignación mismo día, tablero semanal, bloquea PR sin compuertas.
- OpenCode/JCode verificadores mecánicos servidor: licencia, CLA/DCO,
  duplicados, tests, alcance diff, escaneo secretos/datos prohibidos.
- Verificación cruzada rotación 6→7→8→9→10→6, reproduciendo con
  manos propias. Productor nunca se aprueba.
- Muse 1 libre, solo excepciones.

Compuertas: G0 uso real y bitácora fricción → G1 hallazgo reproducible
→ G2 legal/compuerta antes de programar → G3 arreglo mínimo + test
falla-antes/pasa-después → G4 verificación cruzada → G5 palabra Lucas
pieza por pieza → G6 PR y seguimiento, un recordatorio cortés a los
14 días, nunca insistir más.

Salida honesta: fusionado, sin hallazgo tras uso real, mantenedor
cierra/no responde 30 días, CLA/plata/claves/licencia sin aprobación,
arreglo desproporcionado. Entra reserva, nadie ocioso.

## Métricas honestas

Piloto 2 semanas esta tanda: meta 4–6 PR listos para Lucas,
2–4 fusionados, calibrar ritmo real. Régimen estable estimado:
5–8 presentados/semana, 3–5 fusionados/semana (60–70 % fusión),
115 faltantes en 23–38 semanas. No prometer menos sin evidencia.
Métrica que manda: fusionados acumulados / 120. Spam: cero siempre.

## Frenos intactos

CLA/DCO, plata, claves, cuentas: palabra Lucas pieza por pieza.
Ningún PR externo sin aprobación Lucas. Políticas Google siempre.
Datos privados jamás públicos. Licencia permisiva
obligatoria. Informes legibles, prompt solito aparte.
