// Package extensiones validates extension/flow manifests for ideas
// 91 (verified marketplace) and 93 (community flow library): declared
// permissions from a closed list, semantic version, and a SHA-256 that
// must match the payload. Publishing/installing stays an explicit
// owner action; this package only decides "is this manifest honest
// enough to even consider". The public SDK/API surface (idea 92) is
// documented in docs/sdk-y-extensiones.md over the existing
// OpenAI-compatible API (internal/desktop) and channel parity contract.
package extensiones

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strings"
)

// Manifiesto is the declared identity of an extension or shared flow.
type Manifiesto struct {
	Nombre   string   `json:"nombre"`
	Version  string   `json:"version"`
	Autor    string   `json:"autor"`
	Permisos []string `json:"permisos"`
	SHA256   string   `json:"sha256"`
}

// PermisosConocidos is the closed permission vocabulary. Anything
// outside it (e.g. "todo", "root") invalidates the manifest.
var PermisosConocidos = map[string]bool{
	"leer-notas": true, "escribir-notas": true, "leer-archivos": true,
	"red": true, "enviar-mensajes": true, "gastar": true, "borrar": true,
}

var (
	reVersion = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	reSHA     = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// Validar returns every problem found (empty = manifest is well-formed).
// High-risk permissions are allowed only when declared, never implied.
func Validar(m Manifiesto) []string {
	var errs []string
	if strings.TrimSpace(m.Nombre) == "" {
		errs = append(errs, "sin nombre")
	}
	if !reVersion.MatchString(m.Version) {
		errs = append(errs, "versión no es X.Y.Z: "+m.Version)
	}
	if strings.TrimSpace(m.Autor) == "" {
		errs = append(errs, "sin autor (procedencia obligatoria)")
	}
	if !reSHA.MatchString(strings.ToLower(m.SHA256)) {
		errs = append(errs, "sha256 ausente o inválido")
	}
	for _, p := range m.Permisos {
		if !PermisosConocidos[p] {
			errs = append(errs, "permiso desconocido: "+p)
		}
	}
	return errs
}

// RiesgoAlto flags manifests asking to spend, send or delete: those
// need the reinforced confirmation of internal/confianza (idea 66).
func RiesgoAlto(m Manifiesto) bool {
	for _, p := range m.Permisos {
		if p == "gastar" || p == "enviar-mensajes" || p == "borrar" {
			return true
		}
	}
	return false
}

// VerificarHash checks the payload against the declared SHA-256.
func VerificarHash(datos []byte, esperado string) bool {
	sum := sha256.Sum256(datos)
	return hex.EncodeToString(sum[:]) == strings.ToLower(strings.TrimSpace(esperado))
}
