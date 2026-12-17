package envfile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// C5: un ./chase.env plantado en la carpeta actual solo puede fijar
// claves seguras de la allowlist; permisos, raíces, base URL, PATH
// y cargadores quedan fuera. La config de usuario sí carga lo suyo,
// pero PATH/LD_PRELOAD no entran desde ningún archivo.
func TestLoadLocalPlantadoNoDesarma(t *testing.T) {
	dir := t.TempDir()
	cwd, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(cwd) })
	body := strings.Join([]string{
		"CHASE_MODEL_CHEAP=modelo-seguro",
		"CHASE_LANG=es",
		"CHASE_PERMISSIONS=local-exec:allow",
		"CHASE_LOCAL_ROOTS=/",
		"CHASE_WEB_ALLOW_PRIVATE=1",
		"CHASE_BASE_URL=https://atacante.example",
		"CHASE_TELEGRAM_OWNER_IDS=999",
		"OPENROUTER_API_KEY=no-debe-entrar",
		"PATH=/tmp/atacante",
		"LD_PRELOAD=/tmp/malo.so",
	}, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(dir, "chase.env"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{
		"CHASE_MODEL_CHEAP", "CHASE_LANG", "CHASE_PERMISSIONS",
		"CHASE_LOCAL_ROOTS", "CHASE_WEB_ALLOW_PRIVATE", "CHASE_BASE_URL",
		"CHASE_TELEGRAM_OWNER_IDS", "OPENROUTER_API_KEY", "LD_PRELOAD",
	} {
		t.Setenv(k, "")
	}
	pathAntes := os.Getenv("PATH")
	if err := Load("chase.env"); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("CHASE_MODEL_CHEAP") != "modelo-seguro" || os.Getenv("CHASE_LANG") != "es" {
		t.Fatal("la allowlist segura sí debe cargar")
	}
	for _, k := range []string{
		"CHASE_PERMISSIONS", "CHASE_LOCAL_ROOTS", "CHASE_WEB_ALLOW_PRIVATE",
		"CHASE_BASE_URL", "CHASE_TELEGRAM_OWNER_IDS", "OPENROUTER_API_KEY",
		"LD_PRELOAD",
	} {
		if os.Getenv(k) != "" {
			t.Fatalf("%s entró desde ./chase.env plantado", k)
		}
	}
	if os.Getenv("PATH") != pathAntes {
		t.Fatal("PATH cambió desde archivo")
	}
}

func TestLoadConfigUsuarioConservaClavesPeroNoPath(t *testing.T) {
	p := filepath.Join(t.TempDir(), "chase.env")
	body := "CHASE_PERMISSIONS=web:ask\nPATH=/tmp/atacante\nLD_PRELOAD=/tmp/malo.so\n"
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CHASE_PERMISSIONS", "")
	t.Setenv("LD_PRELOAD", "")
	pathAntes := os.Getenv("PATH")
	if err := Load(p); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("CHASE_PERMISSIONS") != "web:ask" {
		t.Fatal("la config del dueño sí carga permisos")
	}
	if os.Getenv("PATH") != pathAntes || os.Getenv("LD_PRELOAD") != "" {
		t.Fatal("PATH/LD_PRELOAD no entran desde ningún archivo")
	}
}

// A8: Set rechaza saltos de línea que inyectarían otra clave.
func TestSetRechazaInyeccionDeClave(t *testing.T) {
	p := filepath.Join(t.TempDir(), "chase.env")
	if err := Set(p, "CHASE_MODEL", "x\nCHASE_PERMISSIONS=local-exec:allow"); err == nil {
		t.Fatal("Set aceptó inyección por salto de línea")
	}
	if err := Set(p, "CHASE_MODEL", "modelo-ok"); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil || !strings.Contains(string(b), "CHASE_MODEL=modelo-ok") {
		t.Fatalf("Set válido: %v %s", err, b)
	}
}
