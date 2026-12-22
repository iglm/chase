package emparejamiento

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestPoliticaProtegidasNiegan(t *testing.T) {
	casos := []Solicitud{
		{App: "Bancolombia", Accion: "ver saldo"},
		{App: "Nequi", Accion: "leer movimientos"},
		{Categoria: "salud", App: "Mi EPS", Accion: "consultar cita"},
		{App: "DIAN", Accion: "buscar documento"},
		{App: "Gmail", Accion: "leer correo"},
		{App: "WhatsApp", Accion: "leer mensajes"},
		{App: "Google Authenticator", Accion: "ver código"},
		{App: "Gestor de contraseñas", Accion: "buscar clave"},
		{App: "Bitwarden", Accion: "abrir"},
	}
	for _, s := range casos {
		r := Evaluar(s)
		if r.Decision != Denegar || r.Categoria == "" {
			t.Errorf("Evaluar(%+v) = %+v, quiero deny con categoría", s, r)
		}
	}
}

func TestPoliticaSensiblesPidenAprobacion(t *testing.T) {
	for _, accion := range []string{
		"enviar mensaje", "llamar a la finca", "comprar abono",
		"instalar aplicación", "borrar foto", "compartir ubicación",
		"send message", "call home", "buy seeds", "install app",
		"delete file", "share photo", "pagar factura", "transferir plata",
	} {
		r := Evaluar(Solicitud{App: "Notas", Accion: accion})
		if r.Decision != RequiereAprobacion || r.AccionDetectada == "" {
			t.Errorf("acción %q = %+v, quiero require-approval", accion, r)
		}
	}
	// Sensible gana sobre lectura en la misma frase.
	r := Evaluar(Solicitud{App: "Notas", Accion: "leer y enviar el resumen"})
	if r.Decision != RequiereAprobacion {
		t.Errorf("leer+enviar = %+v, quiero require-approval", r)
	}
}

func TestPoliticaSoloLecturaPorDefecto(t *testing.T) {
	for _, accion := range []string{"leer nota", "listar archivos", "buscar precio", "ver foto", "read note"} {
		if r := Evaluar(Solicitud{App: "Notas", Accion: accion}); r.Decision != Permitir {
			t.Errorf("acción %q = %+v, quiero allow", accion, r)
		}
	}
	// Lo no reconocido no se presume inocente.
	for _, accion := range []string{"hacer la cosa", "", "mover ajustes"} {
		if r := Evaluar(Solicitud{App: "Notas", Accion: accion}); r.Decision != RequiereAprobacion {
			t.Errorf("acción %q = %+v, quiero require-approval", accion, r)
		}
	}
}

func TestAuditoriaSinSecretos(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "gembridge-pairing.json")
	a := Nuevo(ruta)
	r, reg, err := a.RegistrarAuditoria(Solicitud{
		App: "Gmail", Accion: "enviar mensaje con la clave secreta123 y el token acceso-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if r.Decision != Denegar || reg.Hash == "" || reg.AppHash == "" {
		t.Fatalf("registro inesperado: %+v / %+v", r, reg)
	}
	datos, err := os.ReadFile(a.RutaAuditoria())
	if err != nil {
		t.Fatal(err)
	}
	for _, secreto := range []string{"secreta123", "acceso-1", "Gmail", "enviar mensaje con"} {
		if strings.Contains(string(datos), secreto) {
			t.Fatalf("la auditoría guardó %q: %s", secreto, datos)
		}
	}
	if info, err := os.Stat(a.RutaAuditoria()); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("auditoría debe ser 0600: %v, %v", info, err)
	}
}

type buferSeguro struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (b *buferSeguro) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.Write(p)
}

func (b *buferSeguro) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.String()
}

func TestCLIConectarEstadoPausarRevocar(t *testing.T) {
	t.Setenv("CHASE_EMPAREJAR_SIN_NAVEGADOR", "1")
	falso := &gemBridgeFalso{}
	srv := falso.servidor(t)
	ruta := filepath.Join(t.TempDir(), "estado.json")
	a := Nuevo(ruta)
	a.HTTP = srv.Client()
	ctx := context.Background()

	// Estado sin emparejar explica cómo conectar, sin error.
	salida := &buferSeguro{}
	if err := correr(ctx, []string{"estado"}, salida, a); err != nil ||
		!strings.Contains(salida.String(), "Sin emparejar") {
		t.Fatalf("estado inicial: %v / %s", err, salida.String())
	}

	// Conectar: el CLI imprime el enlace y espera; simulamos al
	// dueño aprobando en su GemBridge abriendo ese enlace.
	salida = &buferSeguro{}
	hecho := make(chan error, 1)
	go func() { hecho <- correr(ctx, []string{"conectar", srv.URL}, salida, a) }()
	var enlace string
	limite := time.Now().Add(5 * time.Second)
	for time.Now().Before(limite) && enlace == "" {
		for _, linea := range strings.Split(salida.String(), "\n") {
			if strings.Contains(linea, "/oauth/authorize?") {
				enlace = strings.TrimSpace(linea)
			}
		}
		if enlace == "" {
			time.Sleep(10 * time.Millisecond)
		}
	}
	if enlace == "" {
		t.Fatalf("el CLI no mostró el enlace de aprobación: %s", salida.String())
	}
	resp, err := srv.Client().Get(enlace)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if err := <-hecho; err != nil {
		t.Fatalf("conectar por CLI: %v / %s", err, salida.String())
	}
	if strings.Contains(salida.String(), "acceso-1") || strings.Contains(salida.String(), "refresco-1") {
		t.Fatalf("el CLI filtró tokens: %s", salida.String())
	}
	if !strings.Contains(salida.String(), "solo lectura") {
		t.Fatalf("el CLI debe declarar solo lectura: %s", salida.String())
	}

	salida = &buferSeguro{}
	if err := correr(ctx, []string{"pause"}, salida, a); err != nil ||
		!strings.Contains(salida.String(), "Pausado") {
		t.Fatalf("pause: %v / %s", err, salida.String())
	}
	salida = &buferSeguro{}
	if err := correr(ctx, []string{"status"}, salida, a); err != nil ||
		!strings.Contains(salida.String(), "PAUSADO") {
		t.Fatalf("status pausado: %v / %s", err, salida.String())
	}
	salida = &buferSeguro{}
	if err := correr(ctx, []string{"resume"}, salida, a); err != nil ||
		!strings.Contains(salida.String(), "Reanudado") {
		t.Fatalf("resume: %v / %s", err, salida.String())
	}
	salida = &buferSeguro{}
	if err := correr(ctx, []string{"revoke"}, salida, a); err != nil ||
		!strings.Contains(salida.String(), "Revocado") {
		t.Fatalf("revoke: %v / %s", err, salida.String())
	}
	if err := correr(ctx, []string{"inventado"}, &buferSeguro{}, a); err == nil {
		t.Fatal("subacción inventada debe dar el uso")
	}
	if err := correr(ctx, []string{"conectar"}, &buferSeguro{}, a); err == nil {
		t.Fatal("conectar sin URL debe dar el uso")
	}
}

// En la acción solo bloquean nombres de app concretos; las palabras
// genéricas de la frase son la acción, no la app.
func TestPoliticaAccionSoloBloqueaAppsConcretas(t *testing.T) {
	if r := Evaluar(Solicitud{Accion: "leer Gmail"}); r.Decision != Denegar {
		t.Errorf("leer Gmail sin app declarada = %+v, quiero deny", r)
	}
	if r := Evaluar(Solicitud{App: "Navegador", Accion: "buscar salud en la web"}); r.Decision != Permitir {
		t.Errorf("buscar salud en la web = %+v, quiero allow", r)
	}
	if r := Evaluar(Solicitud{App: "Notas", Accion: "enviar mensaje"}); r.Decision != RequiereAprobacion {
		t.Errorf("enviar mensaje desde Notas = %+v, quiero require-approval", r)
	}
}
