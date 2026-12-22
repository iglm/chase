package agent

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/model"
)

// Regresión Lucas 2026-12-20: /model listó 44 modelos de 7API,
// le dijo «/model <número>», respondió solo «42»
// (kimi-k3.1-pro) y ahí quedó. Tras listar, el número pelado,
// «fuerte 42» y el ID exacto deben aplicar y guardarse.
func TestModelNumeroPeladoTrasListar(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, "chase.env")
	t.Setenv("CHASE_ENV_FILE", envPath)

	// Catálogo falso de 44, con kimi-k3.1-pro en el 42, como el
	// caso real.
	var data strings.Builder
	data.WriteString(`{"data":[`)
	for i := 1; i <= 44; i++ {
		id := fmt.Sprintf("modelo-%02d", i)
		if i == 42 {
			id = "modelo-42-kimi-k3.1-pro" // orden alfabético del catálogo lo deja en el 42
		}
		if i > 1 {
			data.WriteString(",")
		}
		fmt.Fprintf(&data, `{"id":%q}`, id)
	}
	data.WriteString(`]}`)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(data.String()))
	}))
	defer srv.Close()

	newAgent := func() *Agent {
		return &Agent{
			Cerebro: dir, LedgerPath: filepath.Join(dir, "ledger.jsonl"),
			Client: &model.Client{Provider: "7api",
				BaseURL: "https://7api.st/v1", APIKey: "clave-de-prueba",
				Cheap: "glm-5.3-flash", Strong: "gpt-6.3-astra",
				HTTP: &http.Client{Transport: rewriteTransport{target: srv.URL}}},
		}
	}

	// Caso exacto: /model -> «42».
	a := newAgent()
	rep, err := a.AnswerInSession("telegram:1", "/model", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "42) modelo-42-kimi-k3.1-pro") ||
		!strings.Contains(rep.Text, "responde solo el número") {
		t.Fatalf("lista /model inesperada:\n%s", rep.Text)
	}
	rep, err = a.AnswerInSession("telegram:1", "42", false)
	if err != nil {
		t.Fatal(err)
	}
	if a.Client.Cheap != "modelo-42-kimi-k3.1-pro" ||
		!strings.Contains(rep.Text, "modelo diario = modelo-42-kimi-k3.1-pro") ||
		!strings.Contains(rep.Text, "sin reiniciar") {
		t.Fatalf("«42» pelado no aplicó: cheap=%s rep=%q", a.Client.Cheap, rep.Text)
	}
	if b, _ := os.ReadFile(envPath); !strings.Contains(string(b), "CHASE_MODEL_CHEAP=modelo-42-kimi-k3.1-pro") {
		t.Fatalf("no quedó guardado en chase.env: %s", b)
	}
	// Consumida la elección, otro «42» ya no secuestra.
	if a.esSeleccionPendiente("42") {
		t.Fatal("la elección pendiente debió consumirse al aplicar")
	}

	// «fuerte 42» tras listar pone el fuerte y no toca el diario.
	// Estado compartido fresco: la elección anterior ya manda
	// entre canales (modelo_estado.go) y este subcaso parte del
	// entorno, como un dueño que aún no eligió.
	t.Setenv("CHASE_MODEL_STATE", filepath.Join(dir, "estado-fuerte.json"))
	a = newAgent()
	if _, err := a.AnswerInSession("telegram:1", "/model", false); err != nil {
		t.Fatal(err)
	}
	rep, err = a.AnswerInSession("telegram:1", "fuerte 42", false)
	if err != nil {
		t.Fatal(err)
	}
	if a.Client.Strong != "modelo-42-kimi-k3.1-pro" || a.Client.Cheap != "glm-5.3-flash" ||
		!strings.Contains(rep.Text, "modelo fuerte = modelo-42-kimi-k3.1-pro") {
		t.Fatalf("«fuerte 42» no aplicó: strong=%s cheap=%s rep=%q",
			a.Client.Strong, a.Client.Cheap, rep.Text)
	}
	if b, _ := os.ReadFile(envPath); !strings.Contains(string(b), "CHASE_MODEL_STRONG=modelo-42-kimi-k3.1-pro") {
		t.Fatalf("fuerte no guardado: %s", b)
	}

	// ID exacto pelado tras listar.
	t.Setenv("CHASE_MODEL_STATE", filepath.Join(dir, "estado-id.json"))
	a = newAgent()
	if _, err := a.AnswerInSession("telegram:1", "/model", false); err != nil {
		t.Fatal(err)
	}
	rep, err = a.AnswerInSession("telegram:1", "modelo-42-kimi-k3.1-pro", false)
	if err != nil {
		t.Fatal(err)
	}
	if a.Client.Cheap != "modelo-42-kimi-k3.1-pro" {
		t.Fatalf("ID pelado no aplicó: cheap=%s rep=%q", a.Client.Cheap, rep.Text)
	}

	// Fuera de rango: dice el rango, no cambia nada y la
	// elección sigue viva para reintentar.
	t.Setenv("CHASE_MODEL_STATE", filepath.Join(dir, "estado-rango.json"))
	a = newAgent()
	if _, err := a.AnswerInSession("telegram:1", "/model", false); err != nil {
		t.Fatal(err)
	}
	rep, err = a.AnswerInSession("telegram:1", "99", false)
	if err != nil {
		t.Fatal(err)
	}
	if a.Client.Cheap != "glm-5.3-flash" || !strings.Contains(rep.Text, "1 a 44") {
		t.Fatalf("fuera de rango: cheap=%s rep=%q", a.Client.Cheap, rep.Text)
	}
	if _, err := a.AnswerInSession("telegram:1", "42", false); err != nil {
		t.Fatal(err)
	}
	if a.Client.Cheap != "modelo-42-kimi-k3.1-pro" {
		t.Fatalf("reintento tras fuera de rango no aplicó: %s", a.Client.Cheap)
	}

	// Sin lista pendiente, un número pelado no se secuestra; y
	// la elección de una sesión no la reclama otra sesión.
	t.Setenv("CHASE_MODEL_STATE", filepath.Join(dir, "estado-sesion.json"))
	a = newAgent()
	if a.esSeleccionPendiente("42") {
		t.Fatal("número sin lista pendiente secuestrado")
	}
	if _, err := a.AnswerInSession("telegram:1", "/model", false); err != nil {
		t.Fatal(err)
	}
	a.confirmID = identidadDesdeID("telegram:otra")
	if a.esSeleccionPendiente("42") {
		t.Fatal("otra sesión reclamó la elección pendiente")
	}
	a.confirmID = identidadDesdeID("telegram:1")
	if !a.esSeleccionPendiente("42") {
		t.Fatal("la sesión que listó debe poder reclamar el 42")
	}
}
