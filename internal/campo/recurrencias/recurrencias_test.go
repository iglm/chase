package recurrencias

import (
	"testing"
	"time"
)

func fechas(ts []time.Time) []string {
	out := make([]string, len(ts))
	for i, t := range ts {
		out[i] = t.Format("2006-01-02 15:04")
	}
	return out
}

func iguales(t *testing.T, got []time.Time, esperado []string) {
	t.Helper()
	g := fechas(got)
	if len(g) != len(esperado) {
		t.Fatalf("got %v esperado %v", g, esperado)
	}
	for i := range g {
		if g[i] != esperado[i] {
			t.Fatalf("got %v esperado %v", g, esperado)
		}
	}
}

func TestRRULEDiaria(t *testing.T) {
	r, err := ParseRRULE("FREQ=DAILY;INTERVAL=2;COUNT=4")
	if err != nil {
		t.Fatal(err)
	}
	inicio := time.Date(2026, 1, 1, 6, 0, 0, 0, time.UTC)
	out, err := r.Expandir(inicio, 100)
	if err != nil {
		t.Fatal(err)
	}
	iguales(t, out, []string{"2026-01-01 06:00", "2026-01-03 06:00", "2026-01-05 06:00", "2026-01-07 06:00"})
}

func TestRRULESemanal(t *testing.T) {
	r, _ := ParseRRULE("FREQ=WEEKLY;BYDAY=MO,WE;COUNT=5")
	// 2026-01-05 es lunes.
	inicio := time.Date(2026, 1, 5, 7, 0, 0, 0, time.UTC)
	out, _ := r.Expandir(inicio, 100)
	iguales(t, out, []string{"2026-01-05 07:00", "2026-01-07 07:00", "2026-01-12 07:00",
		"2026-01-14 07:00", "2026-01-19 07:00"})
	// Inicio miércoles con BYDAY lunes: la primera es el lunes siguiente.
	r2, _ := ParseRRULE("FREQ=WEEKLY;BYDAY=MO;COUNT=2")
	out2, _ := r2.Expandir(time.Date(2026, 1, 7, 7, 0, 0, 0, time.UTC), 100)
	iguales(t, out2, []string{"2026-01-12 07:00", "2026-01-19 07:00"})
}

func TestRRULEMensual(t *testing.T) {
	r, _ := ParseRRULE("FREQ=MONTHLY;BYMONTHDAY=15,-1;COUNT=4")
	out, _ := r.Expandir(time.Date(2026, 1, 10, 8, 0, 0, 0, time.UTC), 100)
	iguales(t, out, []string{"2026-01-15 08:00", "2026-01-31 08:00", "2026-02-15 08:00", "2026-02-28 08:00"})
	r2, _ := ParseRRULE("FREQ=MONTHLY;BYDAY=2TU;COUNT=3")
	out2, _ := r2.Expandir(time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC), 100)
	iguales(t, out2, []string{"2026-01-13 08:00", "2026-02-10 08:00", "2026-03-10 08:00"})
	r3, _ := ParseRRULE("FREQ=MONTHLY;BYDAY=-1FR;COUNT=2")
	out3, _ := r3.Expandir(time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC), 100)
	iguales(t, out3, []string{"2026-01-30 08:00", "2026-02-27 08:00"})
	// Día 31 en meses cortos se salta, no se recorta.
	r4, _ := ParseRRULE("FREQ=MONTHLY;BYMONTHDAY=31;COUNT=3")
	out4, _ := r4.Expandir(time.Date(2026, 1, 31, 8, 0, 0, 0, time.UTC), 100)
	iguales(t, out4, []string{"2026-01-31 08:00", "2026-03-31 08:00", "2026-05-31 08:00"})
}

func TestRRULEUntilYAnual(t *testing.T) {
	r, _ := ParseRRULE("FREQ=DAILY;UNTIL=20260105")
	out, _ := r.Expandir(time.Date(2026, 1, 3, 6, 0, 0, 0, time.UTC), 100)
	iguales(t, out, []string{"2026-01-03 06:00", "2026-01-04 06:00", "2026-01-05 06:00"})
	r2, _ := ParseRRULE("FREQ=YEARLY;BYMONTH=3,9;BYMONTHDAY=15;COUNT=4")
	out2, _ := r2.Expandir(time.Date(2026, 1, 1, 6, 0, 0, 0, time.UTC), 100)
	iguales(t, out2, []string{"2026-03-15 06:00", "2026-09-15 06:00", "2027-03-15 06:00", "2027-09-15 06:00"})
	if _, err := ParseRRULE("FREQ=HOURLY;COUNT=3"); err == nil {
		t.Error("HOURLY fuera del subconjunto debió fallar")
	}
	if _, err := ParseRRULE("FREQ=DAILY;BYSETPOS=1"); err == nil {
		t.Error("BYSETPOS fuera del subconjunto debió fallar")
	}
}

func TestCron(t *testing.T) {
	c, err := ParseCron("30 6 * * 1-5")
	if err != nil {
		t.Fatal(err)
	}
	// Viernes 2026-01-02 07:00 -> lunes 2026-01-05 06:30.
	sig, err := c.Siguiente(time.Date(2026, 1, 2, 7, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if sig.Format("2006-01-02 15:04") != "2026-01-05 06:30" {
		t.Errorf("cron laboral: %s", sig)
	}
	c2, _ := ParseCron("*/15 * * * *")
	sig2, _ := c2.Siguiente(time.Date(2026, 1, 1, 10, 7, 0, 0, time.UTC))
	if sig2.Format("15:04") != "10:15" {
		t.Errorf("cron paso: %s", sig2)
	}
	// Semántica OR: día 1 o lunes.
	c3, _ := ParseCron("0 0 1 * 1")
	// 2026-01-01 jueves; siguiente: lunes 2026-01-05.
	sig3, _ := c3.Siguiente(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	if sig3.Format("2006-01-02") != "2026-01-05" {
		t.Errorf("cron OR: %s", sig3)
	}
	if _, err := ParseCron("61 * * * *"); err == nil {
		t.Error("minuto 61 debió fallar")
	}
	if _, err := ParseCron("* * * *"); err == nil {
		t.Error("4 campos debió fallar")
	}
}
