# Regla: respetar las políticas de Google en todo trabajo

**Español · [English](regla-politicas-google.en.md)**

Fecha: 2026-12-11. Autor: Lucas Mateo Tabares Franco.

De ahora en adelante, todo trabajo de esta casa que tenga que ver con Google respeta todas sus políticas. Las misiones siguen produciendo; esta regla cambia el cómo, no detiene el trabajo.

Contexto: una cuenta usada con Gemini fue restringida y restaurada el mismo día tras la revisión oficial de seguridad del dispositivo con QR. La auditoría concluyó que el riesgo era el patrón de uso enseñado en textos, no código que llamara a Google, y se corrigió con guardas documentadas.

## Alcance

Todo servicio de Google/Alphabet: Gemini, Gmail, Drive/Workspace, YouTube, Kaggle, Búsqueda, Maps, Android/Google Play, Google Cloud/Firebase, cuentas .edu y descuentos de estudiante. Aplica también a cualquier agente o tercero que actúe por la casa.

## Reglas

1. **Canal oficial siempre.** Lo programático va por la API oficial, con credencial propia y cuota del proyecto. La interfaz de consumo es para uso humano interactivo.
2. **Sin automatizar la UI de consumo.** Ningún agente operando la web/app de consumo como backend; sin scraping prohibido; sin cookies ni sesiones compartidas.
3. **Sin eludir límites.** Nada de rotar cuentas, claves o proyectos para sumar cuota o esquivar un 429/restricción; nada de cuentas nuevas para evadir sanciones.
4. **Sin eludir protecciones.** Nada de bypass de filtros, CAPTCHA, verificación de identidad o controles antiabuso.
5. **Beneficios solo con elegibilidad real.** .edu y descuentos de estudiante solo si la elegibilidad es legítima y verificable; nunca credenciales educativas ajenas.
6. **Ante 429 o restricción: parar.** Pausa, backoff, reporte con evidencia y apelación solo por el canal oficial. Nunca rerutear a otra identidad.
7. **Credenciales protegidas.** Fuera de repos, chats y logs; mínimo privilegio; revisión de terceros antes de reconectar tras un incidente.
8. **Revisar antes de conectar.** Toda integración nueva lee primero los términos vigentes, con dictamen escrito y verificador distinto del productor. Ambigüedad = lectura conservadora.
9. **Reactivación gradual** tras cualquier restricción restaurada, supervisada.
10. **Documentar** cada decisión con fecha, fuente oficial y veredicto.

## Verificación

Quien propone una integración con Google no la aprueba. Cada entrega que toque Google declara servicio, canal usado (humano o API oficial), política consultada y ausencia de automatización de UI, rotación o evasión. Sin esa declaración, no se cierra.
