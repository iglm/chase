package delegate

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testStore(t *testing.T) (*Store, time.Time) {
	t.Helper()
	now := time.Date(2026, 12, 15, 2, 5, 0, 0, time.UTC)
	return &Store{Dir: t.TempDir(), Now: func() time.Time { return now }}, now
}

func claim(t *testing.T, s *Store, id, worker string, expires time.Time) {
	t.Helper()
	l := Lease{Worker: worker, ClaimedAt: expires.Add(-30 * time.Minute),
		HeartbeatAt: expires.Add(-10 * time.Minute), ExpiresAt: expires}
	data, _ := json.Marshal(l)
	// Atomic claim exactly as the protocol tells Gemini: O_EXCL.
	f, err := os.OpenFile(filepath.Join(s.Dir, id+".lease.json"),
		os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatalf("claim: %v", err)
	}
	f.Write(data)
	f.Close()
}

func TestDelegateLifecycleLeaseAndVerification(t *testing.T) {
	s, now := testStore(t)
	task, err := s.Create("Auditar el libro completo y entregar informe con evidencia")
	if err != nil {
		t.Fatal(err)
	}
	if task.State != "pendiente" || !strings.HasPrefix(task.ID, "ENC-20261215-020500-") {
		t.Fatalf("created: %+v", task)
	}
	body, _ := os.ReadFile(filepath.Join(s.Dir, task.ID+".md"))
	for _, want := range []string{"lease atómico", "heartbeat", "resultado.md", "Productor ≠ verificador"} {
		if !strings.Contains(string(body), want) {
			t.Fatalf("assignment missing %q", want)
		}
	}

	// Verify before delivery: rechazada with the exact missing piece.
	got, verdict, err := s.Verify(task.ID)
	if err != nil || got.State != "rechazada" || !strings.Contains(verdict, "falta") {
		t.Fatalf("early verify: %+v %v\n%s", got, err, verdict)
	}
	os.Remove(filepath.Join(s.Dir, task.ID+".verificacion.md"))

	// Gemini claims with a live lease; a second claim must fail.
	claim(t, s, task.ID, "gemini", now.Add(30*time.Minute))
	if _, err := os.OpenFile(filepath.Join(s.Dir, task.ID+".lease.json"),
		os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644); err == nil {
		t.Fatal("second atomic claim must fail while lease file exists")
	}
	got, _ = s.Get(task.ID)
	if got.State != "reclamada" || got.Lease.Worker != "gemini" {
		t.Fatalf("claimed state: %+v", got)
	}

	// Delivery with evidence -> verificada.
	result := "# Resultado\n\n## Qué se hizo\n\nAuditoría completa del libro, capítulo por capítulo, " +
		"con hallazgos ordenados por impacto y correcciones aplicadas en el manuscrito.\n\n" +
		"## Evidencia\n\n- Archivo: informes/auditoria.md\n- Comando: verificador corrido, 0 errores\n" +
		"archivos_tocados: ninguno\n"
	if err := os.WriteFile(filepath.Join(s.Dir, task.ID+".resultado.md"), []byte(result), 0o644); err != nil {
		t.Fatal(err)
	}
	got, verdict, err = s.Verify(task.ID)
	if err != nil || got.State != "verificada" || !strings.Contains(verdict, "veredicto: verificada") {
		t.Fatalf("verify delivery: %+v %v\n%s", got, err, verdict)
	}
	tasks, _ := s.List()
	if len(tasks) != 1 || tasks[0].State != "verificada" {
		t.Fatalf("list: %+v", tasks)
	}
}

func TestExpiredLeaseReturnsToPending(t *testing.T) {
	s, now := testStore(t)
	task, _ := s.Create("Tarea grande de ejemplo para lease vencido")
	claim(t, s, task.ID, "gemini", now.Add(-time.Minute)) // already expired
	got, _ := s.Get(task.ID)
	if got.State != "pendiente" {
		t.Fatalf("expired lease must free the task, got %s", got.State)
	}
}

func TestDeliveryWithoutEvidenceRejected(t *testing.T) {
	s, now := testStore(t)
	task, _ := s.Create("Otra tarea grande sin evidencia en la entrega")
	claim(t, s, task.ID, "gemini", now.Add(30*time.Minute))
	os.WriteFile(filepath.Join(s.Dir, task.ID+".resultado.md"),
		[]byte(strings.Repeat("listo, créeme. ", 30)), 0o644)
	got, verdict, _ := s.Verify(task.ID)
	if got.State != "rechazada" || !strings.Contains(verdict, "evidencia") {
		t.Fatalf("no-evidence delivery must be rejected: %+v\n%s", got, verdict)
	}
}

func TestDisabledStoreFailsClosed(t *testing.T) {
	s := &Store{}
	if s.Enabled() {
		t.Fatal("empty dir must be disabled")
	}
	if _, err := s.Create("tarea grande cualquiera de prueba"); err == nil {
		t.Fatal("disabled store must refuse")
	}
}

func TestGetRejectsPathTraversalIDs(t *testing.T) {
	s := &Store{Dir: t.TempDir()}
	for _, id := range []string{"../etc/passwd", "ENC-../../x", "ENC-a/b", "ENC-a.md", "", "OTRO-1"} {
		if _, err := s.Get(id); err == nil {
			t.Fatalf("ID %q debió rechazarse", id)
		}
		if _, _, err := s.Verify(id); err == nil {
			t.Fatalf("Verify %q debió rechazarse", id)
		}
	}
}

func TestContractRejectsSecretAndBadHash(t *testing.T) {
	s, now := testStore(t)
	task, _ := s.Create("Tarea grande para contrato con secretos y hashes")
	claim(t, s, task.ID, "gemini", now.Add(30*time.Minute))
	secret := "ghp_" + strings.Repeat("a", 24)
	result := "# Resultado\n\n## Evidencia\n\narchivos_tocados: ninguno\n- token: " + secret + "\n" + strings.Repeat("detalle verificable. ", 10)
	os.WriteFile(filepath.Join(s.Dir, task.ID+".resultado.md"), []byte(result), 0o644)
	got, verdict, _ := s.Verify(task.ID)
	if got.State != "rechazada" || strings.Contains(verdict, secret) || !strings.Contains(verdict, "secreto") {
		t.Fatalf("secret must be rejected without echo: %s\n%s", got.State, verdict)
	}
	// Hash line pointing outside / mismatched is rejected; correct hash passes.
	ws := filepath.Dir(s.Dir)
	os.WriteFile(filepath.Join(ws, "informe.txt"), []byte("hello"), 0o644)
	bad := "# Resultado\n\n## Evidencia\n\n- sha256: " + strings.Repeat("0", 64) + "  informe.txt\n" + strings.Repeat("detalle. ", 20)
	os.WriteFile(filepath.Join(s.Dir, task.ID+".resultado.md"), []byte(bad), 0o644)
	if got, _, _ := s.Verify(task.ID); got.State != "rechazada" {
		t.Fatalf("bad hash must reject, got %s", got.State)
	}
	good := "# Resultado\n\n## Evidencia\n\n- sha256: 2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824  informe.txt\n" + strings.Repeat("detalle. ", 20)
	os.WriteFile(filepath.Join(s.Dir, task.ID+".resultado.md"), []byte(good), 0o644)
	if got, verdict, _ := s.Verify(task.ID); got.State != "verificada" {
		t.Fatalf("good hash must verify: %s\n%s", got.State, verdict)
	}
}
