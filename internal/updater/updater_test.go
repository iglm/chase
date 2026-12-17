package updater

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/buildinfo"
)

// makeTarGz arma un asset como el de la release: chase/chase con el
// contenido dado, más un README que debe ignorarse.
func makeTarGz(t *testing.T, binary []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, data := range map[string][]byte{
		"chase/README.md":           []byte("readme"),
		"chase/" + binaryName():     binary,
		"chase/examples/otro/chase": []byte("no soy el binario"),
	} {
		hdr := &tar.Header{Name: name, Mode: 0o755, Size: int64(len(data)), Typeflag: tar.TypeReg}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// releaseServer sirve /latest como la API de GitHub y los assets en
// /assets/<nombre>, con el SHA256SUMS.txt calculado sobre assetData
// (o corrupto si sumsHash no es "").
func releaseServer(t *testing.T, tag string, assetData []byte, sumsHash string) (*httptest.Server, string) {
	t.Helper()
	assetName, err := AssetName()
	if err != nil {
		t.Skipf("plataforma sin asset de release: %v", err)
	}
	if sumsHash == "" {
		sumsHash = sha256Hex(assetData)
	}
	sums := fmt.Sprintf("%s  %s\n%s  Chase.apk\n", sumsHash, assetName, sha256Hex([]byte("apk")))
	var srv *httptest.Server
	mux := http.NewServeMux()
	mux.HandleFunc("/latest", func(w http.ResponseWriter, r *http.Request) {
		payload := map[string]any{
			"tag_name": tag,
			"html_url": srv.URL + "/release/" + tag,
			"body":     "Notas de la versión " + tag,
			"assets": []map[string]string{
				{"name": assetName, "browser_download_url": srv.URL + "/assets/" + assetName},
				{"name": "SHA256SUMS.txt", "browser_download_url": srv.URL + "/assets/SHA256SUMS.txt"},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload)
	})
	mux.HandleFunc("/assets/", func(w http.ResponseWriter, r *http.Request) {
		switch strings.TrimPrefix(r.URL.Path, "/assets/") {
		case assetName:
			_, _ = w.Write(assetData)
		case "SHA256SUMS.txt":
			_, _ = w.Write([]byte(sums))
		default:
			http.NotFound(w, r)
		}
	})
	srv = httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, assetName
}

func TestCheckNuevaVersion(t *testing.T) {
	// Una versión mayor que la que corre, sea cual sea.
	core, _, err := parseSemver(buildinfo.Version)
	if err != nil {
		t.Fatalf("buildinfo.Version no es semver: %v", err)
	}
	nueva := fmt.Sprintf("v%d.%d.0", core[0], core[1]+1)
	srv, assetName := releaseServer(t, nueva, makeTarGz(t, []byte("nuevo")), "")
	t.Setenv("CHASE_UPDATE_API_URL", srv.URL+"/latest")

	rel, available, err := Check(context.Background())
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if !available {
		t.Errorf("available=false para %s corriendo %s", nueva, buildinfo.Version)
	}
	if rel.Tag != nueva || rel.Version != strings.TrimPrefix(nueva, "v") {
		t.Errorf("Tag/Version = %q/%q, esperaba %q/%q", rel.Tag, rel.Version, nueva, strings.TrimPrefix(nueva, "v"))
	}
	if rel.URL != srv.URL+"/release/"+nueva {
		t.Errorf("URL = %q", rel.URL)
	}
	if rel.Assets[assetName] != srv.URL+"/assets/"+assetName {
		t.Errorf("Assets[%q] = %q", assetName, rel.Assets[assetName])
	}
	if rel.Assets["SHA256SUMS.txt"] == "" {
		t.Errorf("falta SHA256SUMS.txt en Assets: %v", rel.Assets)
	}
	if !strings.Contains(rel.Notes, nueva) {
		t.Errorf("Notes = %q", rel.Notes)
	}
}

func TestCheckMismaVersionNoDisponible(t *testing.T) {
	srv, _ := releaseServer(t, "v"+buildinfo.Version, makeTarGz(t, []byte("x")), "")
	t.Setenv("CHASE_UPDATE_API_URL", srv.URL+"/latest")

	_, available, err := Check(context.Background())
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if available {
		t.Errorf("available=true con la misma versión %s", buildinfo.Version)
	}
}

func TestCheckRechazaHTTPFueraDeLocalhost(t *testing.T) {
	t.Setenv("CHASE_UPDATE_API_URL", "http://example.com/releases/latest")
	if _, _, err := Check(context.Background()); err == nil {
		t.Fatal("Check aceptó http fuera de localhost")
	}
}

func TestCompareSemver(t *testing.T) {
	casos := []struct {
		a, b string
		want int
	}{
		{"v1.2.3", "1.2.3", 0},
		{"1.2.4", "1.2.3", 1},
		{"1.2.3", "1.3.0", -1},
		{"2.0.0", "1.9.9", 1},
		{"1.0", "1.0.0", 0},
		{"1.0.0-alpha", "1.0.0", -1},
		{"1.0.0-alpha", "1.0.0-alpha.1", -1},
		{"1.0.0-alpha.1", "1.0.0-alpha.beta", -1},
		{"1.0.0-alpha.beta", "1.0.0-beta", -1},
		{"1.0.0-beta", "1.0.0-beta.2", -1},
		{"1.0.0-beta.2", "1.0.0-beta.11", -1},
		{"1.0.0-beta.11", "1.0.0-rc.1", -1},
		{"1.0.0-rc.1", "1.0.0", -1},
		{"1.0.0+build.5", "1.0.0", 0},
	}
	for _, c := range casos {
		got, err := Compare(c.a, c.b)
		if err != nil {
			t.Errorf("Compare(%q,%q): %v", c.a, c.b, err)
			continue
		}
		if got != c.want {
			t.Errorf("Compare(%q,%q) = %d, esperaba %d", c.a, c.b, got, c.want)
		}
	}
	if _, err := Compare("no-es-version", "1.0.0"); err == nil {
		t.Error("Compare aceptó una versión inválida")
	}
}

func TestPeriodicDueYRecordCheck(t *testing.T) {
	statePath := filepath.Join(t.TempDir(), "sub", "update-state.json")

	due, err := PeriodicDue(statePath, 24*time.Hour)
	if err != nil || !due {
		t.Fatalf("sin estado previo: due=%v err=%v, esperaba true/nil", due, err)
	}

	if err := RecordCheck(statePath, "v0.11.0"); err != nil {
		t.Fatalf("RecordCheck: %v", err)
	}
	info, err := os.Stat(statePath)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("permisos del estado = %o, esperaba 600", info.Mode().Perm())
	}
	data, err := os.ReadFile(statePath)
	if err != nil {
		t.Fatal(err)
	}
	var st map[string]any
	if err := json.Unmarshal(data, &st); err != nil {
		t.Fatalf("estado no es JSON: %v (%s)", err, data)
	}
	if st["version"] != "0.11.0" || st["last_check"] == nil {
		t.Errorf("estado inesperado: %s", data)
	}

	due, err = PeriodicDue(statePath, 24*time.Hour)
	if err != nil || due {
		t.Errorf("recién comprobado: due=%v err=%v, esperaba false/nil", due, err)
	}
	due, err = PeriodicDue(statePath, 0)
	if err != nil || !due {
		t.Errorf("intervalo 0: due=%v err=%v, esperaba true/nil", due, err)
	}

	// Estado viejo: vencido.
	viejo := fmt.Sprintf(`{"schema_version":1,"last_check":%q,"version":"0.10.0"}`,
		time.Now().Add(-48*time.Hour).UTC().Format(time.RFC3339))
	if err := os.WriteFile(statePath, []byte(viejo), 0o600); err != nil {
		t.Fatal(err)
	}
	due, err = PeriodicDue(statePath, 24*time.Hour)
	if err != nil || !due {
		t.Errorf("estado de hace 48h: due=%v err=%v, esperaba true/nil", due, err)
	}

	// Estado dañado: no bloquea, toca comprobar.
	if err := os.WriteFile(statePath, []byte("{roto"), 0o600); err != nil {
		t.Fatal(err)
	}
	due, err = PeriodicDue(statePath, 24*time.Hour)
	if err != nil || !due {
		t.Errorf("estado dañado: due=%v err=%v, esperaba true/nil", due, err)
	}
}

// applyFixture deja un ejecutable "viejo" en un directorio temporal,
// apunta CHASE_UPDATE_TARGET ahí y devuelve la Release servida por
// httptest con el asset dado.
func applyFixture(t *testing.T, assetData []byte, sumsHash string) (Release, string) {
	t.Helper()
	srv, assetName := releaseServer(t, "v999.0.0", assetData, sumsHash)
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

func TestApplyTarGzChecksumOK(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("en Windows el asset es zip; el tar.gz se cubre en Unix")
	}
	nuevo := []byte("binario nuevo de Chase")
	rel, target := applyFixture(t, makeTarGz(t, nuevo), "")

	if err := Apply(context.Background(), rel); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, nuevo) {
		t.Errorf("ejecutable = %q, esperaba %q", got, nuevo)
	}
	info, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o755 {
		t.Errorf("permisos del binario nuevo = %o, esperaba 755", info.Mode().Perm())
	}
	prev, err := os.ReadFile(target + ".prev")
	if err != nil {
		t.Fatalf("respaldo .prev: %v", err)
	}
	if string(prev) != "binario viejo" {
		t.Errorf(".prev = %q, esperaba el binario viejo", prev)
	}
	// Sin temporales olvidados en el directorio.
	entries, err := os.ReadDir(filepath.Dir(target))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".chase-") {
			t.Errorf("temporal olvidado: %s", e.Name())
		}
	}
}

func TestApplyChecksumMaloNoReemplaza(t *testing.T) {
	rel, target := applyFixture(t, makeTarGz(t, []byte("binario nuevo")),
		sha256Hex([]byte("otra cosa")))

	err := Apply(context.Background(), rel)
	if err == nil {
		t.Fatal("Apply aceptó un checksum que no coincide")
	}
	if !strings.Contains(err.Error(), "SHA-256") {
		t.Errorf("error poco claro: %v", err)
	}
	got, rerr := os.ReadFile(target)
	if rerr != nil {
		t.Fatal(rerr)
	}
	if string(got) != "binario viejo" {
		t.Errorf("ejecutable pisado pese al checksum malo: %q", got)
	}
	if _, serr := os.Stat(target + ".prev"); !os.IsNotExist(serr) {
		t.Errorf("se creó .prev pese a no reemplazar (stat err=%v)", serr)
	}
}

func TestApplySinChecksumsNoInstala(t *testing.T) {
	rel, target := applyFixture(t, makeTarGz(t, []byte("nuevo")), "")
	delete(rel.Assets, "SHA256SUMS.txt")
	if err := Apply(context.Background(), rel); err == nil {
		t.Fatal("Apply instaló sin SHA256SUMS.txt")
	}
	got, _ := os.ReadFile(target)
	if string(got) != "binario viejo" {
		t.Errorf("ejecutable pisado sin checksums: %q", got)
	}
}

// La extracción zip (asset de Windows) se prueba directo, porque en
// Unix Apply nunca elige el asset .zip.
func TestExtractBinaryZip(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, data := range map[string][]byte{
		"chase/README.md":       []byte("readme"),
		"chase/" + binaryName(): []byte("binario zip"),
	} {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(t.TempDir(), "chase-windows-amd64.zip")
	if err := os.WriteFile(archive, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := extractBinary(archive, "chase-windows-amd64.zip", &out); err != nil {
		t.Fatalf("extractBinary zip: %v", err)
	}
	if out.String() != "binario zip" {
		t.Errorf("extraído = %q, esperaba %q", out.String(), "binario zip")
	}
}

func TestCheckFallback403SinAPI(t *testing.T) {
	core, _, err := parseSemver(buildinfo.Version)
	if err != nil {
		t.Fatal(err)
	}
	nueva := fmt.Sprintf("v%d.%d.0", core[0], core[1]+1)
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/iglm/chase/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden) // límite API pública
	})
	mux.HandleFunc("/iglm/chase/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/iglm/chase/releases/tag/"+nueva, http.StatusFound)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	t.Setenv("CHASE_UPDATE_API_URL", srv.URL+"/repos/iglm/chase/releases/latest")
	rel, available, err := Check(context.Background())
	if err != nil {
		t.Fatalf("Check con 403: %v", err)
	}
	if !available || rel.Tag != nueva {
		t.Fatalf("rel=%+v available=%v", rel, available)
	}
	want := srv.URL + "/iglm/chase/releases/download/" + nueva + "/SHA256SUMS.txt"
	if rel.Assets["SHA256SUMS.txt"] != want {
		t.Errorf("sums=%q want %q", rel.Assets["SHA256SUMS.txt"], want)
	}
	if rel.Assets["chase-windows-amd64.zip"] == "" {
		t.Errorf("falta asset windows: %v", rel.Assets)
	}
}
