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

// Regresión Lucas 2026-12-15: «simplemente si le digo /update se
// actualiza y ya» — nada de «/update aplicar» — y al actualizar
// muestra un informe pequeño de mejoras.
func TestUpdateSoloActualizaConInforme(t *testing.T) {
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
	// Nunca tocar el ejecutable real del test.
	t.Setenv("CHASE_UPDATE_TARGET", filepath.Join(t.TempDir(), "chase"))

	a := &Agent{LedgerPath: filepath.Join(t.TempDir(), "ledger.jsonl")}
	rep, err := a.Answer("/update", false)
	if err != nil {
		t.Fatal(err)
	}
	// Sin asset en la release falsa, Apply falla limpio: lo que se
	// prueba es que /update a secas intentó aplicar (antes solo
	// avisaba y pedía «/update aplicar») y que trae el informe.
	if strings.Contains(rep.Text, "/update aplicar") {
		t.Fatalf("/update sigue pidiendo aplicar:\n%s", rep.Text)
	}
	if !strings.Contains(rep.Text, "No se aplicó la actualización") {
		t.Fatalf("/update no intentó actualizar:\n%s", rep.Text)
	}
	for _, want := range []string{"Informe de mejoras de v99.0.0", "Carita Shih Tzu", "/update solo"} {
		if !strings.Contains(rep.Text, want) {
			t.Errorf("sin %q en la respuesta:\n%s", want, rep.Text)
		}
	}
	if rep.Input+rep.Output != 0 {
		t.Errorf("/update gastó tokens: %+v", rep)
	}

	// Al día: /update también muestra el informe de la versión.
	tag = "v" + buildinfo.Version
	rep, err = a.Answer("/update", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "Ya estás al día") ||
		!strings.Contains(rep.Text, "Informe de mejoras") {
		t.Fatalf("al día sin informe:\n%s", rep.Text)
	}
}
