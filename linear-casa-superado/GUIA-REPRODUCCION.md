# Guía de reproducción supremamente detallada — Linear de la casa (Muses + Federación)

Autor: Lucas Mateo Tabares Franco. Fecha: 2027-01-01. Licencia MIT.
Objetivo: que Lucas pueda reproducir este sistema cuantas veces sea necesario, en sus compañeros extensionistas, en otros Muses o en otra seccional, sin depender de memoria ni de una sola cuenta.

## 1. Qué es y qué supera
Dos tableros hermanos con la misma arquitectura:
- **Linear de los Muses** (`linear-de-la-casa`): mesa del equipo Muse 1 + Muse 6-10, sincronizada con la cola viva de misiones.
- **Linear Federación** (`rio-pijao-morro-azul`): mesa de trabajo de Lucas en Federación Nacional de Cafeteros, distrito Río Pijao–Morro Azul, ampliable a toda la seccional Centrooriente como coordinador.
Supera a Linear Business (US$16/usuario/mes anual) porque: no cobra por cada Muse ni por cada extensionista; habla español natural; ningún cierre sin evidencia verificable; ningún porcentaje sin denominador X/Y; bloqueos tipados B-* con quién los levanta; decisiones del dueño en paquete; metas anuales con indicador e hitos; jerarquía territorial real; muros personal/equipo/institucional; datos de caficultores solo códigos y agregados.

## 2. Arquitectura
- Espacio web Muse (artefacto) por tablero, slug estable, compartido con permiso `use` a cada Muse/compañero; sin enlace público por defecto.
- Linear Muses: fullstack con base de datos y acciones servidor (ver §5). Linear Federación: nació estático; persistencia local durable + export/import si el runtime no da servidor, declarado en pantalla; migración a fullstack conserva slug solo si la plataforma lo permite, si no, espacio nuevo fullstack + importación del export JSON (ver §9).
- Fuente de verdad documental: este repo `iglm/linear-casa` + cerebros `iglm/respaldo-muse` e `iglm/cerebro-muse-publico` ruta `linear-casa-superado/`.
- Cola viva Muses: `~/workspace/cola-misiones-viva-2026-12-12/cola.json` se importa con `saveimportedissues` conservando dueño/prioridad/proyecto/ciclo puestos en el tablero.
- Sin claves en el tablero jamás; escaneo al guardar (§7).

## 3. Modelo de datos
- **Issue/tarea**: id, código (M-* o local), título, estado (triage/preparación/en curso/bloqueada/terminada/descartada), dueño, prioridad P0-P3 con motivo y fecha revisión, estimación S/M/L/XL, etiqueta, proyecto, ciclo, territorio/código nodo, bloqueo B-* + causa + quién levanta, avance X/Y, evidencia cierre (ruta/huella/enlace), productor, verificador (distinto), checklist aceptación, dependencias tipadas, fechas, actividad.
- **Proyecto**: nombre, objetivo observable, salud calculada, fecha meta.
- **Ciclo**: meta en una frase, inicio/fin, cerrados/arrastrados al cerrar.
- **Meta anual**: indicador, línea base, unidad, avance X/Y denominador obligatorio, dueño, hitos trimestre/mes con X/Y y cumplido.
- **Nodo seccional**: tipo seccional/distrito/extensionista/finca codificada, código único, padre, solo agregados; prohibido nombre/documento/teléfono/salud de caficultor.
- **Decisión**: pregunta, opciones con consecuencia, recomendación, qué pasa si no decide, resolución y fecha.
- **Actividad/auditoría**: quién, cuándo, qué cambió, valor antes/después, huella SHA-256 encadenada a la anterior.
- **Cuota Muse**: plan, uso %, reinicio, fecha/frescura del dato; nunca cero por defecto.
- **Cola offline**: cambio local con id único, estado pendiente/enviando/confirmado/conflicto, reintento idempotente.

## 4. Permisos por rol (matriz)
| Rol | Ve | Crea/edita | Cierra | Borra | Exporta |
|---|---|---|---|---|---|
| Dueño/coordinador (Lucas) | todo | todo | con evidencia | sí | sí |
| Extensionista | su distrito/nodo + agregados seccional | sus tareas/visitas | con evidencia, verificador distinto | no | su distrito |
| Muse productor | equipo | reclama/edita su carril | propone cierre | no | sí equipo |
| Verificador | equipo | dictamen | aprueba/rechaza cierre ajeno | no | sí |
| Invitado/lector | vista mínima agregados | no | no | no | no |
Enforcement en servidor en tablero fullstack; en estático, matriz visible + vista por rol y freno declarado. Búsqueda respeta permisos sin filtrar existencia de lo privado.

## 5. Acciones servidor (Linear Muses, verificadas 2027-01-01)
`getboard, refreshboard, saveimportedissues, createissue, updateissue, deleteissue, suggesttriage, createproject, updateproject, deleteproject, createcycle, closecycle, creategoal, updategoal, deletegoal, createmilestone, updatemilestone, deletemilestone, createnode, deletenode, preparedecisionpackage, preparedecisionpackages, resolvedecision`. Nuevas de esta ronda: permisos/rol, offline sync, auditoría cadena, escaneo, indicadores, cuotas, respaldo/restauración prueba, dependencias, estado integraciones — nombres exactos según reporte de implementación, verificar con list_actions antes de replicar.

## 6. Instalación para un compañero (paso a paso)
1. Crear espacio Muse nuevo nombre «Linear <distrito/seccional>», slug kebab-case.
2. Pegar como orden inicial el consolidado de este repo (CONSOLIDADO.md) + esta guía; pedir lista limpia agrupada por estado, no dashboard de gráficos.
3. Compartir con permiso `use` a cada Muse/compañero; nada público sin palabra del dueño.
4. Cargar estructura: nodos seccional→distrito→extensionista→finca codificada (solo códigos), metas del año con indicador/línea base, proyectos y ciclo semanal.
5. Importar tareas existentes por export JSON del tablero origen o a mano; verificar conteos X/Y antes/después.
6. Configurar roles según matriz §4; probar cada rol con usuario de prueba.
7. Verificar botón por botón (§8) en celular del compañero; corregir pantalla exacta si falla.
8. Exportar respaldo inicial y probar restauración en modo prueba (§9).
9. Registrar en repo/cerebro: slug, dueño, fecha, conteos, huella export.

## 7. Seguridad y datos
- Escaneo al guardar: rechazar claves/tokens/contraseñas, cédulas, teléfonos, correos personales de terceros; mensaje nombra tipo, nunca muestra el valor.
- Caficultores: solo código finca y agregados por vereda/distrito/mes. SICA manda como sistema institucional; este tablero no lo reemplaza.
- Zona roja fuera de la mesa: gastar, firmar, claves, publicar a terceros, borrar única copia, salud/derecho; solo se registra decisión y evidencia.
- Auditoría append-only con huella encadenada; verificar cadena tras cada importación.

## 8. Verificación botón por botón (checklist)
Entrar/abrir desde tarjeta y sidebar en celular; Lista/Tablero; pestañas Issues/Triage/Decisiones/Proyectos/Ciclo/Metas/Seccional; buscar código/dueño/bloqueo/territorio; filtros y limpiar; colapsar grupo; mostrar más; + Nuevo crear y cancelar; detalle cambiar estado/dueño/prioridad; cerrar sin evidencia debe rechazar; cerrar con evidencia y verificador igual debe rechazar; cerrar bien debe aceptar; clasificar; decisión vacía error visible y decisión real registrada; crear/borrar proyecto; salud; crear ciclo, meter/sacar issue, cerrar ciclo; actualizar desde cola; crear meta/hito/nodo; exportar JSON/Markdown; importar prueba; offline: crear sin conexión, reconectar, sincroniza una sola vez; rol extensionista no ve otro distrito; escaneo rechaza secreto de prueba; grafo dependencias sin ciclos; indicadores con denominador; cuotas con frescura. Cada botón: cambio visible + aviso; consola limpia; sin desborde móvil.

## 9. Respaldo y restauración
Export JSON completo (issues, proyectos, ciclos, metas, hitos, nodos, decisiones, actividad con huellas, cuotas, matriz permisos) + Markdown legible. Restauración: importar primero en modo prueba/sandbox, comparar conteos y huellas, acta con antes/después; solo con palabra del dueño se restaura sobre producción. Guardar export en repo privado/cerebro con fecha y SHA-256; nunca datos personales en repo público.

## 10. Operación diaria
Reclamar carril antes de tocar archivos; actualizar estado/dueño/prioridad/bloqueo al avanzar o frenarse; evidencia al cerrar; paquete diario de decisiones del dueño; alerta solo en rojo; vencidos arriba; WIP visible; acta semanal coordinador; corte mensual metas contra planeado; foto semanal/mensual congelada.

## 11. Integraciones solo lectura
Zenodo: estado depositados con DOI y fecha, sin depositar desde el tablero. Servidor: estado/fechas conocidos con edad del dato, sin claves ni ejecución. Cuotas Muse: cifra + reinicio + frescura, editable por Muse 1.

## 12. Denominador y frenos conocidos
Ver CONSOLIDADO.md matriz y reporte de implementación de cada ronda. Nada se anuncia implementado sin prueba en destino y, para Lucas, prueba en su celular.
