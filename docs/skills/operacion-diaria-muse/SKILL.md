# Operación diaria Muse

Skill propia de la casa, adoptada tras auditoría de solo lectura de una guía externa. Se adoptaron solo cuatro piezas que faltaban; no se instaló la guía ni ningún paquete opcional. Rechazados con motivo en el registro de carencias: rotación de cuotas o cuentas gratuitas, IP residencial con navegador persistente alineado, correo temporal para cuentas o códigos de terceros y voz externa gratuita para videos.

Script: `operacion.py junto a esta skill`, Python de biblioteca estándar, sin red y sin secretos. Estado operativo en `carpeta local de estado operativo`.

## 1. Hoja diaria única por delta

Comando: `python3 operacion.py junto a esta skill hoja`

Genera `carpeta local de estado operativoHOJA-DIARIA.md` desde la cola viva: conteos por estado, cambios desde la hoja anterior, misión en curso, solo bloqueos nuevos o cambiados y un siguiente paso. No repite listas conocidas; sin cambio real rige el silencio ya aprobado por el usuario. La hoja es resumen operativo, nunca reemplaza la cola ni la memoria.

## 2. Contador de compactaciones y relevo

Al aparecer un resumen por compactación en un chat, registrarlo: `operacion.py compactacion <chat> --registrar`. Umbral por defecto: 3 compactaciones. Con 2 se prepara relevo; con 3 se rota de chat o se abre relevo limpio. Consultar sin registrar: `operacion.py compactacion <chat>`.

Paquete de relevo de cinco campos, ni uno más: objetivo, estado, decisiones, evidencia y siguiente paso. Comando: `operacion.py relevo <chat> "<objetivo>" "<estado>" "<decisiones>" "<evidencia>" "<siguiente paso>"`. El relevo no copia secretos, credenciales ni datos sensibles innecesarios; cita rutas, IDs y hashes verificables.

## 3. Simulacro periódico de restauración

Comando: `operacion.py simulacro` y, para forzarlo, `operacion.py simulacro --forzar`. Periodicidad: cada 7 días; si el último simulacro está vigente, el script lo declara omitido y no repite trabajo. Toma el respaldo `.tar.gz` más reciente de `carpeta local de respaldos`, verifica SHA-256, extrae solo en carpeta temporal con rechazo de rutas inseguras, comprueba archivos clave y borra el temporal al terminar. Nunca restaura sobre la memoria viva ni sobrescribe respaldos. Resultado en `carpeta local de estado operativosimulacro-restauracion.json`. Si falla, es alerta real: respaldo sin restauración probada no se anuncia como seguro.

## 4. Lista única de carencias y versión de capacidad

Comando: `operacion.py carencias listar`. Registro único en `carpeta local de estado operativocarencias.json`, con `version_capacidad` y entradas adoptadas, pendientes o rechazadas, cada una con motivo. Agregar pendiente: `carencias agregar "<título>" "<motivo>"`. Adoptar sube la versión menor de capacidad: `carencias adoptar "<título>" "<motivo y autorización>"`. Rechazar deja motivo permanente para no reproponer: `carencias rechazar "<título>" "<motivo>"`. Ninguna carencia autoriza instalar herramientas externas: eso sigue exigiendo auditoría y confirmación expresa por pieza.

## Frenos intactos

Esta skill no autoriza gastar, firmar, publicar o enviar a terceros, crear claves o cuentas, borrar única copia, rotar cuentas, cuotas o IP, usar correo temporal ajeno ni voz externa. Conserva recuerdos y acuerdos existentes; antes de cambios de configuración se hace respaldo fechado. Toda mejora adoptada se espeja a cerebros GitHub: privado completo sin secretos y público sanitizado y genérico, verificando releyendo.
