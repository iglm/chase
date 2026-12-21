// Paquete cripto: capacidad 84. Primitivas aplicadas con stdlib:
// SHA-256/512, HMAC, AES-256-GCM (cifrado autenticado) y Ed25519.
// No es gestión de claves: quien llama custodia claves y nonces.
package cripto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"io"
)

// SHA256Hex devuelve el hash SHA-256 en hexadecimal.
func SHA256Hex(datos []byte) string {
	s := sha256.Sum256(datos)
	return hex.EncodeToString(s[:])
}

// SHA512Hex devuelve el hash SHA-512 en hexadecimal.
func SHA512Hex(datos []byte) string {
	s := sha512.Sum512(datos)
	return hex.EncodeToString(s[:])
}

// SHA256Flujo hashea un flujo sin cargarlo en memoria.
func SHA256Flujo(r io.Reader) (string, error) {
	h := sha256.New()
	if _, err := io.Copy(h, r); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// HMACSHA256 devuelve HMAC-SHA-256 en hexadecimal.
func HMACSHA256(clave, mensaje []byte) string {
	m := hmac.New(sha256.New, clave)
	m.Write(mensaje)
	return hex.EncodeToString(m.Sum(nil))
}

// VerificarHMAC compara en tiempo constante contra el hex esperado.
func VerificarHMAC(clave, mensaje []byte, esperadoHex string) bool {
	esperado, err := hex.DecodeString(esperadoHex)
	if err != nil {
		return false
	}
	m := hmac.New(sha256.New, clave)
	m.Write(mensaje)
	return hmac.Equal(m.Sum(nil), esperado)
}

// IgualConstante compara dos secretos en tiempo constante.
func IgualConstante(a, b []byte) bool {
	return subtle.ConstantTimeCompare(a, b) == 1
}

// GenerarClaveAES256 crea una clave aleatoria de 32 bytes (crypto/rand).
func GenerarClaveAES256() ([]byte, error) {
	clave := make([]byte, 32)
	_, err := rand.Read(clave)
	return clave, err
}

func gcm(clave []byte) (cipher.AEAD, error) {
	if len(clave) != 16 && len(clave) != 24 && len(clave) != 32 {
		return nil, fmt.Errorf("cripto: clave AES debe tener 16/24/32 bytes, tiene %d", len(clave))
	}
	bloque, err := aes.NewCipher(clave)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(bloque)
}

// CifrarAESGCM cifra con AES-GCM y nonce aleatorio; la salida es nonce||cifrado||tag.
// datosAsociados se autentican sin cifrarse (puede ser nil).
func CifrarAESGCM(clave, claro, datosAsociados []byte) ([]byte, error) {
	a, err := gcm(clave)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, a.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return a.Seal(nonce, nonce, claro, datosAsociados), nil
}

// DescifrarAESGCM invierte CifrarAESGCM; falla si clave, tag o datos asociados no cuadran.
func DescifrarAESGCM(clave, cifrado, datosAsociados []byte) ([]byte, error) {
	a, err := gcm(clave)
	if err != nil {
		return nil, err
	}
	if len(cifrado) < a.NonceSize() {
		return nil, fmt.Errorf("cripto: cifrado demasiado corto")
	}
	claro, err := a.Open(nil, cifrado[:a.NonceSize()], cifrado[a.NonceSize():], datosAsociados)
	if err != nil {
		return nil, fmt.Errorf("cripto: descifrado/autenticación falló: %w", err)
	}
	return claro, nil
}

// ParEd25519 genera un par de claves de firma Ed25519.
func ParEd25519() (publica ed25519.PublicKey, privada ed25519.PrivateKey, err error) {
	return ed25519.GenerateKey(rand.Reader)
}

// FirmarEd25519 firma el mensaje.
func FirmarEd25519(privada ed25519.PrivateKey, mensaje []byte) ([]byte, error) {
	if len(privada) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("cripto: clave privada Ed25519 inválida")
	}
	return ed25519.Sign(privada, mensaje), nil
}

// VerificarEd25519 comprueba una firma.
func VerificarEd25519(publica ed25519.PublicKey, mensaje, firma []byte) bool {
	if len(publica) != ed25519.PublicKeySize {
		return false
	}
	return ed25519.Verify(publica, mensaje, firma)
}

// DerivarHKDFSHA256 implementa HKDF (RFC 5869) con SHA-256, sin x/crypto.
func DerivarHKDFSHA256(secreto, sal, info []byte, largo int) ([]byte, error) {
	if largo <= 0 || largo > 255*32 {
		return nil, fmt.Errorf("cripto: largo HKDF fuera de rango %d", largo)
	}
	if sal == nil {
		sal = make([]byte, 32)
	}
	extraer := hmac.New(sha256.New, sal)
	extraer.Write(secreto)
	prk := extraer.Sum(nil)
	var out, t []byte
	for i := byte(1); len(out) < largo; i++ {
		h := hmac.New(sha256.New, prk)
		h.Write(t)
		h.Write(info)
		h.Write([]byte{i})
		t = h.Sum(nil)
		out = append(out, t...)
	}
	return out[:largo], nil
}
