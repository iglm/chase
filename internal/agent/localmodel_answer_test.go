package agent

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/localmodel"
	"github.com/iglm/chase/internal/model"
)

func fakeLocalModel(t *testing.T, ram float64) *Agent {
	t.Helper()
	oldDetect, oldInstall := localModelDetect, localModelInstall
	localModelDetect = func() localmodel.Hardware {
		return localmodel.Hardware{RAMGB: ram, CPUs: 4, OS: "linux", Arch: "amd64"}
	}
	localModelInstall = func(m localmodel.Model) (string, string, string, func(), error) {
		return "/tmp/modelos/" + m.File, "http://127.0.0.1:49152/v1", "Auxiliares locales propios: embeddings=nomic-embed-text-v1.5-q4km (descargado, 80 MB).", func() {}, nil
	}
	t.Cleanup(func() { localModelDetect, localModelInstall = oldDetect, oldInstall })
	env := filepath.Join(t.TempDir(), "chase.env")
	t.Setenv("CHASE_ENV_FILE", env)
	for _, k := range []string{"CHASE_PROVIDER", "CHASE_API_BASE", "CHASE_MODEL_CHEAP", "CHASE_MODEL_CONTEXT_TOKENS", "CHASE_LOCAL_MODEL_FILE", "CHASE_OFFLINE_BASE_URL", "CHASE_OFFLINE_MODEL_ID", "CHASE_OFFLINE_FALLBACK", "CHASE_OFFLINE_OFFER"} {
		t.Setenv(k, os.Getenv(k))
	}
	a := &Agent{Client: &model.Client{Provider: "custom", BaseURL: "https://api.example.com/v1", APIKey: "clave", Cheap: "glm-5.3-flash"}}
	fakeToolEchoModel(t, a, "modelo_local")
	fakeBase := a.Client.BaseURL
	localModelInstall = func(m localmodel.Model) (string, string, string, func(), error) {
		return "/tmp/modelos/" + m.File, fakeBase, "Auxiliares locales propios: embeddings=nomic-embed-text-v1.5-q4km (descargado, 80 MB).", func() {}, nil
	}
	return a
}

// Lucas 2026-12-16: desde Telegram Chase mandó a instalar Ollama.
// La pregunta debe recomendar según RAM y ofrecerse a hacerlo él,
// sin instrucciones de runtime externo y sin tocar la API.
func TestLocalModelQuestionRecommendsAndOffers(t *testing.T) {
	a := fakeLocalModel(t, 15)
	rep, err := a.Answer("¿cuál es el modelo local más adecuado para este equipo?", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "Granite 3.1 8B") || !strings.Contains(rep.Text, "descárgalo") {
		t.Fatalf("debe recomendar y ofrecerse: %s", rep.Text)
	}
	if strings.Contains(rep.Text, "Ollama") || strings.Contains(rep.Text, "Instalar un runtime") {
		t.Fatalf("nunca mandar a instalar runtime externo: %s", rep.Text)
	}
	if a.Client.Cheap != "glm-5.3-flash" {
		t.Fatal("preguntar no cambia el proveedor")
	}
	// «descárgalo» tras la oferta ejecuta y cambia en vivo.
	rep, err = a.Answer("descárgalo", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "Listo y probado") || a.Client.Cheap != "granite-3.1-8b-instruct" ||
		a.Client.BaseURL == "https://api.example.com/v1" || a.Client.APIKey != "" {
		t.Fatalf("debe quedar local en vivo: %s / %+v", rep.Text, a.Client)
	}
	b, _ := os.ReadFile(os.Getenv("CHASE_ENV_FILE"))
	if !strings.Contains(string(b), "CHASE_PROVIDER=llamacpp") ||
		!strings.Contains(string(b), "CHASE_LOCAL_MODEL_FILE=/tmp/modelos/") {
		t.Fatalf("debe persistir para reinicio: %s", b)
	}
}

func TestLocalModelDirectOrderInstalls(t *testing.T) {
	a := fakeLocalModel(t, 3)
	rep, err := a.Answer("usa un modelo local", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "Qwen2.5 0.5B") || a.Client.Cheap != "qwen2.5-0.5b-instruct" {
		t.Fatalf("orden directa instala el de su RAM: %s / %+v", rep.Text, a.Client)
	}
}

func TestLocalModelTooLittleRAMHonest(t *testing.T) {
	a := fakeLocalModel(t, 1)
	rep, err := a.Answer("quiero modelo local", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "muy poco") || a.Client.Cheap != "glm-5.3-flash" {
		t.Fatalf("RAM insuficiente honesto, sin cambios: %s", rep.Text)
	}
}

func TestIsLocalModelInstallCommand(t *testing.T) {
	if !IsLocalModelInstallCommand("descarga el modelo local") {
		t.Fatal("orden de descarga")
	}
	if IsLocalModelInstallCommand("¿cuál modelo local me sirve?") {
		t.Fatal("pregunta no es orden")
	}
}

// Regresión fallo en vivo 2026-12-16: recomendación -> reinicio/
// clon nuevo (pendiente solo en memoria se perdía) -> «descárgalo»
// no descargaba nada. La oferta persistida + la orden a secas
// deben ejecutar igual.
func TestDescargaloTrasReinicioYsinRecomendacion(t *testing.T) {
	a := fakeLocalModel(t, 15)
	dir := t.TempDir()
	a.LedgerPath = filepath.Join(dir, "ledger.jsonl")
	a.Cerebro = dir
	rep, err := a.Answer("¿cuál es el modelo local más adecuado para este equipo?", false)
	if err != nil || !strings.Contains(rep.Text, "descárgalo") {
		t.Fatalf("recomendación: %v %s", err, rep.Text)
	}
	// Agente nuevo, como tras reiniciar el servicio: sin memoria.
	b := fakeLocalModel(t, 15)
	b.LedgerPath = a.LedgerPath
	b.Cerebro = dir
	rep, err = b.Answer("descárgalo", false)
	if err != nil || !strings.Contains(rep.Text, "Listo y probado") ||
		b.Client.Cheap != "granite-3.1-8b-instruct" {
		t.Fatalf("descárgalo tras reinicio debe descargar: %v %s / %+v", err, rep.Text, b.Client)
	}
	// Sin recomendación previa, la frase exacta también descarga
	// el recomendado por RAM.
	c := fakeLocalModel(t, 15)
	c.LedgerPath = filepath.Join(t.TempDir(), "ledger.jsonl")
	rep, err = c.Answer("descárgalo", false)
	if err != nil || !strings.Contains(rep.Text, "Listo y probado") ||
		c.Client.Cheap != "granite-3.1-8b-instruct" {
		t.Fatalf("descárgalo sin recomendación: %v %s", err, rep.Text)
	}
	if !IsLocalModelInstallCommand("descárgalo") {
		t.Fatal("la frase exacta es orden de instalación (puerta dueño)")
	}
}

// Regresión fallo en vivo 2026-12-20: /api -> 1 dejó la oferta
// pendiente y «descárgalo» cayó en modelo-primero; el modelo no
// invocó modelo_local y respondió que no tenía terminal ni podía
// descargar. La confirmación exacta es orden formal del dueño:
// debe instalar sin llamar al modelo, y la consulta de progreso
// debe leer el estado real sin pasar por él.
func TestDescargaloNoDependeDeQueElModeloInvoqueHerramienta(t *testing.T) {
	a := fakeLocalModel(t, 15)
	dir := t.TempDir()
	a.LedgerPath = filepath.Join(dir, "ledger.jsonl")
	a.Cerebro = dir
	t.Setenv("CHASE_LOCAL_MODEL_DIR", dir)

	calls, installs := 0, 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		fmt.Fprint(w, `{"choices":[{"message":{"content":"No puedo ejecutar descargas reales desde aquí: no tengo acceso a tu terminal."}}],"usage":{"prompt_tokens":10,"completion_tokens":10}}`)
	}))
	defer srv.Close()
	a.Client.BaseURL = srv.URL
	a.Client.APIKey = "test"
	a.Client.Cheap = "modelo-que-no-invoca-herramientas"
	localModelInstall = func(m localmodel.Model) (string, string, string, func(), error) {
		installs++
		return "/tmp/modelos/" + m.File, srv.URL, "Auxiliares locales propios: embeddings=nomic-embed-text-v1.5-q4km (descargado, 80 MB).", func() {}, nil
	}

	a.pendingLocalModel = true
	a.saveLocalModelOffer("qwen2.5-1.5b-instruct")
	rep, err := a.Answer("descárgalo", false)
	if err != nil || calls != 0 || installs != 1 ||
		!strings.Contains(rep.Text, "Listo y probado") ||
		strings.Contains(rep.Text, "no tengo acceso a tu terminal") ||
		a.Client.Cheap != "granite-3.1-8b-instruct" {
		t.Fatalf("descárgalo debe ejecutar sin modelo: err=%v calls=%d installs=%d rep=%+v client=%+v", err, calls, installs, rep, a.Client)
	}

	writeDownloadState(dir, "descargando modelo Qwen2.5 1.5B", 50<<20, 100<<20, "")
	rep, err = a.Answer("¿cómo va la descarga?", false)
	if err != nil || calls != 0 || !strings.Contains(rep.Text, "50%") {
		t.Fatalf("progreso debe leerse del estado real sin modelo: err=%v calls=%d rep=%+v", err, calls, rep)
	}
}
