package main

// JSON ordenado con el formato de salida de json.dumps de Python
// (ensure_ascii=False; indent=2 o separadores ", " y ": "), para que la
// conversión a Go produzca exactamente las mismas salidas que la versión
// Python original, incluido el orden de claves leído del manifiesto.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// jVal es un valor JSON: nil, bool, jNum, string, []jVal o *jObj.
type jVal interface{}

// jNum conserva el literal numérico tal como venía en el manifiesto.
type jNum string

type jObj struct {
	keys []string
	vals map[string]jVal
}

func newJObj(pairs ...interface{}) *jObj {
	o := &jObj{vals: map[string]jVal{}}
	for i := 0; i+1 < len(pairs); i += 2 {
		o.set(pairs[i].(string), pairs[i+1])
	}
	return o
}

func (o *jObj) set(key string, val jVal) {
	if _, ok := o.vals[key]; !ok {
		o.keys = append(o.keys, key)
	}
	o.vals[key] = val
}

func (o *jObj) get(key string) (jVal, bool) {
	v, ok := o.vals[key]
	return v, ok
}

func parseJSON(raw []byte) (jVal, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	v, err := parseValue(dec)
	if err != nil {
		return nil, err
	}
	if dec.More() {
		return nil, fmt.Errorf("datos extra tras el valor JSON")
	}
	return v, nil
}

func parseValue(dec *json.Decoder) (jVal, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch t := tok.(type) {
	case json.Delim:
		switch t {
		case '{':
			obj := &jObj{vals: map[string]jVal{}}
			for dec.More() {
				ktok, err := dec.Token()
				if err != nil {
					return nil, err
				}
				key, ok := ktok.(string)
				if !ok {
					return nil, fmt.Errorf("clave JSON no textual")
				}
				val, err := parseValue(dec)
				if err != nil {
					return nil, err
				}
				obj.set(key, val)
			}
			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			return obj, nil
		case '[':
			arr := []jVal{}
			for dec.More() {
				val, err := parseValue(dec)
				if err != nil {
					return nil, err
				}
				arr = append(arr, val)
			}
			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			return arr, nil
		}
		return nil, fmt.Errorf("delimitador JSON inesperado: %v", t)
	case json.Number:
		return jNum(t.String()), nil
	case string, bool, nil:
		return t, nil
	}
	return nil, fmt.Errorf("valor JSON inesperado: %T", tok)
}

// dumpJSON serializa como json.dumps(..., ensure_ascii=False):
// indent=true equivale a indent=2; indent=false a los separadores por
// defecto ", " y ": ".
func dumpJSON(v jVal, indent bool) string {
	var b strings.Builder
	writeJSON(&b, v, indent, 0)
	return b.String()
}

func writeJSON(b *strings.Builder, v jVal, indent bool, depth int) {
	switch t := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		if t {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case jNum:
		b.WriteString(string(t))
	case string:
		writeJSONString(b, t)
	case []jVal:
		if len(t) == 0 {
			b.WriteString("[]")
			return
		}
		b.WriteString("[")
		for i, item := range t {
			if i > 0 {
				b.WriteString(",")
			}
			if indent {
				b.WriteString("\n" + strings.Repeat("  ", depth+1))
			} else if i > 0 {
				b.WriteString(" ")
			}
			writeJSON(b, item, indent, depth+1)
		}
		if indent {
			b.WriteString("\n" + strings.Repeat("  ", depth))
		}
		b.WriteString("]")
	case *jObj:
		if len(t.keys) == 0 {
			b.WriteString("{}")
			return
		}
		b.WriteString("{")
		for i, key := range t.keys {
			if i > 0 {
				b.WriteString(",")
			}
			if indent {
				b.WriteString("\n" + strings.Repeat("  ", depth+1))
			} else if i > 0 {
				b.WriteString(" ")
			}
			writeJSONString(b, key)
			b.WriteString(": ")
			writeJSON(b, t.vals[key], indent, depth+1)
		}
		if indent {
			b.WriteString("\n" + strings.Repeat("  ", depth))
		}
		b.WriteString("}")
	}
}

// writeJSONString escapa como Python con ensure_ascii=False: comillas,
// barra invertida y controles; el resto del Unicode va tal cual.
func writeJSONString(b *strings.Builder, s string) {
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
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
			if c < 0x20 {
				fmt.Fprintf(b, `\u%04x`, c)
			} else {
				b.WriteByte(c)
			}
		}
	}
	b.WriteByte('"')
}
