import importlib.util, json, pathlib, tarfile, tempfile, unittest
spec = importlib.util.spec_from_file_location("operacion", pathlib.Path(__file__).with_name("operacion.py"))
op = importlib.util.module_from_spec(spec); spec.loader.exec_module(op)

class TestOperacion(unittest.TestCase):
    def setUp(self):
        self.td = tempfile.TemporaryDirectory(); self.base = pathlib.Path(self.td.name)
    def tearDown(self): self.td.cleanup()
    def test_hoja_delta_sin_repetir(self):
        cola = self.base/"cola.json"
        cola.write_text(json.dumps({"misiones":[{"id":"M-1","estado":"en_progreso","tamano":"S","descripcion":"Cerrar prueba","checkpoint":"ok"}]}))
        _, t1 = op.hoja(cola, self.base); self.assertIn("Cambios desde la hoja anterior: 1", t1)
        _, t2 = op.hoja(cola, self.base); self.assertIn("Cambios desde la hoja anterior: 0", t2)
        self.assertIn("sin bloqueos nuevos", t2)
    def test_compactacion_umbral_y_relevo(self):
        for _ in range(2): op.compactacion("whatsapp", "registrar", self.base)
        self.assertEqual(op.compactacion("whatsapp", base=self.base)["estado"], "preparar relevo")
        op.compactacion("whatsapp", "registrar", self.base)
        self.assertEqual(op.compactacion("whatsapp", base=self.base)["estado"], "rotar ahora con relevo")
        _, txt = op.relevo("whatsapp", "o", "e", "d", "ev", "s", self.base)
        for campo in ("Objetivo","Estado","Decisiones","Evidencia","Siguiente paso"): self.assertIn(campo, txt)
    def test_simulacro_seguro_y_periodico(self):
        src = self.base/"src"; src.mkdir(); (src/"MEMORY.md").write_text("m"); (src/"AGENTS.md").write_text("a")
        tar = self.base/"respaldo.tar.gz"
        with tarfile.open(tar, "w:gz") as tf: tf.add(src/"MEMORY.md", "MEMORY.md"); tf.add(src/"AGENTS.md", "AGENTS.md")
        r = op.simulacro(tar, self.base, forzar=True); self.assertTrue(r["ok"]); self.assertEqual(r["archivos_extraidos"], 2)
        r2 = op.simulacro(tar, self.base); self.assertIn("omitido", r2)
    def test_carencias_version_y_rechazo(self):
        d = op.carencias(self.base); self.assertEqual(d["version_capacidad"], "1.0.0")
        self.assertTrue(any(e["estado"]=="rechazada" and e["motivo"] for e in d["entradas"]))
        d = op.carencia_accion("adoptar", "Nueva capacidad", "autorizada", self.base)
        self.assertEqual(d["version_capacidad"], "1.1.0")

if __name__ == "__main__": unittest.main()
