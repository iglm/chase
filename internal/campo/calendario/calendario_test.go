package calendario

import (
	"testing"
	"time"
)

func TestFestivos2025(t *testing.T) {
	f := Festivos(2025)
	if len(f) != 18 {
		t.Fatalf("2025 debe tener 18 festivos, tiene %d", len(f))
	}
	esperados := map[string]string{
		"2025-01-01": "Año Nuevo", "2025-01-06": "Día de los Reyes Magos",
		"2025-03-24": "Día de San José", "2025-04-17": "Jueves Santo",
		"2025-04-18": "Viernes Santo", "2025-05-01": "Día del Trabajo",
		"2025-06-02": "Ascensión del Señor", "2025-06-23": "Corpus Christi",
		"2025-06-30": "Sagrado Corazón de Jesús", "2025-06-30b": "",
		"2025-07-20": "Día de la Independencia", "2025-08-07": "Batalla de Boyacá",
		"2025-08-18": "Asunción de la Virgen", "2025-10-13": "Día de la Raza",
		"2025-11-03": "Día de Todos los Santos", "2025-11-17": "Independencia de Cartagena",
		"2025-12-08": "Día de la Inmaculada Concepción", "2025-12-25": "Navidad",
	}
	// San Pedro y San Pablo 2025: 29 jun domingo -> lunes 30 jun (coincide
	// con Sagrado Corazón: dos festivos el mismo lunes).
	conteo30 := 0
	for _, fest := range f {
		clave := fest.Fecha.Format("2006-01-02")
		if clave == "2025-06-30" {
			conteo30++
		}
		if nombre, ok := esperados[clave]; ok && nombre != "" && fest.Nombre != nombre && clave != "2025-06-30" {
			t.Errorf("%s: %q, esperado %q", clave, fest.Nombre, nombre)
		}
	}
	if conteo30 != 2 {
		t.Errorf("el 2025-06-30 deben coincidir 2 festivos, hay %d", conteo30)
	}
	// Reyes 2025 cae lunes: no se traslada.
	for _, fest := range f {
		if fest.Nombre == "Día de los Reyes Magos" && fest.Trasladado {
			t.Error("Reyes 2025 cae lunes y no debe trasladarse")
		}
		if fest.Nombre == "Día de San José" && !fest.Trasladado {
			t.Error("San José 2025 (jueves) debe trasladarse al lunes 24")
		}
	}
}

func TestFestivos2026Nuevo(t *testing.T) {
	f := Festivos(2026)
	if len(f) != 19 {
		t.Fatalf("2026 debe tener 19 festivos (Ley 2578 de 2026), tiene %d", len(f))
	}
	encontrado := false
	for _, fest := range f {
		if fest.Fecha.Format("2006-01-02") == "2026-07-13" {
			encontrado = true
		}
	}
	if !encontrado {
		t.Error("falta Chiquinquirá trasladado al lunes 2026-07-13")
	}
	if len(Festivos(2024)) != 18 {
		t.Error("2024 debe tener 18")
	}
}

func TestPascua(t *testing.T) {
	casos := map[int]string{2024: "2024-03-31", 2025: "2025-04-20", 2026: "2026-04-05", 2027: "2027-03-28"}
	for anio, esperado := range casos {
		if got := Pascua(anio).Format("2006-01-02"); got != esperado {
			t.Errorf("Pascua %d: %s != %s", anio, got, esperado)
		}
	}
}

func TestDiasLaborales(t *testing.T) {
	// Viernes 2025-04-11 + 1 laboral = lunes 14 (sáb/dom fuera).
	desde := time.Date(2025, 4, 11, 0, 0, 0, 0, time.UTC)
	if got := SumarDiasLaborales(desde, 1).Format("2006-01-02"); got != "2025-04-14" {
		t.Errorf("sumar 1: %s", got)
	}
	// Miércoles 2025-04-16 +1 salta Jueves y Viernes Santo y el fin de semana.
	desde = time.Date(2025, 4, 16, 0, 0, 0, 0, time.UTC)
	if got := SumarDiasLaborales(desde, 1).Format("2006-01-02"); got != "2025-04-21" {
		t.Errorf("semana santa: %s", got)
	}
	if got := SumarDiasLaborales(desde, -1).Format("2006-01-02"); got != "2025-04-15" {
		t.Errorf("retroceder: %s", got)
	}
	n := DiasLaboralesEntre(time.Date(2025, 4, 11, 0, 0, 0, 0, time.UTC),
		time.Date(2025, 4, 21, 0, 0, 0, 0, time.UTC))
	if n != 4 { // 14, 15, 16 y 21; 17 y 18 son festivos
		t.Errorf("laborales entre: %d", n)
	}
	if ok, _ := EsFestivo(time.Date(2025, 12, 25, 0, 0, 0, 0, time.UTC)); !ok {
		t.Error("Navidad es festivo")
	}
	if EsDiaLaboral(time.Date(2025, 12, 25, 0, 0, 0, 0, time.UTC)) {
		t.Error("Navidad no es laboral")
	}
	sig := SiguienteFestivo(time.Date(2025, 12, 26, 0, 0, 0, 0, time.UTC))
	if sig.Fecha.Format("2006-01-02") != "2026-01-01" {
		t.Errorf("siguiente festivo: %s", sig.Fecha)
	}
}
