package modulos

import (
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/documentos/pdf"
	"github.com/iglm/chase/internal/formatos/msgpack"
	"github.com/iglm/chase/internal/formatos/protobufwire"
)

func TestLote04(t *testing.T) {
	dir := t.TempDir()

	// Unknown command
	if _, ok, err := runLote04("comando-inexistente", nil); ok || err != nil {
		t.Fatalf("esperaba handled=false err=nil, obtuve ok=%v err=%v", ok, err)
	}

	// 1. pdf-texto
	t.Run("pdf-texto", func(t *testing.T) {
		doc := pdf.NuevoDocumento("Prueba", "Chase").Parrafo("Hola desde PDF")
		data, err := doc.Render()
		if err != nil {
			t.Fatalf("render pdf: %v", err)
		}
		p := filepath.Join(dir, "prueba.pdf")
		if err := os.WriteFile(p, data, 0o600); err != nil {
			t.Fatal(err)
		}
		out, ok, err := runLote04("pdf-texto", []string{p})
		if !ok || err != nil {
			t.Fatalf("pdf-texto fallo: ok=%v err=%v", ok, err)
		}
		if !strings.Contains(out, "paginas: 1") || !strings.Contains(out, "Hola desde PDF") {
			t.Fatalf("salida inesperada: %q", out)
		}
		if _, ok, err := runLote04("pdf-texto", nil); !ok || err == nil {
			t.Fatalf("esperaba error por argumentos faltantes")
		}
	})

	// 2. po-leer
	t.Run("po-leer", func(t *testing.T) {
		poData := `msgid ""
msgstr ""
"Content-Type: text/plain; charset=UTF-8\n"

msgid "hello"
msgstr "hola"

msgid "bye"
msgstr "adios"
`
		p := filepath.Join(dir, "es.po")
		if err := os.WriteFile(p, []byte(poData), 0o600); err != nil {
			t.Fatal(err)
		}
		out, ok, err := runLote04("po-leer", []string{p, "hello"})
		if !ok || err != nil {
			t.Fatalf("po-leer lookup fallo: ok=%v err=%v", ok, err)
		}
		if out != "hola" {
			t.Fatalf("esperaba %q, obtuve %q", "hola", out)
		}
		all, ok, err := runLote04("po-leer", []string{p})
		if !ok || err != nil {
			t.Fatalf("po-leer lista fallo: ok=%v err=%v", ok, err)
		}
		if !strings.Contains(all, "hello => hola") || !strings.Contains(all, "bye => adios") {
			t.Fatalf("salida inesperada: %q", all)
		}
	})

	// 3. ini-leer
	t.Run("ini-leer", func(t *testing.T) {
		iniData := `[DEFAULT]
env = prod

[app]
nombre = chase
url = https://%(env)s.example.com
`
		p := filepath.Join(dir, "config.ini")
		if err := os.WriteFile(p, []byte(iniData), 0o600); err != nil {
			t.Fatal(err)
		}
		out, ok, err := runLote04("ini-leer", []string{p, "app", "url"})
		if !ok || err != nil {
			t.Fatalf("ini-leer clave fallo: ok=%v err=%v", ok, err)
		}
		if out != "https://prod.example.com" {
			t.Fatalf("esperaba url interpolada, obtuve %q", out)
		}
		all, ok, err := runLote04("ini-leer", []string{p})
		if !ok || err != nil {
			t.Fatalf("ini-leer completo fallo: ok=%v err=%v", ok, err)
		}
		if !strings.Contains(all, "[app]") || !strings.Contains(all, "nombre = chase") {
			t.Fatalf("salida inesperada: %q", all)
		}
	})

	// 4. jsonschema-validar
	t.Run("jsonschema-validar", func(t *testing.T) {
		schema := `{"type":"object","required":["nombre"],"properties":{"nombre":{"type":"string"}}}`
		validInst := `{"nombre":"chase"}`
		invalidInst := `{"nombre":123}`
		sp := filepath.Join(dir, "schema.json")
		vp := filepath.Join(dir, "valid.json")
		ip := filepath.Join(dir, "invalid.json")
		if err := os.WriteFile(sp, []byte(schema), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(vp, []byte(validInst), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(ip, []byte(invalidInst), 0o600); err != nil {
			t.Fatal(err)
		}
		out, ok, err := runLote04("jsonschema-validar", []string{sp, vp})
		if !ok || err != nil {
			t.Fatalf("jsonschema-validar valido fallo: ok=%v err=%v", ok, err)
		}
		if out != "válido" {
			t.Fatalf("esperaba válido, obtuve %q", out)
		}
		outInv, ok, err := runLote04("jsonschema-validar", []string{sp, ip})
		if !ok || err != nil {
			t.Fatalf("jsonschema-validar invalido fallo: ok=%v err=%v", ok, err)
		}
		if !strings.Contains(outInv, "inválido") {
			t.Fatalf("esperaba inválido, obtuve %q", outInv)
		}
	})

	// 5. monitoreo-meminfo
	t.Run("monitoreo-meminfo", func(t *testing.T) {
		meminfo := `MemTotal:       1000000 kB
MemFree:         200000 kB
MemAvailable:    500000 kB
`
		p := filepath.Join(dir, "meminfo")
		if err := os.WriteFile(p, []byte(meminfo), 0o600); err != nil {
			t.Fatal(err)
		}
		out, ok, err := runLote04("monitoreo-meminfo", []string{p})
		if !ok || err != nil {
			t.Fatalf("monitoreo-meminfo fallo: ok=%v err=%v", ok, err)
		}
		if !strings.Contains(out, "uso=50.0%") {
			t.Fatalf("salida inesperada: %q", out)
		}
	})

	// 6. msgpack-leer
	t.Run("msgpack-leer", func(t *testing.T) {
		raw, err := msgpack.Marshal(map[string]any{"clave": "valor", "n": 42})
		if err != nil {
			t.Fatalf("msgpack marshal: %v", err)
		}
		p := filepath.Join(dir, "data.msgpack")
		if err := os.WriteFile(p, raw, 0o600); err != nil {
			t.Fatal(err)
		}
		out, ok, err := runLote04("msgpack-leer", []string{p})
		if !ok || err != nil {
			t.Fatalf("msgpack-leer fallo: ok=%v err=%v", ok, err)
		}
		if !strings.Contains(out, `"clave": "valor"`) || !strings.Contains(out, `"n": 42`) {
			t.Fatalf("salida inesperada: %q", out)
		}
	})

	// 7. plantilla-render
	t.Run("plantilla-render", func(t *testing.T) {
		tp := filepath.Join(dir, "saludo.tmpl")
		cp := filepath.Join(dir, "ctx.json")
		if err := os.WriteFile(tp, []byte("Hola {{ nombre }}!"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(cp, []byte(`{"nombre":"Chase"}`), 0o600); err != nil {
			t.Fatal(err)
		}
		out, ok, err := runLote04("plantilla-render", []string{tp, cp})
		if !ok || err != nil {
			t.Fatalf("plantilla-render fallo: ok=%v err=%v", ok, err)
		}
		if out != "Hola Chase!" {
			t.Fatalf("esperaba %q, obtuve %q", "Hola Chase!", out)
		}
	})

	// 8. proto-wire
	t.Run("proto-wire", func(t *testing.T) {
		var buf []byte
		buf = protobufwire.AppendInt64(buf, 1, 150)
		buf = protobufwire.AppendString(buf, 2, "chase")
		hx := hex.EncodeToString(buf)
		out, ok, err := runLote04("proto-wire", []string{hx})
		if !ok || err != nil {
			t.Fatalf("proto-wire fallo: ok=%v err=%v", ok, err)
		}
		if !strings.Contains(out, "#1 varint=150") || !strings.Contains(out, `#2 bytes="chase"`) {
			t.Fatalf("salida inesperada: %q", out)
		}
	})

	// 9. registro-nivel
	t.Run("registro-nivel", func(t *testing.T) {
		out, ok, err := runLote04("registro-nivel", []string{"WARNING"})
		if !ok || err != nil {
			t.Fatalf("registro-nivel fallo: ok=%v err=%v", ok, err)
		}
		if !strings.Contains(out, "WARN") {
			t.Fatalf("salida inesperada: %q", out)
		}
		msgOut, ok, err := runLote04("registro-nivel", []string{"INFO", "evento", "ok"})
		if !ok || err != nil {
			t.Fatalf("registro-nivel mensaje fallo: ok=%v err=%v", ok, err)
		}
		if !strings.Contains(msgOut, `"msg":"evento ok"`) {
			t.Fatalf("salida JSON inesperada: %q", msgOut)
		}
	})

	// 10. toml-leer
	t.Run("toml-leer", func(t *testing.T) {
		tomlData := `titulo = "chase"
[servidor]
puerto = 8080
`
		p := filepath.Join(dir, "config.toml")
		if err := os.WriteFile(p, []byte(tomlData), 0o600); err != nil {
			t.Fatal(err)
		}
		out, ok, err := runLote04("toml-leer", []string{p})
		if !ok || err != nil {
			t.Fatalf("toml-leer fallo: ok=%v err=%v", ok, err)
		}
		if !strings.Contains(out, `"titulo": "chase"`) || !strings.Contains(out, `"puerto": 8080`) {
			t.Fatalf("salida inesperada: %q", out)
		}
	})

	if !strings.Contains(helpLote04, "pdf-texto") || !strings.Contains(helpLote04, "toml-leer") {
		t.Fatalf("helpLote04 incompleto: %q", helpLote04)
	}
}
