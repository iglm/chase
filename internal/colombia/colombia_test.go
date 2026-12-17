package colombia

import (
	"testing"
	"time"
)

func findHoliday(year int, name string) (time.Time, bool) {
	for _, h := range Holidays(year) {
		if h.Name == name {
			return h.Date, true
		}
	}
	return time.Time{}, false
}

func TestHolidays2025KnownDates(t *testing.T) {
	// Fechas conocidas de Colombia 2025.
	cases := map[string]string{
		"Año Nuevo":                  "2025-01-01",
		"Día de los Reyes Magos":     "2025-01-06", // lunes, no se traslada
		"Día de San José":            "2025-03-24", // 19 mar mié → lunes 24
		"Jueves Santo":               "2025-04-17",
		"Viernes Santo":              "2025-04-18",
		"Día del Trabajo":            "2025-05-01",
		"Ascensión del Señor":        "2025-06-02",
		"Corpus Christi":             "2025-06-23",
		"San Pedro y San Pablo":      "2025-06-30", // 29 jun dom → lunes 30
		"Sagrado Corazón de Jesús":   "2025-06-30",
		"Día de la Independencia":    "2025-07-20",
		"Batalla de Boyacá":          "2025-08-07",
		"Asunción de la Virgen":      "2025-08-18", // 15 ago vie → lunes 18
		"Día de la Raza":             "2025-10-13", // 12 oct dom → lunes 13
		"Día de Todos los Santos":    "2025-11-03", // 1 nov sáb → lunes 3
		"Independencia de Cartagena": "2025-11-17", // 11 nov mar → lunes 17
		"Inmaculada Concepción":      "2025-12-08",
		"Navidad":                    "2025-12-25",
	}
	if got := len(Holidays(2025)); got != 18 {
		t.Fatalf("Colombia tiene 18 festivos, got %d", got)
	}
	for name, want := range cases {
		d, ok := findHoliday(2025, name)
		if !ok || d.Format("2006-01-02") != want {
			t.Errorf("%s: got %v, esperaba %s", name, d.Format("2006-01-02"), want)
		}
	}
	if e := EasterSunday(2026); e.Format("2006-01-02") != "2026-04-05" {
		t.Fatalf("Pascua 2026: %v", e)
	}
}

func TestBusinessDays(t *testing.T) {
	// Semana Santa 2025: miércoles 16 abr + 1 hábil = lunes 21
	// (jueves y viernes festivos, fin de semana).
	start := date(2025, 4, 16)
	if got := AddBusinessDays(start, 1); got.Format("2006-01-02") != "2025-04-21" {
		t.Fatalf("AddBusinessDays: %v", got)
	}
	if got := AddBusinessDays(date(2025, 4, 21), -1); got.Format("2006-01-02") != "2025-04-16" {
		t.Fatalf("AddBusinessDays negativo: %v", got)
	}
	if n := BusinessDaysBetween(date(2025, 4, 16), date(2025, 4, 21)); n != 1 {
		t.Fatalf("BusinessDaysBetween: %d", n)
	}
	if IsBusinessDay(date(2025, 4, 18)) {
		t.Fatal("Viernes Santo no es hábil")
	}
}

func TestTRMValidationAndConversion(t *testing.T) {
	now := date(2026, 12, 17)
	trm := TRM{COPCentsPerUSD: 400000, Source: "Banco de la República",
		Date: now, ValidUntil: now.AddDate(0, 0, 1)} // 4.000,00 COP/USD de ejemplo
	if err := trm.Validate(now); err != nil {
		t.Fatal(err)
	}
	if got := trm.USDToCOPCents(10000); got != 40000000 { // 100 USD = 400.000 COP
		t.Fatalf("USD→COP: %d centavos", got)
	}
	if got := trm.COPToUSDCents(40000000); got != 10000 {
		t.Fatalf("COP→USD: %d centavos", got)
	}
	vencida := trm
	vencida.ValidUntil = now.AddDate(0, 0, -1)
	if err := vencida.Validate(now); err == nil {
		t.Fatal("TRM vencida debe fallar cerrado")
	}
	if err := (TRM{}).Validate(now); err == nil {
		t.Fatal("TRM vacía no debe validar: el valor no se inventa")
	}
}

func TestWithholdings(t *testing.T) {
	rules := []WithholdingRule{
		{Name: "retefuente ejemplo", RateBasisPoints: 250, MinBaseCents: 100000},
		{Name: "reteica ejemplo", RateBasisPoints: 100, MinBaseCents: 0},
	}
	lines, total, err := CalculateWithholdings(10000000, rules) // base 100.000 COP
	if err != nil {
		t.Fatal(err)
	}
	if lines[0].AmountCents != 250000 || lines[1].AmountCents != 100000 || total != 350000 {
		t.Fatalf("retenciones: %+v total %d", lines, total)
	}
	lines, total, _ = CalculateWithholdings(50000, rules) // bajo base mínima de la primera
	if lines[0].Applied || total != 500 {
		t.Fatalf("base mínima no respetada: %+v total %d", lines, total)
	}
}
