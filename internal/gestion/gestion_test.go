package gestion

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func testStore(t *testing.T) *Store {
	t.Helper()
	s := New(t.TempDir())
	s.Now = func() time.Time { return time.Date(2026, 12, 20, 20, 41, 0, 0, time.UTC) }
	return s
}

func mustHandle(t *testing.T, s *Store, user, text string) string {
	t.Helper()
	out, handled, err := s.Handle(user, text)
	if err != nil {
		t.Fatalf("%q: %v", text, err)
	}
	if !handled {
		t.Fatalf("%q no fue reclamado", text)
	}
	return out
}

func TestCasoFincaCompleto(t *testing.T) {
	s := testStore(t)
	u := "lucas"
	mustHandle(t, s, u, "crea la finca El Venado")
	mustHandle(t, s, u, "vendí café por 2 millones en el lote 3")
	mustHandle(t, s, u, "compré fertilizante por 250 mil para el lote 3")
	mustHandle(t, s, u, "me deben 500 mil por café pergamino, vence 2026-01-15")
	mustHandle(t, s, u, "debo 200 mil al proveedor de insumos")
	out := mustHandle(t, s, u, "cobré 200 mil del café pergamino")
	if !strings.Contains(out, "$300.000") {
		t.Fatalf("cobro parcial: %s", out)
	}
	sum, err := s.Summary(u, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if sum.IncomeCents != 250_000_000 || sum.ExpenseCents != 45_000_000 || sum.NetCents != 205_000_000 {
		t.Fatalf("balance finca: %+v", sum)
	}
	if sum.Receivable != 30_000_000 || sum.Payable != 20_000_000 {
		t.Fatalf("cartera finca: %+v", sum)
	}
	if sum.ByCostCenter["lote 3"] != 175_000_000 {
		t.Fatalf("por lote: %+v", sum.ByCostCenter)
	}
	csv, err := s.ExportCSV(u, "")
	if err != nil || !strings.Contains(csv, "ventas de café") {
		t.Fatalf("csv: %v %s", err, csv)
	}
}

func TestCasoNegocioDistinto(t *testing.T) {
	s := testStore(t)
	u := "panadera"
	mustHandle(t, s, u, "crea el negocio Panadería La Espiga tipo panadería")
	mustHandle(t, s, u, "vendí pan por 180 mil")
	mustHandle(t, s, u, "gasté 60 mil en arriendo")
	mustHandle(t, s, u, "agrega cliente Ana Pérez, calle 10")
	mustHandle(t, s, u, "me deben 40 mil por torta de Ana")
	out := mustHandle(t, s, u, "balance de este mes")
	if !strings.Contains(out, "Panadería La Espiga") || !strings.Contains(out, "$160.000") {
		t.Fatalf("balance panadería: %s", out)
	}
	// Privacidad: otro usuario no ve nada de la panadera.
	bs, err := s.Businesses("otro")
	if err != nil || len(bs) != 0 {
		t.Fatalf("fuga entre usuarios: %v %+v", err, bs)
	}
}

func TestCaficultoresNotasYCompromisos(t *testing.T) {
	s := testStore(t)
	u := "extensionista"
	mustHandle(t, s, u, "agrega caficultor Héctor Enríquez, vereda Cumbarco")
	c, err := s.AddPlace(u, "Héctor", Place{Name: "Finca La Esperanza", Kind: "finca", AreaHa: 3.5, Location: "Cumbarco"})
	if err != nil || len(c.Places) != 1 {
		t.Fatalf("lugar: %v %+v", err, c)
	}
	mustHandle(t, s, u, "registra visita a Héctor: roya en 12% del lote renovado")
	mustHandle(t, s, u, "compromiso con Héctor: entregar análisis de suelo el 2026-01-10")
	out := mustHandle(t, s, u, "ficha de Héctor")
	if !strings.Contains(out, "La Esperanza") || !strings.Contains(out, "roya") {
		t.Fatalf("ficha: %s", out)
	}
	mustHandle(t, s, u, "anota: revisar roya del lote renovado #cafe #roya")
	mustHandle(t, s, u, "recuérdame mañana llamar a Héctor por el análisis")
	notes, err := s.SearchNotes(u, "roya", 10)
	if err != nil || len(notes) != 1 || len(notes[0].Tags) != 2 {
		t.Fatalf("notas: %v %+v", err, notes)
	}
	due, err := s.DueReminders(u, s.Now().Add(48*time.Hour))
	if err != nil || len(due) != 1 {
		t.Fatalf("recordatorios: %v %+v", err, due)
	}
	open, err := s.OpenCommitments(u)
	if err != nil || len(open) != 1 || open[0].Commitment.Due != "2026-01-10" {
		t.Fatalf("compromisos: %v %+v", err, open)
	}
}

func TestRespaldoYRestauracionProbada(t *testing.T) {
	s := testStore(t)
	u := "lucas"
	mustHandle(t, s, u, "crea la finca El Venado")
	mustHandle(t, s, u, "vendí café por 1 millón")
	dest := filepath.Join(t.TempDir(), "respaldo.zip")
	path, hash, err := s.Backup(u, dest)
	if err != nil || hash == "" {
		t.Fatalf("respaldo: %v", err)
	}
	// Dañar el estado vivo y restaurar.
	mustHandle(t, s, u, "gasté 900 mil en insumos")
	if _, err := s.Restore(u, path); err != nil {
		t.Fatal(err)
	}
	sum, err := s.Summary(u, "", "", "")
	if err != nil || sum.ExpenseCents != 0 || sum.IncomeCents != 100_000_000 {
		t.Fatalf("restaurado: %v %+v", err, sum)
	}
	// Respaldo corrupto no destruye.
	b, _ := os.ReadFile(path)
	b[len(b)/2] ^= 0xFF
	bad := filepath.Join(t.TempDir(), "malo.zip")
	_ = os.WriteFile(bad, b, 0o600)
	if _, err := s.Restore(u, bad); err == nil {
		t.Fatal("restauró un respaldo corrupto")
	}
	sum2, _ := s.Summary(u, "", "", "")
	if sum2.IncomeCents != sum.IncomeCents {
		t.Fatal("el respaldo corrupto tocó los datos")
	}
}

func TestNoSecuestraConversacion(t *testing.T) {
	s := testStore(t)
	for _, text := range []string{
		"hola, ¿cómo estás?",
		"cuéntame un chiste de café",
		"¿qué opinas del precio del café?",
	} {
		if _, handled, err := s.Handle("u", text); handled || err != nil {
			t.Fatalf("secuestró %q", text)
		}
	}
}

func TestMontos(t *testing.T) {
	cases := map[string]int64{
		"250 mil": 25_000_000, "2 millones": 200_000_000,
		"$1.250.000": 125_000_000, "80.000": 8_000_000, "80,50": 8_050,
	}
	for in, want := range cases {
		got, ok := ParseAmount(in)
		if !ok || got != want {
			t.Fatalf("%q = %d,%v; quiero %d", in, got, ok, want)
		}
	}
}

func TestConcurrencia(t *testing.T) {
	s := testStore(t)
	u := "u"
	if _, _, err := s.AddBusiness(u, "Tienda", "tienda", "COP"); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = s.AddTransaction(u, TransactionInput{Type: "ingreso", Category: "ventas", AmountCents: 100_000})
		}()
	}
	wg.Wait()
	sum, err := s.Summary(u, "", "", "")
	if err != nil || sum.Count != 20 || sum.IncomeCents != 2_000_000 {
		t.Fatalf("concurrencia: %v %+v", err, sum)
	}
}
