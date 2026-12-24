package fuentemodelo

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/localmodel"
)

func TestFuentesCompletas(t *testing.T) {
	for _, id := range []string{"automatico", "huggingface", "ollama", "llamacpp", "api", "determinista"} {
		if _, ok := FuentePorID(id); !ok {
			t.Fatalf("falta la fuente %s", id)
		}
	}
	if _, ok := FuentePorID("hf"); !ok {
		t.Fatal("alias hf debe resolver a huggingface")
	}
	txt := TextoFuentes()
	for _, quiere := range []string{"Hugging Face", "Ollama", "Automático", "licencia", "sin token obligatorio"} {
		if !strings.Contains(txt, quiere) {
			t.Fatalf("TextoFuentes no menciona %q", quiere)
		}
	}
}

func TestPlanAutomaticoSegunEquipo(t *testing.T) {
	// Motor ya corriendo: se usa ese, cero descarga.
	dec := PlanAutomatico(localmodel.Hardware{RAMGB: 8, CPUs: 8, OS: "linux", Arch: "amd64"},
		[]localmodel.Engine{{ID: "ollama", Name: "Ollama", Kind: "motor", BaseURL: "http://127.0.0.1:11434/v1", DefaultModel: "qwen2.5:1.5b"}}, false)
	if dec.Fuente != "ollama" || !strings.Contains(dec.Explicacion, "ya está corriendo") {
		t.Fatalf("con Ollama corriendo debe escoger Ollama: %+v", dec)
	}
	// RAM suficiente sin motor: Hugging Face probado con licencia.
	dec = PlanAutomatico(localmodel.Hardware{RAMGB: 8, CPUs: 8, OS: "linux", Arch: "amd64"}, nil, false)
	if dec.Fuente != "huggingface" || dec.Licencia != "Apache-2.0" || !strings.Contains(dec.Explicacion, "8.0 GB de RAM") {
		t.Fatalf("con 8 GB debe recomendar Hugging Face probado: %+v", dec)
	}
	// RAM corta con API: API honesta.
	dec = PlanAutomatico(localmodel.Hardware{RAMGB: 1, CPUs: 2, OS: "linux", Arch: "arm64"}, nil, true)
	if dec.Fuente != "api" || !strings.Contains(dec.Explicacion, "no alcanza") {
		t.Fatalf("con 1 GB y API debe quedarse en API: %+v", dec)
	}
	// RAM desconocida sin API: pegar clave o determinista.
	dec = PlanAutomatico(localmodel.Hardware{CPUs: 4, OS: "windows", Arch: "amd64"}, nil, false)
	if dec.Fuente != "api" || !strings.Contains(dec.Siguiente, "determinista") {
		t.Fatalf("sin RAM detectada debe guiar a API/determinista: %+v", dec)
	}
}

// servidorHF falso: metadatos con licencia y GGUF con huella,
// descarga con Range para probar reanudación sin bajar un
// modelo real pesado.
func servidorHF(t *testing.T, contenido []byte, licencia string) *httptest.Server {
	t.Helper()
	sum := sha256.Sum256(contenido)
	huella := hex.EncodeToString(sum[:])
	mux := http.NewServeMux()
	mux.HandleFunc("/api/models/dueno/modelo-gguf", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("sin HF_TOKEN no debe viajar autorización: el token no es obligatorio")
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"id":"dueno/modelo-gguf","private":false,"gated":false,"cardData":{"license":%q},"siblings":[{"rfilename":"modelo-q4.gguf","size":%d,"lfs":{"oid":%q,"size":%d}},{"rfilename":"README.md","size":10}]}`,
			licencia, len(contenido), huella, len(contenido))
	})
	mux.HandleFunc("/dueno/modelo-gguf/resolve/main/modelo-q4.gguf", func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "modelo-q4.gguf", time.Unix(1700000000, 0), bytes.NewReader(contenido))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestHuggingFaceLicenciaYDescargaVerificada(t *testing.T) {
	t.Setenv("HF_TOKEN", "")
	contenido := []byte(strings.Repeat("GGUF-falso-para-prueba-", 500))
	srv := servidorHF(t, contenido, "apache-2.0")

	m, err := ConsultarHF(context.Background(), srv.Client(), srv.URL, "dueno/modelo-gguf", "")
	if err != nil {
		t.Fatal(err)
	}
	if m.Licencia != "apache-2.0" || len(m.Archivos) != 1 {
		t.Fatalf("metadatos mal leídos: %+v", m)
	}
	if !strings.Contains(m.TextoLicencia(), "Licencia del modelo") ||
		!strings.Contains(m.TextoLicencia(), "no necesitas token") {
		t.Fatalf("la licencia debe mostrarse antes de descargar: %s", m.TextoLicencia())
	}
	m, err = ConsultarHF(context.Background(), srv.Client(), srv.URL, "dueno/modelo-gguf", "modelo-q4.gguf")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	// Parcial previo: la descarga reanuda con Range y verifica.
	part := filepath.Join(dir, "modelo-q4.gguf.part")
	if err := os.WriteFile(part, contenido[:1000], 0o644); err != nil {
		t.Fatal(err)
	}
	dst, err := DescargarHF(context.Background(), srv.Client(), m, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(dst)
	if err != nil || string(got) != string(contenido) {
		t.Fatalf("descarga reanudada y verificada incorrecta: %v", err)
	}
	if _, err := os.Stat(part); !os.IsNotExist(err) {
		t.Fatal("el .part no debe quedar tras el renombrado atómico")
	}
	// Segunda vez: reutiliza sin red (servidor cerrado no importa
	// porque verificarArchivo pasa antes de pedir nada).
	dst2, err := DescargarHF(context.Background(), srv.Client(), m, dir, nil)
	if err != nil || dst2 != dst {
		t.Fatalf("debe reutilizar el archivo verificado: %s %v", dst2, err)
	}
	lineas := strings.Join(EnvLinesHF(m, dst), "\n")
	if !strings.Contains(lineas, "CHASE_MODEL_SOURCE=huggingface") {
		t.Fatalf("env sin fuente declarada: %s", lineas)
	}
}

func TestHuggingFaceRechazos(t *testing.T) {
	if _, err := ConsultarHF(context.Background(), nil, "", "sin-barra", ""); err == nil {
		t.Fatal("repo sin usuario/repo debe rechazarse")
	}
	if _, err := ConsultarHF(context.Background(), nil, "http://ejemplo.com", "dueno/modelo", ""); err == nil {
		t.Fatal("base no conocida debe rechazarse")
	}
	if _, err := ConsultarHF(context.Background(), nil, "", "dueno/modelo", "../fuera.gguf"); err == nil {
		t.Fatal("ruta con escape debe rechazarse")
	}
	if ClaseLicencia("apache-2.0") != "comercial clara" ||
		!strings.Contains(ClaseLicencia("llama3.1"), "restringida") ||
		!strings.Contains(ClaseLicencia(""), "no declarada") {
		t.Fatal("clasificación de licencias incorrecta")
	}
}

func TestResumenDoctor(t *testing.T) {
	r := ResumenDoctor(context.Background())
	fuentes, _ := r["fuentes"].([]string)
	if len(fuentes) != len(Fuentes) {
		t.Fatalf("doctor debe reflejar todas las fuentes: %v", fuentes)
	}
	if r["sin_precarga"] != true || r["token_hf_obligatorio"] != false {
		t.Fatalf("doctor debe declarar sin precarga y sin token obligatorio: %v", r)
	}
	if _, ok := r["automatico"].(Decision); !ok {
		t.Fatal("doctor debe traer la decisión automática")
	}
	if txt, _ := r["capa_agentica"].(string); !strings.Contains(txt, "sin tool-calling") {
		t.Fatal("doctor debe reflejar la capa agéntica")
	}
}

// M2 (auditoría Gemini 2026-12-23, M-393): pedir el GGUF en
// minúsculas encuentra el archivo publicado con mayúsculas y la
// URL de descarga usa el nombre canónico.
func TestConsultarHFIgnoraMayusculasDelArchivo(t *testing.T) {
	t.Setenv("HF_TOKEN", "")
	mux := http.NewServeMux()
	mux.HandleFunc("/api/models/Dueno/Modelo-GGUF", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":"Dueno/Modelo-GGUF","private":false,"gated":false,"cardData":{"license":"apache-2.0"},"siblings":[{"rfilename":"Modelo-Q4_K_M.GGUF","size":123}]}`)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	m, err := ConsultarHF(context.Background(), srv.Client(), srv.URL, "Dueno/Modelo-GGUF", "modelo-q4_k_m.gguf")
	if err != nil {
		t.Fatal(err)
	}
	if m.Escogido == nil || m.Escogido.Nombre != "Modelo-Q4_K_M.GGUF" {
		t.Fatalf("escogido incorrecto: %+v", m.Escogido)
	}
	if !strings.HasSuffix(m.URLDescarga, "/resolve/main/Modelo-Q4_K_M.GGUF") {
		t.Fatalf("URL sin nombre canónico: %s", m.URLDescarga)
	}
}

// M-398: sin huella SHA-256 válida el modelo no se descarga ni se
// usa (falla cerrado); antes verificarArchivo devolvía nil.
func TestSinHuellaFallaCerrado(t *testing.T) {
	dir := t.TempDir()
	archivo := filepath.Join(dir, "modelo-q4.gguf")
	if err := os.WriteFile(archivo, []byte("GGUF-falso"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, sha := range []string{"", "corta", strings.Repeat("z", 64)} {
		if err := verificarArchivo(archivo, ArchivoHF{Nombre: "modelo-q4.gguf", SHA256: sha}); err == nil {
			t.Fatalf("huella %q debía fallar cerrado", sha)
		}
	}
	m := ModeloHF{Repo: "dueno/modelo", URLDescarga: "https://huggingface.co/dueno/modelo/resolve/main/modelo-q4.gguf",
		Escogido: &ArchivoHF{Nombre: "modelo-q4.gguf"}}
	if _, err := DescargarHF(context.Background(), nil, m, dir, nil); err == nil ||
		!strings.Contains(err.Error(), "falla cerrado") {
		t.Fatalf("descarga sin huella debía frenarse antes de la red: %v", err)
	}
	if txt := m.TextoLicencia(); !strings.Contains(txt, "no lo descarga") {
		t.Fatalf("el texto previo debe declarar el freno: %s", txt)
	}
}
