// Paquete contrasenas: capacidad 85. PBKDF2-HMAC-SHA256 propio
// (formato modular verificable) y HOTP/TOTP RFC 4226/6238.
// Declarado: sin bcrypt/Argon2 (x/crypto); PBKDF2 con iteraciones
// altas es el sustituto stdlib. Nunca guardar contraseñas en claro.
package contrasenas

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"hash"
	"strconv"
	"strings"
	"time"
)

// IteracionesPorDefecto: recomendación OWASP 2023 para PBKDF2-SHA256.
const IteracionesPorDefecto = 600_000

// PBKDF2 deriva una clave (RFC 8018) con la función hash dada.
func PBKDF2(clave, sal []byte, iteraciones, largo int, h func() hash.Hash) []byte {
	prf := hmac.New(h, clave)
	hashLen := prf.Size()
	bloques := (largo + hashLen - 1) / hashLen
	var dk []byte
	for bloque := 1; bloque <= bloques; bloque++ {
		prf.Reset()
		prf.Write(sal)
		var buf [4]byte
		binary.BigEndian.PutUint32(buf[:], uint32(bloque))
		prf.Write(buf[:])
		u := prf.Sum(nil)
		t := append([]byte(nil), u...)
		for i := 1; i < iteraciones; i++ {
			prf.Reset()
			prf.Write(u)
			u = prf.Sum(nil)
			for j := range t {
				t[j] ^= u[j]
			}
		}
		dk = append(dk, t...)
	}
	return dk[:largo]
}

// HashContrasena produce "$pbkdf2-sha256$<iter>$<sal b64>$<hash b64>".
// iteraciones<=0 usa el valor por defecto. Sal aleatoria de 16 bytes.
func HashContrasena(contrasena string, iteraciones int) (string, error) {
	if contrasena == "" {
		return "", fmt.Errorf("contrasenas: contraseña vacía")
	}
	if iteraciones <= 0 {
		iteraciones = IteracionesPorDefecto
	}
	sal := make([]byte, 16)
	if _, err := rand.Read(sal); err != nil {
		return "", err
	}
	dk := PBKDF2([]byte(contrasena), sal, iteraciones, 32, sha256.New)
	return fmt.Sprintf("$pbkdf2-sha256$%d$%s$%s", iteraciones,
		base64.RawStdEncoding.EncodeToString(sal),
		base64.RawStdEncoding.EncodeToString(dk)), nil
}

// VerificarContrasena comprueba en tiempo constante contra el formato modular.
func VerificarContrasena(contrasena, almacenado string) bool {
	partes := strings.Split(almacenado, "$")
	if len(partes) != 5 || partes[1] != "pbkdf2-sha256" {
		return false
	}
	iter, err := strconv.Atoi(partes[2])
	if err != nil || iter <= 0 || iter > 10_000_000 {
		return false
	}
	sal, err1 := base64.RawStdEncoding.DecodeString(partes[3])
	esperado, err2 := base64.RawStdEncoding.DecodeString(partes[4])
	if err1 != nil || err2 != nil || len(esperado) == 0 {
		return false
	}
	dk := PBKDF2([]byte(contrasena), sal, iter, len(esperado), sha256.New)
	return subtle.ConstantTimeCompare(dk, esperado) == 1
}

// SecretoTOTP genera un secreto base32 de 20 bytes para apps autenticadoras.
func SecretoTOTP() (string, error) {
	b := make([]byte, 20)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b), nil
}

func decodificarSecreto(secretoBase32 string) ([]byte, error) {
	s := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(secretoBase32), " ", ""))
	if resto := len(s) % 8; resto != 0 {
		s += strings.Repeat("=", 8-resto)
	}
	return base32.StdEncoding.DecodeString(s)
}

// HOTP genera el código de un contador (RFC 4226, SHA-1, 6-8 dígitos).
func HOTP(secretoBase32 string, contador uint64, digitos int) (string, error) {
	clave, err := decodificarSecreto(secretoBase32)
	if err != nil {
		return "", fmt.Errorf("contrasenas: secreto base32 inválido: %w", err)
	}
	return hotp(clave, contador, digitos), nil
}

func hotp(clave []byte, contador uint64, digitos int) string {
	if digitos <= 0 {
		digitos = 6
	}
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], contador)
	m := hmac.New(sha1.New, clave)
	m.Write(buf[:])
	suma := m.Sum(nil)
	off := suma[len(suma)-1] & 0x0F
	valor := (uint32(suma[off])&0x7F)<<24 | uint32(suma[off+1])<<16 | uint32(suma[off+2])<<8 | uint32(suma[off+3])
	mod := uint32(1)
	for i := 0; i < digitos; i++ {
		mod *= 10
	}
	return fmt.Sprintf("%0*d", digitos, valor%mod)
}

// TOTP genera el código para un instante (paso 30 s por defecto si pasoS<=0).
func TOTP(secretoBase32 string, instante time.Time, pasoS int64, digitos int) (string, error) {
	if pasoS <= 0 {
		pasoS = 30
	}
	return HOTP(secretoBase32, uint64(instante.Unix()/pasoS), digitos)
}

// VerificarTOTP acepta el código del paso actual y ±ventana pasos.
func VerificarTOTP(secretoBase32, codigo string, instante time.Time, ventana int) bool {
	clave, err := decodificarSecreto(secretoBase32)
	if err != nil {
		return false
	}
	contador := instante.Unix() / 30
	for d := -ventana; d <= ventana; d++ {
		esperado := hotp(clave, uint64(contador+int64(d)), len(codigo))
		if subtle.ConstantTimeCompare([]byte(esperado), []byte(codigo)) == 1 {
			return true
		}
	}
	return false
}

// URLTOTP construye la URL otpauth:// para código QR de alta.
func URLTOTP(emisor, cuenta, secretoBase32 string) string {
	esc := func(s string) string {
		r := strings.NewReplacer(" ", "%20", ":", "%3A", "@", "%40")
		return r.Replace(s)
	}
	return fmt.Sprintf("otpauth://totp/%s:%s?secret=%s&issuer=%s&digits=6&period=30",
		esc(emisor), esc(cuenta), secretoBase32, esc(emisor))
}
