package contrasenas

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
	"time"
)

// Paridad Python hashlib.pbkdf2_hmac (ver paridad.py).
func TestPBKDF2Paridad(t *testing.T) {
	dk := PBKDF2([]byte("contrasena-fixture"), []byte("sal-fixture-1234"), 100000, 32, sha256.New)
	if hex.EncodeToString(dk) != "9fa98037294d3a9a0da33107ede410b6ddbb5a11b795f1b0438ede5dbd1b4980" {
		t.Fatalf("pbkdf2 %s", hex.EncodeToString(dk))
	}
}

func TestHashYVerificar(t *testing.T) {
	almacenado, err := HashContrasena("clave-de-prueba", 5000)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(almacenado, "$pbkdf2-sha256$5000$") {
		t.Fatalf("formato %s", almacenado)
	}
	if !VerificarContrasena("clave-de-prueba", almacenado) {
		t.Fatal("contraseña correcta no verifica")
	}
	if VerificarContrasena("otra-clave", almacenado) {
		t.Fatal("contraseña errónea verifica")
	}
	if VerificarContrasena("clave-de-prueba", "basura") {
		t.Fatal("formato basura verifica")
	}
}

// Vectores RFC 6238 (secreto ASCII "12345678901234567890", 8 dígitos).
func TestTOTPRFC6238(t *testing.T) {
	secreto := "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"
	casos := map[int64]string{59: "94287082", 1111111109: "07081804", 1234567890: "89005924"}
	for instante, esperado := range casos {
		codigo, err := TOTP(secreto, time.Unix(instante, 0), 30, 8)
		if err != nil || codigo != esperado {
			t.Fatalf("t=%d código %s != %s (%v)", instante, codigo, esperado, err)
		}
	}
	codigo6, _ := TOTP(secreto, time.Unix(59, 0), 30, 6)
	if !VerificarTOTP(secreto, codigo6, time.Unix(59, 0), 1) {
		t.Fatal("TOTP propio no verifica")
	}
	if VerificarTOTP(secreto, "000000", time.Unix(59, 0), 1) && codigo6 != "000000" {
		t.Fatal("TOTP erróneo verifica")
	}
	nuevo, err := SecretoTOTP()
	if err != nil || len(nuevo) != 32 {
		t.Fatalf("secreto %q %v", nuevo, err)
	}
	if url := URLTOTP("Chase", "lucas@ejemplo.co", nuevo); !strings.HasPrefix(url, "otpauth://totp/Chase:") {
		t.Fatalf("url %s", url)
	}
}
