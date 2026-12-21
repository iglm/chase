package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConnectCommandGate(t *testing.T) {
	for _, m := range []string{"/api", "/conectar", "/cli", "/api@chaseasisteliviano_bot", "/conectar@chaseasisteliviano_bot", " /API "} {
		if !IsConnectCommand(m) {
			t.Fatalf("%q debe ser comando de conexión", m)
		}
	}
	for _, m := range []string{"api", "/provider", "/proveedor", "quiero la api", "/apis", "/cli ahora", "hola"} {
		if IsConnectCommand(m) {
			t.Fatalf("%q no debe ser comando de conexión", m)
		}
	}
}

func TestAPICommandGeneraTokenPersistenteYArranca(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, "chase.env")
	t.Setenv("CHASE_ENV_FILE", envPath)
	t.Setenv("CHASE_AGENT_API_TOKEN", "")
	t.Setenv("CHASE_API_ADDR", "")
	t.Setenv("CHASE_PUBLIC_API_URL", "")
	oldIP := detectReachableIP
	detectReachableIP = func() string { return "100.115.218.51" }
	defer func() { detectReachableIP = oldIP }()

	started := 0
	a := &Agent{StartAgentAPI: func(token, addr string) (bool, error) {
		started++
		if token == "" || addr != "100.115.218.51:18787" {
			t.Fatalf("starter token/addr: %q %q", token, addr)
		}
		return started > 1, nil
	}}
	rep, err := a.AnswerInSession("telegram:1", "/conectar", false)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Display name: Chase",
		"Base URL: http://100.115.218.51:18787/v1", "API key: ",
		"Model name: chase", "Supports Vision: sin marcar",
		"Fetch Models", "Save agent", "Done",
		"la acabo de arrancar"} {
		if !strings.Contains(rep.Text, want) {
			t.Fatalf("bloque /conectar sin %q:\n%s", want, rep.Text)
		}
	}
	// Token persistido 0600 y estable entre llamadas (no rota).
	fi, err := os.Stat(envPath)
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("chase.env permisos: %v %v", fi, err)
	}
	token1 := readEnvValue(envPath, "CHASE_AGENT_API_TOKEN")
	if len(token1) != 48 || !strings.Contains(rep.Text, token1) {
		t.Fatalf("token persistido no coincide con el bloque")
	}
	// El token NO queda en el historial de la sesión.
	sess := a.Sessions.Get("telegram:1")
	for _, turn := range sess.Turns {
		if strings.Contains(turn.User+turn.Assistant, token1) {
			t.Fatal("token filtrado al historial de sesión")
		}
	}
	rep2, _ := a.Answer("/conectar", false)
	if !strings.Contains(rep2.Text, token1) || !strings.Contains(rep2.Text, "ya estaba corriendo") {
		t.Fatalf("segunda llamada debe reusar token y declarar corriendo:\n%s", rep2.Text)
	}
	if readEnvValue(envPath, "CHASE_AGENT_API_TOKEN") != token1 {
		t.Fatal("/conectar rotó el token existente")
	}
}

func TestCLICommandBloqueListo(t *testing.T) {
	a := &Agent{}
	rep, err := a.Answer("/cli", false)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Display name: Chase", "Command: chase\n",
		"Arguments: agent", "Working directory: (vacío)",
		"no escribas «chase agent» junto en Command", "Save agent",
		`chase "tu mensaje"`, "Local CLI"} {
		if !strings.Contains(rep.Text, want) {
			t.Fatalf("bloque /cli sin %q:\n%s", want, rep.Text)
		}
	}
	if strings.Contains(rep.Text, "Comando: chase agent") {
		t.Fatalf("bloque /cli no debe juntar comando y argumento:\n%s", rep.Text)
	}
}

// /api en loopback avisa en la misma respuesta: solo este
// equipo la alcanza y fuera de loopback sin auth cualquiera
// podría hablar como el dueño. Con dirección alcanzable, no.
func TestAPICommandAvisaLoopbackSinAuth(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CHASE_ENV_FILE", filepath.Join(dir, "chase.env"))
	t.Setenv("CHASE_AGENT_API_TOKEN", "token-loopback")
	t.Setenv("CHASE_API_ADDR", "127.0.0.1:18787")
	t.Setenv("CHASE_PUBLIC_API_URL", "")
	a := &Agent{StartAgentAPI: func(token, addr string) (bool, error) { return true, nil }}
	rep, err := a.Answer("/conectar", false)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"loopback", "solo responde desde este mismo equipo",
		"sin auth", "Base URL: http://127.0.0.1:18787/v1"} {
		if !strings.Contains(rep.Text, want) {
			t.Fatalf("/conectar loopback sin aviso %q:\n%s", want, rep.Text)
		}
	}
	if w := loopbackAPIWarning("100.115.218.51:18787"); w != "" {
		t.Fatalf("Tailscale no debe avisar loopback: %q", w)
	}
	if w := loopbackAPIWarning("localhost:8765"); !strings.Contains(w, "loopback") {
		t.Fatalf("localhost debe avisar: %q", w)
	}
}

func TestBaseURLWildcard(t *testing.T) {
	oldIP := detectReachableIP
	detectReachableIP = func() string { return "192.168.1.50" }
	defer func() { detectReachableIP = oldIP }()
	if got := baseURLFor("0.0.0.0:18787"); got != "http://192.168.1.50:18787/v1" {
		t.Fatalf("wildcard: %s", got)
	}
	if got := baseURLFor("127.0.0.1:8765"); got != "http://127.0.0.1:8765/v1" {
		t.Fatalf("loopback explícito se respeta: %s", got)
	}
}

func TestAPIPrefiereURLPublica(t *testing.T) {
	t.Setenv("CHASE_PUBLIC_API_URL", "https://chase.example.cloud/v1")
	if got := baseURLFor("100.115.218.51:18787"); got != "https://chase.example.cloud/v1" {
		t.Fatalf("URL pública debe ganar a Tailscale: %s", got)
	}
	t.Setenv("CHASE_PUBLIC_API_URL", "https://chase.example.cloud/")
	if got := baseURLFor("192.168.1.50:18787"); got != "https://chase.example.cloud/v1" {
		t.Fatalf("URL pública sin /v1 se completa: %s", got)
	}
}

// Regresión 2026-12-21 (Lucas en vivo): /api abrió el selector
// de proveedor de 27 opciones en vez de su bloque de conexión.
// /api devuelve el bloque autogenerado con la dirección pública,
// el token del dueño y el modelo único chase; el selector vive
// solo en /provider y /proveedor.
func TestAPIExactoEsBloqueConexionNoSelector(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CHASE_ENV_FILE", filepath.Join(dir, "chase.env"))
	t.Setenv("CHASE_AGENT_API_TOKEN", "token-dueno-prueba")
	t.Setenv("CHASE_API_ADDR", "127.0.0.1:18787")
	t.Setenv("CHASE_PUBLIC_API_URL", "https://chase.lucasmateo.cloud/v1")
	a := &Agent{StartAgentAPI: func(token, addr string) (bool, error) { return true, nil }}
	rep, err := a.Answer("/api", false)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Base URL: https://chase.lucasmateo.cloud/v1",
		"API key: token-dueno-prueba", "Model name: chase"} {
		if !strings.Contains(rep.Text, want) {
			t.Fatalf("/api sin %q:\n%s", want, rep.Text)
		}
	}
	for _, no := range []string{"Elige proveedor", "Responde solo el número", "OpenRouter"} {
		if strings.Contains(rep.Text, no) {
			t.Fatalf("/api secuestrado por el selector (%q):\n%s", no, rep.Text)
		}
	}
	if esComandoProveedor("/api") {
		t.Fatal("/api no debe ser comando de proveedor")
	}
	for _, m := range []string{"/provider", "/proveedor"} {
		if !esComandoProveedor(m) {
			t.Fatalf("%q debe abrir el selector", m)
		}
		repP, ok := a.proveedorAnswer(m, m)
		if !ok || !strings.Contains(repP.Text, "Responde solo el número") {
			t.Fatalf("%q sin selector:\n%s", m, repP.Text)
		}
	}
}
