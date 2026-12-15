# Turbovec en todo — búsqueda local por corpus (2026-12-12)

**Español · [English](turbovec-en-todo.en.md)**

Orden de Lucas: implementarlo en todo, siempre. Companion: iglm/turbovec-companion (fork limpio iglm/turbovec para actualizaciones).

Un índice por corpus, nunca mezclados: libros público (14.911 docs, recall@10 0,9333); cerebro privado (1.321, 0,90); distrito privado (1.082, 0,80); GemBridge privado (2.631, 0,9333). Latencias 0,21–0,56 ms, embeddings hashing ES/EN sin servicio externo.

Guardas duras: índice privado solo en la máquina, directorio 0700, jamás a GitHub ni a terceros; columnas personales nunca se embeben; fragmentos con pinta de secreto se rechazan; export_guard rechaza publicar corpus privado. Uso: antes de releer cientos de documentos, buscar primero en el índice del corpus y verificar contra la fuente. Reconstruir cuando el corpus cambie de forma importante; actualizar fork/companion los domingos en la noche.
