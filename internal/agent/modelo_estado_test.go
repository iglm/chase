package agent

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/iglm/chase/internal/model"
)

// Regresión Lucas 2026-12-22 12:59: escribió «gpt-6.3-astra» en
// Telegram, Chase anunció «guardado en chase.env y activo desde
// ya, sin reiniciar» y /model lo marcaba diario y fuerte, pero la
// respuesta siguiente llamó glm-5.3-flash (el modelo del entorno
// de systemd) y el aviso de respaldo nombró ese como principal.
// Raíz: cada canal es un proceso con su cliente en memoria y la
// elección se guardaba en ./chase.env relativo a cada servicio,
// que el arranque nunca manda sobre el entorno. La elección debe
// mandar en la llamada siguiente de TODOS los canales y tras
// reiniciar, no solo anunciarse.
func TestEleccionModeloMandaEntreCanalesYReinicio(t *testing.T) {
	dir := t.TempDir()
	estado := filepath.Join(dir, "estado-compartido", "modelo-actual.json")
	t.Setenv("CHASE_MODEL_STATE", estado)
	t.Setenv("CHASE_ENV_FILE", filepath.Join(dir, "chase.env"))

	// API falsa que registra qué modelo recibe cada llamada.
	var mu sync.Mutex
	var recibidos []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var req struct {
			Model string `json:"model"`
		}
		_ = json.Unmarshal(body, &req)
		mu.Lock()
		recibidos = append(recibidos, req.Model)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}],"usage":{"prompt_tokens":3,"completion_tokens":1}}`))
	}))
	defer srv.Close()

	// Cada canal nace como en el servidor: entorno con glm diario
	// y deepseek fuerte, proceso y cliente propios.
	nuevoCanal := func(nombre string) *Agent {
		d := filepath.Join(dir, nombre)
		_ = os.MkdirAll(d, 0o700)
		return &Agent{
			Cerebro: d, LedgerPath: filepath.Join(d, "ledger.jsonl"),
			Client: &model.Client{Provider: "7api",
				BaseURL: "https://7api.st/v1", APIKey: "clave-de-prueba",
				Cheap: "glm-5.3-flash", Strong: "deepseek-v4.1-flash-1017-hq",
				HTTP: &http.Client{Transport: rewriteTransport{target: srv.URL}}},
		}
	}

	telegram := nuevoCanal("telegram")
	api := nuevoCanal("api")

	// Lucas elige por nombre exacto, diario y fuerte.
	rep, err := telegram.AnswerInSession("telegram:1", "/model gpt-6.3-astra", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "modelo diario = gpt-6.3-astra") ||
		!strings.Contains(rep.Text, "todos los canales") {
		t.Fatalf("elección diario no anunciada como compartida: %q", rep.Text)
	}
	if _, err := telegram.AnswerInSession("telegram:1", "/model fuerte gpt-6.3-astra", false); err != nil {
		t.Fatal(err)
	}

	// El otro canal, sin reiniciar: /model muestra el efectivo
	// escogido (no el de su entorno) y la llamada siguiente lo
	// recibe de verdad.
	rep, err = api.AnswerInSession("api:1", "/model actual", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "Diario: gpt-6.3-astra") ||
		!strings.Contains(rep.Text, "Fuerte: gpt-6.3-astra") ||
		!strings.Contains(rep.Text, "elección guardada") {
		t.Fatalf("/model actual en otro canal no muestra el efectivo escogido:\n%s", rep.Text)
	}
	if _, err := api.AnswerInSession("api:1", "Responde solo: ok", false); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	ultimo := ""
	if len(recibidos) > 0 {
		ultimo = recibidos[len(recibidos)-1]
	}
	mu.Unlock()
	if ultimo != "gpt-6.3-astra" {
		t.Fatalf("la llamada siguiente en otro canal recibió %q, no el escogido gpt-6.3-astra (recibidos=%v)", ultimo, recibidos)
	}

	// Reinicio del servicio (proceso nuevo, entorno glm otra
	// vez): la elección sigue mandando.
	reiniciado := nuevoCanal("telegram-reiniciado")
	reiniciado.refrescarEleccionModelo()
	if reiniciado.Client.Cheap != "gpt-6.3-astra" || reiniciado.Client.Strong != "gpt-6.3-astra" {
		t.Fatalf("tras reiniciar volvió el entorno: diario=%s fuerte=%s",
			reiniciado.Client.Cheap, reiniciado.Client.Strong)
	}

	// /status muestra el efectivo y su fuente.
	rep, err = reiniciado.AnswerInSession("telegram:1", "/status", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "Modelo diario: gpt-6.3-astra") ||
		!strings.Contains(rep.Text, "elección guardada") {
		t.Fatalf("/status no muestra efectivo+fuente:\n%s", rep.Text)
	}
}

// Una elección guardada para otra base no se aplica a ciegas:
// se ignora y /model lo declara.
func TestEleccionModeloDeOtraBaseSeIgnoraDeclarada(t *testing.T) {
	dir := t.TempDir()
	estado := filepath.Join(dir, "modelo-actual.json")
	t.Setenv("CHASE_MODEL_STATE", estado)
	_ = os.WriteFile(estado, []byte(`{"diario":"modelo-ajeno","base_host":"otra.api.example"}`), 0o600)
	a := &Agent{
		Cerebro: dir, LedgerPath: filepath.Join(dir, "ledger.jsonl"),
		Client: &model.Client{Provider: "7api", BaseURL: "https://7api.st/v1",
			APIKey: "clave-de-prueba", Cheap: "glm-5.3-flash"},
	}
	a.refrescarEleccionModelo()
	if a.Client.Cheap != "glm-5.3-flash" {
		t.Fatalf("elección de otra base se aplicó: %s", a.Client.Cheap)
	}
	if !strings.Contains(a.fuenteModeloLinea(), "otra.api.example") {
		t.Fatalf("la ignorada no se declara: %q", a.fuenteModeloLinea())
	}
}
