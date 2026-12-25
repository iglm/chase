package updater

// Firma Ed25519 de SHA256SUMS.txt (parche B3, M-398): diseño y
// verificador listos, activación pendiente de la clave del dueño.
//
// Hoy Apply verifica el SHA-256 del asset contra el
// SHA256SUMS.txt de la misma release: eso protege contra
// descargas corruptas, pero quien comprometa la release puede
// cambiar asset y sums a la vez. La firma Ed25519 con clave
// pública embebida en el binario cierra ese hueco: la clave
// privada vive fuera del repo (secreto de CI / custodia offline
// del dueño, nunca en el código) y firma SHA256SUMS.txt en cada
// release como asset SHA256SUMS.txt.sig (base64, una línea).
//
// Activación, en orden, sin romper a nadie:
//  1. El dueño genera el par Ed25519 fuera del repo y guarda la
//     privada como secreto de CI (CHASE_RELEASE_SIGNING_KEY) con
//     respaldo offline; la pública (64 hex) se embebe aquí en
//     releasePubKeyHex en un commit normal.
//  2. release.yml firma SHA256SUMS.txt y publica el .sig junto a
//     los assets (una release firmada conviviendo con clientes
//     viejos que lo ignoran).
//  3. La versión siguiente exige la firma en Apply: sin .sig o
//     con firma inválida no se instala nada (falla cerrado), y
//     knownAssetNames suma "SHA256SUMS.txt.sig".
//  4. Rotación: key_id en el .sig ("chase-root-AAAA") y dos
//     claves públicas embebidas (activa + respaldo) antes de
//     retirar la vieja; revocación publicando release firmada con
//     la de respaldo.
//
// Mientras releasePubKeyHex esté vacía, Apply omite la firma:
// en cuanto el dueño embeba la pública y publique SHA256SUMS.txt.sig,
// Apply la exige y falla cerrado sin tocar el binario. El verificador
// queda probado con claves de prueba generadas en el test.

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
)

// releasePubKeyHex es la clave pública Ed25519 de releases (64
// caracteres hex). Vacía a propósito hasta que el dueño genere
// el par y embeba la pública; la privada jamás entra al repo.
const releasePubKeyHex = ""

// verificarFirmaSums comprueba que sigB64 (contenido de
// SHA256SUMS.txt.sig) es la firma Ed25519 de sumsBytes bajo la
// clave pública pubHex. Falla cerrado ante clave o firma mal
// formadas: sin verificación no hay actualización.
func verificarFirmaSums(pubHex string, sumsBytes, sigB64 []byte) error {
	pub, err := hex.DecodeString(strings.TrimSpace(pubHex))
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return errors.New("clave pública de actualización inválida; no se instala nada")
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(sigB64)))
	if err != nil || len(sig) != ed25519.SignatureSize {
		return errors.New("firma SHA256SUMS.txt.sig mal formada; no se instala nada")
	}
	if !ed25519.Verify(ed25519.PublicKey(pub), sumsBytes, sig) {
		return errors.New("firma Ed25519 de SHA256SUMS.txt inválida; actualización abortada")
	}
	return nil
}
