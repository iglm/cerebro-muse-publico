#!/usr/bin/env python3
"""Recuperación de un Muse con memorias propias — companion público.

Código propio, MIT, solo biblioteca estándar. No instala nada, no envía
nada a la red y nunca sobrescribe: genera manifiesto verificable de una
carpeta de memorias, detecta patrones de secretos y produce un plan de
restauración en seco (dry-run) para que la persona apruebe antes de tocar
su Muse nuevo.
"""
import argparse, hashlib, json, re, sys
from pathlib import Path

SECRET_PATTERNS = [
    ("clave_privada", re.compile(r"-----BEGIN (?:RSA |EC |OPENSSH )?PRIVATE KEY-----")),
    ("token_github", re.compile(r"\bgh[pousr]_[A-Za-z0-9]{20,}\b")),
    ("token_generico", re.compile(r"(?i)\b(?:api[_-]?key|access[_-]?token|password|passwd|secret)\s*[:=]\s*\S{8,}")),
    ("aws_key", re.compile(r"\bAKIA[0-9A-Z]{16}\b")),
]
TEXT_SUFFIXES = {".md", ".txt", ".json", ".jsonl", ".yaml", ".yml", ".toml", ".csv"}
SKIP_DIRS = {".git", "__pycache__", "node_modules", ".venv"}

def iter_files(root: Path):
    for p in sorted(root.rglob("*")):
        if any(part in SKIP_DIRS for part in p.parts):
            continue
        if p.is_file() and not p.is_symlink():
            yield p

def scan_secrets(path: Path):
    if path.suffix.lower() not in TEXT_SUFFIXES or path.stat().st_size > 2_000_000:
        return []
    text = path.read_text(encoding="utf-8", errors="ignore")
    return [name for name, rx in SECRET_PATTERNS if rx.search(text)]

def build_manifest(root: Path):
    files, warnings = [], []
    for p in iter_files(root):
        rel = p.relative_to(root).as_posix()
        digest = hashlib.sha256(p.read_bytes()).hexdigest()
        hits = scan_secrets(p)
        if hits:
            warnings.append({"ruta": rel, "patrones": hits})
        files.append({"ruta": rel, "bytes": p.stat().st_size, "sha256": digest})
    return {"version": 1, "archivos": files, "alertas_secretos": warnings}

def verify(root: Path, manifest: dict):
    problems = []
    for entry in manifest["archivos"]:
        p = root / entry["ruta"]
        if not p.is_file():
            problems.append(f"falta {entry['ruta']}")
        elif hashlib.sha256(p.read_bytes()).hexdigest() != entry["sha256"]:
            problems.append(f"hash distinto {entry['ruta']}")
    return problems

def restore_plan(manifest: dict):
    steps = [
        "1. Respaldar el Muse nuevo tal como está, antes de tocar nada.",
        "2. Revisar el manifiesto y resolver toda alerta de secretos: los secretos no se restauran, se vuelven a conectar por la vía segura.",
        "3. Copiar primero identidad y reglas (quién es la persona, cómo quiere que le hablen).",
        "4. Copiar memoria y decisiones; verificar hash por hash contra el manifiesto.",
        "5. Probar con 3 preguntas de control cuya respuesta solo conste en la memoria restaurada.",
        "6. Solo con las 3 respuestas correctas, declarar el Muse recuperado; si falla una, revertir al respaldo del paso 1.",
    ]
    return {"archivos_a_restaurar": len(manifest["archivos"]),
            "alertas_secretos": manifest["alertas_secretos"], "pasos": steps}

def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__)
    sub = ap.add_subparsers(dest="cmd", required=True)
    for name in ("manifiesto", "verificar", "plan"):
        s = sub.add_parser(name); s.add_argument("carpeta")
        if name != "manifiesto": s.add_argument("manifiesto")
    args = ap.parse_args(argv)
    root = Path(args.carpeta).expanduser()
    if not root.is_dir():
        print(f"no es carpeta: {root}", file=sys.stderr); return 2
    if args.cmd == "manifiesto":
        m = build_manifest(root); print(json.dumps(m, ensure_ascii=False, indent=2))
        return 1 if m["alertas_secretos"] else 0
    m = json.loads(Path(args.manifiesto).read_text(encoding="utf-8"))
    if args.cmd == "verificar":
        problems = verify(root, m)
        print(json.dumps({"ok": not problems, "problemas": problems}, ensure_ascii=False))
        return 0 if not problems else 1
    print(json.dumps(restore_plan(m), ensure_ascii=False, indent=2)); return 0

if __name__ == "__main__":
    raise SystemExit(main())
