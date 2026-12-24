# Kernel propio: DNS CNAME acotado (2026-12-24)

El cliente DNS del kernel sigue cadenas CNAME de hasta 4 saltos dentro de la misma respuesta, rechaza ciclos y solo acepta el registro final si su dueno es el destino final de la cadena. Verificado en QEMU con respondedor determinista, regresion completa en verde salvo marcador exento de hardware no emulado. Limites: alias sin cachear, sin DNAME, sin segunda consulta recursiva. WiFi real sigue esperando hardware; el sistema Debian acompanante cubre el uso diario.
