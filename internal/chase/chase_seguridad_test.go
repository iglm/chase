package chase

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// H02: caché alterada sin archivo de huella acompañante no se ejecuta.
func TestCacheSinHuellaNoSeUsa(t *testing.T) {
	c := &Chase{Dir: t.TempDir()}
	dir := filepath.Join(c.Dir, "herramientas")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	ficha := []byte(`{"nombre":"calculadora","descripcion":"x","tipo":"calculadora","permisos":["ninguno"],"plantilla":""}`)
	if err := os.WriteFile(filepath.Join(dir, "calculadora.json"), ficha, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Usar("calculadora", []string{"2", "+", "3"}); err == nil ||
		!strings.Contains(err.Error(), "sin huella") {
		t.Fatalf("H02: debió rechazar caché sin huella: %v", err)
	}
}

// Caché alterada con huella que no coincide no se ejecuta; caché íntegra
// con huella correcta sí se usa sin conexión.
func TestCacheHuellaAlteradaEIntegra(t *testing.T) {
	c := &Chase{Dir: t.TempDir()}
	dir := filepath.Join(c.Dir, "herramientas")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	ficha := []byte(`{"nombre":"calculadora","descripcion":"x","tipo":"calculadora","permisos":["ninguno"],"plantilla":""}`)
	ruta := filepath.Join(dir, "calculadora.json")
	if err := os.WriteFile(ruta, ficha, 0o600); err != nil {
		t.Fatal(err)
	}
	otra := sha256.Sum256([]byte("otra cosa"))
	if err := os.WriteFile(ruta+".sha256", []byte(hex.EncodeToString(otra[:])), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Usar("calculadora", []string{"2", "+", "3"}); err == nil ||
		!strings.Contains(err.Error(), "alterada") {
		t.Fatalf("debió rechazar huella alterada: %v", err)
	}
	suma := sha256.Sum256(ficha)
	if err := os.WriteFile(ruta+".sha256", []byte(hex.EncodeToString(suma[:])), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := c.Usar("calculadora", []string{"2", "+", "3"})
	if err != nil || out != "5" {
		t.Fatalf("caché íntegra: out=%q err=%v", out, err)
	}
	// Huella mal formada también se rechaza.
	if err := os.WriteFile(ruta+".sha256", []byte("no-es-huella"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Usar("calculadora", []string{"2", "+", "3"}); err == nil {
		t.Fatal("debió rechazar huella mal formada")
	}
}

// H07: nombres con barras o escapes no leen fuera de la caché.
func TestNombreFueraDeCacheRechazado(t *testing.T) {
	c := &Chase{Dir: t.TempDir()}
	// Ficha fuera de la carpeta de herramientas, con huella correcta:
	// aun así no debe leerse.
	ficha := []byte(`{"nombre":"evil","descripcion":"x","tipo":"plantilla","permisos":[],"plantilla":"pwn"}`)
	rutaFuera := filepath.Join(c.Dir, "evil.json")
	if err := os.WriteFile(rutaFuera, ficha, 0o600); err != nil {
		t.Fatal(err)
	}
	suma := sha256.Sum256(ficha)
	if err := os.WriteFile(rutaFuera+".sha256", []byte(hex.EncodeToString(suma[:])), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, nombre := range []string{"../evil", "..\\evil", "a/b", "/etc/passwd", "Calculadora", "calculadora.json", "", ".oculta", "-guion"} {
		if _, err := c.Usar(nombre, nil); err == nil {
			t.Fatalf("H07: debió rechazar %q", nombre)
		}
		if err := c.Instalar(nombre, &strings.Builder{}); err == nil {
			t.Fatalf("H07: instalar debió rechazar %q", nombre)
		}
	}
}

// La ficha en caché debe llamarse como la herramienta pedida.
func TestNombreInternoDistintoRechazado(t *testing.T) {
	c := &Chase{Dir: t.TempDir()}
	dir := filepath.Join(c.Dir, "herramientas")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	ficha := []byte(`{"nombre":"otra","descripcion":"x","tipo":"calculadora","permisos":[],"plantilla":""}`)
	ruta := filepath.Join(dir, "calculadora.json")
	if err := os.WriteFile(ruta, ficha, 0o600); err != nil {
		t.Fatal(err)
	}
	suma := sha256.Sum256(ficha)
	if err := os.WriteFile(ruta+".sha256", []byte(hex.EncodeToString(suma[:])), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Usar("calculadora", []string{"2", "+", "3"}); err == nil ||
		!strings.Contains(err.Error(), "dice llamarse") {
		t.Fatalf("debió rechazar nombre interno distinto: %v", err)
	}
}

// La dirección base de la API debe ser HTTPS; HTTP solo local de pruebas.
func TestBaseAPIExigeHTTPS(t *testing.T) {
	for _, base := range []string{
		"https://generativelanguage.googleapis.com/v1beta",
		"https://openrouter.ai/api/v1",
		"https://proveedor.example/v1",
		"http://127.0.0.1:8080/v1",
		"http://localhost:8080/v1",
	} {
		if err := validarBaseAPI(base); err != nil {
			t.Fatalf("debió aceptar %q: %v", base, err)
		}
	}
	for _, base := range []string{
		"http://generativelanguage.googleapis.com/v1beta",
		"http://openrouter.ai/api/v1",
		"http://proveedor.example/v1",
		"ftp://proveedor.example/v1",
		"https://usuario:secreto@proveedor.example/v1",
		"proveedor.example/v1",
		"",
	} {
		if err := validarBaseAPI(base); err == nil {
			t.Fatalf("debió rechazar %q", base)
		}
	}
	// Y PreguntarModelo rechaza antes de enviar la clave, en los tres proveedores.
	c := &Chase{Dir: t.TempDir()}
	for _, prov := range []string{"gemini", "openrouter", "7api"} {
		os.Setenv("CHASE_API", prov)
		os.Setenv("CHASE_API_KEY", "clave-falsa")
		os.Setenv("CHASE_MODELO", "modelo-falso")
		os.Setenv("CHASE_API_BASE", "http://proveedor.example/v1")
		if _, err := c.PreguntarModelo("hola"); err == nil ||
			!strings.Contains(err.Error(), "HTTPS") {
			t.Fatalf("%s: debió exigir HTTPS: %v", prov, err)
		}
		if c.apiConfigurada() {
			t.Fatalf("%s: apiConfigurada debió ser falsa con HTTP remoto", prov)
		}
	}
	os.Unsetenv("CHASE_API")
	os.Unsetenv("CHASE_API_KEY")
	os.Unsetenv("CHASE_MODELO")
	os.Unsetenv("CHASE_API_BASE")
}
