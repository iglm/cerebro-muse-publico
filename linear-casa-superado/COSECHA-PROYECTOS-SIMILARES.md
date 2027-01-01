# Cosecha de proyectos similares — Linear propio mejorado
Fecha: 2027-01-01. Fuente: investigación profunda `research_notes/linear-propio-proyectos-similares-20270101-2046/report.md` (índice web con snapshots dic-2026/ene-2027; 25ch verificado en vivo; estrellas como rango/fecha, no cifra en vivo exacta).
Regla de licencias: AGPL/GPL solo patrones redescritos, nunca código; MIT/Apache código solo con atribución y aviso de licencia; sin licencia clara, ideas sí y código no.

## Conclusión
Nadie hace exactamente la combinación completa: metas anuales padre + jerarquía territorial agregada sin datos personales + bloqueos tipados con desbloqueador + evidencia obligatoria + productor≠verificador en servidor + paquetes de decisión + offline campo.

## P0 integridad
1. Puerta de cierre servidor (patrones Routa MIT, Gatewright MIT, OpenProject GPL solo patrón): rechazar cierre sin evidencia tipada, con bloqueo abierto o verificador=productor; registrar rechazo en auditoría.
2. Bloqueos tipados catálogo cerrado + desbloqueador + fecha revisión; impiden cerrar (patrón OpenProject).
3. Claim atómico + lease + heartbeat + reaper, CAS 409, identidad por agente (Beads MIT, Hermes kanban MIT, agentboard MIT).
4. Ready-queue derivada del grafo, enlaces blocks/parent/relates/supersedes (Beads MIT).
5. Event-spine append-only hash encadenado, export JSONL + manifiesto SHA-256 (diseño Sugar sin licencia: solo diseño, no código; Beads historial).

## P1 metas y territorio
6. Meta anual padre indicador/línea base/X-Y/hitos, progreso calculado desde evidencia, cero vs sin-datos separados (Leantime AGPL patrón, OpenOKR AGPL patrón, idea 25ch WIP/evidencia).
7. Jerarquía territorial agregada, permisos por seccional, board frontera dura (OpenProject patrón, Hermes MIT).
8. Decisiones ADR/MADR: contexto, opciones, recomendación, consecuencia, estado, superseded nunca borrar; desbloqueo en cascada (Backlog.md MIT).
9. WIP Doing 2-3, pull no push, soft-limit, finish/park/drop (Taiga/Wekan MIT/25ch).

## P2 campo y agentes
10. Offline ODK/Kobo: borrador→finalizado→pendiente→enviado→confirmado, validación dispositivo, foto/GPS hash, outbox idempotente IDs sin colisión, servidor autoritativo revalida; no CRDT para tablero (ODK Apache-2.0, Kobo AGPL patrón, Electric Apache, Automerge/Yjs MIT solo notas).
11. Interfaz agente verbos cerrados API/MCP/CLI, nunca SQL libre ni auto-verificación (Gatewright/Kaneo MIT, Vikunja AGPL patrón).
12. Checkpoints spec→plan→ejecución→verificación, criterios antes de empezar (Backlog.md MIT, Routa MIT).
13. Vistas mismas datos: tablero, lista/tabla, calendario/Gantt hitos, agregado territorial, bloqueos por tipo/desbloqueador, metas; vistas guardadas (Vikunja/Kaneo/Plane patrones).
14. Import/export sin encierro tipo Kaneo MIT + export JSON/Markdown Backlog.md MIT.
15. Español primero, códigos internos estables (Leantime i18n patrón).

## Tabla y fuentes
Plane AGPL https://github.com/makeplane/plane — intake/triage, ciclos+módulos, vistas; MCP fuente privatizada, no depender.
OpenProject GPL https://www.openproject.org/docs/system-admin-guide/users-permissions/permissions-guide/ — permisos granulares, Blocks impide cerrar.
Leantime AGPL https://leantime.io/all-about-open-source-project-management/ — goals medibles.
Kaneo MIT https://github.com/usekaneo/kaneo — importador Linear, CLI+MCP, base permisiva.
Vikunja AGPL https://opensourcepicks.com/apps/vikunja/ — un binario, 4 vistas; audit Pro pago no evadir; ≥2.8.0.
Taiga MPL/AGPL https://opensourcepicks.com/apps/taiga/ — WIP/swimlanes, no base.
Wekan MIT https://github.com/wekan/wekan — reglas automáticas, soft WIP.
Beads MIT https://ossaihub.com/tool/beads/ — grafo, ready, claim.
Hermes kanban MIT https://github.com/alp82/curia/blob/HEAD/docs/research/hermes-agent.md — dispatcher lease/heartbeat.
Backlog.md MIT https://github.com/MrLesk/Backlog.md — checkpoints, decisiones repo.
Routa MIT http://github.com:443/phodal/routa — review gate capas (joven, verificar).
ODK/Kobo Apache/AGPL https://www.kobotoolbox.net/ — cola campo.
OpenOKR AGPL https://okrgoal.com/llms.txt — ciclo OKR, METHOD.md.
25ch https://25ch.jp/thread/37815 sin respuestas terceros al 2027-01-01; https://25ch.jp/search?q=kanban&scope=all&board=&period=all WIP 2-3.

## Descartados
Huly repo congelado/hosted cerrado; Focalboard no mantenido licencia mixta; Vibe Kanban sunsetting empresa cerrada (código Apache reutilizable asumiendo mantenimiento, no base); Sugar NOASSERTION sin licencia; PowerSync FSL no OSI; Plane MCP paquete fuente privada; Vikunja Pro clave no evadir; Taiga/Kanboard base stack/mantenimiento.
