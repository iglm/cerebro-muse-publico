#!/usr/bin/env python3
"""Búsqueda de la casa, eficiente y sin tarjetas.

Ruta oficial: herramienta de búsqueda de Muse para lo general; este cliente
para consultas repetidas o multimotor contra el SearXNG propio del servidor
(optimizacion-searxng:8080 desde contenedores, o SEARXNG_URL en el entorno),
con caché en disco, deduplicación por URL y salida corta en JSON para gastar
pocos tokens. Nunca navegador vivo a Bing/Google para buscar, nunca frases
de conversación ni datos personales en la consulta.

Uso: buscar.py "consulta publica generica" [max_resultados]
Salida: JSON con titulo, url y resumen corto por resultado, sin duplicados.
Código de salida: 0 con resultados, 2 inconcluso sin resultados o sin
servicio, 1 error de uso. Inconcluso no es fallido.
"""
import hashlib, json, os, pathlib, sys, time, urllib.parse, urllib.request

BASE = pathlib.Path(__file__).parent
CACHE = BASE / "cache-busqueda.json"
TTL = 6 * 3600  # 6 horas: lo que no cambia no se vuelve a consultar


def cargar_cache():
    if CACHE.exists():
        try:
            return json.loads(CACHE.read_text())
        except Exception:
            return {}
    return {}


def guardar_cache(cache):
    CACHE.write_text(json.dumps(cache, ensure_ascii=False))


def buscar(consulta, maximo=8):
    clave = hashlib.sha256(consulta.strip().lower().encode()).hexdigest()
    cache = cargar_cache()
    fila = cache.get(clave)
    if fila and time.time() - fila["t"] < TTL:
        return fila["resultados"][:maximo], "cache"
    base = os.environ.get("SEARXNG_URL", "http://optimizacion-searxng:8080")
    url = base + "/search?" + urllib.parse.urlencode(
        {"q": consulta, "format": "json", "language": "es"})
    req = urllib.request.Request(url, headers={"User-Agent": "busqueda-casa/1.0"})
    with urllib.request.urlopen(req, timeout=20) as r:
        datos = json.loads(r.read().decode())
    vistos, resultados = set(), []
    for item in datos.get("results", []):
        enlace = item.get("url", "")
        if not enlace or enlace in vistos:
            continue
        vistos.add(enlace)
        resultados.append({
            "titulo": (item.get("title") or "")[:160],
            "url": enlace,
            "resumen": (item.get("content") or "")[:280],
        })
    cache[clave] = {"t": time.time(), "resultados": resultados}
    guardar_cache(cache)
    return resultados[:maximo], "searxng"


if __name__ == "__main__":
    if len(sys.argv) < 2:
        print("uso: buscar.py \"consulta publica generica\" [max]", file=sys.stderr)
        sys.exit(1)
    try:
        resultados, fuente = buscar(sys.argv[1], int(sys.argv[2]) if len(sys.argv) > 2 else 8)
    except Exception as e:
        print(json.dumps({"inconcluso": True, "motivo": str(e)[:200]}, ensure_ascii=False))
        sys.exit(2)
    if not resultados:
        print(json.dumps({"inconcluso": True, "motivo": "sin resultados"}, ensure_ascii=False))
        sys.exit(2)
    print(json.dumps({"fuente": fuente, "resultados": resultados}, ensure_ascii=False, indent=2))
