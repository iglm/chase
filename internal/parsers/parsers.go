package parsers

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"strings"
)

type Fragmento struct{ Cita, Texto string }
type Salida struct {
	Estado     string
	Fragmentos []Fragmento
	Falta      string
}

// «leido» exige texto y citas; la ficha nunca sustituye al texto.
func Validar(s Salida) error {
	if s.Estado == "leido" {
		if len(s.Fragmentos) == 0 {
			return fmt.Errorf("leido sin fragmentos")
		}
		for _, f := range s.Fragmentos {
			if f.Cita == "" || strings.TrimSpace(f.Texto) == "" {
				return fmt.Errorf("fragmento sin cita o sin texto")
			}
		}
	}
	return nil
}
func LeerZIP(b []byte, maxTotal int64) (map[string][]byte, error) {
	r, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return nil, err
	}
	out := map[string][]byte{}
	var total int64
	for _, f := range r.File {
		if strings.Contains(f.Name, "..") {
			return nil, fmt.Errorf("ruta peligrosa %s", f.Name)
		}
		if f.UncompressedSize64 > uint64(maxTotal) {
			return nil, fmt.Errorf("anti zip-bomb: %s", f.Name)
		}
		total += int64(f.UncompressedSize64)
		if total > maxTotal {
			return nil, fmt.Errorf("anti zip-bomb: total")
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(io.LimitReader(rc, maxTotal))
		rc.Close()
		if err != nil {
			return nil, err
		}
		out[f.Name] = data
	}
	return out, nil
}
