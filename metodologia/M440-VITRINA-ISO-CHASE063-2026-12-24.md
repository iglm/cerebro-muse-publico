# M-440 — Vitrina e ISO ChaseOS Debian con lo ultimo de Chase (2026-12-24)

Ordenes de Lucas: 09:15 actualizar vitrina y construir ISO con
Chase 0.62; 09:43 actualizar el Debian con lo ultimo de Chase,
coordinando con M-441. La ISO 0.62 se construyo y publico, pero
antes de cerrar M-441 publico Chase v0.63, asi que se reconstruyo
con 0.63 y la vitrina salio en 0.63, lo ultimo al cerrar.

## ISO 0.62 (intermedia, superada el mismo dia)
- Corrida release-debian 51607065941 en verde; release v0.62-debian
  con ISO de 1.693.980.672 bytes, SHA-256
  7e07840ef10c93e9846e73c8d45c95fada5473160ecd3ddc0e31eec3d0ddb493.
- Antes, tres construcciones fallaron en el hook porque la huella
  transcrita del tarball tenia 62 caracteres en vez de 64 (error
  propio). Diagnostico con la cola del registro como anotaciones
  legibles por API (commits 1e8c57ef y ab56af99, mejora que queda en
  el flujo) y correccion con la huella exacta verificada contra el
  tarball descargado (commit e7154938).

## ISO 0.63 (vigente)
- Pin Chase 0.63 en manifiesto y hook, commit
  3364fe39b06d09ef56e072d17b1a7b7ccdc94d3f, huella del tarball
  b9bd6faf6bc05f2e34062aef2a4328f5d8aaec1482b87fa0f893294b2de4cb42
  verificada descargando el archivo real.
- Corrida release-debian 51611074555 en verde completa: pin,
  construccion, contenido (Chase 0.63, Go, espanol, asistente) y
  arranque QEMU UEFI hasta escritorio con aserciones.
- Release https://github.com/iglm/chase-os/releases/tag/v0.63-debian
  con chaseos-0.63-debian-x86_64.iso de 1.693.808.640 bytes,
  SHA-256 9ee471bacc9fc1b8150df77bcb24556381bcaa9bf1d27969524bd4ce0c637bc5
  (digest API y archivo .sha256 descargado coinciden).

## Vitrina
- Vitrina, latest.json vigente, manifiesto, README ES/EN y guias
  ISO/USB a Chase v0.63 y ChaseOS v0.63-debian con tamanos reales de
  los 21 instaladores, commit feb34be2c985a4e5e1540daa018a139a1f9f01d8;
  CI 51613671979 en verde; cero menciones a 0.62 como vigente.
- Despliegue al servidor /root/chase-web/site/ con respaldo previo:
  index.html SHA-256
  9dd7899bdfcc4c1d7dd22c9f8e8c4d334aee53ddc5f7178f66b19a71e7bf9b8e y
  latest.json 84ea17c81bd2d8b58d13f2d238bbcebf50b56f7e27e79ac0704819c94e2f26d6,
  identicos en repo, servidor y https://chase.lucasmateo.cloud/ en vivo.
- Los 23 enlaces unicos de descarga (21 de Chase v0.63 incluido
  Termux, mas ISO y su huella) respondieron 206 a peticion parcial.

## Limites honestos
Falta la prueba de Lucas en HP, VirtualBox y telefono con esta ISO
y con Chase 0.63. La ISO normal no va firmada (guia Rufus y Secure
Boot en la vitrina). Cuando salga una version nueva de Chase, la
ISO y la vitrina se reconstruyen fijando esa version para no desfase.
