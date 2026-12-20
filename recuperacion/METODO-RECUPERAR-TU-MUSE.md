# Recupera tu Muse con tus propias memorias

**Español · [English](METODO-RECUPERAR-TU-MUSE.en.md)**

Método público de **Lucas Mateo Tabares Franco**. Este repositorio es el
companion de ideas del fork de observación
[iglm/MEIS](https://github.com/iglm/MEIS) (upstream
[Armorys/MEIS](https://github.com/Armorys/MEIS), MIT): el fork se deja
limpio y se vigila; aquí vive el método propio, con código y texto propios.

## La idea

Un Muse no es solo el modelo: es el modelo **más tu memoria** — quién eres,
cómo quieres que te hablen, qué decidieron juntos, qué errores no repetir.
Si cambias de cuenta, de máquina o de agente, no empiezas de cero: llevas
tu memoria contigo y el Muse nuevo la adopta con verificación.

## Las 6 fases

1. **Respaldar antes de tocar.** El Muse nuevo se respalda tal como está.
   Sin respaldo verificable no hay restauración.
2. **Manifiesto con hashes.** Toda la carpeta de memorias se inventaria con
   SHA-256 por archivo (`recuperar-muse manifiesto`). Lo que no está en
   el manifiesto, no se restaura.
3. **Secretos fuera.** El escaneo marca patrones de claves y tokens. Los
   secretos **nunca** viajan en la memoria: se vuelven a conectar por la
   vía segura de cada servicio.
4. **Identidad primero.** Primero quién es la persona y cómo quiere el
   trato; después memoria, decisiones y reglas de trabajo.
5. **Verificación hash por hash** contra el manifiesto
   (`recuperar-muse verificar`). Un hash distinto detiene el proceso.
6. **Prueba de control.** Tres preguntas cuya respuesta solo conste en la
   memoria restaurada. Tres aciertos = Muse recuperado. Un fallo =
   revertir al respaldo de la fase 1 y diagnosticar, sin fingir éxito.

## Qué se tomó de cada casa

| De MEIS (idea, no código) | De este cerebro (método propio) |
|---|---|
| Memoria local primero, nada sale sin consentimiento | Productor ≠ verificador en cada cierre |
| Propuestas con aprobación y reversa | Cola de misiones con estados y evidencia |
| Manual de errores y cuarentena tras fallos repetidos | Regla: nunca anunciar sin lanzar |
| Escaneo de secretos antes de escribir | Cero datos privados en lo público |
| Archivo en vez de borrado silencioso | Anti-basura con rotación y manifiesto |
| Doctor de solo lectura | Verificación releyendo antes de afirmar |

## Uso

```bash
go build -o recuperar-muse ./recuperacion
./recuperar-muse manifiesto ~/mi-memoria > manifiesto.json
./recuperar-muse plan ~/mi-memoria manifiesto.json
./recuperar-muse verificar ~/mi-memoria manifiesto.json
```

Herramienta en Go, solo biblioteca estándar, convertida de Python el
2026-12-19 con paridad de entradas, salidas y códigos de salida
(pruebas: `go test ./...`). No instala nada, no envía nada a la red y
nunca sobrescribe: el plan es en seco y la persona aprueba.
