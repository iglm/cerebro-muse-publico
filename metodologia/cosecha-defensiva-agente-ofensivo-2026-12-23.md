# Cosechar un agente ofensivo sin heredar lo ofensivo

Leccion generalizable: de una herramienta de equipo rojo se pueden
tomar solo los patrones que protegen a la persona, invertidos a
defensa. Su plan de operaciones con reglas aprobadas se vuelve un
plan aprobado con alcance: objetivo, carpetas en lista blanca,
acciones permitidas, aprobador y vencimiento, rechazando lo que
salga del alcance. Su red aislada se vuelve lista blanca de rutas
con bloqueo de escapes relativos y de enlaces simbolicos que salen
de la carpeta permitida, resolviendo el prefijo existente mas largo
para cubrir archivos aun no creados. Su registro de hallazgos se
vuelve auditoria encadenada por hashes: alterar una entrada rompe
la cadena y se detecta al verificar. La superficie nueva debe ser
de solo lectura y validacion, sin ejecutar la accion que valida, y
fusionarse sin pisar las defensas que ya existian. Publicar solo
tras pruebas completas en verde, instaladores verificados en la
publicacion real y vitrina comprobada en vivo con huella identica;
lo no conectado aun se declara pendiente, nunca como hecho.
