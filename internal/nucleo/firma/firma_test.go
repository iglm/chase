package firma

import (
	"crypto/ed25519"
	"crypto/rand"
	"testing"
	"time"
)

func TestFirmasYCompuertaCarga(t *testing.T) {
	binario := []byte("wasm-falso")
	m := Manifiesto{Nombre: "ocr", Version: "1.0", SHA256: HashBinario(binario),
		Permisos: []string{"disco:lectura"}, Editor: "casa"}
	clave := []byte("secreto-compartido")
	f := FirmarHMAC(m, clave)
	if !VerificarHMAC(m, clave, f) {
		t.Fatal("hmac válido")
	}
	m2 := m
	m2.Permisos = []string{"red"}
	if VerificarHMAC(m2, clave, f) {
		t.Fatal("manifiesto alterado no debe verificar")
	}
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	fe := FirmarEd25519(m, priv)
	if !VerificarEd25519(m, pub, fe) || VerificarEd25519(m2, pub, fe) {
		t.Fatal("ed25519")
	}
	permitidos := map[string]bool{"disco:lectura": true}
	if err := VerificarCarga(m, binario, permitidos, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := VerificarCarga(m, []byte("otro"), permitidos, time.Now()); err == nil {
		t.Fatal("hash distinto debe bloquear carga")
	}
	if err := VerificarCarga(m2, binario, permitidos, time.Now()); err == nil {
		t.Fatal("permiso red no autorizado debe bloquear")
	}
	m3 := m
	m3.Revocado = true
	if err := VerificarCarga(m3, binario, permitidos, time.Now()); err == nil {
		t.Fatal("revocado debe bloquear")
	}
}
