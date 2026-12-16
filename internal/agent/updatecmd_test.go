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
// necesito saber» — /update confirma corto, sin informe pegado;
// el informe de mejoras solo sale si lo pide.
func TestUpdateSoloActualizaSinInforme(t *testing.T) {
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
	for _, ban := range []string{"Informe de mejoras", "Carita Shih Tzu", "0 tokens", "SHA-256", ".prev"} {
		if strings.Contains(rep.Text, ban) {
			t.Errorf("/update contó de más %q:\n%s", ban, rep.Text)
		}
	}
	if rep.Input+rep.Output != 0 {
		t.Errorf("/update gastó tokens: %+v", rep)
	}

	// Al día: una sola línea, sin informe ni tag duplicado.
	tag = "v" + buildinfo.Version
	rep, err = a.Answer("/update", false)
	if err != nil {
		t.Fatal(err)
	}
	want := "Ya estás al día 🐶: Chase " + buildinfo.Version + "."
	if rep.Text != want {
		t.Fatalf("al día debe ser solo %q, salió:\n%s", want, rep.Text)
	}

	// El informe sigue disponible a demanda explícita.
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
