package main

import (
	"archive/tar"
	"compress/gzip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHashCompatiblePython(t *testing.T) {
	m := map[string]any{"id": "M-1", "estado": "en_progreso", "tamano": "S", "descripcion": "Cerrar prueba ñ", "checkpoint": "ok"}
	if got := missionHash(m); got != "4a35f655f756" {
		t.Fatalf("hash=%s", got)
	}
}
func TestHojaDeltaSinRepetir(t *testing.T) {
	base := t.TempDir()
	cola := filepath.Join(base, "cola.json")
	os.WriteFile(cola, []byte(`{"misiones":[{"id":"M-1","estado":"en_progreso","tamano":"S","descripcion":"Cerrar prueba","checkpoint":"ok"}]}`), 0o644)
	t1, err := hoja(cola, base)
	if err != nil || !strings.Contains(t1, "Cambios desde la hoja anterior: 1") {
		t.Fatalf("%v %s", err, t1)
	}
	t2, _ := hoja(cola, base)
	if !strings.Contains(t2, "Cambios desde la hoja anterior: 0") || !strings.Contains(t2, "sin bloqueos nuevos") {
		t.Fatal(t2)
	}
}
func TestCompactacionUmbralYRelevo(t *testing.T) {
	base := t.TempDir()
	compactacion("whatsapp", "registrar", base, 3)
	compactacion("whatsapp", "registrar", base, 3)
	out, _ := compactacion("whatsapp", "estado", base, 3)
	if out.Estado != "preparar relevo" {
		t.Fatal(out)
	}
	compactacion("whatsapp", "registrar", base, 3)
	out, _ = compactacion("whatsapp", "estado", base, 3)
	if out.Estado != "rotar ahora con relevo" {
		t.Fatal(out)
	}
	txt, _ := relevo("whatsapp", "o", "e", "d", "ev", "s", base)
	for _, campo := range []string{"Objetivo", "Estado", "Decisiones", "Evidencia", "Siguiente paso"} {
		if !strings.Contains(txt, campo) {
			t.Fatal(txt)
		}
	}
}
func TestSimulacroSeguroYPeriodico(t *testing.T) {
	base := t.TempDir()
	tarPath := filepath.Join(base, "respaldo.tar.gz")
	f, _ := os.Create(tarPath)
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	for _, name := range []string{"MEMORY.md", "AGENTS.md"} {
		body := []byte("x")
		tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body))})
		tw.Write(body)
	}
	tw.Close()
	gz.Close()
	f.Close()
	r, err := simulacro(tarPath, base, 7, true)
	if err != nil || !r.OK || r.ArchivosExtraidos != 2 {
		t.Fatalf("%v %+v", err, r)
	}
	r2, _ := simulacro(tarPath, base, 7, false)
	if r2.Omitido == "" {
		t.Fatal(r2)
	}
	// Ruta insegura rechazada.
	bad := filepath.Join(base, "bad.tar.gz")
	f, _ = os.Create(bad)
	gz = gzip.NewWriter(f)
	tw = tar.NewWriter(gz)
	tw.WriteHeader(&tar.Header{Name: "../evil", Mode: 0o644, Size: 1})
	tw.Write([]byte("x"))
	tw.Close()
	gz.Close()
	f.Close()
	if _, err := simulacro(bad, t.TempDir(), 7, true); err == nil {
		t.Fatal("debió rechazar ruta insegura")
	}
}
func TestCarenciasVersionYRechazo(t *testing.T) {
	base := t.TempDir()
	d, _ := carencias(base)
	if d.VersionCapacidad != "1.0.0" {
		t.Fatal(d)
	}
	found := false
	for _, e := range d.Entradas {
		if e.Estado == "rechazada" && e.Motivo != "" {
			found = true
		}
	}
	if !found {
		t.Fatal(d)
	}
	d, _ = carenciaAccion("adoptar", "Nueva capacidad", "autorizada", base)
	if d.VersionCapacidad != "1.1.0" {
		t.Fatal(d)
	}
}
