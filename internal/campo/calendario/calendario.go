// Package calendario implementa la capacidad 63: calendario laboral de
// Colombia (equivalente cosechado de holidays/workalendar, solo stdlib).
//
// Reglas: Ley 51 de 1983 (Ley Emiliani) — seis festivos fijos en su fecha,
// siete trasladados al lunes siguiente si no caen lunes, Jueves y Viernes
// Santo en su día y tres de Pascua trasladados al lunes (Ascensión,
// Corpus Christi, Sagrado Corazón). Desde 2026 se suma el 9 de julio, Día
// de Nuestra Señora del Rosario de Chiquinquirá (Ley 2578 de 2026, también
// con traslado Emiliani; a la fecha de esta cosecha la ley tiene demanda
// ante la Corte Constitucional sin decisión, así que rige). Antes de 2026
// son 18 festivos; desde 2026, 19. No incluye festivos regionales ni
// días de descanso de convenios particulares: eso es dato local.
package calendario

import (
	"sort"
	"time"
)

// Festivo es un día de descanso obligatorio con su fecha de disfrute.
type Festivo struct {
	Fecha      time.Time // día de descanso (medianoche UTC)
	Nombre     string
	Original   time.Time // fecha de la celebración antes del traslado
	Trasladado bool
}

// Pascua devuelve el domingo de Pascua (cómputo gregoriano de Butcher).
func Pascua(anio int) time.Time {
	a := anio % 19
	b, c := anio/100, anio%100
	d, e := b/4, b%4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i, k := c/4, c%4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	mes := (h + l - 7*m + 114) / 31
	dia := (h+l-7*m+114)%31 + 1
	return time.Date(anio, time.Month(mes), dia, 0, 0, 0, 0, time.UTC)
}

func fecha(anio int, mes time.Month, dia int) time.Time {
	return time.Date(anio, mes, dia, 0, 0, 0, 0, time.UTC)
}

// alLunes aplica la Ley Emiliani: si no es lunes, pasa al lunes siguiente.
func alLunes(f time.Time) time.Time {
	if f.Weekday() == time.Monday {
		return f
	}
	dias := (int(time.Monday) - int(f.Weekday()) + 7) % 7
	return f.AddDate(0, 0, dias)
}

// Festivos devuelve los festivos nacionales de Colombia del año, ordenados.
func Festivos(anio int) []Festivo {
	pascua := Pascua(anio)
	type def struct {
		original   time.Time
		nombre     string
		trasladado bool // sujeto a Emiliani
	}
	defs := []def{
		{fecha(anio, 1, 1), "Año Nuevo", false},
		{fecha(anio, 1, 6), "Día de los Reyes Magos", true},
		{fecha(anio, 3, 19), "Día de San José", true},
		{pascua.AddDate(0, 0, -3), "Jueves Santo", false},
		{pascua.AddDate(0, 0, -2), "Viernes Santo", false},
		{fecha(anio, 5, 1), "Día del Trabajo", false},
		{pascua.AddDate(0, 0, 39), "Ascensión del Señor", true},
		{pascua.AddDate(0, 0, 60), "Corpus Christi", true},
		{pascua.AddDate(0, 0, 68), "Sagrado Corazón de Jesús", true},
		{fecha(anio, 6, 29), "San Pedro y San Pablo", true},
		{fecha(anio, 7, 20), "Día de la Independencia", false},
		{fecha(anio, 8, 7), "Batalla de Boyacá", false},
		{fecha(anio, 8, 15), "Asunción de la Virgen", true},
		{fecha(anio, 10, 12), "Día de la Raza", true},
		{fecha(anio, 11, 1), "Día de Todos los Santos", true},
		{fecha(anio, 11, 11), "Independencia de Cartagena", true},
		{fecha(anio, 12, 8), "Día de la Inmaculada Concepción", false},
		{fecha(anio, 12, 25), "Navidad", false},
	}
	if anio >= 2026 {
		defs = append(defs, def{fecha(anio, 7, 9),
			"Día de Nuestra Señora del Rosario de Chiquinquirá", true})
	}
	out := make([]Festivo, 0, len(defs))
	for _, d := range defs {
		f := d.original
		if d.trasladado {
			f = alLunes(f)
		}
		out = append(out, Festivo{Fecha: f, Nombre: d.nombre, Original: d.original,
			Trasladado: !f.Equal(d.original)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Fecha.Before(out[j].Fecha) })
	return out
}

func soloDia(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// EsFestivo dice si el día es festivo nacional y cuál.
func EsFestivo(t time.Time) (bool, string) {
	d := soloDia(t)
	for _, f := range Festivos(d.Year()) {
		if f.Fecha.Equal(d) {
			return true, f.Nombre
		}
	}
	// Un traslado de fin de año podría caer en enero del año siguiente
	// (no ocurre con las fechas actuales, pero se verifica por seguridad).
	for _, f := range Festivos(d.Year() - 1) {
		if f.Fecha.Equal(d) {
			return true, f.Nombre
		}
	}
	return false, ""
}

// EsDiaLaboral: lunes a viernes y no festivo. El sábado laboral depende del
// convenio; quien lo necesite usa EsDiaLaboralConSabado.
func EsDiaLaboral(t time.Time) bool {
	wd := t.Weekday()
	if wd == time.Saturday || wd == time.Sunday {
		return false
	}
	ok, _ := EsFestivo(t)
	return !ok
}

// EsDiaLaboralConSabado: lunes a sábado y no festivo.
func EsDiaLaboralConSabado(t time.Time) bool {
	if t.Weekday() == time.Sunday {
		return false
	}
	ok, _ := EsFestivo(t)
	return !ok
}

// SumarDiasLaborales avanza n días laborales (n negativo retrocede); el día
// de partida no se cuenta.
func SumarDiasLaborales(desde time.Time, n int) time.Time {
	d := soloDia(desde)
	paso := 1
	if n < 0 {
		paso = -1
		n = -n
	}
	for n > 0 {
		d = d.AddDate(0, 0, paso)
		if EsDiaLaboral(d) {
			n--
		}
	}
	return d
}

// DiasLaboralesEntre cuenta días laborales en (desde, hasta] si hasta>desde,
// y el negativo simétrico si hasta<desde.
func DiasLaboralesEntre(desde, hasta time.Time) int {
	a, b := soloDia(desde), soloDia(hasta)
	if b.Before(a) {
		return -DiasLaboralesEntre(b, a)
	}
	n := 0
	for d := a.AddDate(0, 0, 1); !d.After(b); d = d.AddDate(0, 0, 1) {
		if EsDiaLaboral(d) {
			n++
		}
	}
	return n
}

// SiguienteFestivo devuelve el primer festivo en o después de t.
func SiguienteFestivo(t time.Time) Festivo {
	d := soloDia(t)
	for _, f := range Festivos(d.Year()) {
		if !f.Fecha.Before(d) {
			return f
		}
	}
	return Festivos(d.Year() + 1)[0]
}
