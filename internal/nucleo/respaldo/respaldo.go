// Package respaldo: backup con restauración probada. Archivo tar.gz con
// manifiesto SHA-256 por fichero; restaurar verifica cada hash antes de
// dar por bueno, y ProbarRestauracion restaura a un temporal y compara:
// un backup no probado no es un backup.
package respaldo

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Manifiesto del respaldo.
type Manifiesto struct {
	CreadoEn time.Time         `json:"creado_en"`
	Archivos map[string]string `json:"archivos"` // ruta relativa -> sha256 hex
}

const nombreManifiesto = "MANIFIESTO.json"

// Crear respalda un directorio a un .tar.gz con manifiesto de hashes.
func Crear(dirOrigen, rutaDestino string) (Manifiesto, error) {
	man := Manifiesto{CreadoEn: time.Now(), Archivos: map[string]string{}}
	var rutas []string
	err := filepath.WalkDir(dirOrigen, func(ruta string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dirOrigen, ruta)
		rutas = append(rutas, rel)
		return nil
	})
	if err != nil {
		return man, err
	}
	sort.Strings(rutas)
	// hashes primero
	for _, rel := range rutas {
		h, err := hashArchivo(filepath.Join(dirOrigen, rel))
		if err != nil {
			return man, err
		}
		man.Archivos[rel] = h
	}
	f, err := os.Create(rutaDestino)
	if err != nil {
		return man, err
	}
	defer f.Close()
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	escribir := func(nombre string, datos []byte, modo int64) error {
		if err := tw.WriteHeader(&tar.Header{Name: nombre, Size: int64(len(datos)), Mode: modo}); err != nil {
			return err
		}
		_, err := tw.Write(datos)
		return err
	}
	manRaw, _ := json.MarshalIndent(man, "", " ")
	if err := escribir(nombreManifiesto, manRaw, 0o644); err != nil {
		return man, err
	}
	for _, rel := range rutas {
		datos, err := os.ReadFile(filepath.Join(dirOrigen, rel))
		if err != nil {
			return man, err
		}
		if err := escribir(rel, datos, 0o644); err != nil {
			return man, err
		}
	}
	if err := tw.Close(); err != nil {
		return man, err
	}
	return man, gz.Close()
}

func hashArchivo(ruta string) (string, error) {
	f, err := os.Open(ruta)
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

// Restaurar extrae verificando SHA-256 contra el manifiesto. Rechaza
// rutas que escapen del destino (path traversal) y hashes que no cuadren.
func Restaurar(rutaRespaldo, dirDestino string) (Manifiesto, error) {
	f, err := os.Open(rutaRespaldo)
	if err != nil {
		return Manifiesto{}, err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return Manifiesto{}, err
	}
	tr := tar.NewReader(gz)
	var man Manifiesto
	extraidos := map[string]string{}
	for {
		cab, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return man, err
		}
		nombre := filepath.Clean(cab.Name)
		if strings.HasPrefix(nombre, "..") || filepath.IsAbs(nombre) {
			return man, fmt.Errorf("respaldo: ruta insegura %q", cab.Name)
		}
		datos, err := io.ReadAll(tr)
		if err != nil {
			return man, err
		}
		if nombre == nombreManifiesto {
			if err := json.Unmarshal(datos, &man); err != nil {
				return man, err
			}
			continue
		}
		destino := filepath.Join(dirDestino, nombre)
		if err := os.MkdirAll(filepath.Dir(destino), 0o755); err != nil {
			return man, err
		}
		if err := os.WriteFile(destino, datos, 0o644); err != nil {
			return man, err
		}
		suma := sha256.Sum256(datos)
		extraidos[nombre] = hex.EncodeToString(suma[:])
	}
	if len(man.Archivos) == 0 {
		return man, errors.New("respaldo: sin manifiesto")
	}
	for rel, esperado := range man.Archivos {
		if extraidos[rel] != esperado {
			return man, fmt.Errorf("respaldo: hash no cuadra en %s", rel)
		}
	}
	return man, nil
}

// ProbarRestauracion restaura a un temporal y verifica hashes sin tocar
// el destino real. Devuelve nº de archivos probados.
func ProbarRestauracion(rutaRespaldo string) (int, error) {
	tmp, err := os.MkdirTemp("", "respaldo-prueba-")
	if err != nil {
		return 0, err
	}
	defer os.RemoveAll(tmp)
	man, err := Restaurar(rutaRespaldo, tmp)
	if err != nil {
		return 0, err
	}
	return len(man.Archivos), nil
}
