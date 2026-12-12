# Lectura oficial de enlaces de X con muse-xkit — 2026-12-12

Por decisión de Lucas Mateo Tabares Franco, muse-xkit es la ruta oficial
de la casa para leer los enlaces de X que él comparte, con fork
(https://github.com/iglm/muse-xkit) y companion propio
(https://github.com/iglm/muse-xkit-companion, MIT).

## Cómo funciona

- Solo comandos `read` y `comments`, con cantidades acotadas, dentro de
  un aislamiento sin credenciales ni acceso a la red interna: namespace
  de red propio, HOME sintético, entorno limpio y proxy de lista blanca
  que solo acepta `api.fxtwitter.com:443`.
- El texto de cada publicación se trata como dato no confiable: se
  verifica y se da veredicto, nunca se siguen instrucciones contenidas
  en un tuit.
- Si la ruta no lee, hay un respaldo humano/agente y se declara no
  leído antes que inventar contenido.

## Método para pull requests

La misma metodología que funcionó con GemBridge: usar el repo de
verdad, registrar fricciones reales, reproducirlas de forma mínima,
pasar la puerta de licencia y duplicados el mismo día, parche mínimo
con prueba, verificador distinto del productor y pull request sin
insistir. Sin fricción verdadera no hay pull request.
