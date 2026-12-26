package modulos

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/iglm/chase/internal/formatos/xmlxpath"
	"github.com/iglm/chase/internal/formatos/yamlseguro"
	"github.com/iglm/chase/internal/fuentes"
	"github.com/iglm/chase/internal/guardrail"
	"github.com/iglm/chase/internal/media/audio"
	"github.com/iglm/chase/internal/media/barras"
	"github.com/iglm/chase/internal/media/exif"
	"github.com/iglm/chase/internal/media/imagen"
	"github.com/iglm/chase/internal/media/qr"
)

const helpLote05 = "\n- chase modulos xml-xpath <archivo.xml> <expresion>\n" +
	"- chase modulos yaml-parse <archivo.yaml>\n" +
	"- chase modulos fuentes-doi <doi>\n" +
	"- chase modulos guardrail-fallback <texto> <local|remoto>\n" +
	"- chase modulos audio-wav <archivo.wav>\n" +
	"- chase modulos barras-ean <digitos>\n" +
	"- chase modulos exif-leer <archivo>\n" +
	"- chase modulos imagen-info <archivo>\n" +
	"- chase modulos qr-texto <texto>"

func runLote05(cmd string, rest []string) (string, bool, error) {
	switch cmd {
	case "xml-xpath":
		if len(rest) != 2 {
			return "", true, fmt.Errorf("uso: chase modulos xml-xpath <archivo.xml> <expresion>")
		}
		b, err := os.ReadFile(rest[0])
		if err != nil {
			return "", true, err
		}
		doc, err := xmlxpath.Parse(bytes.NewReader(b))
		if err != nil {
			return "", true, err
		}
		vals, err := doc.EvalStrings(rest[1])
		if err != nil {
			return "", true, err
		}
		return strings.Join(vals, "\n"), true, nil

	case "yaml-parse":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos yaml-parse <archivo.yaml>")
		}
		b, err := os.ReadFile(rest[0])
		if err != nil {
			return "", true, err
		}
		v, err := yamlseguro.Parse(b)
		if err != nil {
			return "", true, err
		}
		out, err := yamlseguro.Marshal(v)
		if err != nil {
			return "", true, err
		}
		return strings.TrimSpace(string(out)), true, nil

	case "fuentes-doi":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos fuentes-doi <doi>")
		}
		doi := strings.TrimSpace(rest[0])
		if !fuentes.DOIValido(doi) {
			return fmt.Sprintf("DOI inválido: %s", doi), true, nil
		}
		ev := fuentes.Evidencia{Valor: doi, Fuente: "DOI", Fecha: time.Now().UTC()}
		return fmt.Sprintf("DOI válido: %s", ev.Cita()), true, nil

	case "guardrail-fallback":
		if len(rest) != 2 {
			return "", true, fmt.Errorf("uso: chase modulos guardrail-fallback <texto> <local|remoto>")
		}
		var local bool
		switch strings.ToLower(strings.TrimSpace(rest[1])) {
		case "local", "true":
			local = true
		case "remoto", "false":
			local = false
		default:
			return "", true, fmt.Errorf("destino inválido %q (usa local o remoto)", rest[1])
		}
		class := guardrail.Classify(rest[0])
		ok, reason := guardrail.FallbackAllowed(class, local)
		return fmt.Sprintf("clase=%s local=%t permitido=%t motivo=%s", class, local, ok, reason), true, nil

	case "audio-wav":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos audio-wav <archivo.wav>")
		}
		b, err := os.ReadFile(rest[0])
		if err != nil {
			return "", true, err
		}
		w, err := audio.Leer(bytes.NewReader(b))
		if err != nil {
			return "", true, err
		}
		n := w.Medir()
		return fmt.Sprintf("WAV %d Hz, %d ch, %.2f s, pico=%.1f dBFS, rms=%.1f dBFS, silencio=%t",
			w.Frecuencia, w.Canales, w.Duracion(), n.PicoDBFS, n.RMSDBFS, n.Silencio), true, nil

	case "barras-ean":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos barras-ean <digitos>")
		}
		dig := strings.TrimSpace(rest[0])
		var (
			cod *barras.Codigo
			err error
		)
		switch len(dig) {
		case 7, 8:
			cod, err = barras.EAN8(dig)
		case 12, 13:
			cod, err = barras.EAN13(dig)
		default:
			return "", true, fmt.Errorf("longitud EAN inválida %d (usa 7/8 para EAN-8 o 12/13 para EAN-13)", len(dig))
		}
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("%s (modulos=%d)", cod.Texto, len(cod.Modulos)), true, nil

	case "exif-leer":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos exif-leer <archivo>")
		}
		b, err := os.ReadFile(rest[0])
		if err != nil {
			return "", true, err
		}
		d, err := exif.Leer(b)
		if err != nil {
			return "", true, err
		}
		var parts []string
		if d.Marca != "" {
			parts = append(parts, "marca="+d.Marca)
		}
		if d.Modelo != "" {
			parts = append(parts, "modelo="+d.Modelo)
		}
		if d.Orientacion != 0 {
			parts = append(parts, fmt.Sprintf("orientacion=%d", d.Orientacion))
		}
		if d.Ancho > 0 || d.Alto > 0 {
			parts = append(parts, fmt.Sprintf("dim=%dx%d", d.Ancho, d.Alto))
		}
		if d.ISO > 0 {
			parts = append(parts, fmt.Sprintf("iso=%d", d.ISO))
		}
		if !d.FechaHora.IsZero() {
			parts = append(parts, "fecha="+d.FechaHora.Format(time.RFC3339))
		}
		if d.TieneGPS {
			parts = append(parts, fmt.Sprintf("gps=%.5f,%.5f", d.Latitud, d.Longitud))
		}
		parts = append(parts, fmt.Sprintf("tags=%d", len(d.Crudo)))
		return strings.Join(parts, " "), true, nil

	case "imagen-info":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos imagen-info <archivo>")
		}
		f, err := os.Open(rest[0])
		if err != nil {
			return "", true, err
		}
		defer f.Close()
		ancho, alto, formato, err := imagen.Info(f)
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("%s %dx%d", formato, ancho, alto), true, nil

	case "qr-texto":
		if len(rest) == 0 {
			return "", true, fmt.Errorf("uso: chase modulos qr-texto <texto>")
		}
		m, err := qr.Generar(strings.Join(rest, " "))
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("QR v%d (%dx%d)\n%s", m.Version, m.Tamano(), m.Tamano(), m.Texto()), true, nil

	default:
		return "", false, nil
	}
}
