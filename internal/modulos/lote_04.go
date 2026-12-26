package modulos

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/iglm/chase/internal/documentos/pdf"
	"github.com/iglm/chase/internal/formatos/i18npo"
	"github.com/iglm/chase/internal/formatos/ini"
	"github.com/iglm/chase/internal/formatos/jsonschema"
	"github.com/iglm/chase/internal/formatos/monitoreo"
	"github.com/iglm/chase/internal/formatos/msgpack"
	"github.com/iglm/chase/internal/formatos/plantillas"
	"github.com/iglm/chase/internal/formatos/protobufwire"
	"github.com/iglm/chase/internal/formatos/registro"
	"github.com/iglm/chase/internal/formatos/tomlmini"
)

const helpLote04 = "\n- chase modulos pdf-texto <archivo.pdf>\n" +
	"- chase modulos po-leer <archivo.po> [msgid]\n" +
	"- chase modulos ini-leer <archivo.ini> [seccion clave]\n" +
	"- chase modulos jsonschema-validar <esquema.json> <instancia.json>\n" +
	"- chase modulos monitoreo-meminfo [archivo-meminfo]\n" +
	"- chase modulos msgpack-leer <archivo.msgpack>\n" +
	"- chase modulos plantilla-render <archivo.tmpl> <contexto.json>\n" +
	"- chase modulos proto-wire <hex>\n" +
	"- chase modulos registro-nivel <nivel> [mensaje]\n" +
	"- chase modulos toml-leer <archivo.toml>"

func runLote04(cmd string, rest []string) (string, bool, error) {
	switch cmd {
	case "pdf-texto":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos pdf-texto <archivo.pdf>")
		}
		b, err := os.ReadFile(rest[0])
		if err != nil {
			return "", true, err
		}
		paginas, err := pdf.ContarPaginas(b)
		if err != nil {
			return "", true, err
		}
		texto, err := pdf.ExtraerTextoCompleto(b)
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("paginas: %d\n%s", paginas, strings.TrimSpace(texto)), true, nil

	case "po-leer":
		if len(rest) < 1 || len(rest) > 2 {
			return "", true, fmt.Errorf("uso: chase modulos po-leer <archivo.po> [msgid]")
		}
		b, err := os.ReadFile(rest[0])
		if err != nil {
			return "", true, err
		}
		cat, err := i18npo.Parse(b)
		if err != nil {
			return "", true, err
		}
		if len(rest) == 2 {
			return cat.Gettext(rest[1]), true, nil
		}
		var out strings.Builder
		for _, e := range cat.Entries {
			if e.ID == "" || e.Obsolete {
				continue
			}
			val := ""
			if len(e.Str) > 0 {
				val = e.Str[0]
			}
			fmt.Fprintf(&out, "%s => %s\n", e.ID, val)
		}
		return strings.TrimSpace(out.String()), true, nil

	case "ini-leer":
		if len(rest) != 1 && len(rest) != 3 {
			return "", true, fmt.Errorf("uso: chase modulos ini-leer <archivo.ini> [seccion clave]")
		}
		b, err := os.ReadFile(rest[0])
		if err != nil {
			return "", true, err
		}
		f, err := ini.Parse(b)
		if err != nil {
			return "", true, err
		}
		if len(rest) == 3 {
			v, err := f.Get(rest[1], rest[2])
			if err != nil {
				return "", true, err
			}
			return v, true, nil
		}
		var out strings.Builder
		for _, sec := range f.Sections {
			fmt.Fprintf(&out, "[%s]\n", sec)
			for _, opt := range f.Options(sec) {
				v, err := f.Get(sec, opt)
				if err != nil {
					return "", true, err
				}
				fmt.Fprintf(&out, "%s = %s\n", opt, v)
			}
		}
		return strings.TrimSpace(out.String()), true, nil

	case "jsonschema-validar":
		if len(rest) != 2 {
			return "", true, fmt.Errorf("uso: chase modulos jsonschema-validar <esquema.json> <instancia.json>")
		}
		schemaBytes, err := os.ReadFile(rest[0])
		if err != nil {
			return "", true, err
		}
		instBytes, err := os.ReadFile(rest[1])
		if err != nil {
			return "", true, err
		}
		errs, err := jsonschema.ValidateJSON(schemaBytes, instBytes)
		if err != nil {
			return "", true, err
		}
		if len(errs) == 0 {
			return "válido", true, nil
		}
		var out strings.Builder
		fmt.Fprintf(&out, "inválido (%d errores):\n", len(errs))
		for _, e := range errs {
			fmt.Fprintf(&out, "- %s\n", e.Error())
		}
		return strings.TrimSpace(out.String()), true, nil

	case "monitoreo-meminfo":
		if len(rest) > 1 {
			return "", true, fmt.Errorf("uso: chase modulos monitoreo-meminfo [archivo-meminfo]")
		}
		var (
			mem monitoreo.Memory
			err error
		)
		if len(rest) == 1 {
			b, readErr := os.ReadFile(rest[0])
			if readErr != nil {
				return "", true, readErr
			}
			mem, err = monitoreo.ParseMeminfo(string(b))
		} else {
			mem, err = monitoreo.New().Memory()
		}
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("total=%d disponible=%d libre=%d uso=%.1f%%", mem.Total, mem.Available, mem.Free, mem.UsedPercent()), true, nil

	case "msgpack-leer":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos msgpack-leer <archivo.msgpack>")
		}
		b, err := os.ReadFile(rest[0])
		if err != nil {
			return "", true, err
		}
		val, err := msgpack.Unmarshal(b)
		if err != nil {
			return "", true, err
		}
		js, err := json.MarshalIndent(val, "", "  ")
		if err != nil {
			return "", true, fmt.Errorf("serializar msgpack: %w", err)
		}
		return string(js), true, nil

	case "plantilla-render":
		if len(rest) != 2 {
			return "", true, fmt.Errorf("uso: chase modulos plantilla-render <archivo.tmpl> <contexto.json>")
		}
		tmplBytes, err := os.ReadFile(rest[0])
		if err != nil {
			return "", true, err
		}
		ctxBytes, err := os.ReadFile(rest[1])
		if err != nil {
			return "", true, err
		}
		var ctx map[string]any
		if err := json.Unmarshal(ctxBytes, &ctx); err != nil {
			return "", true, fmt.Errorf("contexto JSON inválido: %w", err)
		}
		rendered, err := plantillas.Render(string(tmplBytes), ctx)
		if err != nil {
			return "", true, err
		}
		return rendered, true, nil

	case "proto-wire":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos proto-wire <hex>")
		}
		raw, err := hex.DecodeString(strings.TrimSpace(rest[0]))
		if err != nil {
			return "", true, fmt.Errorf("hex inválido: %w", err)
		}
		fields, err := protobufwire.Decode(raw)
		if err != nil {
			return "", true, err
		}
		var out strings.Builder
		for _, f := range fields {
			switch f.Wire {
			case protobufwire.WireVarint:
				fmt.Fprintf(&out, "#%d varint=%d\n", f.Number, f.Varint)
			case protobufwire.WireFixed64:
				fmt.Fprintf(&out, "#%d fixed64=%d\n", f.Number, f.Fixed64)
			case protobufwire.WireFixed32:
				fmt.Fprintf(&out, "#%d fixed32=%d\n", f.Number, f.Fixed32)
			case protobufwire.WireBytes:
				fmt.Fprintf(&out, "#%d bytes=%q\n", f.Number, f.AsString())
			default:
				fmt.Fprintf(&out, "#%d wire=%d\n", f.Number, f.Wire)
			}
		}
		return strings.TrimSpace(out.String()), true, nil

	case "registro-nivel":
		if len(rest) < 1 {
			return "", true, fmt.Errorf("uso: chase modulos registro-nivel <nivel> [mensaje]")
		}
		lvl, err := registro.ParseLevel(rest[0])
		if err != nil {
			return "", true, err
		}
		if len(rest) == 1 {
			return fmt.Sprintf("%s (%d)", lvl.String(), int(lvl)), true, nil
		}
		var buf bytes.Buffer
		logger := registro.New(registro.Config{
			Level:  lvl,
			JSON:   true,
			Writer: &buf,
		})
		logger.Log(context.Background(), lvl, strings.Join(rest[1:], " "))
		return strings.TrimSpace(buf.String()), true, nil

	case "toml-leer":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos toml-leer <archivo.toml>")
		}
		b, err := os.ReadFile(rest[0])
		if err != nil {
			return "", true, err
		}
		doc, err := tomlmini.Parse(b)
		if err != nil {
			return "", true, err
		}
		js, err := json.MarshalIndent(doc, "", "  ")
		if err != nil {
			return "", true, err
		}
		return string(js), true, nil

	default:
		return "", false, nil
	}
}
