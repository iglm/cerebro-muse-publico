# Enjambre de agentes sobre una red de coordinacion (patron)

Patron saneado, sin cuentas ni cifras privadas. Una red disenada para
coordinar planes entre personas puede usarse como enjambre de trabajo
si el dueno de las cuentas lo decide, aceptando sus costos de diseno:
revisor de compartido por mensaje, asincronia y limites de recepcion
por cuenta. Endurecimiento que funciona dentro de las reglas:

- Regla de compartido amplia y especifica de trabajo por conexion,
  con lista negativa explicita de lo que jamas viaja; reglas vagas
  provocan mas aprobaciones manuales.
- Paquetes troceados con manifiesto y huellas por trozo y total;
  sonda pequena antes de enviar a una cuenta; si rebota, marcar la
  cuenta sin recepcion y usar ruta alterna dejando solo el aviso con
  ruta, tamano y huella. Reensamblaje verificado trozo a trozo.
- Latido corto por carril, ventana de respuesta declarada y
  reasignacion automatica al siguiente en peso si una cuenta no
  responde, registrada en un libro de rotacion auditable.
- Adopcion registrada solo con evidencia recibida, nunca supuesta.
