package updater

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// checksumFixture sirve por httptest el asset de esta plataforma y
// un SHA256SUMS.txt con el cuerpo/estado dados, deja un ejecutable
// "viejo" como destino y devuelve la Release y la ruta destino.
// Todos los casos de este archivo deben abortar antes de reemplazar:
// el éxito y el mismatch ya los cubren TestApplyTarGzChecksumOK y
// TestApplyChecksumMaloNoReemplaza.
func checksumFixture(t *testing.T, sumsBody string, sumsStatus int) (Release, string) {
	t.Helper()
	assetName, err := AssetName()
	if err != nil {
		t.Skipf("plataforma sin asset de release: %v", err)
	}
	assetData := makeTarGz(t, []byte("binario nuevo"))
	mux := http.NewServeMux()
	mux.HandleFunc("/assets/", func(w http.ResponseWriter, r *http.Request) {
		switch strings.TrimPrefix(r.URL.Path, "/assets/") {
		case assetName:
			_, _ = w.Write(assetData)
		case "SHA256SUMS.txt":
			if sumsStatus != http.StatusOK {
				w.WriteHeader(sumsStatus)
				return
			}
			_, _ = w.Write([]byte(sumsBody))
		default:
			http.NotFound(w, r)
		}
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	target := filepath.Join(t.TempDir(), binaryName())
	if err := os.WriteFile(target, []byte("binario viejo"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CHASE_UPDATE_TARGET", target)
	rel := Release{
		Tag:     "v999.0.0",
		Version: "999.0.0",
		Assets: map[string]string{
			assetName:        srv.URL + "/assets/" + assetName,
			"SHA256SUMS.txt": srv.URL + "/assets/SHA256SUMS.txt",
		},
	}
	return rel, target
}

func assertNoReemplaza(t *testing.T, rel Release, target string) {
	t.Helper()
	if err := Apply(context.Background(), rel); err == nil {
		t.Fatal("Apply instaló sin checksum válido")
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "binario viejo" {
		t.Errorf("ejecutable pisado sin verificar: %q", got)
	}
	if _, serr := os.Stat(target + ".prev"); !os.IsNotExist(serr) {
		t.Errorf("se creó .prev pese a no reemplazar (stat err=%v)", serr)
	}
}

// SHA256SUMS.txt ausente en la descarga (404): sin hash esperado no
// se baja ni se instala nada.
func TestApplySums404NoReemplaza(t *testing.T) {
	rel, target := checksumFixture(t, "", http.StatusNotFound)
	assertNoReemplaza(t, rel, target)
}

// El asset no aparece en SHA256SUMS.txt (solo otros archivos).
func TestApplyAssetAusenteEnSumsNoReemplaza(t *testing.T) {
	sums := fmt.Sprintf("%s  Chase.apk\n%s  chase-linux-amd64.deb\n",
		sha256Hex([]byte("apk")), sha256Hex([]byte("deb")))
	rel, target := checksumFixture(t, sums, http.StatusOK)
	assertNoReemplaza(t, rel, target)
}

// Formato malo: hash corto, hash no hexadecimal, nombre con ruta o
// con sufijo (no es la línea exacta) y duplicado contradictorio.
func TestApplySumsFormatoMaloNoReemplaza(t *testing.T) {
	assetName, err := AssetName()
	if err != nil {
		t.Skipf("plataforma sin asset de release: %v", err)
	}
	bueno := sha256Hex([]byte("lo que sea"))
	casos := map[string]string{
		"hash corto":          "abc123  " + assetName + "\n",
		"hash no hexadecimal": strings.Repeat("z", 64) + "  " + assetName + "\n",
		"nombre con ruta":     bueno + "  dist/" + assetName + "\n",
		"nombre con sufijo":   bueno + "  " + assetName + ".sig\n",
		"sums vacio":          "",
		"duplicado distinto":  bueno + "  " + assetName + "\n" + sha256Hex([]byte("otro")) + "  " + assetName + "\n",
		"linea con 3 campos":  bueno + "  " + assetName + " extra\n",
	}
	for nombre, sums := range casos {
		t.Run(nombre, func(t *testing.T) {
			rel, target := checksumFixture(t, sums, http.StatusOK)
			assertNoReemplaza(t, rel, target)
		})
	}
}

// La línea exacta con marcador binario "*" y hash en mayúsculas sí
// se acepta en el parseo (formato válido de sha256sum).
func TestParseChecksumsLineaExacta(t *testing.T) {
	hash := sha256Hex([]byte("asset"))
	sums := fmt.Sprintf("%s  Chase.apk\n%s *chase-linux-amd64.tar.gz\n",
		sha256Hex([]byte("apk")), strings.ToUpper(hash))
	got, err := parseChecksums([]byte(sums), "chase-linux-amd64.tar.gz")
	if err != nil {
		t.Fatalf("parseChecksums: %v", err)
	}
	if got != hash {
		t.Errorf("hash = %q, esperaba %q", got, hash)
	}
}
