// Package colombia trae reglas locales colombianas deterministas:
// festivos (fijos, Ley Emiliani y Semana Santa por cómputo pascual),
// calendario laboral, TRM como estructura con fuente/fecha/caducidad
// (nunca inventa el valor: lo trae el llamador de la fuente oficial) y
// retenciones parametrizables. Solo biblioteca estándar.
package colombia

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

// Holiday es un festivo con su fecha efectiva de descanso.
type Holiday struct {
	Date time.Time // medianoche UTC de la fecha calendario
	Name string
}

func date(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

// EasterSunday calcula el Domingo de Resurrección (algoritmo gregoriano
// anónimo / de Meeus).
func EasterSunday(year int) time.Time {
	a := year % 19
	b, c := year/100, year%100
	d, e := b/4, b%4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i, k := c/4, c%4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	month := (h + l - 7*m + 114) / 31
	day := (h+l-7*m+114)%31 + 1
	return date(year, time.Month(month), day)
}

// nextMonday traslada al lunes siguiente si no cae lunes (Ley Emiliani);
// si ya es lunes, se queda.
func nextMonday(d time.Time) time.Time {
	offset := (8 - int(d.Weekday())) % 7 // lunes=1
	if d.Weekday() == time.Monday {
		offset = 0
	} else if d.Weekday() == time.Sunday {
		offset = 1
	}
	return d.AddDate(0, 0, offset)
}

// Holidays devuelve los festivos de Colombia del año, ordenados.
// Fijos: Año Nuevo, Día del Trabajo, Independencia, Batalla de Boyacá,
// Inmaculada Concepción, Navidad. Emiliani (traslado a lunes): Reyes,
// San José, San Pedro y San Pablo, Asunción, Día de la Raza, Todos los
// Santos, Independencia de Cartagena. Por Pascua: Jueves y Viernes
// Santo, Ascensión, Corpus Christi y Sagrado Corazón (estos tres
// trasladados a lunes).
func Holidays(year int) []Holiday {
	easter := EasterSunday(year)
	fixed := []Holiday{
		{date(year, 1, 1), "Año Nuevo"},
		{date(year, 5, 1), "Día del Trabajo"},
		{date(year, 7, 20), "Día de la Independencia"},
		{date(year, 8, 7), "Batalla de Boyacá"},
		{date(year, 12, 8), "Inmaculada Concepción"},
		{date(year, 12, 25), "Navidad"},
		{easter.AddDate(0, 0, -3), "Jueves Santo"},
		{easter.AddDate(0, 0, -2), "Viernes Santo"},
	}
	emiliani := []Holiday{
		{date(year, 1, 6), "Día de los Reyes Magos"},
		{date(year, 3, 19), "Día de San José"},
		{date(year, 6, 29), "San Pedro y San Pablo"},
		{date(year, 8, 15), "Asunción de la Virgen"},
		{date(year, 10, 12), "Día de la Raza"},
		{date(year, 11, 1), "Día de Todos los Santos"},
		{date(year, 11, 11), "Independencia de Cartagena"},
		{easter.AddDate(0, 0, 39), "Ascensión del Señor"},
		{easter.AddDate(0, 0, 60), "Corpus Christi"},
		{easter.AddDate(0, 0, 68), "Sagrado Corazón de Jesús"},
	}
	out := append([]Holiday(nil), fixed...)
	for _, h := range emiliani {
		out = append(out, Holiday{nextMonday(h.Date), h.Name})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date.Before(out[j].Date) })
	return out
}

func holidaySet(year int) map[string]string {
	set := map[string]string{}
	for _, h := range Holidays(year) {
		set[h.Date.Format("2006-01-02")] = h.Name
	}
	return set
}

// IsHoliday dice si la fecha calendario es festivo y cuál.
func IsHoliday(d time.Time) (string, bool) {
	name, ok := holidaySet(d.Year())[d.Format("2006-01-02")]
	return name, ok
}

// IsBusinessDay: lunes a viernes y no festivo.
func IsBusinessDay(d time.Time) bool {
	if d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
		return false
	}
	_, festivo := IsHoliday(d)
	return !festivo
}

// AddBusinessDays suma n días hábiles (n puede ser negativo). El día de
// partida no se cuenta.
func AddBusinessDays(start time.Time, n int) time.Time {
	step := 1
	if n < 0 {
		step = -1
		n = -n
	}
	d := date(start.Year(), start.Month(), start.Day())
	for n > 0 {
		d = d.AddDate(0, 0, step)
		if IsBusinessDay(d) {
			n--
		}
	}
	return d
}

// BusinessDaysBetween cuenta días hábiles en (from, to] si to>=from;
// negativo si to<from.
func BusinessDaysBetween(from, to time.Time) int {
	f := date(from.Year(), from.Month(), from.Day())
	t := date(to.Year(), to.Month(), to.Day())
	if t.Before(f) {
		return -BusinessDaysBetween(to, from)
	}
	count := 0
	for d := f.AddDate(0, 0, 1); !d.After(t); d = d.AddDate(0, 0, 1) {
		if IsBusinessDay(d) {
			count++
		}
	}
	return count
}

// TRM es la tasa representativa del mercado con procedencia obligatoria.
// Este paquete no trae el valor: lo obtiene el llamador de la fuente
// oficial (Banco de la República / Superfinanciera) y aquí solo se
// valida vigencia y se convierte con aritmética entera.
type TRM struct {
	COPCentsPerUSD int64     // centavos de COP por 1 USD
	Source         string    // p. ej. "Banco de la República"
	Date           time.Time // fecha de la tasa
	ValidUntil     time.Time // caducidad declarada
}

// Validate falla cerrado si falta fuente, el valor no es positivo o la
// tasa está vencida: mejor declarar "TRM vencida" que convertir con una
// cifra vieja presentada como de hoy.
func (t TRM) Validate(now time.Time) error {
	if t.COPCentsPerUSD <= 0 {
		return errors.New("colombia: TRM sin valor positivo (no se inventa)")
	}
	if t.Source == "" || t.Date.IsZero() {
		return errors.New("colombia: TRM sin fuente o fecha declaradas")
	}
	if !t.ValidUntil.IsZero() && now.After(t.ValidUntil) {
		return fmt.Errorf("colombia: TRM de %s vencida el %s (fuente %s)",
			t.Date.Format("2006-01-02"), t.ValidUntil.Format("2006-01-02"), t.Source)
	}
	return nil
}

// USDToCOPCents convierte centavos de USD a centavos de COP con redondeo
// mitad hacia arriba, sin float.
func (t TRM) USDToCOPCents(usdCents int64) int64 {
	return (usdCents*t.COPCentsPerUSD + 50) / 100
}

// COPToUSDCents convierte centavos de COP a centavos de USD.
func (t TRM) COPToUSDCents(copCents int64) int64 {
	if t.COPCentsPerUSD == 0 {
		return 0
	}
	return (copCents*100 + t.COPCentsPerUSD/2) / t.COPCentsPerUSD
}

// WithholdingRule es una retención parametrizable: la tarifa y la base
// mínima las pone el usuario/contador según la norma vigente; el paquete
// no congela tarifas que cambian por reforma.
type WithholdingRule struct {
	Name            string
	RateBasisPoints int64 // 250 = 2,50 %
	MinBaseCents    int64 // bajo esta base no se retiene
}

// WithholdingLine es el resultado por regla.
type WithholdingLine struct {
	Name        string
	AmountCents int64
	Applied     bool
}

// CalculateWithholdings aplica las reglas sobre la base en centavos con
// redondeo mitad hacia arriba. Devuelve líneas y total.
func CalculateWithholdings(baseCents int64, rules []WithholdingRule) ([]WithholdingLine, int64, error) {
	if baseCents < 0 {
		return nil, 0, errors.New("colombia: base negativa")
	}
	var lines []WithholdingLine
	var total int64
	for _, r := range rules {
		if r.RateBasisPoints < 0 || r.RateBasisPoints > 10000 {
			return nil, 0, fmt.Errorf("colombia: tarifa inválida en %q", r.Name)
		}
		line := WithholdingLine{Name: r.Name}
		if baseCents >= r.MinBaseCents {
			line.Applied = true
			line.AmountCents = (baseCents*r.RateBasisPoints + 5000) / 10000
			total += line.AmountCents
		}
		lines = append(lines, line)
	}
	return lines, total, nil
}
