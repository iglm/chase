package cripto

import (
	"bytes"
	"encoding/hex"
	"testing"
)

// Vectores del oráculo Python hashlib/hmac (ver paridad.py).
func TestHashYHMACParidad(t *testing.T) {
	if got := SHA256Hex([]byte("chase-oleada3")); got != "a2dbc0008eb0b5be5dcd4b5acfde8c655fdfe865446f2850c31eee8e23bfa24d" {
		t.Fatalf("sha256 %s", got)
	}
	if got := HMACSHA256([]byte("clave-fixture"), []byte("mensaje")); got != "39bed3b81538b8e93fd31c645efff26afbd8b8fa45a58d8c74f429d70d8f706d" {
		t.Fatalf("hmac %s", got)
	}
	if !VerificarHMAC([]byte("clave-fixture"), []byte("mensaje"), "39bed3b81538b8e93fd31c645efff26afbd8b8fa45a58d8c74f429d70d8f706d") {
		t.Fatal("verificar HMAC válido")
	}
	if VerificarHMAC([]byte("clave-fixture"), []byte("otro"), "39bed3b81538b8e93fd31c645efff26afbd8b8fa45a58d8c74f429d70d8f706d") {
		t.Fatal("HMAC de otro mensaje no debe verificar")
	}
	flujo, err := SHA256Flujo(bytes.NewReader([]byte("chase-oleada3")))
	if err != nil || flujo != SHA256Hex([]byte("chase-oleada3")) {
		t.Fatalf("flujo %s %v", flujo, err)
	}
}

func TestAESGCM(t *testing.T) {
	clave := bytes.Repeat([]byte{0x42}, 32) // fixture, no secreto real
	cifrado, err := CifrarAESGCM(clave, []byte("datos de campo"), []byte("lote-1"))
	if err != nil {
		t.Fatal(err)
	}
	claro, err := DescifrarAESGCM(clave, cifrado, []byte("lote-1"))
	if err != nil || string(claro) != "datos de campo" {
		t.Fatalf("descifrado %q %v", claro, err)
	}
	if _, err := DescifrarAESGCM(clave, cifrado, []byte("lote-2")); err == nil {
		t.Fatal("datos asociados distintos deben fallar")
	}
	alterado := append([]byte{}, cifrado...)
	alterado[len(alterado)-1] ^= 1
	if _, err := DescifrarAESGCM(clave, alterado, []byte("lote-1")); err == nil {
		t.Fatal("tag alterado debe fallar")
	}
	if _, err := CifrarAESGCM([]byte("corta"), []byte("x"), nil); err == nil {
		t.Fatal("clave corta debe fallar")
	}
}

func TestEd25519YHKDF(t *testing.T) {
	publica, privada, err := ParEd25519()
	if err != nil {
		t.Fatal(err)
	}
	firma, err := FirmarEd25519(privada, []byte("acta de cosecha"))
	if err != nil || !VerificarEd25519(publica, []byte("acta de cosecha"), firma) {
		t.Fatalf("firma no verifica: %v", err)
	}
	if VerificarEd25519(publica, []byte("acta alterada"), firma) {
		t.Fatal("firma de otro mensaje no debe verificar")
	}
	// HKDF RFC 5869 caso 1 (SHA-256): OKM conocido.
	ikm, _ := hex.DecodeString("0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b")
	sal, _ := hex.DecodeString("000102030405060708090a0b0c")
	info, _ := hex.DecodeString("f0f1f2f3f4f5f6f7f8f9")
	okm, err := DerivarHKDFSHA256(ikm, sal, info, 42)
	if err != nil {
		t.Fatal(err)
	}
	esperado := "3cb25f25faacd57a90434f64d0362f2a2d2d0a90cf1a5a4c5db02d56ecc4c5bf34007208d5b887185865"
	if hex.EncodeToString(okm) != esperado {
		t.Fatalf("hkdf %s", hex.EncodeToString(okm))
	}
}
