# Fila viva en GitHub: relevo entre agentes

Método genérico (sin datos operativos): la fila de tareas vive en un repo privado, no en el chat, para que cualquier agente tome el relevo si el anterior muere o se corta.

- **Cadencia:** espejo inmediato al registrar, cambiar estado, checkpoint o cerrar; latido cada 30 minutos solo si cambió el hash (sin commits vacíos); verificación remota tras cada espejo.
- **Artefactos:** cola completa (JSON), relevo humano (Markdown: en curso/pausadas/bloqueadas/pendientes + protocolo) y manifiesto (hash, conteos, siguiente ID, hora).
- **Un solo commit** por espejo (árbol Git), nunca archivo por archivo.
- **Relevo:** leer fila, reclamar solo pendiente/pausada o en curso sin checkpoint reciente, orden S→M→L FIFO, no pisar carril vivo, verificar releyendo y citar ID exacto.
- **Frontera:** operativo en privado; en público solo el método. Abortar si aparece patrón de credencial.
