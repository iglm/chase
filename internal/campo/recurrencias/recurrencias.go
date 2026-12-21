// Package recurrencias implementa la capacidad 64: recurrencias RRULE
// (subconjunto de RFC 5545, equivalente a dateutil.rrule) y cron de 5
// campos (equivalente a croniter), solo biblioteca estándar.
//
// Subconjunto RRULE declarado: FREQ=DAILY|WEEKLY|MONTHLY|YEARLY,
// INTERVAL, COUNT, UNTIL (fecha o fecha-hora UTC), BYDAY (MO..SU, con
// ordinal en MONTHLY/YEARLY p. ej. 2TU, -1FR), BYMONTHDAY (con negativos),
// BYMONTH, BYYEARDAY no, BYSETPOS no, BYHOUR/BYMINUTE no (la hora la pone
// el inicio). WKST se asume lunes. Fuera del subconjunto se devuelve error,
// nunca una expansión silenciosamente distinta.
package recurrencias

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Regla es una RRULE ya parseada.
type Regla struct {
	Freq       string // DAILY, WEEKLY, MONTHLY, YEARLY
	Intervalo  int
	Count      int       // 0 = sin límite
	Until      time.Time // cero = sin límite; inclusive
	ByDay      []DiaSemanaOrdinal
	ByMonthDay []int
	ByMonth    []int
}

// DiaSemanaOrdinal: Ordinal 0 = todos; 2 = segundo del mes; -1 = último.
type DiaSemanaOrdinal struct {
	Dia     time.Weekday
	Ordinal int
}

var dias = map[string]time.Weekday{
	"MO": time.Monday, "TU": time.Tuesday, "WE": time.Wednesday,
	"TH": time.Thursday, "FR": time.Friday, "SA": time.Saturday, "SU": time.Sunday,
}

// ParseRRULE parsea "FREQ=WEEKLY;INTERVAL=2;BYDAY=MO,WE;COUNT=10".
func ParseRRULE(s string) (Regla, error) {
	r := Regla{Intervalo: 1}
	s = strings.TrimSpace(strings.TrimPrefix(strings.ToUpper(strings.TrimSpace(s)), "RRULE:"))
	if s == "" {
		return r, errors.New("RRULE vacía")
	}
	for _, parte := range strings.Split(s, ";") {
		kv := strings.SplitN(parte, "=", 2)
		if len(kv) != 2 {
			return r, fmt.Errorf("parte RRULE inválida: %q", parte)
		}
		clave, valor := kv[0], kv[1]
		switch clave {
		case "FREQ":
			switch valor {
			case "DAILY", "WEEKLY", "MONTHLY", "YEARLY":
				r.Freq = valor
			default:
				return r, fmt.Errorf("FREQ fuera del subconjunto: %s", valor)
			}
		case "INTERVAL":
			n, err := strconv.Atoi(valor)
			if err != nil || n < 1 {
				return r, fmt.Errorf("INTERVAL inválido: %s", valor)
			}
			r.Intervalo = n
		case "COUNT":
			n, err := strconv.Atoi(valor)
			if err != nil || n < 1 {
				return r, fmt.Errorf("COUNT inválido: %s", valor)
			}
			r.Count = n
		case "UNTIL":
			t, err := parseUntil(valor)
			if err != nil {
				return r, err
			}
			r.Until = t
		case "BYDAY":
			for _, tok := range strings.Split(valor, ",") {
				d, err := parseDiaOrdinal(tok)
				if err != nil {
					return r, err
				}
				r.ByDay = append(r.ByDay, d)
			}
		case "BYMONTHDAY":
			for _, tok := range strings.Split(valor, ",") {
				n, err := strconv.Atoi(tok)
				if err != nil || n == 0 || n > 31 || n < -31 {
					return r, fmt.Errorf("BYMONTHDAY inválido: %s", tok)
				}
				r.ByMonthDay = append(r.ByMonthDay, n)
			}
		case "BYMONTH":
			for _, tok := range strings.Split(valor, ",") {
				n, err := strconv.Atoi(tok)
				if err != nil || n < 1 || n > 12 {
					return r, fmt.Errorf("BYMONTH inválido: %s", tok)
				}
				r.ByMonth = append(r.ByMonth, n)
			}
		default:
			return r, fmt.Errorf("clave RRULE fuera del subconjunto: %s", clave)
		}
	}
	if r.Freq == "" {
		return r, errors.New("RRULE sin FREQ")
	}
	return r, nil
}

func parseUntil(v string) (time.Time, error) {
	for _, layout := range []string{"20060102T150405Z", "20060102T150405", "20060102"} {
		if t, err := time.ParseInLocation(layout, v, time.UTC); err == nil {
			if layout == "20060102" {
				// UNTIL solo fecha: incluye todo ese día.
				return t.Add(24*time.Hour - time.Second), nil
			}
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("UNTIL inválido: %s", v)
}

func parseDiaOrdinal(tok string) (DiaSemanaOrdinal, error) {
	if len(tok) < 2 {
		return DiaSemanaOrdinal{}, fmt.Errorf("BYDAY inválido: %s", tok)
	}
	dia, ok := dias[tok[len(tok)-2:]]
	if !ok {
		return DiaSemanaOrdinal{}, fmt.Errorf("BYDAY inválido: %s", tok)
	}
	ord := 0
	if pref := tok[:len(tok)-2]; pref != "" {
		n, err := strconv.Atoi(pref)
		if err != nil || n == 0 || n > 53 || n < -53 {
			return DiaSemanaOrdinal{}, fmt.Errorf("BYDAY inválido: %s", tok)
		}
		ord = n
	}
	return DiaSemanaOrdinal{Dia: dia, Ordinal: ord}, nil
}

// Expandir genera ocurrencias desde inicio (inclusive si cumple la regla),
// hasta Count, Until o limite (lo primero que se alcance). limite debe ser
// positivo: es la protección contra reglas infinitas.
func (r Regla) Expandir(inicio time.Time, limite int) ([]time.Time, error) {
	if limite <= 0 {
		return nil, errors.New("limite debe ser positivo")
	}
	if r.Intervalo < 1 {
		r.Intervalo = 1
	}
	var out []time.Time
	agregar := func(t time.Time) bool { // devuelve false si hay que parar
		if t.Before(inicio) {
			return true
		}
		if !r.Until.IsZero() && t.After(r.Until) {
			return false
		}
		out = append(out, t)
		if r.Count > 0 && len(out) >= r.Count {
			return false
		}
		return len(out) < limite
	}
	// Tope de periodos explorados para no ciclar con reglas sin ocurrencias.
	const maxPeriodos = 100000
	switch r.Freq {
	case "DAILY":
		for i := 0; i < maxPeriodos; i++ {
			t := inicio.AddDate(0, 0, i*r.Intervalo)
			if !r.Until.IsZero() && t.After(r.Until) {
				return out, nil
			}
			if r.cumpleFiltrosDia(t) {
				if !agregar(t) {
					return out, nil
				}
			}
		}
	case "WEEKLY":
		// Semana que contiene el inicio, lunes como primer día.
		lunes := inicio.AddDate(0, 0, -diasDesdeLunes(inicio))
		seleccion := r.ByDay
		if len(seleccion) == 0 {
			seleccion = []DiaSemanaOrdinal{{Dia: inicio.Weekday()}}
		}
		for sem := 0; sem < maxPeriodos; sem++ {
			base := lunes.AddDate(0, 0, sem*7*r.Intervalo)
			if !r.Until.IsZero() && base.After(r.Until.AddDate(0, 0, 7)) {
				return out, nil
			}
			var semana []time.Time
			for _, d := range seleccion {
				t := base.AddDate(0, 0, diasDesdeLunesDia(d.Dia))
				if r.cumpleFiltrosDia(t) {
					semana = append(semana, t)
				}
			}
			sort.Slice(semana, func(i, j int) bool { return semana[i].Before(semana[j]) })
			for _, t := range semana {
				if !agregar(t) {
					return out, nil
				}
			}
		}
	case "MONTHLY", "YEARLY":
		for i := 0; i < maxPeriodos; i++ {
			var meses []time.Time
			if r.Freq == "MONTHLY" {
				meses = []time.Time{time.Date(inicio.Year(), inicio.Month()+time.Month(i*r.Intervalo), 1,
					inicio.Hour(), inicio.Minute(), inicio.Second(), inicio.Nanosecond(), inicio.Location())}
			} else {
				anio := inicio.Year() + i*r.Intervalo
				lista := r.ByMonth
				if len(lista) == 0 {
					lista = []int{int(inicio.Month())}
				}
				for _, m := range lista {
					meses = append(meses, time.Date(anio, time.Month(m), 1,
						inicio.Hour(), inicio.Minute(), inicio.Second(), inicio.Nanosecond(), inicio.Location()))
				}
			}
			for _, mes := range meses {
				if !r.Until.IsZero() && mes.After(r.Until.AddDate(0, 1, 0)) {
					return out, nil
				}
				for _, t := range r.diasDelMes(mes, inicio) {
					if !agregar(t) {
						return out, nil
					}
				}
			}
		}
	default:
		return nil, fmt.Errorf("FREQ fuera del subconjunto: %s", r.Freq)
	}
	return out, nil
}

func diasDesdeLunes(t time.Time) int { return diasDesdeLunesDia(t.Weekday()) }
func diasDesdeLunesDia(d time.Weekday) int {
	return (int(d) - int(time.Monday) + 7) % 7
}

// cumpleFiltrosDia aplica BYMONTH y, en DAILY/WEEKLY, BYDAY/BYMONTHDAY como filtro.
func (r Regla) cumpleFiltrosDia(t time.Time) bool {
	if len(r.ByMonth) > 0 && r.Freq != "YEARLY" {
		ok := false
		for _, m := range r.ByMonth {
			ok = ok || int(t.Month()) == m
		}
		if !ok {
			return false
		}
	}
	if r.Freq == "DAILY" {
		if len(r.ByDay) > 0 {
			ok := false
			for _, d := range r.ByDay {
				ok = ok || d.Dia == t.Weekday()
			}
			if !ok {
				return false
			}
		}
		if len(r.ByMonthDay) > 0 && !coincideDiaMes(t, r.ByMonthDay) {
			return false
		}
	}
	if r.Freq == "WEEKLY" && len(r.ByMonthDay) > 0 && !coincideDiaMes(t, r.ByMonthDay) {
		return false
	}
	return true
}

func coincideDiaMes(t time.Time, lista []int) bool {
	ultimo := time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	for _, n := range lista {
		d := n
		if d < 0 {
			d = ultimo + n + 1
		}
		if t.Day() == d {
			return true
		}
	}
	return false
}

// diasDelMes resuelve las ocurrencias de un mes para MONTHLY/YEARLY.
func (r Regla) diasDelMes(mes, inicio time.Time) []time.Time {
	ultimo := time.Date(mes.Year(), mes.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	vistos := map[int]bool{}
	var diasMes []int
	agregarDia := func(d int) {
		if d >= 1 && d <= ultimo && !vistos[d] {
			vistos[d] = true
			diasMes = append(diasMes, d)
		}
	}
	if len(r.ByMonthDay) == 0 && len(r.ByDay) == 0 {
		agregarDia(inicio.Day())
	}
	for _, n := range r.ByMonthDay {
		d := n
		if d < 0 {
			d = ultimo + n + 1
		}
		agregarDia(d)
	}
	for _, bd := range r.ByDay {
		var coincidencias []int
		for d := 1; d <= ultimo; d++ {
			t := time.Date(mes.Year(), mes.Month(), d, 0, 0, 0, 0, time.UTC)
			if t.Weekday() == bd.Dia {
				coincidencias = append(coincidencias, d)
			}
		}
		if bd.Ordinal == 0 {
			for _, d := range coincidencias {
				agregarDia(d)
			}
		} else if bd.Ordinal > 0 && bd.Ordinal <= len(coincidencias) {
			agregarDia(coincidencias[bd.Ordinal-1])
		} else if bd.Ordinal < 0 && -bd.Ordinal <= len(coincidencias) {
			agregarDia(coincidencias[len(coincidencias)+bd.Ordinal])
		}
	}
	sort.Ints(diasMes)
	out := make([]time.Time, 0, len(diasMes))
	for _, d := range diasMes {
		out = append(out, time.Date(mes.Year(), mes.Month(), d,
			inicio.Hour(), inicio.Minute(), inicio.Second(), inicio.Nanosecond(), inicio.Location()))
	}
	return out
}

// --- Cron de 5 campos -------------------------------------------------------

// Cron es una expresión cron parseada: minuto hora día-mes mes día-semana.
// Soporta *, listas, rangos y pasos (*/n, a-b/n). Día-semana 0 y 7 = domingo.
// Semántica Vixie: si día-mes y día-semana están restringidos, basta que uno
// coincida (OR); si uno es *, manda el otro.
type Cron struct {
	Minutos, Horas, DiasMes, Meses, DiasSemana map[int]bool
	domRestringido, dowRestringido             bool
}

// ParseCron parsea una expresión cron de 5 campos.
func ParseCron(expr string) (Cron, error) {
	campos := strings.Fields(expr)
	if len(campos) != 5 {
		return Cron{}, fmt.Errorf("cron debe tener 5 campos, tiene %d", len(campos))
	}
	var c Cron
	var err error
	if c.Minutos, err = parseCampoCron(campos[0], 0, 59); err != nil {
		return c, err
	}
	if c.Horas, err = parseCampoCron(campos[1], 0, 23); err != nil {
		return c, err
	}
	if c.DiasMes, err = parseCampoCron(campos[2], 1, 31); err != nil {
		return c, err
	}
	if c.Meses, err = parseCampoCron(campos[3], 1, 12); err != nil {
		return c, err
	}
	if c.DiasSemana, err = parseCampoCron(campos[4], 0, 7); err != nil {
		return c, err
	}
	if c.DiasSemana[7] {
		c.DiasSemana[0] = true
		delete(c.DiasSemana, 7)
	}
	c.domRestringido = campos[2] != "*"
	c.dowRestringido = campos[4] != "*"
	return c, nil
}

func parseCampoCron(s string, min, max int) (map[int]bool, error) {
	out := map[int]bool{}
	for _, parte := range strings.Split(s, ",") {
		paso := 1
		base := parte
		if i := strings.Index(parte, "/"); i >= 0 {
			base = parte[:i]
			n, err := strconv.Atoi(parte[i+1:])
			if err != nil || n < 1 {
				return nil, fmt.Errorf("paso cron inválido: %s", parte)
			}
			paso = n
		}
		lo, hi := min, max
		if base != "*" {
			if i := strings.Index(base, "-"); i >= 0 {
				var err error
				if lo, err = strconv.Atoi(base[:i]); err != nil {
					return nil, fmt.Errorf("rango cron inválido: %s", parte)
				}
				if hi, err = strconv.Atoi(base[i+1:]); err != nil {
					return nil, fmt.Errorf("rango cron inválido: %s", parte)
				}
			} else {
				n, err := strconv.Atoi(base)
				if err != nil {
					return nil, fmt.Errorf("valor cron inválido: %s", parte)
				}
				lo, hi = n, n
			}
		}
		if lo < min || hi > max || lo > hi {
			return nil, fmt.Errorf("valor cron fuera de rango [%d,%d]: %s", min, max, parte)
		}
		for v := lo; v <= hi; v += paso {
			out[v] = true
		}
	}
	return out, nil
}

// Coincide dice si el minuto de t cumple la expresión.
func (c Cron) Coincide(t time.Time) bool {
	if !c.Minutos[t.Minute()] || !c.Horas[t.Hour()] || !c.Meses[int(t.Month())] {
		return false
	}
	dom := c.DiasMes[t.Day()]
	dow := c.DiasSemana[int(t.Weekday())]
	switch {
	case c.domRestringido && c.dowRestringido:
		return dom || dow
	case c.domRestringido:
		return dom
	case c.dowRestringido:
		return dow
	}
	return true
}

// Siguiente devuelve la primera ocurrencia estrictamente después de desde
// (resolución de minuto, búsqueda acotada a 5 años).
func (c Cron) Siguiente(desde time.Time) (time.Time, error) {
	t := desde.Truncate(time.Minute).Add(time.Minute)
	limite := desde.AddDate(5, 0, 0)
	for t.Before(limite) {
		if c.Coincide(t) {
			return t, nil
		}
		t = t.Add(time.Minute)
	}
	return time.Time{}, errors.New("sin ocurrencia cron en 5 años")
}
