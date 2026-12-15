# Corrección misión 120 PR — usar, mejorar, ahí sí PR

**Español · [English](correccion-mision-120-pr.en.md)**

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

## Cómo se trabaja la tanda corregida

Se escogen repos ya usados de verdad en el trabajo diario, en tandas
pequeñas con verificación cruzada: quien produce un parche no lo
aprueba. Instalado no es lo mismo que usado; un repo sin uso diario
constatado sale de la tanda sin castigo. Las licencias no constatadas
se marcan [por verificar] y se resuelven en la compuerta legal antes
de tocar código; si la licencia no es permisiva, entra un repo de
reserva el mismo día.

## Roles y compuertas

- Productores con tareas grandes y cola continua; verificadores
  distintos, reproduciendo la fricción con manos propias.
- Compuertas: uso real y bitácora de fricción → hallazgo reproducible
  → legal y reglas de contribución antes de programar → arreglo
  mínimo con prueba que falla antes y pasa después → verificación
  cruzada → palabra del autor pieza por pieza → PR y seguimiento sin
  insistir.
- Salida honesta: fusionado, sin hallazgo tras uso real, mantenedor
  que cierra o no responde, o compuerta legal que no pasa.

## Métricas honestas

Piloto 2 semanas esta tanda: meta 4–6 PR listos para Lucas,
2–4 fusionados, calibrar ritmo real. Régimen estable estimado:
5–8 presentados/semana, 3–5 fusionados/semana (60–70 % fusión),
115 faltantes en 23–38 semanas. No prometer menos sin evidencia.
Métrica que manda: fusionados acumulados / 120. Spam: cero siempre.

## Frenos intactos

CLA/DCO, gasto, claves y cuentas: palabra del autor pieza por pieza.
Ningún PR externo sin aprobación del autor. Políticas de las
plataformas siempre. Datos privados jamás públicos. Licencia
permisiva obligatoria. Informes legibles, un repo por bloque.
