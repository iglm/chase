package geo

// Puerta segura de lectura (migrada de internal/fieldgeo en la
// 0.28, que se retira): tope de tamaño y rechazo de DOCTYPE /
// entidades (anti-XXE) antes de parsear GPX/KML del usuario, más
// la histéresis de desnivel y el confinamiento de rutas que
// fieldgeo ya garantizaba. office/geo.go queda como lector
// streaming de memoria acotada para documentos grandes; este
// paquete es el modelo completo (ida y vuelta, lotes, IDW).

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// MaxInputBytes acota la lectura GPX/KML para no cargar archivos
// gigantes en RAM (mismo tope que traía fieldgeo).
const MaxInputBytes = 32 << 20

func readSafeXML(r io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxInputBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxInputBytes {
		return nil, errors.New("geo: archivo demasiado grande")
	}
	upper := bytes.ToUpper(data)
	if bytes.Contains(upper, []byte("<!DOCTYPE")) || bytes.Contains(upper, []byte("<!ENTITY")) {
		return nil, errors.New("geo: DOCTYPE/entidades rechazados (anti-XXE)")
	}
	return data, nil
}

// ElevationGain suma solo subidas que superan el umbral de
// histéresis, para que el ruido del GPS (±1 m) no infle el
// desnivel. Migrada de fieldgeo sin cambiar la regla.
func ElevationGain(eles []float64, thresholdM float64) float64 {
	if len(eles) == 0 {
		return 0
	}
	if thresholdM <= 0 {
		thresholdM = 3
	}
	gain, ref := 0.0, eles[0]
	for _, e := range eles[1:] {
		if e-ref >= thresholdM {
			gain += e - ref
			ref = e
		} else if ref-e >= thresholdM {
			ref = e
		}
	}
	return gain
}

// CheckPath verifica que path quede dentro de root (allowlist),
// resolviendo symlinks cuando el destino existe. Devuelve la ruta
// limpia absoluta. Migrada de fieldgeo sin cambiar la regla.
func CheckPath(root, path string) (string, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(absRoot); err == nil {
		absRoot = resolved
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(absPath); err == nil {
		absPath = resolved
	} else if !os.IsNotExist(err) {
		return "", err
	}
	rel, err := filepath.Rel(absRoot, absPath)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("geo: ruta fuera de la raíz permitida: %s", path)
	}
	return absPath, nil
}

// TrackDistanceM suma la distancia por segmentos: el salto entre
// el fin de un segmento GPX y el inicio del siguiente nunca se
// suma (regla de fieldgeo). Sin segmentos, es TrackLengthM.
func TrackDistanceM(t Track) (float64, error) {
	if len(t.Segments) == 0 {
		if len(t.Points) < 2 {
			return 0, nil
		}
		return TrackLengthM(t.Points)
	}
	total := 0.0
	for _, seg := range t.Segments {
		if len(seg) < 2 {
			continue
		}
		d, err := TrackLengthM(seg)
		if err != nil {
			return 0, err
		}
		total += d
	}
	return total, nil
}

// TrackElevationGainM suma el desnivel positivo con histéresis
// por segmento (nunca a través del salto entre segmentos).
func TrackElevationGainM(t Track, hysteresisM float64) float64 {
	segs := t.Segments
	if len(segs) == 0 {
		segs = [][]Point{t.Points}
	}
	total := 0.0
	for _, seg := range segs {
		var eles []float64
		for _, p := range seg {
			eles = append(eles, p.Ele)
		}
		total += ElevationGain(eles, hysteresisM)
	}
	return total
}
