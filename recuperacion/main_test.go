package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Pruebas convertidas de tests/test_recuperar_muse.py, con los mismos
// tres casos y casos extra de paridad (orden, carpetas omitidas, enlaces).

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestManifiestoYVerificacion(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "MEMORY.md"), "# Memoria\nPrefiere café sin azúcar.\n")
	m, err := buildManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	alertas, _ := m.get("alertas_secretos")
	if arr := alertas.([]jVal); len(arr) != 0 {
		t.Fatalf("alertas inesperadas: %v", arr)
	}
	archivos, _ := m.get("archivos")
	if arr := archivos.([]jVal); len(arr) != 1 {
		t.Fatalf("archivos = %d, quiero 1", len(arr))
	}
	problems, err := verify(dir, m)
	if err != nil || len(problems) != 0 {
		t.Fatalf("verify = %v, %v", problems, err)
	}
	writeFile(t, filepath.Join(dir, "MEMORY.md"), "cambiado")
	problems, err = verify(dir, m)
	if err != nil || len(problems) == 0 {
		t.Fatalf("verify tras cambio = %v, %v", problems, err)
	}
}

func TestAlertaSecretoNoEntraAlPlan(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "nota.md"), "api"+"_key = abcdefgh12345678\n")
	m, err := buildManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	alertas, _ := m.get("alertas_secretos")
	arr := alertas.([]jVal)
	if len(arr) != 1 {
		t.Fatalf("alertas = %v", arr)
	}
	ruta, _ := arr[0].(*jObj).get("ruta")
	if ruta != "nota.md" {
		t.Fatalf("ruta alerta = %v", ruta)
	}
	plan, err := restorePlan(m)
	if err != nil {
		t.Fatal(err)
	}
	pasos, _ := plan.get("pasos")
	if len(pasos.([]jVal)) != 6 {
		t.Fatalf("pasos = %v", pasos)
	}
	planAlertas, _ := plan.get("alertas_secretos")
	if len(planAlertas.([]jVal)) != 1 {
		t.Fatalf("alertas del plan = %v", planAlertas)
	}
}

func TestCLIPlan(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.md"), "hola")
	m, err := buildManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	man := filepath.Join(dir, "manifiesto.json")
	writeFile(t, man, dumpJSON(m, false))
	var out, errOut bytes.Buffer
	code := run([]string{"plan", dir, man}, &out, &errOut)
	if code != 0 || !strings.Contains(out.String(), "archivos_a_restaurar") {
		t.Fatalf("plan: código %d, salida %q, error %q", code, out.String(), errOut.String())
	}
}

func TestOrdenYOmisiones(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a-b.md"), "1")
	writeFile(t, filepath.Join(dir, "a", "b.md"), "2")
	writeFile(t, filepath.Join(dir, ".git", "config"), "3")
	writeFile(t, filepath.Join(dir, "node_modules", "x.md"), "4")
	writeFile(t, filepath.Join(dir, ".oculto.md"), "5")
	if err := os.Symlink(filepath.Join(dir, "a-b.md"), filepath.Join(dir, "enlace.md")); err != nil {
		t.Fatal(err)
	}
	m, err := buildManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	archivos, _ := m.get("archivos")
	var rutas []string
	for _, a := range archivos.([]jVal) {
		ruta, _ := a.(*jObj).get("ruta")
		rutas = append(rutas, ruta.(string))
	}
	// Orden por componentes de ruta, como sorted(Path.rglob("*")).
	want := []string{".oculto.md", "a/b.md", "a-b.md"}
	if strings.Join(rutas, ",") != strings.Join(want, ",") {
		t.Fatalf("rutas = %v, quiero %v", rutas, want)
	}
}

func TestCLICodigosDeSalida(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "nota.md"), "pass"+"word = abcdefgh12345678\n")
	var out, errOut bytes.Buffer
	if code := run([]string{"manifiesto", dir}, &out, &errOut); code != 1 {
		t.Fatalf("manifiesto con secreto: código %d, quiero 1", code)
	}
	out.Reset()
	errOut.Reset()
	if code := run([]string{"manifiesto", filepath.Join(dir, "no-existe")}, &out, &errOut); code != 2 {
		t.Fatalf("carpeta inexistente: código %d, quiero 2", code)
	}
	if !strings.HasPrefix(errOut.String(), "no es carpeta: ") {
		t.Fatalf("error inesperado: %q", errOut.String())
	}
	out.Reset()
	errOut.Reset()
	if code := run(nil, &out, &errOut); code != 2 {
		t.Fatalf("sin argumentos: código %d, quiero 2", code)
	}
}

func TestFormatoJSONPython(t *testing.T) {
	v := newJObj("ok", true, "problemas", []jVal{})
	if got := dumpJSON(v, false); got != `{"ok": true, "problemas": []}` {
		t.Fatalf("compacto = %s", got)
	}
	parsed, err := parseJSON([]byte("{\"ruta\": \"a.md\", \"patrones\": [\"x\"]}"))
	if err != nil {
		t.Fatal(err)
	}
	want := "{\n  \"ruta\": \"a.md\",\n  \"patrones\": [\n    \"x\"\n  ]\n}"
	if got := dumpJSON(parsed, true); got != want {
		t.Fatalf("indentado = %s", got)
	}
}
