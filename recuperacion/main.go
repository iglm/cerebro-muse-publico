// Recuperación de un Muse con memorias propias — companion público.
//
// Código propio, MIT, solo biblioteca estándar. No instala nada, no envía
// nada a la red y nunca sobrescribe: genera manifiesto verificable de una
// carpeta de memorias, detecta patrones de secretos y produce un plan de
// restauración en seco (dry-run) para que la persona apruebe antes de tocar
// su Muse nuevo.
//
// Convertido de Python a Go (2026-12-19) con paridad de entradas, salidas
// y códigos de salida frente a la versión Python original.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	osuser "os/user"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

var secretPatterns = []struct {
	name string
	rx   *regexp.Regexp
}{
	{"clave_privada", regexp.MustCompile(`-----BEGIN (?:RSA |EC |OPENSSH )?PRIVATE KEY-----`)},
	{"token_github", regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{20,}\b`)},
	{"token_generico", regexp.MustCompile(`(?i)\b(?:api[_-]?key|access[_-]?token|password|passwd|secret)\s*[:=]\s*\S{8,}`)},
	{"aws_key", regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`)},
}

var textSuffixes = map[string]bool{
	".md": true, ".txt": true, ".json": true, ".jsonl": true,
	".yaml": true, ".yml": true, ".toml": true, ".csv": true,
}

var skipDirs = map[string]bool{
	".git": true, "__pycache__": true, "node_modules": true, ".venv": true,
}

// pyClean normaliza una ruta como pathlib.Path en POSIX: colapsa barras
// repetidas y componentes ".", conserva ".." y la raíz.
func pyClean(p string) string {
	if p == "" {
		return "."
	}
	abs := strings.HasPrefix(p, "/")
	var parts []string
	for _, part := range strings.Split(p, "/") {
		if part == "" || part == "." {
			continue
		}
		parts = append(parts, part)
	}
	if abs {
		return "/" + strings.Join(parts, "/")
	}
	if len(parts) == 0 {
		return "."
	}
	return strings.Join(parts, "/")
}

// expandUser equivale a Path.expanduser: "~" y "~usuario".
func expandUser(p string) string {
	if p != "~" && !strings.HasPrefix(p, "~/") && !strings.HasPrefix(p, "~") {
		return p
	}
	if p == "~" || strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			if p == "~" {
				return home
			}
			return home + p[1:]
		}
		return p
	}
	rest := p[1:]
	name, tail := rest, ""
	if i := strings.Index(rest, "/"); i >= 0 {
		name, tail = rest[:i], rest[i:]
	}
	if u, err := osuser.Lookup(name); err == nil && u.HomeDir != "" {
		return u.HomeDir + tail
	}
	return p
}

// pySuffix equivale a Path.suffix: último punto con algo antes y después.
func pySuffix(name string) string {
	i := strings.LastIndex(name, ".")
	if i > 0 && i < len(name)-1 {
		return name[i:]
	}
	return ""
}

// pyJoin equivale a Path(root) / ruta: una ruta absoluta reemplaza la base.
func pyJoin(root, ruta string) string {
	if strings.HasPrefix(ruta, "/") {
		return pyClean(ruta)
	}
	if root == "." {
		return pyClean(ruta)
	}
	return pyClean(root + "/" + ruta)
}

type fileEntry struct {
	full string // ruta tal como la produciría rglob (para ordenar y filtrar)
	rel  string // ruta relativa a la raíz, con barras POSIX
	size int64
}

// iterFiles recoge los archivos regulares bajo root sin seguir enlaces
// simbólicos, ordenados por componentes de ruta como sorted(Path.rglob).
func iterFiles(root string) []fileEntry {
	var out []fileEntry
	var walk func(dir, rel string)
	walk = func(dir, rel string) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return // rglob ignora carpetas ilegibles
		}
		for _, e := range entries {
			childRel := e.Name()
			if rel != "" {
				childRel = rel + "/" + e.Name()
			}
			full := childRel
			if root == "/" {
				full = "/" + childRel
			} else if root != "." {
				full = root + "/" + childRel
			}
			if e.IsDir() {
				walk(dir+"/"+e.Name(), childRel)
				continue
			}
			if !e.Type().IsRegular() {
				continue // enlaces simbólicos y especiales quedan fuera
			}
			skipped := false
			for _, part := range strings.Split(full, "/") {
				if skipDirs[part] {
					skipped = true
					break
				}
			}
			if skipped {
				continue
			}
			info, err := e.Info()
			if err != nil {
				continue
			}
			out = append(out, fileEntry{full: full, rel: childRel, size: info.Size()})
		}
	}
	walk(root, "")
	sort.Slice(out, func(i, j int) bool {
		return compareParts(out[i].full, out[j].full) < 0
	})
	return out
}

// compareParts ordena por tupla de componentes, como sorted() sobre Path.
func compareParts(a, b string) int {
	pa, pb := strings.Split(a, "/"), strings.Split(b, "/")
	for i := 0; i < len(pa) && i < len(pb); i++ {
		if pa[i] != pb[i] {
			if pa[i] < pb[i] {
				return -1
			}
			return 1
		}
	}
	switch {
	case len(pa) < len(pb):
		return -1
	case len(pa) > len(pb):
		return 1
	}
	return 0
}

func hashFile(path string) (string, error) {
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

// scanSecrets devuelve los nombres de patrones presentes, en orden fijo.
// Lee como UTF-8 ignorando bytes inválidos, como errors="ignore".
func scanSecrets(path string, size int64) ([]string, error) {
	name := filepath.Base(path)
	if !textSuffixes[strings.ToLower(pySuffix(name))] || size > 2_000_000 {
		return nil, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	text := dropInvalidUTF8(raw)
	var hits []string
	for _, p := range secretPatterns {
		if p.rx.MatchString(text) {
			hits = append(hits, p.name)
		}
	}
	return hits, nil
}

func dropInvalidUTF8(raw []byte) string {
	if utf8.Valid(raw) {
		return string(raw)
	}
	var b strings.Builder
	b.Grow(len(raw))
	for len(raw) > 0 {
		r, size := utf8.DecodeRune(raw)
		if r == utf8.RuneError && size == 1 {
			raw = raw[1:]
			continue
		}
		b.Write(raw[:size])
		raw = raw[size:]
	}
	return b.String()
}

func buildManifest(root string) (*jObj, error) {
	files := []jVal{}
	warnings := []jVal{}
	for _, fe := range iterFiles(root) {
		path := fe.full
		digest, err := hashFile(path)
		if err != nil {
			return nil, err
		}
		hits, err := scanSecrets(path, fe.size)
		if err != nil {
			return nil, err
		}
		if len(hits) > 0 {
			patrones := make([]jVal, len(hits))
			for i, h := range hits {
				patrones[i] = h
			}
			warnings = append(warnings, newJObj(
				"ruta", fe.rel,
				"patrones", patrones,
			))
		}
		files = append(files, newJObj(
			"ruta", fe.rel,
			"bytes", jNum(fmt.Sprintf("%d", fe.size)),
			"sha256", digest,
		))
	}
	return newJObj(
		"version", jNum("1"),
		"archivos", files,
		"alertas_secretos", warnings,
	), nil
}

func manifestFiles(manifest *jObj) ([]jVal, error) {
	v, ok := manifest.get("archivos")
	if !ok {
		return nil, fmt.Errorf("manifiesto sin clave 'archivos'")
	}
	arr, ok := v.([]jVal)
	if !ok {
		return nil, fmt.Errorf("'archivos' no es una lista")
	}
	return arr, nil
}

func verify(root string, manifest *jObj) ([]string, error) {
	archivos, err := manifestFiles(manifest)
	if err != nil {
		return nil, err
	}
	problems := []string{}
	for _, entry := range archivos {
		obj, ok := entry.(*jObj)
		if !ok {
			return nil, fmt.Errorf("entrada de manifiesto no es un objeto")
		}
		rutaV, _ := obj.get("ruta")
		ruta, _ := rutaV.(string)
		shaV, _ := obj.get("sha256")
		sha, _ := shaV.(string)
		p := pyJoin(root, ruta)
		info, err := os.Stat(p)
		if err != nil || !info.Mode().IsRegular() {
			problems = append(problems, "falta "+ruta)
			continue
		}
		digest, err := hashFile(p)
		if err != nil {
			return nil, err
		}
		if digest != sha {
			problems = append(problems, "hash distinto "+ruta)
		}
	}
	return problems, nil
}

func restorePlan(manifest *jObj) (*jObj, error) {
	archivos, err := manifestFiles(manifest)
	if err != nil {
		return nil, err
	}
	alertas, ok := manifest.get("alertas_secretos")
	if !ok {
		return nil, fmt.Errorf("manifiesto sin clave 'alertas_secretos'")
	}
	steps := []jVal{
		"1. Respaldar el Muse nuevo tal como está, antes de tocar nada.",
		"2. Revisar el manifiesto y resolver toda alerta de secretos: los secretos no se restauran, se vuelven a conectar por la vía segura.",
		"3. Copiar primero identidad y reglas (quién es la persona, cómo quiere que le hablen).",
		"4. Copiar memoria y decisiones; verificar hash por hash contra el manifiesto.",
		"5. Probar con 3 preguntas de control cuya respuesta solo conste en la memoria restaurada.",
		"6. Solo con las 3 respuestas correctas, declarar el Muse recuperado; si falla una, revertir al respaldo del paso 1.",
	}
	return newJObj(
		"archivos_a_restaurar", jNum(fmt.Sprintf("%d", len(archivos))),
		"alertas_secretos", alertas,
		"pasos", steps,
	), nil
}

const description = "Recuperación de un Muse con memorias propias — companion público. " +
	"Código propio, MIT, solo biblioteca estándar. No instala nada, no envía " +
	"nada a la red y nunca sobrescribe: genera manifiesto verificable de una " +
	"carpeta de memorias, detecta patrones de secretos y produce un plan de " +
	"restauración en seco (dry-run) para que la persona apruebe antes de tocar " +
	"su Muse nuevo."

// termWidth replica el ancho que usa argparse: COLUMNS o 80 por defecto.
func termWidth() int {
	if c := os.Getenv("COLUMNS"); c != "" {
		n := 0
		for _, r := range c {
			if r < '0' || r > '9' {
				n = 0
				break
			}
			n = n*10 + int(r-'0')
		}
		if n > 0 {
			return n
		}
	}
	return 80
}

// wrapText envuelve como textwrap.fill(width=ancho-2): corta tras guiones.
func wrapText(s string, width int) string {
	if width < 10 {
		width = 10
	}
	// Piezas que terminan en espacio o guion, como los chunks de textwrap.
	var chunks []string
	start := 0
	for i, r := range s {
		if r == ' ' || r == '-' {
			chunks = append(chunks, s[start:i+len(string(r))])
			start = i + len(string(r))
		}
	}
	if start < len(s) {
		chunks = append(chunks, s[start:])
	}
	var lines []string
	line := ""
	for _, chunk := range chunks {
		visible := utf8.RuneCountInString(strings.TrimRight(line+chunk, " "))
		if line != "" && visible > width {
			lines = append(lines, strings.TrimRight(line, " "))
			line = strings.TrimLeft(chunk, " ")
		} else {
			line += chunk
		}
	}
	if strings.TrimSpace(line) != "" {
		lines = append(lines, strings.TrimRight(line, " "))
	}
	return strings.Join(lines, "\n")
}

func isHelpToken(a string) bool {
	if a == "-h" || strings.HasPrefix(a, "-h") && !strings.HasPrefix(a, "--") {
		return true
	}
	// argparse acepta prefijos inequívocos de --help.
	return strings.HasPrefix(a, "--h") && strings.HasPrefix("--help", a)
}

func printMainHelp(stdout io.Writer, prog, usage string) {
	fmt.Fprintln(stdout, usage)
	fmt.Fprintln(stdout)
	fmt.Fprintln(stdout, wrapText(description, termWidth()-2))
	fmt.Fprintln(stdout)
	fmt.Fprintln(stdout, "positional arguments:")
	fmt.Fprintln(stdout, "  {manifiesto,verificar,plan}")
	fmt.Fprintln(stdout)
	fmt.Fprintln(stdout, "options:")
	fmt.Fprintln(stdout, "  -h, --help            show this help message and exit")
}

func run(argv []string, stdout, stderr io.Writer) int {
	prog := "recuperar-muse"
	if len(os.Args) > 0 {
		prog = filepath.Base(os.Args[0])
	}
	usage := fmt.Sprintf("usage: %s [-h] {manifiesto,verificar,plan} ...", prog)

	// Nivel principal: opciones desconocidas antes del subcomando quedan
	// como extras, igual que en argparse.
	var extras []string
	cmd := ""
	rest := []string{}
	for i, a := range argv {
		if isHelpToken(a) {
			printMainHelp(stdout, prog, usage)
			return 0
		}
		if strings.HasPrefix(a, "-") && a != "-" && a != "--" {
			extras = append(extras, a)
			continue
		}
		cmd = a
		rest = argv[i+1:]
		break
	}
	if cmd == "" {
		fmt.Fprintln(stderr, usage)
		fmt.Fprintf(stderr, "%s: error: the following arguments are required: cmd\n", prog)
		return 2
	}
	if cmd != "manifiesto" && cmd != "verificar" && cmd != "plan" {
		fmt.Fprintln(stderr, usage)
		fmt.Fprintf(stderr, "%s: error: argument cmd: invalid choice: '%s' (choose from 'manifiesto', 'verificar', 'plan')\n", prog, cmd)
		return 2
	}

	names := []string{"carpeta"}
	if cmd != "manifiesto" {
		names = append(names, "manifiesto")
	}
	subUsage := fmt.Sprintf("usage: %s %s [-h] %s", prog, cmd, strings.Join(names, " "))

	var positional []string
	seenDashDash := false
	for _, a := range rest {
		switch {
		case seenDashDash:
			if len(positional) < len(names) {
				positional = append(positional, a)
			} else {
				extras = append(extras, a)
			}
		case a == "--":
			seenDashDash = true
		case isHelpToken(a):
			fmt.Fprintln(stdout, subUsage)
			fmt.Fprintln(stdout)
			fmt.Fprintln(stdout, "positional arguments:")
			for _, n := range names {
				fmt.Fprintln(stdout, "  "+n)
			}
			fmt.Fprintln(stdout)
			fmt.Fprintln(stdout, "options:")
			fmt.Fprintln(stdout, "  -h, --help  show this help message and exit")
			return 0
		case strings.HasPrefix(a, "-") && a != "-":
			extras = append(extras, a)
		default:
			if len(positional) < len(names) {
				positional = append(positional, a)
			} else {
				extras = append(extras, a)
			}
		}
	}
	if len(positional) < len(names) {
		fmt.Fprintln(stderr, subUsage)
		fmt.Fprintf(stderr, "%s %s: error: the following arguments are required: %s\n",
			prog, cmd, strings.Join(names[len(positional):], ", "))
		return 2
	}
	if len(extras) > 0 {
		fmt.Fprintln(stderr, usage)
		fmt.Fprintf(stderr, "%s: error: unrecognized arguments: %s\n", prog, strings.Join(extras, " "))
		return 2
	}

	root := pyClean(expandUser(positional[0]))
	if info, err := os.Stat(root); err != nil || !info.IsDir() {
		fmt.Fprintf(stderr, "no es carpeta: %s\n", root)
		return 2
	}

	if cmd == "manifiesto" {
		m, err := buildManifest(root)
		if err != nil {
			fmt.Fprintln(stderr, "error:", err)
			return 1
		}
		fmt.Fprintln(stdout, dumpJSON(m, true))
		alertas, _ := m.get("alertas_secretos")
		if arr, ok := alertas.([]jVal); ok && len(arr) > 0 {
			return 1
		}
		return 0
	}

	raw, err := os.ReadFile(positional[1])
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	parsed, err := parseJSON(raw)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	manifest, ok := parsed.(*jObj)
	if !ok {
		fmt.Fprintln(stderr, "error: el manifiesto no es un objeto JSON")
		return 1
	}

	if cmd == "verificar" {
		problems, err := verify(root, manifest)
		if err != nil {
			fmt.Fprintln(stderr, "error:", err)
			return 1
		}
		problemas := make([]jVal, len(problems))
		for i, p := range problems {
			problemas[i] = p
		}
		fmt.Fprintln(stdout, dumpJSON(newJObj(
			"ok", len(problems) == 0,
			"problemas", problemas,
		), false))
		if len(problems) == 0 {
			return 0
		}
		return 1
	}

	plan, err := restorePlan(manifest)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	fmt.Fprintln(stdout, dumpJSON(plan, true))
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
