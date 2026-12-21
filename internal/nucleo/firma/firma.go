// Package firma: firma de plásmidos (motores Wasm/nativos descargables)
// con HMAC-SHA256 y Ed25519, y manifiesto firmado que el anfitrión Wasm
// (wazero, ya en Chase) verifica antes de cargar: origen, hash, permisos
// declarados y caducidad. Sin firma válida no se carga nada.
package firma

import (
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Manifiesto de un plásmido.
type Manifiesto struct {
	Nombre   string    `json:"nombre"`
	Version  string    `json:"version"`
	SHA256   string    `json:"sha256"`   // del binario .wasm/nativo
	Permisos []string  `json:"permisos"` // declarados: "red", "disco:lectura", ...
	Editor   string    `json:"editor"`
	ExpiraEn time.Time `json:"expira_en,omitempty"`
	Revocado bool      `json:"revocado,omitempty"`
}

// Canonico serializa de forma determinista para firmar.
func (m Manifiesto) Canonico() []byte {
	permisos := append([]string(nil), m.Permisos...)
	sort.Strings(permisos)
	return []byte(strings.Join([]string{m.Nombre, m.Version, m.SHA256,
		strings.Join(permisos, ","), m.Editor,
		m.ExpiraEn.Format(time.RFC3339), fmt.Sprint(m.Revocado)}, "|"))
}

// HashBinario SHA-256 hex de un binario.
func HashBinario(binario []byte) string {
	s := sha256.Sum256(binario)
	return hex.EncodeToString(s[:])
}

// FirmarHMAC / VerificarHMAC con clave compartida.
func FirmarHMAC(m Manifiesto, clave []byte) string {
	mac := hmac.New(sha256.New, clave)
	mac.Write(m.Canonico())
	return hex.EncodeToString(mac.Sum(nil))
}
func VerificarHMAC(m Manifiesto, clave []byte, firmaHex string) bool {
	esperada, err := hex.DecodeString(FirmarHMAC(m, clave))
	if err != nil {
		return false
	}
	recibida, err := hex.DecodeString(firmaHex)
	if err != nil {
		return false
	}
	return hmac.Equal(esperada, recibida)
}

// FirmarEd25519 / VerificarEd25519 con clave pública del editor.
func FirmarEd25519(m Manifiesto, privada ed25519.PrivateKey) string {
	return hex.EncodeToString(ed25519.Sign(privada, m.Canonico()))
}
func VerificarEd25519(m Manifiesto, publica ed25519.PublicKey, firmaHex string) bool {
	firma, err := hex.DecodeString(firmaHex)
	if err != nil || len(publica) != ed25519.PublicKeySize {
		return false
	}
	return ed25519.Verify(publica, m.Canonico(), firma)
}

// VerificarCarga es la compuerta del anfitrión antes de cargar el plásmido:
// hash del binario, no revocado, no expirado y permisos dentro de lo
// permitido por la política local.
func VerificarCarga(m Manifiesto, binario []byte, permisosPermitidos map[string]bool, ahora time.Time) error {
	if HashBinario(binario) != m.SHA256 {
		return errors.New("firma: hash del binario no cuadra con el manifiesto")
	}
	if m.Revocado {
		return errors.New("firma: plásmido revocado")
	}
	if !m.ExpiraEn.IsZero() && ahora.After(m.ExpiraEn) {
		return errors.New("firma: manifiesto expirado")
	}
	for _, p := range m.Permisos {
		if !permisosPermitidos[p] {
			return fmt.Errorf("firma: permiso no autorizado localmente: %s", p)
		}
	}
	return nil
}

// Serializar manifiesto firmado (JSON con firma) para distribuir.
type ManifiestoFirmado struct {
	Manifiesto Manifiesto `json:"manifiesto"`
	Algoritmo  string     `json:"algoritmo"` // "hmac-sha256" | "ed25519"
	Firma      string     `json:"firma"`
}

func (mf ManifiestoFirmado) JSON() ([]byte, error) { return json.MarshalIndent(mf, "", " ") }
func ParsearJSON(datos []byte) (ManifiestoFirmado, error) {
	var mf ManifiestoFirmado
	err := json.Unmarshal(datos, &mf)
	return mf, err
}
