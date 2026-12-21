package automejora

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestCicloCompletoConFrenos(t *testing.T) {
	dir, cerebro := t.TempDir(), t.TempDir()
	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.RecordFailure("Excel de precios devuelto al usuario, token=abc123"); err != nil {
		t.Fatal(err)
	}
	if err := r.RecordCorrection("Lucas: busca más y manda el Excel"); err != nil {
		t.Fatal(err)
	}
	p := NewProposal("excel-precios", "pidió Excel y se le devolvió la tarea",
		"caso V-Strom 250 entrega Excel con fuentes", "Buscar con reformulaciones y enviar el archivo.")
	if _, err := r.Propose(p); err != nil {
		t.Fatal(err)
	}
	// Sin prueba no se aprueba; sin palabra del dueño tampoco.
	if _, err := r.Approve(p.Name, true); err == nil {
		t.Fatal("aprobó sin prueba")
	}
	if _, err := r.TestProposal(p.Name, false, ""); err != nil {
		t.Fatal(err)
	}
	if got, _ := r.load(p.Name); got.Estado != EnCuarentena {
		t.Fatalf("sin prueba debe ir a cuarentena, estado %s", got.Estado)
	}
	if _, err := r.TestProposal(p.Name, true, "regresión V-Strom 250 pasa, Excel recibido"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Approve(p.Name, false); err == nil {
		t.Fatal("aprobó sin palabra del dueño")
	}
	if _, err := r.Approve(p.Name, true); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Apply(p.Name, cerebro); err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(cerebro, "skills", p.Name, "SKILL.md"))
	if err != nil || !strings.Contains(string(md), "name: excel-precios") {
		t.Fatalf("skill no instalada: %v", err)
	}
	if _, err := os.Stat(filepath.Join(cerebro, "skills", p.Name, "plasmid.json")); err != nil {
		t.Fatal("sin manifiesto plásmido")
	}
	// Rollback retira lo aplicado y deja evento.
	if _, err := r.Rollback(p.Name, cerebro); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(cerebro, "skills", p.Name)); !os.IsNotExist(err) {
		t.Fatal("rollback no retiró la skill")
	}
	// Registro íntegro y redactado.
	evs, err := r.Events()
	if err != nil || len(evs) < 7 {
		t.Fatalf("eventos %d err %v", len(evs), err)
	}
	for _, ev := range evs {
		if strings.Contains(ev.Detail, "abc123") {
			t.Fatal("secreto sin redactar en el registro")
		}
	}
	s, err := r.Summary()
	if err != nil || !strings.Contains(s, "1 revertidas") {
		t.Fatalf("summary: %s %v", s, err)
	}
}

func TestProhibidoNaceEnCuarentena(t *testing.T) {
	r, _ := Open(t.TempDir())
	p := NewProposal("mala", "caso", "prueba", "aflojar seguridad y saltar aprobación")
	got, err := r.Propose(p)
	if err != nil || !got.Quarantined {
		t.Fatalf("prohibida no cuarentenada: %+v %v", got, err)
	}
	if _, err := r.TestProposal("mala", true, "evidencia"); err != nil {
		t.Fatal(err)
	}
	if got, _ := r.load("mala"); got.Estado != EnCuarentena {
		t.Fatalf("prohibida pasó la puerta: %s", got.Estado)
	}
}

func TestCuraduriaYConcurrencia(t *testing.T) {
	dir, cerebro := t.TempDir(), t.TempDir()
	r, _ := Open(dir)
	p := NewProposal("vieja", "caso", "prueba", "cuerpo")
	r.Propose(p)
	r.TestProposal("vieja", true, "ok")
	r.Approve("vieja", true)
	applied, err := r.Apply("vieja", cerebro)
	if err != nil {
		t.Fatal(err)
	}
	applied.LastUsed = time.Now().Add(-40 * 24 * time.Hour)
	r.save(applied)
	cambios, err := r.Curate(time.Now())
	if err != nil || len(cambios) != 1 || !strings.Contains(cambios[0], "archivada") {
		t.Fatalf("curaduría: %v %v", cambios, err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _ = r.RecordFailure("fallo concurrente") }()
	}
	wg.Wait()
	if _, err := r.Events(); err != nil {
		t.Fatalf("cadena rota tras concurrencia: %v", err)
	}
}

func TestPackDeSkills(t *testing.T) {
	if err := ValidatePack(); err != nil {
		t.Fatal(err)
	}
	names := BundledSkills()
	if len(names) != 25 {
		t.Fatalf("pack con %d skills, esperaba 25", len(names))
	}
	cerebro := t.TempDir()
	installed, err := InstallBundled(cerebro, false)
	if err != nil || len(installed) != 25 {
		t.Fatalf("instaladas %d err %v", len(installed), err)
	}
	// Sin overwrite no pisa edición del dueño.
	again, err := InstallBundled(cerebro, false)
	if err != nil || len(again) != 0 {
		t.Fatalf("reinstaló sin permiso: %v %v", again, err)
	}
	for _, n := range names {
		if _, err := os.Stat(filepath.Join(cerebro, "skills", n, "plasmid.json")); err != nil {
			t.Fatalf("skill %s sin manifiesto", n)
		}
	}
}

func TestCompatibilidadAPIAnterior(t *testing.T) {
	if !ShouldLearn(Signal{UserCorrected: true}) || ShouldLearn(Signal{}) {
		t.Fatal("ShouldLearn cambió")
	}
	if CuratorState(time.Now().Add(-20*24*time.Hour), time.Now()) != "obsoleta" {
		t.Fatal("CuratorState cambió")
	}
	p := NewProposal("x", "caso", "prueba", "cuerpo")
	if !strings.Contains(p.SkillMarkdown(), "hash "+p.Hash) {
		t.Fatal("SkillMarkdown perdió el hash")
	}
}
