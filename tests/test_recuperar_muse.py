import json, subprocess, sys
from pathlib import Path
TOOL = Path(__file__).resolve().parents[1] / "recuperacion" / "recuperar_muse.py"
sys.path.insert(0, str(TOOL.parent))
import recuperar_muse as rm

def test_manifiesto_y_verificacion(tmp_path):
    (tmp_path / "MEMORY.md").write_text("# Memoria\nPrefiere café sin azúcar.\n")
    m = rm.build_manifest(tmp_path)
    assert m["alertas_secretos"] == [] and len(m["archivos"]) == 1
    assert rm.verify(tmp_path, m) == []
    (tmp_path / "MEMORY.md").write_text("cambiado")
    assert rm.verify(tmp_path, m) != []

def test_alerta_secreto_no_entra_al_plan(tmp_path):
    (tmp_path / "nota.md").write_text("api_key = abcdefgh12345678\n")
    m = rm.build_manifest(tmp_path)
    assert m["alertas_secretos"] and m["alertas_secretos"][0]["ruta"] == "nota.md"
    plan = rm.restore_plan(m)
    assert plan["alertas_secretos"] and len(plan["pasos"]) == 6

def test_cli_plan(tmp_path):
    (tmp_path / "a.md").write_text("hola")
    man = tmp_path / "manifiesto.json"
    man.write_text(json.dumps(rm.build_manifest(tmp_path)))
    r = subprocess.run([sys.executable, str(TOOL), "plan", str(tmp_path), str(man)],
                       capture_output=True, text=True)
    assert r.returncode == 0 and "archivos_a_restaurar" in r.stdout
