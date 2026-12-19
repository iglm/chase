package agent

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/buildinfo"
)

// Lucas 2026-12-15: «simplemente si le digo /update se actualiza
// y ya». Corrección 2026-12-16: «sigue contándome cosas que no
// necesito saber», pero «informe mejoras dejarlo»: fuera tokens/
// checksum/respaldo, el informe de mejoras se queda en /update.
func TestUpdateSoloActualizaConInformeSinNarracion(t *testing.T) {
	var srv *httptest.Server
	tag := "v99.0.0"
	mux := http.NewServeMux()
	mux.HandleFunc("/latest", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"tag_name": tag,
			"html_url": srv.URL + "/release/" + tag,
			"body":     "# Chase 99.0.0\n\n- **Carita Shih Tzu** al iniciar.\n- **/update solo** actualiza.\n",
			"assets":   []map[string]string{},
		})
	})
	srv = httptest.NewServer(mux)
	defer srv.Close()
	t.Setenv("CHASE_UPDATE_API_URL", srv.URL+"/latest")
	t.Setenv("CHASE_UPDATE_TARGET", filepath.Join(t.TempDir(), "chase"))

	a := &Agent{LedgerPath: filepath.Join(t.TempDir(), "ledger.jsonl")}
	rep, err := a.Answer("/update", false)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rep.Text, "/update aplicar") {
		t.Fatalf("/update sigue pidiendo aplicar:\n%s", rep.Text)
	}
	if !strings.Contains(rep.Text, "No se aplicó la actualización") {
		t.Fatalf("/update no intentó actualizar:\n%s", rep.Text)
	}
	for _, want := range []string{"Informe de mejoras de v99.0.0", "Carita Shih Tzu"} {
		if !strings.Contains(rep.Text, want) {
			t.Errorf("informe de mejoras debe quedarse, falta %q:\n%s", want, rep.Text)
		}
	}
	for _, ban := range []string{"0 tokens", "SHA-256", ".prev"} {
		if strings.Contains(rep.Text, ban) {
			t.Errorf("/update contó de más %q:\n%s", ban, rep.Text)
		}
	}
	if rep.Input+rep.Output != 0 {
		t.Errorf("/update gastó tokens: %+v", rep)
	}

	// Al día: confirmación corta sin tag duplicado + informe.
	tag = "v" + buildinfo.Version
	rep, err = a.Answer("/update", false)
	if err != nil {
		t.Fatal(err)
	}
	want := "Ya estás al día 🐶: Chase " + buildinfo.Version + "."
	if !strings.HasPrefix(rep.Text, want) || !strings.Contains(rep.Text, "Informe de mejoras") {
		t.Fatalf("al día debe empezar %q y traer informe, salió:\n%s", want, rep.Text)
	}
	if strings.Contains(rep.Text, "("+tag+")") || strings.Contains(rep.Text, "Nada que actualizar") {
		t.Fatalf("al día con narración innecesaria:\n%s", rep.Text)
	}

	// El informe también sale a demanda explícita.
	fakeNaturalModel(t, a)
	rep, err = a.Answer("informe de mejoras", false)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Informe de mejoras", "Carita Shih Tzu"} {
		if !strings.Contains(rep.Text, want) {
			t.Errorf("informe a demanda sin %q:\n%s", want, rep.Text)
		}
	}
}
