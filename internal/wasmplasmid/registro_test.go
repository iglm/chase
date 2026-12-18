package wasmplasmid

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

// escribirOrigen deja una carpeta instalable (manifest.json +
// module.wasm) dentro de t.TempDir y devuelve su ruta.
func escribirOrigen(t *testing.T, m Manifest, modulo []byte) string {
	t.Helper()
	origen := filepath.Join(t.TempDir(), "origen")
	if err := os.MkdirAll(origen, 0o700); err != nil {
		t.Fatal(err)
	}
	datos, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(origen, "manifest.json"), datos, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(origen, "module.wasm"), modulo, 0o600); err != nil {
		t.Fatal(err)
	}
	return origen
}

func abrirTemporal(t *testing.T) (*Registro, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "registro")
	r, err := AbrirRegistro(dir)
	if err != nil {
		t.Fatal(err)
	}
	return r, dir
}

func TestRegistroInstalaListaCargaYEjecuta(t *testing.T) {
	r, dir := abrirTemporal(t)
	instalado, err := r.Instalar(escribirOrigen(t, DemoManifest(), DemoModule))
	if err != nil {
		t.Fatal(err)
	}
	if instalado.Name != "suma-demo" || instalado.SHA256 != DemoManifest().SHA256 {
		t.Fatalf("instalado = %+v", instalado)
	}

	lista := r.Listar()
	if len(lista) != 1 || lista[0].Name != "suma-demo" || lista[0].Version != "1.0.0" {
		t.Fatalf("Listar = %+v", lista)
	}
	if buscado, ok := r.Buscar("suma-demo"); !ok || buscado.Version != "1.0.0" {
		t.Fatalf("Buscar = %+v, %v", buscado, ok)
	}
	if _, ok := r.Buscar("no-existe"); ok {
		t.Fatal("Buscar de un ausente debe dar false")
	}

	m, modulo, err := r.Cargar("suma-demo")
	if err != nil {
		t.Fatal(err)
	}
	if m.SHA256 != Hash(DemoModule) || string(modulo) != string(DemoModule) {
		t.Fatalf("Cargar = %+v, %d bytes", m, len(modulo))
	}
	out, err := r.Ejecutar(context.Background(), "suma-demo", "add", 19, 23)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 || out[0] != 42 {
		t.Fatalf("Ejecutar add(19,23) = %v, want [42]", out)
	}
	if _, _, err := r.Cargar("no-existe"); err == nil {
		t.Fatal("Cargar de un ausente debe fallar")
	}

	// Archivos del registro y permisos 0700/0600.
	for _, nombre := range []string{"plasmids.json", "chase.lock", "revocados.json"} {
		info, err := os.Stat(filepath.Join(dir, nombre))
		if err != nil {
			t.Fatalf("falta %s: %v", nombre, err)
		}
		if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
			t.Fatalf("%s permisos %o, want 600", nombre, info.Mode().Perm())
		}
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(dir)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o700 {
			t.Fatalf("carpeta permisos %o, want 700", info.Mode().Perm())
		}
	}
	lockCrudo, err := os.ReadFile(filepath.Join(dir, "chase.lock"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(lockCrudo), `"version": "1.0.0"`) ||
		!strings.Contains(string(lockCrudo), Hash(DemoModule)) {
		t.Fatalf("chase.lock no fija versión+sha256 exactos:\n%s", lockCrudo)
	}

	// Reabrir el mismo registro conserva lo instalado y
	// reinstalar lo idéntico es idempotente.
	r2, err := AbrirRegistro(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(r2.Listar()) != 1 {
		t.Fatalf("tras reabrir Listar = %+v", r2.Listar())
	}
	if _, err := r2.Instalar(escribirOrigen(t, DemoManifest(), DemoModule)); err != nil {
		t.Fatalf("reinstalar idéntico: %v", err)
	}
	if len(r2.Listar()) != 1 {
		t.Fatalf("tras reinstalar Listar = %+v", r2.Listar())
	}
}

func TestRegistroRechazaInvalidos(t *testing.T) {
	r, _ := abrirTemporal(t)

	malo := DemoManifest()
	malo.SHA256 = strings.Repeat("0", 64)
	if _, err := r.Instalar(escribirOrigen(t, malo, DemoModule)); err == nil {
		t.Fatal("hash que no coincide debe rechazarse al instalar")
	}

	malo = DemoManifest()
	malo.Capabilities = []string{"shell"}
	if _, err := r.Instalar(escribirOrigen(t, malo, DemoModule)); err == nil {
		t.Fatal("capacidad shell debe rechazarse al instalar")
	}

	malo = DemoManifest()
	malo.Name = "../evil"
	if _, err := r.Instalar(escribirOrigen(t, malo, DemoModule)); err == nil {
		t.Fatal("nombre con traversal debe rechazarse")
	}

	if _, err := r.Instalar(filepath.Join(t.TempDir(), "vacia")); err == nil {
		t.Fatal("carpeta origen sin manifest.json debe fallar")
	}
	if len(r.Listar()) != 0 {
		t.Fatalf("nada inválido debió quedar instalado: %+v", r.Listar())
	}
}

func TestRegistroMismaVersionOtroHashRechazado(t *testing.T) {
	r, _ := abrirTemporal(t)
	if _, err := r.Instalar(escribirOrigen(t, DemoManifest(), DemoModule)); err != nil {
		t.Fatal(err)
	}
	// Módulo distinto pero válido (sub en vez de add: 0x6b),
	// misma nombre+versión: el lockfile fija el hash exacto.
	otro := append([]byte(nil), DemoModule...)
	otro[len(otro)-2] = 0x6b
	m := DemoManifest()
	m.SHA256 = Hash(otro)
	if _, err := r.Instalar(escribirOrigen(t, m, otro)); err == nil {
		t.Fatal("misma versión con otro SHA-256 debe rechazarse")
	}
	// Como versión nueva sí entra y pasa a ser la cargada.
	m.Version = "1.1.0"
	if _, err := r.Instalar(escribirOrigen(t, m, otro)); err != nil {
		t.Fatal(err)
	}
	cargado, _, err := r.Cargar("suma-demo")
	if err != nil {
		t.Fatal(err)
	}
	if cargado.Version != "1.1.0" {
		t.Fatalf("Cargar debió dar la versión más alta, dio %s", cargado.Version)
	}
	if len(r.Listar()) != 2 {
		t.Fatalf("Listar = %+v", r.Listar())
	}
}

func TestRegistroRevocadoNoSeCorre(t *testing.T) {
	r, _ := abrirTemporal(t)
	vieja := DemoManifest()
	nueva := DemoManifest()
	nueva.Version = "1.1.0"
	for _, m := range []Manifest{vieja, nueva} {
		if _, err := r.Instalar(escribirOrigen(t, m, DemoModule)); err != nil {
			t.Fatal(err)
		}
	}
	if r.EsRevocado(nueva) {
		t.Fatal("aún no revocado")
	}
	if err := r.Revocar("suma-demo", "1.1.0"); err != nil {
		t.Fatal(err)
	}
	if err := r.Revocar("suma-demo", "1.1.0"); err != nil {
		t.Fatalf("revocar dos veces debe ser idempotente: %v", err)
	}
	if !r.EsRevocado(nueva) {
		t.Fatal("EsRevocado debe dar true tras Revocar")
	}
	if r.EsRevocado(vieja) {
		t.Fatal("la versión vieja no está revocada")
	}
	// La más alta está revocada: Cargar/Ejecutar se niegan sin
	// bajar en silencio a la anterior.
	if _, _, err := r.Cargar("suma-demo"); err == nil {
		t.Fatal("Cargar un revocado debe fallar")
	}
	if _, err := r.Ejecutar(context.Background(), "suma-demo", "add", 1, 2); err == nil {
		t.Fatal("Ejecutar un revocado debe fallar")
	}
	// La versión exacta no revocada sí carga y corre.
	m, modulo, err := r.CargarVersion("suma-demo", "1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	out, err := RunExport(context.Background(), m, modulo, "add", 2, 3)
	if err != nil || len(out) != 1 || out[0] != 5 {
		t.Fatalf("versión no revocada: %v, %v", out, err)
	}
	// Reinstalar el revocado también se niega, y sigue listado.
	if _, err := r.Instalar(escribirOrigen(t, nueva, DemoModule)); err == nil {
		t.Fatal("instalar un revocado debe fallar")
	}
	if len(r.Listar()) != 2 {
		t.Fatalf("el revocado sigue en el índice: %+v", r.Listar())
	}

	// Revocación preventiva de algo no instalado.
	if err := r.Revocar("futuro", "9.9.9"); err != nil {
		t.Fatal(err)
	}
	futuro := DemoManifest()
	futuro.Name = "futuro"
	futuro.Version = "9.9.9"
	if !r.EsRevocado(futuro) {
		t.Fatal("revocación preventiva debe contar")
	}
	if _, err := r.Instalar(escribirOrigen(t, futuro, DemoModule)); err == nil {
		t.Fatal("instalar tras revocación preventiva debe fallar")
	}
	if err := r.Revocar("", "1.0.0"); err == nil {
		t.Fatal("revocar sin nombre debe fallar")
	}
}

func TestRegistroDetectaManipulacion(t *testing.T) {
	r, dir := abrirTemporal(t)
	if _, err := r.Instalar(escribirOrigen(t, DemoManifest(), DemoModule)); err != nil {
		t.Fatal(err)
	}
	// Módulo guardado alterado: Validate lo corta al cargar.
	rutaModulo := filepath.Join(dir, "modules", "suma-demo@1.0.0", "module.wasm")
	alterado := append([]byte(nil), DemoModule...)
	alterado[len(alterado)-2] = 0x6b
	if err := os.WriteFile(rutaModulo, alterado, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := r.Cargar("suma-demo"); err == nil {
		t.Fatal("módulo alterado debe fallar al cargar")
	}
	if err := os.WriteFile(rutaModulo, DemoModule, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := r.Cargar("suma-demo"); err != nil {
		t.Fatalf("restaurado debe cargar: %v", err)
	}

	// Lockfile con otro hash: se niega aunque el módulo sea bueno.
	rutaLock := filepath.Join(dir, "chase.lock")
	lockCrudo, err := os.ReadFile(rutaLock)
	if err != nil {
		t.Fatal(err)
	}
	lockMalo := strings.Replace(string(lockCrudo), Hash(DemoModule), strings.Repeat("0", 64), 1)
	if err := os.WriteFile(rutaLock, []byte(lockMalo), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := r.Cargar("suma-demo"); err == nil {
		t.Fatal("lockfile que no coincide debe fallar al cargar")
	}
	// Lockfile borrado: al reabrir se crea vacío y Cargar sigue
	// negándose (nada fijado), no se acepta en silencio.
	if err := os.Remove(rutaLock); err != nil {
		t.Fatal(err)
	}
	r2, err := AbrirRegistro(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := r2.Cargar("suma-demo"); err == nil {
		t.Fatal("sin entrada en chase.lock debe fallar al cargar")
	}
}

func TestRegistroConcurrente(t *testing.T) {
	r, _ := abrirTemporal(t)
	origen := escribirOrigen(t, DemoManifest(), DemoModule)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := r.Instalar(origen); err != nil {
				t.Error(err)
			}
			_ = r.Listar()
			_ = r.EsRevocado(DemoManifest())
		}()
	}
	wg.Wait()
	if len(r.Listar()) != 1 {
		t.Fatalf("Listar tras concurrencia = %+v", r.Listar())
	}
}
