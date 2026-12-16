package agent

import (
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
	localModelInstall = func(m localmodel.Model) (string, string, func(), error) {
		return "/tmp/modelos/" + m.File, "http://127.0.0.1:49152/v1", func() {}, nil
	}
	t.Cleanup(func() { localModelDetect, localModelInstall = oldDetect, oldInstall })
	env := filepath.Join(t.TempDir(), "chase.env")
	t.Setenv("CHASE_ENV_FILE", env)
	return &Agent{Client: &model.Client{Provider: "custom", BaseURL: "https://api.example.com/v1", APIKey: "clave", Cheap: "glm-5.3-flash"}}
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
	if !strings.Contains(rep.Text, "Qwen2.5 1.5B") || !strings.Contains(rep.Text, "descárgalo") {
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
	if !strings.Contains(rep.Text, "Listo y probado") || a.Client.Cheap != "qwen2.5-1.5b-instruct" ||
		a.Client.BaseURL != "http://127.0.0.1:49152/v1" || a.Client.APIKey != "" {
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
