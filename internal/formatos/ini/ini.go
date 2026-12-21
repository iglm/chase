// Package ini implementa configparser de Python (capacidad 108): secciones,
// DEFAULT con herencia, interpolación %(nombre)s, comentarios ; y #,
// delimitadores = y :, claves en minúscula y continuación indentada.
package ini

import (
	"fmt"
	"sort"
	"strings"
)

// File es un INI parseado conservando el orden de secciones y claves.
type File struct {
	Defaults map[string]string
	Sections []string
	values   map[string]map[string]string
	keys     map[string][]string
}

func newFile() *File {
	return &File{Defaults: map[string]string{}, values: map[string]map[string]string{}, keys: map[string][]string{}}
}

// Parse parsea texto INI estilo configparser (strict: duplicados = error).
func Parse(data []byte) (*File, error) {
	f := newFile()
	section := ""
	seen := map[string]bool{}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	var lastKey string
	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			lastKey = ""
			continue
		}
		indented := len(raw) > 0 && (raw[0] == ' ' || raw[0] == '\t')
		if indented && lastKey != "" {
			// Continuación del valor anterior.
			f.setRaw(section, lastKey, f.raw(section, lastKey)+"\n"+line)
			continue
		}
		if strings.HasPrefix(line, "[") {
			if !strings.HasSuffix(line, "]") {
				return nil, fmt.Errorf("línea %d: cabecera de sección inválida", i+1)
			}
			section = strings.TrimSpace(line[1 : len(line)-1])
			if section == "" {
				return nil, fmt.Errorf("línea %d: sección vacía", i+1)
			}
			if seen[section] {
				return nil, fmt.Errorf("línea %d: sección duplicada %q", i+1, section)
			}
			seen[section] = true
			lastKey = ""
			if !strings.EqualFold(section, "DEFAULT") {
				f.Sections = append(f.Sections, section)
				f.values[section] = map[string]string{}
			}
			continue
		}
		// Clave = valor o clave : valor (el primero que aparezca).
		idxEq := strings.Index(line, "=")
		idxCo := strings.Index(line, ":")
		idx := -1
		switch {
		case idxEq >= 0 && idxCo >= 0:
			idx = min(idxEq, idxCo)
		case idxEq >= 0:
			idx = idxEq
		case idxCo >= 0:
			idx = idxCo
		}
		if idx < 0 {
			return nil, fmt.Errorf("línea %d: se esperaba clave = valor", i+1)
		}
		key := strings.ToLower(strings.TrimSpace(line[:idx]))
		val := strings.TrimSpace(line[idx+1:])
		// Comentario en línea solo tras espacio (como configparser inline_comment_prefixes=None: no; se conserva).
		if key == "" {
			return nil, fmt.Errorf("línea %d: clave vacía", i+1)
		}
		if section == "" {
			return nil, fmt.Errorf("línea %d: clave fuera de sección", i+1)
		}
		if _, dup := f.rawMap(section)[key]; dup {
			return nil, fmt.Errorf("línea %d: clave duplicada %q en %q", i+1, key, section)
		}
		f.setRaw(section, key, val)
		lastKey = key
	}
	return f, nil
}

func (f *File) rawMap(section string) map[string]string {
	if strings.EqualFold(section, "DEFAULT") {
		return f.Defaults
	}
	m, ok := f.values[section]
	if !ok {
		m = map[string]string{}
		f.values[section] = m
	}
	return m
}

func (f *File) setRaw(section, key, val string) {
	m := f.rawMap(section)
	if _, exists := m[key]; !exists {
		f.keys[section] = append(f.keys[section], key)
	}
	m[key] = val
}

func (f *File) raw(section, key string) string {
	if v, ok := f.rawMap(section)[key]; ok {
		return v
	}
	return f.Defaults[key]
}

// HasSection indica si la sección existe (sin contar DEFAULT).
func (f *File) HasSection(name string) bool {
	_, ok := f.values[name]
	return ok
}

// Options devuelve las claves visibles en una sección (propias + DEFAULT).
func (f *File) Options(section string) []string {
	seen := map[string]bool{}
	var out []string
	for _, k := range f.keys[section] {
		seen[k] = true
		out = append(out, k)
	}
	var extra []string
	for k := range f.Defaults {
		if !seen[k] {
			extra = append(extra, k)
		}
	}
	sort.Strings(extra)
	return append(out, extra...)
}

// Get devuelve el valor con interpolación %(nombre)s resuelta (como
// configparser.get). La clave se busca en minúscula.
func (f *File) Get(section, key string) (string, error) {
	key = strings.ToLower(key)
	return f.get(section, key, map[string]bool{})
}

func (f *File) get(section, key string, visiting map[string]bool) (string, error) {
	if visiting[key] {
		return "", fmt.Errorf("interpolación circular en %q", key)
	}
	visiting[key] = true
	defer delete(visiting, key)
	val, ok := f.rawMap(section)[key]
	if !ok {
		val, ok = f.Defaults[key]
		if !ok {
			return "", fmt.Errorf("no existe %q en la sección %q", key, section)
		}
	}
	var b strings.Builder
	for i := 0; i < len(val); i++ {
		if val[i] == '%' && i+1 < len(val) {
			if val[i+1] == '%' {
				b.WriteByte('%')
				i++
				continue
			}
			if val[i+1] == '(' {
				end := strings.Index(val[i:], ")s")
				if end < 0 {
					return "", fmt.Errorf("interpolación mal formada en %q", key)
				}
				name := strings.ToLower(val[i+2 : i+end])
				sub, err := f.get(section, name, visiting)
				if err != nil {
					return "", err
				}
				b.WriteString(sub)
				i += end + 1
				continue
			}
			return "", fmt.Errorf("%% suelto en el valor de %q (use %%%%)", key)
		}
		b.WriteByte(val[i])
	}
	return b.String(), nil
}

// GetBool interpreta 1/yes/true/on y 0/no/false/off como configparser.
func (f *File) GetBool(section, key string) (bool, error) {
	v, err := f.Get(section, key)
	if err != nil {
		return false, err
	}
	switch strings.ToLower(v) {
	case "1", "yes", "true", "on":
		return true, nil
	case "0", "no", "false", "off":
		return false, nil
	}
	return false, fmt.Errorf("%q no es booleano", v)
}

// Marshal emite el INI (DEFAULT primero si tiene claves).
func (f *File) Marshal() []byte {
	var b strings.Builder
	write := func(name string, m map[string]string, keys []string) {
		b.WriteString("[" + name + "]\n")
		ks := keys
		if ks == nil {
			for k := range m {
				ks = append(ks, k)
			}
			sort.Strings(ks)
		}
		for _, k := range ks {
			b.WriteString(k + " = " + strings.ReplaceAll(m[k], "\n", "\n\t") + "\n")
		}
		b.WriteString("\n")
	}
	if len(f.Defaults) > 0 {
		write("DEFAULT", f.Defaults, f.keys["DEFAULT"])
	}
	for _, s := range f.Sections {
		write(s, f.values[s], f.keys[s])
	}
	return []byte(b.String())
}
