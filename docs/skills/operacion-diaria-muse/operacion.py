#!/usr/bin/env python3
"""Operación diaria Muse: hoja delta, compactaciones, restauración, carencias.
Solo biblioteca estándar, sin red, sin secretos. Estado en ~/workspace/operacion-diaria-muse/.
"""
import argparse, collections, datetime, hashlib, json, os, pathlib, shutil, tarfile, tempfile

HOME = pathlib.Path.home()
BASE = pathlib.Path(os.environ.get("OPERACION_DIARIA_DIR", HOME / "workspace/operacion-diaria-muse"))
COLA = HOME / "workspace/cola-misiones-viva-2026-12-12/cola.json"
TZ = datetime.timezone(datetime.timedelta(hours=-5))

def now(): return datetime.datetime.now(TZ)
def load(p, default):
    try: return json.loads(pathlib.Path(p).read_text())
    except Exception: return default
def save(p, data):
    p = pathlib.Path(p); p.parent.mkdir(parents=True, exist_ok=True)
    tmp = p.with_suffix(p.suffix + ".tmp"); tmp.write_text(json.dumps(data, ensure_ascii=False, indent=2)); tmp.replace(p)
def sha(p): return hashlib.sha256(pathlib.Path(p).read_bytes()).hexdigest()
def short(s, n=180):
    s = " ".join(str(s or "").split())
    return s if len(s) <= n else s[:n-1] + "…"

def hoja(cola_path=COLA, base=BASE):
    cola = load(cola_path, {"misiones": []}); ms = cola.get("misiones", [])
    counts = collections.Counter(m.get("estado", "?") for m in ms)
    snap = {m["id"]: hashlib.sha256(json.dumps(m, sort_keys=True, ensure_ascii=False).encode()).hexdigest()[:12] for m in ms if m.get("id")}
    prev = load(base / "hoja-estado.json", {})
    cambios = [mid for mid, h in snap.items() if prev.get(mid) != h]
    borradas = [mid for mid in prev if mid not in snap]
    byid = {m.get("id"): m for m in ms}
    orden = {"S": 0, "M": 1, "L": 2}
    activas = [m for m in ms if m.get("estado") == "en_progreso"]
    siguiente = None
    for estado in ("pendiente",):
        cand = [m for m in ms if m.get("estado") == estado]
        if cand:
            siguiente = sorted(cand, key=lambda m: (orden.get(m.get("tamano", "M"), 1), m.get("created_at", "")))[0]; break
    decisiones = [byid[i] for i in cambios if byid.get(i, {}).get("estado") in ("bloqueada", "pausada")][:3]
    lines = [f"# Hoja diaria única — {now():%Y-%m-%d %H:%M} America/Bogota", "",
             "Estado: " + ", ".join(f"{k} {counts.get(k,0)}" for k in ("en_progreso","pendiente","pausada","bloqueada","completada")) + ".",
             f"Cambios desde la hoja anterior: {len(cambios)} misión(es) nueva(s) o modificada(s)" + (f", {len(borradas)} retirada(s) de la cola viva" if borradas else "") + "."]
    if activas:
        lines.append("En curso: " + "; ".join(f"{m['id']} {short(m.get('descripcion'),110)}" for m in activas[:3]) + ".")
    else:
        lines.append("En curso: ninguna misión en progreso en la cola viva.")
    if decisiones:
        lines.append("Decisiones nuevas o bloqueos cambiados:")
        lines += [f"- {m['id']}: {short(m.get('checkpoint') or m.get('descripcion'),220)}" for m in decisiones]
    else:
        lines.append("Decisiones: sin bloqueos nuevos desde la hoja anterior; no se repite la lista conocida.")
    if activas:
        lines.append(f"Siguiente paso: cerrar o desbloquear {activas[0]['id']} con evidencia verificada en destino.")
    elif siguiente:
        lines.append(f"Siguiente paso: tomar {siguiente['id']} ({siguiente.get('tamano','M')}) {short(siguiente.get('descripcion'),160)}.")
    else:
        lines.append("Siguiente paso: esperar la próxima orden de Lucas; las pausadas no se retoman sin su palabra y las bloqueadas no se repiten sin cambio.")
    lines += ["", "Regla: esta hoja muestra delta, no listas completas. Sin cambio real, silencio en el chat."]
    base.mkdir(parents=True, exist_ok=True)
    out = base / "HOJA-DIARIA.md"; out.write_text("\n".join(lines) + "\n")
    save(base / "hoja-estado.json", snap)
    return out, "\n".join(lines)

def compactacion(chat, accion="estado", base=BASE, umbral=3):
    p = base / "compactaciones.json"; data = load(p, {})
    rec = data.get(chat, {"conteo": 0, "eventos": [], "umbral": umbral})
    if accion == "registrar":
        rec["conteo"] += 1; rec["eventos"].append(now().isoformat()); rec["umbral"] = umbral
        data[chat] = rec; save(p, data)
    n, u = rec["conteo"], rec.get("umbral", umbral)
    estado = "rotar ahora con relevo" if n >= u else ("preparar relevo" if n == u - 1 else "seguir en este chat")
    return {"chat": chat, "compactaciones": n, "umbral": u, "estado": estado, "eventos": rec["eventos"]}

def relevo(chat, objetivo, estado, decisiones, evidencia, siguiente, base=BASE):
    c = compactacion(chat, base=base)
    txt = (f"# Relevo de chat — {chat}\n\nCompactaciones registradas: {c['compactaciones']}/{c['umbral']} ({c['estado']}).\n\n"
           f"1. Objetivo: {objetivo}\n2. Estado: {estado}\n3. Decisiones: {decisiones}\n"
           f"4. Evidencia: {evidencia}\n5. Siguiente paso: {siguiente}\n")
    base.mkdir(parents=True, exist_ok=True)
    out = base / f"RELEVO-{chat}.md"; out.write_text(txt); return out, txt

def ultimo_respaldo():
    cand = sorted((HOME / "memory/backup").rglob("*.tar.gz"), key=lambda p: p.stat().st_mtime, reverse=True)
    return cand[0] if cand else None

def simulacro(respaldo=None, base=BASE, dias=7, forzar=False):
    reporte = base / "simulacro-restauracion.json"; prev = load(reporte, {})
    if not forzar and prev.get("fecha"):
        try:
            f = datetime.datetime.fromisoformat(prev["fecha"])
            if (now() - f).days < dias:
                return {**prev, "omitido": f"simulacro vigente de hace {(now()-f).days} día(s); próximo a los {dias}"}
        except Exception: pass
    respaldo = pathlib.Path(respaldo) if respaldo else ultimo_respaldo()
    if not respaldo or not respaldo.exists(): raise FileNotFoundError("sin respaldo .tar.gz para simulacro")
    with tempfile.TemporaryDirectory(prefix="simulacro-muse-") as td:
        root = pathlib.Path(td).resolve(); extraidos = []
        with tarfile.open(respaldo, "r:gz") as tf:
            for m in tf.getmembers():
                dest = (root / m.name).resolve()
                if root != dest and root not in dest.parents:
                    raise ValueError(f"ruta insegura en respaldo: {m.name}")
                if m.isfile():
                    src = tf.extractfile(m); dest.parent.mkdir(parents=True, exist_ok=True)
                    dest.write_bytes(src.read()); extraidos.append(dest)
        nombres = [str(p.relative_to(root)) for p in extraidos]
        claves = [n for n in nombres if pathlib.Path(n).name in ("MEMORY.md","AGENTS.md","SOUL.md","cola.json")]
        resultado = {"fecha": now().isoformat(), "respaldo": str(respaldo), "sha256": sha(respaldo),
                     "bytes": respaldo.stat().st_size, "archivos_extraidos": len(extraidos),
                     "archivos_clave": claves, "ok": len(extraidos) > 0 and len(claves) >= 2,
                     "temporal_borrado": True, "periodicidad_dias": dias}
    save(reporte, resultado); return resultado

def carencias(base=BASE):
    p = base / "carencias.json"
    data = load(p, None)
    if data is None:
        data = {"version_capacidad": "1.0.0", "entradas": [
            {"id":"C-001","titulo":"Hoja diaria única por delta","estado":"adoptada","motivo":"Lucas adoptó 2026-12-23; evita repetir listas conocidas"},
            {"id":"C-002","titulo":"Contador de compactaciones con relevo de cinco campos","estado":"adoptada","motivo":"Lucas adoptó 2026-12-23; rotación visible antes de perder contexto"},
            {"id":"C-003","titulo":"Simulacro periódico de restauración","estado":"adoptada","motivo":"Lucas adoptó 2026-12-23; respaldar sin probar restauración no prueba nada"},
            {"id":"C-004","titulo":"Lista única de carencias con versión de capacidad","estado":"adoptada","motivo":"Lucas adoptó 2026-12-23; rechazos con motivo no se reproponen"},
            {"id":"C-005","titulo":"Rotación de cuotas o cuentas gratuitas","estado":"rechazada","motivo":"Evadir límites o cosechar cuentas choca con frenos de casa"},
            {"id":"C-006","titulo":"IP residencial y navegador persistente alineado","estado":"rechazada","motivo":"Puede parecer evasión de controles; no rotar cuentas ni claves"},
            {"id":"C-007","titulo":"Correo temporal para cuentas o códigos de terceros","estado":"rechazada","motivo":"Solo tendría sentido probando aplicaciones propias"},
            {"id":"C-008","titulo":"Voz externa gratuita para videos","estado":"rechazada","motivo":"Videos nuevos usan voz nativa de Muse salvo orden por pieza"}]}
        save(p, data)
    return data

def carencia_accion(accion, titulo="", motivo="", base=BASE):
    data = carencias(base)
    if accion == "listar": return data
    if accion in ("agregar","rechazar","adoptar"):
        estado = {"agregar":"pendiente","rechazar":"rechazada","adoptar":"adoptada"}[accion]
        nid = f"C-{len(data['entradas'])+1:03d}"
        data["entradas"].append({"id":nid,"titulo":titulo,"estado":estado,"motivo":motivo})
        if accion == "adoptar":
            v = [int(x) for x in data["version_capacidad"].split(".")]; v[1] += 1; v[2] = 0
            data["version_capacidad"] = ".".join(map(str, v))
        save(base / "carencias.json", data); return data
    raise ValueError(accion)

def main():
    ap = argparse.ArgumentParser(); sub = ap.add_subparsers(dest="cmd", required=True)
    sub.add_parser("hoja")
    c = sub.add_parser("compactacion"); c.add_argument("chat"); c.add_argument("--registrar", action="store_true"); c.add_argument("--umbral", type=int, default=3)
    r = sub.add_parser("relevo"); r.add_argument("chat"); r.add_argument("objetivo"); r.add_argument("estado"); r.add_argument("decisiones"); r.add_argument("evidencia"); r.add_argument("siguiente")
    s = sub.add_parser("simulacro"); s.add_argument("--respaldo"); s.add_argument("--dias", type=int, default=7); s.add_argument("--forzar", action="store_true")
    k = sub.add_parser("carencias"); k.add_argument("accion", choices=["listar","agregar","adoptar","rechazar"]); k.add_argument("titulo", nargs="?", default=""); k.add_argument("motivo", nargs="?", default="")
    a = ap.parse_args()
    if a.cmd == "hoja": print(hoja()[1])
    elif a.cmd == "compactacion": print(json.dumps(compactacion(a.chat, "registrar" if a.registrar else "estado", umbral=a.umbral), ensure_ascii=False, indent=2))
    elif a.cmd == "relevo": print(relevo(a.chat, a.objetivo, a.estado, a.decisiones, a.evidencia, a.siguiente)[1])
    elif a.cmd == "simulacro": print(json.dumps(simulacro(a.respaldo, dias=a.dias, forzar=a.forzar), ensure_ascii=False, indent=2))
    elif a.cmd == "carencias": print(json.dumps(carencia_accion(a.accion, a.titulo, a.motivo), ensure_ascii=False, indent=2))

if __name__ == "__main__": main()
