package ocr

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type motorFalso struct{ idiomas []string }

func (m motorFalso) Nombre() string    { return "falso" }
func (m motorFalso) Idiomas() []string { return m.idiomas }
func (m motorFalso) Leer([]byte) (string, float64, error) {
	return "hola", 0.9, nil
}

func TestPreflightDeclaraSinMotor(t *testing.T) {
	for nombre, m := range map[string]Motor{
		"nil":      nil,
		"sinmotor": SinMotor{},
		"solo-spa": motorFalso{idiomas: []string{"spa"}},
	} {
		e := Preflight(m)
		if e.Disponible {
			t.Fatalf("%s: no debió estar disponible: %+v", nombre, e)
		}
		if !strings.Contains(e.Declaracion(), "Sin motor OCR") {
			t.Fatalf("%s: declaración no honesta: %q", nombre, e.Declaracion())
		}
	}
	e := Preflight(motorFalso{idiomas: []string{"spa", "eng"}})
	if !e.Disponible || !strings.Contains(e.Declaracion(), "spa+eng") {
		t.Fatalf("motor es+en debió estar disponible: %+v %q", e, e.Declaracion())
	}
	if _, err := Leer(SinMotor{}, []byte{1}); !errors.Is(err, ErrSinMotor) {
		t.Fatalf("Leer(SinMotor) debió dar ErrSinMotor, dio %v", err)
	}
}

func activoDePrueba(t *testing.T) (string, Activo, ed25519.PublicKey) {
	t.Helper()
	dir := t.TempDir()
	archivos := map[string][]byte{
		"module.wasm":              []byte("wasm-falso"),
		"tessdata/spa.traineddata": []byte("spa-falso"),
		"tessdata/eng.traineddata": []byte("eng-falso"),
	}
	porRuta := map[string]Archivo{}
	for ruta, datos := range archivos {
		completa := filepath.Join(dir, ruta)
		if err := os.MkdirAll(filepath.Dir(completa), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(completa, datos, 0o600); err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(datos)
		porRuta[ruta] = Archivo{Ruta: ruta, Bytes: int64(len(datos)), SHA256: hex.EncodeToString(sum[:])}
	}
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	a := Activo{
		Nombre: "tesseract-lstm-wasm", Version: "0.0.0-prueba",
		Modulo: porRuta["module.wasm"],
		Datos: map[string]Archivo{
			"spa": porRuta["tessdata/spa.traineddata"],
			"eng": porRuta["tessdata/eng.traineddata"],
		},
		Licencias: []string{"tesseract Apache-2.0", "tessdata_fast Apache-2.0", "leptonica BSD-2-Clause"},
	}
	return dir, Firmar(a, priv), pub
}

func TestVerificarActivoFirmado(t *testing.T) {
	dir, a, pub := activoDePrueba(t)
	e, err := VerificarActivo(dir, a, pub)
	if err != nil || !e.Disponible {
		t.Fatalf("activo firmado debió verificar: %+v %v", e, err)
	}

	// Archivo alterado tras firmar: falla cerrada.
	if err := os.WriteFile(filepath.Join(dir, "tessdata/spa.traineddata"), []byte("otro"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := VerificarActivo(dir, a, pub); !errors.Is(err, ErrActivoInvalido) {
		t.Fatalf("activo alterado debió fallar, dio %v", err)
	}
}

func TestVerificarActivoRechazaClaveAjenaYSinEng(t *testing.T) {
	dir, a, _ := activoDePrueba(t)
	otraPub, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := VerificarActivo(dir, a, otraPub); !errors.Is(err, ErrActivoInvalido) {
		t.Fatalf("clave ajena debió fallar, dio %v", err)
	}

	dir2, a2, pub2 := activoDePrueba(t)
	delete(a2.Datos, "eng")
	// Sin re-firmar también falla la firma; el punto es que
	// nunca verifica sin eng.
	if _, err := VerificarActivo(dir2, a2, pub2); !errors.Is(err, ErrActivoInvalido) {
		t.Fatalf("sin eng debió fallar, dio %v", err)
	}
}
