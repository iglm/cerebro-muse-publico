// Operación diaria Muse: hoja delta, compactaciones, restauración, carencias.
// Solo biblioteca estándar de Go, sin red, sin secretos.
package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

var tz = time.FixedZone("America/Bogota", -5*60*60)

func now() time.Time  { return time.Now().In(tz) }
func homeDir() string { h, _ := os.UserHomeDir(); return h }
func baseDir() string {
	if v := os.Getenv("OPERACION_DIARIA_DIR"); v != "" {
		return v
	}
	return filepath.Join(homeDir(), "workspace/operacion-diaria-muse")
}
func colaPath() string {
	return filepath.Join(homeDir(), "workspace/cola-misiones-viva-2026-12-12/cola.json")
}

func decodeJSON(data []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	return d.Decode(v)
}
func loadJSON(path string, v any) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	return decodeJSON(data, v) == nil
}
func marshalIndent(v any) ([]byte, error) {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.SetIndent("", "  ")
	if err := e.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(b.Bytes(), "\n"), nil
}
func saveJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := marshalIndent(v)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
func printJSON(v any) {
	data, _ := marshalIndent(v)
	fmt.Println(string(data))
}
func shaFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
func short(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}
func str(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}

// canonicalJSON replica json.dumps(..., sort_keys=True, ensure_ascii=False)
// de Python, para que hoja-estado.json conserve los mismos hashes.
func canonicalJSON(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case bool:
		if x {
			return "true"
		}
		return "false"
	case json.Number:
		return x.String()
	case float64:
		return strconv.FormatFloat(x, 'g', -1, 64)
	case string:
		return quoteJSON(x)
	case []any:
		parts := make([]string, len(x))
		for i, e := range x {
			parts[i] = canonicalJSON(e)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			parts = append(parts, quoteJSON(k)+": "+canonicalJSON(x[k]))
		}
		return "{" + strings.Join(parts, ", ") + "}"
	default:
		data, _ := json.Marshal(x)
		return string(data)
	}
}
func quoteJSON(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		default:
			if r < 0x20 {
				fmt.Fprintf(&b, `\u%04x`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}
func missionHash(m map[string]any) string {
	h := sha256.Sum256([]byte(canonicalJSON(m)))
	return hex.EncodeToString(h[:])[:12]
}

func hoja(colaP, base string) (string, error) {
	var cola struct {
		Misiones []map[string]any `json:"misiones"`
	}
	loadJSON(colaP, &cola)
	counts := map[string]int{}
	snap := map[string]string{}
	byID := map[string]map[string]any{}
	for _, m := range cola.Misiones {
		counts[str(m["estado"])]++
		if id := str(m["id"]); id != "" {
			snap[id] = missionHash(m)
			byID[id] = m
		}
	}
	prev := map[string]string{}
	loadJSON(filepath.Join(base, "hoja-estado.json"), &prev)
	var cambios []string
	for _, m := range cola.Misiones {
		id := str(m["id"])
		if id != "" && prev[id] != snap[id] {
			cambios = append(cambios, id)
		}
	}
	borradas := 0
	for id := range prev {
		if _, ok := snap[id]; !ok {
			borradas++
		}
	}
	orden := map[string]int{"S": 0, "M": 1, "L": 2}
	var activas, pendientes []map[string]any
	for _, m := range cola.Misiones {
		switch str(m["estado"]) {
		case "en_progreso":
			activas = append(activas, m)
		case "pendiente":
			pendientes = append(pendientes, m)
		}
	}
	sort.SliceStable(pendientes, func(i, j int) bool {
		oi, okI := orden[str(pendientes[i]["tamano"])]
		if !okI {
			oi = 1
		}
		oj, okJ := orden[str(pendientes[j]["tamano"])]
		if !okJ {
			oj = 1
		}
		if oi != oj {
			return oi < oj
		}
		return str(pendientes[i]["created_at"]) < str(pendientes[j]["created_at"])
	})
	var decisiones []map[string]any
	for _, id := range cambios {
		if e := str(byID[id]["estado"]); e == "bloqueada" || e == "pausada" {
			decisiones = append(decisiones, byID[id])
			if len(decisiones) == 3 {
				break
			}
		}
	}
	estados := []string{"en_progreso", "pendiente", "pausada", "bloqueada", "completada"}
	partes := make([]string, len(estados))
	for i, e := range estados {
		partes[i] = fmt.Sprintf("%s %d", e, counts[e])
	}
	lines := []string{
		"# Hoja diaria única — " + now().Format("2006-01-02 15:04") + " America/Bogota", "",
		"Estado: " + strings.Join(partes, ", ") + ".",
	}
	cambio := fmt.Sprintf("Cambios desde la hoja anterior: %d misión(es) nueva(s) o modificada(s)", len(cambios))
	if borradas > 0 {
		cambio += fmt.Sprintf(", %d retirada(s) de la cola viva", borradas)
	}
	lines = append(lines, cambio+".")
	if len(activas) > 0 {
		var p []string
		for i, m := range activas {
			if i == 3 {
				break
			}
			p = append(p, str(m["id"])+" "+short(str(m["descripcion"]), 110))
		}
		lines = append(lines, "En curso: "+strings.Join(p, "; ")+".")
	} else {
		lines = append(lines, "En curso: ninguna misión en progreso en la cola viva.")
	}
	if len(decisiones) > 0 {
		lines = append(lines, "Decisiones nuevas o bloqueos cambiados:")
		for _, m := range decisiones {
			txt := str(m["checkpoint"])
			if txt == "" {
				txt = str(m["descripcion"])
			}
			lines = append(lines, "- "+str(m["id"])+": "+short(txt, 220))
		}
	} else {
		lines = append(lines, "Decisiones: sin bloqueos nuevos desde la hoja anterior; no se repite la lista conocida.")
	}
	switch {
	case len(activas) > 0:
		lines = append(lines, "Siguiente paso: cerrar o desbloquear "+str(activas[0]["id"])+" con evidencia verificada en destino.")
	case len(pendientes) > 0:
		m := pendientes[0]
		tam := str(m["tamano"])
		if tam == "" {
			tam = "M"
		}
		lines = append(lines, fmt.Sprintf("Siguiente paso: tomar %s (%s) %s.", str(m["id"]), tam, short(str(m["descripcion"]), 160)))
	default:
		lines = append(lines, "Siguiente paso: esperar la próxima orden de el usuario; las pausadas no se retoman sin su palabra y las bloqueadas no se repiten sin cambio.")
	}
	lines = append(lines, "", "Regla: esta hoja muestra delta, no listas completas. Sin cambio real, silencio en el chat.")
	text := strings.Join(lines, "\n")
	if err := os.MkdirAll(base, 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(base, "HOJA-DIARIA.md"), []byte(text+"\n"), 0o644); err != nil {
		return "", err
	}
	if err := saveJSON(filepath.Join(base, "hoja-estado.json"), snap); err != nil {
		return "", err
	}
	return text, nil
}

type compactRec struct {
	Conteo  int      `json:"conteo"`
	Eventos []string `json:"eventos"`
	Umbral  int      `json:"umbral"`
}
type compactOut struct {
	Chat           string   `json:"chat"`
	Compactaciones int      `json:"compactaciones"`
	Umbral         int      `json:"umbral"`
	Estado         string   `json:"estado"`
	Eventos        []string `json:"eventos"`
}

func compactacion(chat, accion, base string, umbral int) (compactOut, error) {
	p := filepath.Join(base, "compactaciones.json")
	data := map[string]compactRec{}
	loadJSON(p, &data)
	rec, ok := data[chat]
	if !ok {
		rec = compactRec{Eventos: []string{}, Umbral: umbral}
	}
	if rec.Eventos == nil {
		rec.Eventos = []string{}
	}
	if accion == "registrar" {
		rec.Conteo++
		rec.Eventos = append(rec.Eventos, now().Format(time.RFC3339Nano))
		rec.Umbral = umbral
		data[chat] = rec
		if err := saveJSON(p, data); err != nil {
			return compactOut{}, err
		}
	}
	u := rec.Umbral
	if u == 0 {
		u = umbral
	}
	estado := "seguir en este chat"
	if rec.Conteo >= u {
		estado = "rotar ahora con relevo"
	} else if rec.Conteo == u-1 {
		estado = "preparar relevo"
	}
	return compactOut{chat, rec.Conteo, u, estado, rec.Eventos}, nil
}

func relevo(chat, objetivo, estado, decisiones, evidencia, siguiente, base string) (string, error) {
	c, err := compactacion(chat, "estado", base, 3)
	if err != nil {
		return "", err
	}
	txt := fmt.Sprintf("# Relevo de chat — %s\n\nCompactaciones registradas: %d/%d (%s).\n\n1. Objetivo: %s\n2. Estado: %s\n3. Decisiones: %s\n4. Evidencia: %s\n5. Siguiente paso: %s\n",
		chat, c.Compactaciones, c.Umbral, c.Estado, objetivo, estado, decisiones, evidencia, siguiente)
	if err := os.MkdirAll(base, 0o755); err != nil {
		return "", err
	}
	err = os.WriteFile(filepath.Join(base, "RELEVO-"+chat+".md"), []byte(txt), 0o644)
	return txt, err
}

func ultimoRespaldo() string {
	var best string
	var bestTime time.Time
	root := filepath.Join(homeDir(), "memory/backup")
	filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(path, ".tar.gz") {
			if info, e := d.Info(); e == nil && (best == "" || info.ModTime().After(bestTime)) {
				best, bestTime = path, info.ModTime()
			}
		}
		return nil
	})
	return best
}

type simulacroOut struct {
	Fecha             string   `json:"fecha"`
	Respaldo          string   `json:"respaldo"`
	SHA256            string   `json:"sha256"`
	Bytes             int64    `json:"bytes"`
	ArchivosExtraidos int      `json:"archivos_extraidos"`
	ArchivosClave     []string `json:"archivos_clave"`
	OK                bool     `json:"ok"`
	TemporalBorrado   bool     `json:"temporal_borrado"`
	PeriodicidadDias  int      `json:"periodicidad_dias"`
	Omitido           string   `json:"omitido,omitempty"`
}

func simulacro(respaldo, base string, dias int, forzar bool) (simulacroOut, error) {
	reporte := filepath.Join(base, "simulacro-restauracion.json")
	var prev simulacroOut
	if loadJSON(reporte, &prev) && !forzar && prev.Fecha != "" {
		if f, err := time.Parse(time.RFC3339Nano, prev.Fecha); err == nil {
			d := int(now().Sub(f).Hours() / 24)
			if d < dias {
				prev.Omitido = fmt.Sprintf("simulacro vigente de hace %d día(s); próximo a los %d", d, dias)
				return prev, nil
			}
		}
	}
	if respaldo == "" {
		respaldo = ultimoRespaldo()
	}
	info, err := os.Stat(respaldo)
	if respaldo == "" || err != nil {
		return simulacroOut{}, fmt.Errorf("sin respaldo .tar.gz para simulacro")
	}
	td, err := os.MkdirTemp("", "simulacro-muse-")
	if err != nil {
		return simulacroOut{}, err
	}
	defer os.RemoveAll(td)
	root, _ := filepath.EvalSymlinks(td)
	f, err := os.Open(respaldo)
	if err != nil {
		return simulacroOut{}, err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return simulacroOut{}, err
	}
	tr := tar.NewReader(gz)
	var nombres []string
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return simulacroOut{}, err
		}
		dest := filepath.Join(root, hdr.Name)
		rel, err := filepath.Rel(root, dest)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return simulacroOut{}, fmt.Errorf("ruta insegura en respaldo: %s", hdr.Name)
		}
		if hdr.Typeflag != tar.TypeReg && hdr.Typeflag != tar.TypeRegA {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return simulacroOut{}, err
		}
		out, err := os.Create(dest)
		if err != nil {
			return simulacroOut{}, err
		}
		if _, err := io.Copy(out, tr); err != nil {
			out.Close()
			return simulacroOut{}, err
		}
		out.Close()
		nombres = append(nombres, filepath.ToSlash(rel))
	}
	claves := []string{}
	for _, n := range nombres {
		switch filepath.Base(n) {
		case "MEMORY.md", "AGENTS.md", "SOUL.md", "cola.json":
			claves = append(claves, n)
		}
	}
	sha, err := shaFile(respaldo)
	if err != nil {
		return simulacroOut{}, err
	}
	res := simulacroOut{
		Fecha: now().Format(time.RFC3339Nano), Respaldo: respaldo, SHA256: sha,
		Bytes: info.Size(), ArchivosExtraidos: len(nombres), ArchivosClave: claves,
		OK: len(nombres) > 0 && len(claves) >= 2, TemporalBorrado: true, PeriodicidadDias: dias,
	}
	if err := saveJSON(reporte, res); err != nil {
		return simulacroOut{}, err
	}
	return res, nil
}

type carencia struct {
	ID     string `json:"id"`
	Titulo string `json:"titulo"`
	Estado string `json:"estado"`
	Motivo string `json:"motivo"`
}
type carenciasData struct {
	VersionCapacidad string     `json:"version_capacidad"`
	Entradas         []carencia `json:"entradas"`
}

func carencias(base string) (carenciasData, error) {
	p := filepath.Join(base, "carencias.json")
	var data carenciasData
	if loadJSON(p, &data) && data.VersionCapacidad != "" {
		return data, nil
	}
	data = carenciasData{"1.0.0", []carencia{
		{"C-001", "Hoja diaria única por delta", "adoptada", "Adoptada; evita repetir listas conocidas"},
		{"C-002", "Contador de compactaciones con relevo de cinco campos", "adoptada", "Adoptada; rotación visible antes de perder contexto"},
		{"C-003", "Simulacro periódico de restauración", "adoptada", "Adoptada; respaldar sin probar restauración no prueba nada"},
		{"C-004", "Lista única de carencias con versión de capacidad", "adoptada", "Adoptada; rechazos con motivo no se reproponen"},
		{"C-005", "Rotación de cuotas o cuentas gratuitas", "rechazada", "Evadir límites o cosechar cuentas choca con frenos de casa"},
		{"C-006", "IP residencial y navegador persistente alineado", "rechazada", "Puede parecer evasión de controles; no rotar cuentas ni claves"},
		{"C-007", "Correo temporal para cuentas o códigos de terceros", "rechazada", "Solo tendría sentido probando aplicaciones propias"},
		{"C-008", "Voz externa gratuita para videos", "rechazada", "Videos nuevos usan voz nativa de Muse salvo orden por pieza"},
	}}
	return data, saveJSON(p, data)
}

func carenciaAccion(accion, titulo, motivo, base string) (carenciasData, error) {
	data, err := carencias(base)
	if err != nil {
		return data, err
	}
	if accion == "listar" {
		return data, nil
	}
	estados := map[string]string{"agregar": "pendiente", "rechazar": "rechazada", "adoptar": "adoptada"}
	estado, ok := estados[accion]
	if !ok {
		return data, fmt.Errorf("acción desconocida: %s", accion)
	}
	data.Entradas = append(data.Entradas, carencia{fmt.Sprintf("C-%03d", len(data.Entradas)+1), titulo, estado, motivo})
	if accion == "adoptar" {
		parts := strings.Split(data.VersionCapacidad, ".")
		if len(parts) == 3 {
			minor, _ := strconv.Atoi(parts[1])
			data.VersionCapacidad = fmt.Sprintf("%s.%d.0", parts[0], minor+1)
		}
	}
	return data, saveJSON(filepath.Join(base, "carencias.json"), data)
}

func usage() {
	fmt.Fprintln(os.Stderr, "uso: operacion hoja | compactacion <chat> [--registrar] [--umbral N] | relevo <chat> <objetivo> <estado> <decisiones> <evidencia> <siguiente> | simulacro [--respaldo ruta] [--dias N] [--forzar] | carencias listar|agregar|adoptar|rechazar [titulo] [motivo]")
}

func run(args []string) error {
	if len(args) == 0 {
		usage()
		return fmt.Errorf("falta comando")
	}
	base := baseDir()
	switch args[0] {
	case "hoja":
		txt, err := hoja(colaPath(), base)
		if err == nil {
			fmt.Println(txt)
		}
		return err
	case "compactacion":
		if len(args) < 2 {
			usage()
			return fmt.Errorf("falta chat")
		}
		accion, umbral := "estado", 3
		for i := 2; i < len(args); i++ {
			if args[i] == "--registrar" {
				accion = "registrar"
			} else if args[i] == "--umbral" && i+1 < len(args) {
				i++
				umbral, _ = strconv.Atoi(args[i])
			}
		}
		out, err := compactacion(args[1], accion, base, umbral)
		if err == nil {
			printJSON(out)
		}
		return err
	case "relevo":
		if len(args) != 7 {
			usage()
			return fmt.Errorf("relevo exige chat y cinco campos")
		}
		txt, err := relevo(args[1], args[2], args[3], args[4], args[5], args[6], base)
		if err == nil {
			fmt.Print(txt)
		}
		return err
	case "simulacro":
		respaldo, dias, forzar := "", 7, false
		for i := 1; i < len(args); i++ {
			switch args[i] {
			case "--forzar":
				forzar = true
			case "--respaldo":
				if i+1 < len(args) {
					i++
					respaldo = args[i]
				}
			case "--dias":
				if i+1 < len(args) {
					i++
					dias, _ = strconv.Atoi(args[i])
				}
			}
		}
		out, err := simulacro(respaldo, base, dias, forzar)
		if err == nil {
			printJSON(out)
		}
		return err
	case "carencias":
		if len(args) < 2 {
			usage()
			return fmt.Errorf("falta acción")
		}
		titulo, motivo := "", ""
		if len(args) > 2 {
			titulo = args[2]
		}
		if len(args) > 3 {
			motivo = args[3]
		}
		out, err := carenciaAccion(args[1], titulo, motivo, base)
		if err == nil {
			printJSON(out)
		}
		return err
	default:
		usage()
		return fmt.Errorf("comando desconocido: %s", args[0])
	}
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
