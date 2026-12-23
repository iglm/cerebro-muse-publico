# Método: actualización segura de forks

Procedimiento genérico y reutilizable para mantener forks al día sin perder
trabajo propio:

1. Inventariar todos los repositorios de la cuenta y separar los forks reales.
2. Comparar la rama predeterminada de cada fork contra la rama predeterminada
   de su upstream, registrando ahead, behind y estado.
3. Sincronizar solo los forks atrasados sin divergencia, preferiendo
   fast-forward, y preservar intactos los adelantados con trabajo propio.
4. No forzar nunca: un fork divergente con conflicto se documenta como
   bloqueado y se resuelve después con revisión y pruebas, no a ciegas.
5. Verificar después de sincronizar comparando de nuevo todos los forks, no
   solo los tocados, y reportar conteos de sincronizados, ya al día y
   bloqueados con evidencia.
6. Recordar que la sincronización de ramas no copia etiquetas ni releases del
   upstream; una versión nueva puede estar en el código del fork sin aparecer
   como release propia.

Ejemplo agregado de una corrida real: 57 forks revisados, 7 sincronizados por
fast-forward, 49 ya al día y 1 divergente bloqueado sin forzar.
