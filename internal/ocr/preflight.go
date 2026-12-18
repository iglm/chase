package ocr

// Preflight y activo firmado del motor OCR.
//
// Hoy Chase no trae motor OCR en escritorio/servidor: el único
// empaquetado es Tesseract4Android en el APK estable
// (android/vendor/README.md). El motor propio planeado es
// Tesseract LSTM compilado a WebAssembly y corrido por wazero
// como activo firmado; la evaluación de viabilidad y los pasos
// exactos están en bateria/documentos-ocr-motor.md. Mientras
// ese activo no exista, Preflight declara «sin motor» en llano,
// SinMotor se niega a reconocer y nada descarga binarios ni
// modelos en ejecución.

import (
	"crypto/ed25519"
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
)

// ErrSinMotor: no hay motor OCR en esta compilación.
var ErrSinMotor = errors.New("ocr: esta compilación no trae motor OCR; la imagen no sale del equipo y no se inventa su texto")

// ErrActivoInvalido: el activo firmado no verificó.
var ErrActivoInvalido = errors.New("ocr: activo OCR inválido o sin verificar")

// IdiomasRequeridos son los códigos tessdata que el activo de
// Chase debe traer: español primero, inglés segundo.
var IdiomasRequeridos = []string{"spa", "eng"}

// Descripcion es lo que un Motor real declara de sí mismo para
// el preflight. Un Motor que no la implementa no se da por
// bueno: sin idiomas declarados no se promete es+en.
type Descripcion interface {
	Nombre() string
	Idiomas() []string
}

// Estado es el veredicto del preflight, listo para mostrarse.
type Estado struct {
	Disponible bool
	Motor      string
	Idiomas    []string
	// Motivo explica en español llano por qué no hay motor.
	Motivo string
}

// Declaracion rinde el Estado en una frase honesta.
func (e Estado) Declaracion() string {
	if e.Disponible {
		return fmt.Sprintf("OCR local disponible (%s, idiomas: %s), sin internet ni tokens.", e.Motor, strings.Join(e.Idiomas, "+"))
	}
	motivo := e.Motivo
	if motivo == "" {
		motivo = "esta compilación no trae motor OCR"
	}
	return "Sin motor OCR: " + motivo + "; la imagen no sale del equipo y no se inventa su texto."
}

const motivoSinActivo = "esta compilación no trae motor OCR (el activo firmado Tesseract/Wasm aún no está empaquetado)"

// Preflight dice si hay un motor usable. Nil, SinMotor, un
// motor sin descripción o uno al que le falte spa/eng declaran
// «sin motor» con el motivo; no se descarga ni se sondea red.
func Preflight(m Motor) Estado {
	if m == nil {
		return Estado{Motivo: motivoSinActivo}
	}
	if _, ok := m.(SinMotor); ok {
		return Estado{Motivo: motivoSinActivo}
	}
	d, ok := m.(Descripcion)
	if !ok {
		return Estado{Motivo: "el motor OCR presente no declara nombre ni idiomas y no se da por bueno"}
	}
	idiomas := d.Idiomas()
	for _, req := range IdiomasRequeridos {
		if !contiene(idiomas, req) {
			return Estado{Motor: d.Nombre(), Idiomas: idiomas,
				Motivo: fmt.Sprintf("el motor %s no trae el idioma %s", d.Nombre(), req)}
		}
	}
	return Estado{Disponible: true, Motor: d.Nombre(), Idiomas: idiomas}
}

// SinMotor es el defecto honesto: ningún motor empaquetado.
type SinMotor struct{}

func (SinMotor) Nombre() string    { return "" }
func (SinMotor) Idiomas() []string { return nil }
func (SinMotor) Leer([]byte) (string, float64, error) {
	return "", 0, ErrSinMotor
}

// Archivo fija un archivo del activo por tamaño y SHA-256.
type Archivo struct {
	// Ruta relativa a la carpeta del activo, p. ej.
	// "module.wasm" o "tessdata/spa.traineddata".
	Ruta   string `json:"ruta"`
	Bytes  int64  `json:"bytes"`
	SHA256 string `json:"sha256"`
}

// Activo es el manifiesto firmado del activo OCR: el módulo
// Wasm más un traineddata por idioma, cada uno fijado por hash,
// y el manifiesto entero firmado con ed25519 (mismo esquema que
// wasmplasmid.Manifest). La clave pública del manifiesto no es
// confianza por sí sola: VerificarActivo exige que sea la clave
// fijada en Chase, para que un activo sustituido no se
// re-firme a sí mismo.
type Activo struct {
	Nombre  string             `json:"nombre"`
	Version string             `json:"version"`
	Modulo  Archivo            `json:"modulo"`
	Datos   map[string]Archivo `json:"datos"` // "spa", "eng"
	// Licencias nombra la licencia de cada pieza empaquetada
	// (tesseract/tessdata Apache-2.0, leptonica BSD-2-Clause);
	// sin declararlas, el activo no verifica.
	Licencias    []string `json:"licencias"`
	Firma        string   `json:"firma,omitempty"`
	ClavePublica string   `json:"clave_publica,omitempty"`
}

func (a Activo) canonico() []byte {
	c := a
	c.Firma = ""
	b, _ := json.Marshal(c)
	return b
}

// Firmar firma el manifiesto (solo del lado que construye el
// activo, nunca en ejecución).
func Firmar(a Activo, priv ed25519.PrivateKey) Activo {
	a.ClavePublica = hex.EncodeToString(priv.Public().(ed25519.PublicKey))
	a.Firma = hex.EncodeToString(ed25519.Sign(priv, a.canonico()))
	return a
}

// VerificarActivo comprueba la carpeta del activo de punta a
// punta: clave fijada, firma ed25519, idiomas requeridos,
// licencias declaradas y tamaño+SHA-256 de cada archivo.
// Cualquier diferencia falla cerrada con ErrActivoInvalido; si
// todo pasa devuelve el Estado que el futuro Motor wazero
// reportará. Nunca descarga nada.
func VerificarActivo(dir string, a Activo, claveFijada ed25519.PublicKey) (Estado, error) {
	falla := func(format string, args ...any) (Estado, error) {
		return Estado{Motivo: "activo OCR no verificado"},
			fmt.Errorf("%w: %s", ErrActivoInvalido, fmt.Sprintf(format, args...))
	}
	if strings.TrimSpace(a.Nombre) == "" || strings.TrimSpace(a.Version) == "" {
		return falla("manifiesto sin nombre o versión")
	}
	if len(a.Licencias) == 0 {
		return falla("manifiesto sin licencias declaradas")
	}
	pub, err := hex.DecodeString(strings.TrimSpace(a.ClavePublica))
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return falla("clave pública inválida en el manifiesto")
	}
	if len(claveFijada) != ed25519.PublicKeySize || !ed25519.PublicKey(pub).Equal(claveFijada) {
		return falla("la clave del manifiesto no es la clave fijada en Chase")
	}
	sig, err := hex.DecodeString(strings.TrimSpace(a.Firma))
	if err != nil || !ed25519.Verify(claveFijada, a.canonico(), sig) {
		return falla("la firma del manifiesto no verifica")
	}
	for _, req := range IdiomasRequeridos {
		if _, ok := a.Datos[req]; !ok {
			return falla("falta el modelo de idioma %s", req)
		}
	}
	archivos := []Archivo{a.Modulo}
	idiomas := make([]string, 0, len(a.Datos))
	for lang, f := range a.Datos {
		idiomas = append(idiomas, lang)
		archivos = append(archivos, f)
	}
	sort.Strings(idiomas)
	for _, f := range archivos {
		if err := verificarArchivo(dir, f); err != nil {
			return falla("%v", err)
		}
	}
	return Estado{Disponible: true, Motor: a.Nombre + "@" + a.Version, Idiomas: idiomas}, nil
}

func verificarArchivo(dir string, f Archivo) error {
	if f.Ruta == "" || filepath.IsAbs(f.Ruta) || strings.Contains(f.Ruta, "..") {
		return fmt.Errorf("ruta de activo no válida %q", f.Ruta)
	}
	file, err := os.Open(filepath.Join(dir, filepath.Clean(f.Ruta)))
	if err != nil {
		return fmt.Errorf("no se pudo abrir %s: %w", f.Ruta, err)
	}
	defer file.Close()
	h := sha256.New()
	n, err := io.Copy(h, file)
	if err != nil {
		return fmt.Errorf("no se pudo leer %s: %w", f.Ruta, err)
	}
	if f.Bytes > 0 && n != f.Bytes {
		return fmt.Errorf("%s tiene %d bytes y el manifiesto fija %d", f.Ruta, n, f.Bytes)
	}
	if got := hex.EncodeToString(h.Sum(nil)); !strings.EqualFold(got, strings.TrimSpace(f.SHA256)) {
		return fmt.Errorf("el SHA-256 de %s no coincide con el manifiesto", f.Ruta)
	}
	return nil
}

func contiene(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}
