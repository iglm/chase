package updater

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"testing"
)

// B3 (M-398): el verificador Ed25519 acepta la firma buena y
// rechaza sums alterados, firma de otra clave y formatos rotos.
// La clave es de prueba, generada aquí; ninguna privada real
// vive en el repo.
func TestVerificarFirmaSums(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	sums := []byte("abc123  chase-linux-amd64.tar.gz\n")
	sig := base64.StdEncoding.EncodeToString(ed25519.Sign(priv, sums))
	pubHex := hex.EncodeToString(pub)
	if err := verificarFirmaSums(pubHex, sums, []byte(sig+"\n")); err != nil {
		t.Fatalf("firma válida rechazada: %v", err)
	}
	if err := verificarFirmaSums(pubHex, []byte("def456  chase-linux-amd64.tar.gz\n"), []byte(sig)); err == nil {
		t.Fatal("sums alterados debían rechazarse")
	}
	otraPub, _, _ := ed25519.GenerateKey(rand.Reader)
	if err := verificarFirmaSums(hex.EncodeToString(otraPub), sums, []byte(sig)); err == nil {
		t.Fatal("firma de otra clave debía rechazarse")
	}
	for _, tc := range []struct{ pub, sig string }{
		{"", sig}, {"zz", sig}, {pubHex, ""}, {pubHex, "no-base64!!"}, {pubHex, base64.StdEncoding.EncodeToString([]byte("corta"))},
	} {
		if err := verificarFirmaSums(tc.pub, sums, []byte(tc.sig)); err == nil {
			t.Fatalf("pub=%q sig=%q debía fallar cerrado", tc.pub, tc.sig)
		}
	}
	// La clave embebida sigue vacía hasta la activación del dueño:
	// si alguien la rellena, este test obliga a actualizar el
	// diseño y a exigir la firma en Apply en el mismo cambio.
	if releasePubKeyHex != "" {
		t.Fatal("releasePubKeyHex ya no está vacía: activa la exigencia en Apply y actualiza docs/diseno-firma-ed25519-updater.md")
	}
}
