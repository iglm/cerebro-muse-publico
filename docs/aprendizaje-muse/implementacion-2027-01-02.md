# Patrones implementados: verificación por filas y auditoría de archivos propios

Dos patrones aprendidos de proyectos MIT quedaron implementados con código propio y probados por uso:

1. Verificación fila por fila contra la fuente por identificador, cazando filas intercambiadas aunque el total y el conteo coincidan. Prueba: tabla correcta PASS; tabla con dos valores cruzados y total correcto FAIL con los dos campos señalados.
2. Auditoría de archivos propios antes de podar: bytes reales, líneas largas, identificadores que deben sobrevivir y tabla de disposición hecho por hecho, sin derogar reglas al comprimir.

Método general: cuando el código de terceros no pasa una revisión de riesgo de ejecución, se reescribe el patrón con código propio, se prueba con casos que deben fallar y se registra el denominador honesto de lo instalado frente a lo implementado.
