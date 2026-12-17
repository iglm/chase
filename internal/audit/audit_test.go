package audit

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestAuditChainVerifiesAndDetectsAlteration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	c, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Append(Turno, "cheap", "pregunta abierta respondida"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Append(Herramienta, "buscar_web", "consulta de precio"); err != nil {
		t.Fatal(err)
	}
	e3, err := c.Append(Turno, "tool", "cálculo local")
	if err != nil {
		t.Fatal(err)
	}
	if head, seq := c.Head(); head != e3.Hash || seq != 3 {
		t.Fatalf("head incorrecto: %s %d", head, seq)
	}
	if bad, n, err := VerifyFile(path); err != nil || bad != 0 || n != 3 {
		t.Fatalf("cadena sana no verifica: bad=%d n=%d err=%v", bad, n, err)
	}
	// Alter the middle entry: verification must break at seq 2.
	data, _ := os.ReadFile(path)
	tampered := strings.Replace(string(data), "consulta de precio", "consulta alterada", 1)
	if err := os.WriteFile(path, []byte(tampered), 0o600); err != nil {
		t.Fatal(err)
	}
	if bad, _, err := VerifyFile(path); err == nil || bad != 2 {
		t.Fatalf("alteración no detectada en seq 2: bad=%d err=%v", bad, err)
	}
	// A broken chain is never extended silently.
	if _, err := Open(path); err == nil {
		t.Fatal("Open extendió una cadena rota")
	}
}

func TestAuditDetectsDeletion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	c, _ := Open(path)
	for _, s := range []string{"uno", "dos", "tres"} {
		if _, err := c.Append(Turno, "tool", s); err != nil {
			t.Fatal(err)
		}
	}
	lines := strings.Split(strings.TrimSpace(mustRead(t, path)), "\n")
	if err := os.WriteFile(path, []byte(lines[0]+"\n"+lines[2]+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if bad, _, err := VerifyFile(path); err == nil || bad != 3 {
		t.Fatalf("borrado no detectado: bad=%d err=%v", bad, err)
	}
}

func TestAuditNeverStoresSecret(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	c, _ := Open(path)
	if _, err := c.Append(Herramienta, "leer_url", "la clave del wifi es campo2026 y token=sk-1234567890abcdef"); err != nil {
		t.Fatal(err)
	}
	raw := mustRead(t, path)
	if strings.Contains(raw, "campo2026") || strings.Contains(raw, "sk-1234567890abcdef") {
		t.Fatalf("secreto en la cadena: %s", raw)
	}
	if bad, _, err := VerifyFile(path); err != nil || bad != 0 {
		t.Fatalf("cadena con redacción no verifica: bad=%d err=%v", bad, err)
	}
	fi, _ := os.Stat(path)
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("permisos %v, esperado 0600", fi.Mode().Perm())
	}
}

func TestAuditConcurrentAppendsKeepChain(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	c, _ := Open(path)
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := c.Append(Turno, "tool", "turno concurrente"); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if bad, n, err := VerifyFile(path); err != nil || bad != 0 || n != 16 {
		t.Fatalf("concurrencia rompió la cadena: bad=%d n=%d err=%v", bad, n, err)
	}
	// Reopen resumes seq/head instead of restarting.
	c2, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	e, err := c2.Append(Turno, "tool", "tras reinicio")
	if err != nil || e.Seq != 17 {
		t.Fatalf("reanudación incorrecta: %+v err=%v", e, err)
	}
}

func mustRead(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Ola 1: dos procesos (dos Chain) anexando en paralelo al mismo
// archivo no rompen la secuencia gracias al lock de archivo.
func TestCadenaParalelaEntreProcesos(t *testing.T) {
	path := t.TempDir() + "/auditoria.jsonl"
	c1, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	c2, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for _, c := range []*Chain{c1, c2} {
		wg.Add(1)
		go func(c *Chain) {
			defer wg.Done()
			for i := 0; i < 25; i++ {
				if _, err := c.Append(Turno, "cheap", "turno paralelo"); err != nil {
					t.Error(err)
					return
				}
			}
		}(c)
	}
	wg.Wait()
	bad, count, err := VerifyFile(path)
	if err != nil || bad != 0 || count != 50 {
		t.Fatalf("cadena rota: bad=%d count=%d err=%v", bad, count, err)
	}
}
