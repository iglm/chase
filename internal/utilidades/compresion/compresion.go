// Paquete compresion: capacidad 86. ZIP, TAR, GZIP y TAR.GZ con stdlib,
// con protección contra zip-slip/tar-slip al extraer.
// Declarado: sin zstd (dependencia externa) ni cifrado ZIP.
package compresion

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Archivo en memoria para empaquetar.
type Archivo struct {
	Nombre     string // ruta relativa con /
	Datos      []byte
	Modificado time.Time
}

// CrearZIP empaqueta archivos en un ZIP en memoria (deflate).
func CrearZIP(archivos []Archivo) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, a := range archivos {
		if err := validarNombre(a.Nombre); err != nil {
			return nil, err
		}
		cab := &zip.FileHeader{Name: a.Nombre, Method: zip.Deflate}
		if !a.Modificado.IsZero() {
			cab.Modified = a.Modificado
		}
		w, err := zw.CreateHeader(cab)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(a.Datos); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ListarZIP devuelve los nombres contenidos.
func ListarZIP(datos []byte) ([]string, error) {
	zr, err := zip.NewReader(bytes.NewReader(datos), int64(len(datos)))
	if err != nil {
		return nil, fmt.Errorf("compresion: ZIP inválido: %w", err)
	}
	var nombres []string
	for _, f := range zr.File {
		nombres = append(nombres, f.Name)
	}
	sort.Strings(nombres)
	return nombres, nil
}

// LeerZIP extrae todo a memoria (con límite total anti zip-bomb; 0 = 512 MiB).
func LeerZIP(datos []byte, limiteTotal int64) ([]Archivo, error) {
	if limiteTotal <= 0 {
		limiteTotal = 512 << 20
	}
	zr, err := zip.NewReader(bytes.NewReader(datos), int64(len(datos)))
	if err != nil {
		return nil, fmt.Errorf("compresion: ZIP inválido: %w", err)
	}
	var out []Archivo
	var total int64
	for _, f := range zr.File {
		if strings.HasSuffix(f.Name, "/") {
			continue
		}
		if err := validarNombre(f.Name); err != nil {
			return nil, err
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		contenido, err := io.ReadAll(io.LimitReader(rc, limiteTotal-total+1))
		rc.Close()
		if err != nil {
			return nil, err
		}
		total += int64(len(contenido))
		if total > limiteTotal {
			return nil, fmt.Errorf("compresion: ZIP supera el límite de %d bytes descomprimidos", limiteTotal)
		}
		out = append(out, Archivo{Nombre: f.Name, Datos: contenido, Modificado: f.Modified})
	}
	return out, nil
}

// ExtraerZIPADisco extrae bajo destino rechazando rutas que escapen (zip-slip).
func ExtraerZIPADisco(datos []byte, destino string) ([]string, error) {
	archivos, err := LeerZIP(datos, 0)
	if err != nil {
		return nil, err
	}
	return escribirADisco(archivos, destino)
}

func escribirADisco(archivos []Archivo, destino string) ([]string, error) {
	raiz, err := filepath.Abs(destino)
	if err != nil {
		return nil, err
	}
	var escritos []string
	for _, a := range archivos {
		ruta := filepath.Join(raiz, filepath.FromSlash(a.Nombre))
		if ruta != raiz && !strings.HasPrefix(ruta, raiz+string(os.PathSeparator)) {
			return escritos, fmt.Errorf("compresion: ruta escapa del destino: %q", a.Nombre)
		}
		if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
			return escritos, err
		}
		if err := os.WriteFile(ruta, a.Datos, 0o644); err != nil {
			return escritos, err
		}
		escritos = append(escritos, ruta)
	}
	return escritos, nil
}

func validarNombre(nombre string) error {
	if nombre == "" || strings.HasPrefix(nombre, "/") || strings.Contains(nombre, "\\") {
		return fmt.Errorf("compresion: nombre inválido %q", nombre)
	}
	for _, parte := range strings.Split(nombre, "/") {
		if parte == ".." {
			return fmt.Errorf("compresion: nombre con .. prohibido %q", nombre)
		}
	}
	return nil
}

// CrearTAR empaqueta en TAR (ustar) en memoria.
func CrearTAR(archivos []Archivo) ([]byte, error) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, a := range archivos {
		if err := validarNombre(a.Nombre); err != nil {
			return nil, err
		}
		mod := a.Modificado
		if mod.IsZero() {
			mod = time.Unix(0, 0)
		}
		cab := &tar.Header{Name: a.Nombre, Mode: 0o644, Size: int64(len(a.Datos)), ModTime: mod, Format: tar.FormatUSTAR}
		if err := tw.WriteHeader(cab); err != nil {
			return nil, err
		}
		if _, err := tw.Write(a.Datos); err != nil {
			return nil, err
		}
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// LeerTAR extrae un TAR a memoria rechazando enlaces y rutas peligrosas.
func LeerTAR(datos []byte, limiteTotal int64) ([]Archivo, error) {
	if limiteTotal <= 0 {
		limiteTotal = 512 << 20
	}
	tr := tar.NewReader(bytes.NewReader(datos))
	var out []Archivo
	var total int64
	for {
		cab, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("compresion: TAR inválido: %w", err)
		}
		if cab.Typeflag != tar.TypeReg && cab.Typeflag != 0 {
			continue // directorios, enlaces, etc.: no se materializan
		}
		if err := validarNombre(cab.Name); err != nil {
			return nil, err
		}
		contenido, err := io.ReadAll(io.LimitReader(tr, limiteTotal-total+1))
		if err != nil {
			return nil, err
		}
		total += int64(len(contenido))
		if total > limiteTotal {
			return nil, fmt.Errorf("compresion: TAR supera el límite descomprimido")
		}
		out = append(out, Archivo{Nombre: cab.Name, Datos: contenido, Modificado: cab.ModTime})
	}
	return out, nil
}

// ComprimirGZIP / DescomprimirGZIP de un bloque.
func ComprimirGZIP(datos []byte) ([]byte, error) {
	var buf bytes.Buffer
	gw, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := gw.Write(datos); err != nil {
		return nil, err
	}
	if err := gw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func DescomprimirGZIP(datos []byte, limite int64) ([]byte, error) {
	if limite <= 0 {
		limite = 512 << 20
	}
	gr, err := gzip.NewReader(bytes.NewReader(datos))
	if err != nil {
		return nil, fmt.Errorf("compresion: GZIP inválido: %w", err)
	}
	out, err := io.ReadAll(io.LimitReader(gr, limite+1))
	if err != nil {
		return nil, err
	}
	if int64(len(out)) > limite {
		return nil, fmt.Errorf("compresion: GZIP supera el límite descomprimido")
	}
	return out, nil
}

// CrearTARGZ / LeerTARGZ combinan TAR+GZIP.
func CrearTARGZ(archivos []Archivo) ([]byte, error) {
	tarDatos, err := CrearTAR(archivos)
	if err != nil {
		return nil, err
	}
	return ComprimirGZIP(tarDatos)
}

func LeerTARGZ(datos []byte, limiteTotal int64) ([]Archivo, error) {
	tarDatos, err := DescomprimirGZIP(datos, limiteTotal)
	if err != nil {
		return nil, err
	}
	return LeerTAR(tarDatos, limiteTotal)
}
