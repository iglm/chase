// Package finanzas: finanzas operativas generales (finca, editorial, pyme, hogar, proyecto: el centro es texto libre).
// Libro de movimientos por centro (lote/libro/curso), flujo de caja mensual,
// vencimientos y saldo proyectado. Montos en centavos enteros: sin flotantes
// en dinero.
package finanzas

import (
	"fmt"
	"sort"
	"time"
)

type Movimiento struct {
	Fecha    time.Time
	Centro   string // "lote:...", "libro:...", "curso:...", "finca"
	Concepto string
	Monto    int64      // centavos; + ingreso, - egreso
	Vence    *time.Time // si es compromiso por cobrar/pagar
	Pagado   bool
}

type Libro struct{ Movs []Movimiento }

func (l *Libro) Agregar(m Movimiento) { l.Movs = append(l.Movs, m) }

func (l *Libro) Saldo(centro string, hasta time.Time) int64 {
	var s int64
	for _, m := range l.Movs {
		if centro != "" && m.Centro != centro {
			continue
		}
		if !hasta.IsZero() && m.Fecha.After(hasta) {
			continue
		}
		if m.Vence != nil && !m.Pagado {
			continue // compromiso aún no mueve caja
		}
		s += m.Monto
	}
	return s
}

type MesFlujo struct {
	Mes       string // 2026-12
	Ingresos  int64
	Egresos   int64 // positivo
	Neto      int64
	Acumulado int64
}

func (l *Libro) FlujoMensual(centro string) []MesFlujo {
	porMes := map[string]*MesFlujo{}
	for _, m := range l.Movs {
		if centro != "" && m.Centro != centro {
			continue
		}
		if m.Vence != nil && !m.Pagado {
			continue
		}
		clave := m.Fecha.Format("2006-01")
		f, ok := porMes[clave]
		if !ok {
			f = &MesFlujo{Mes: clave}
			porMes[clave] = f
		}
		if m.Monto >= 0 {
			f.Ingresos += m.Monto
		} else {
			f.Egresos += -m.Monto
		}
		f.Neto += m.Monto
	}
	meses := make([]string, 0, len(porMes))
	for k := range porMes {
		meses = append(meses, k)
	}
	sort.Strings(meses)
	out := make([]MesFlujo, 0, len(meses))
	var acum int64
	for _, k := range meses {
		acum += porMes[k].Neto
		porMes[k].Acumulado = acum
		out = append(out, *porMes[k])
	}
	return out
}

// Vencimientos: compromisos no pagados que vencen en [desde, hasta], ordenados.
func (l *Libro) Vencimientos(desde, hasta time.Time) []Movimiento {
	var out []Movimiento
	for _, m := range l.Movs {
		if m.Vence == nil || m.Pagado {
			continue
		}
		if m.Vence.Before(desde) || m.Vence.After(hasta) {
			continue
		}
		out = append(out, m)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Vence.Before(*out[j].Vence) })
	return out
}

// SaldoProyectado: saldo de caja hoy + compromisos que vencen hasta la fecha.
func (l *Libro) SaldoProyectado(hoy, hasta time.Time) int64 {
	s := l.Saldo("", hoy)
	for _, m := range l.Movs {
		if m.Vence != nil && !m.Pagado && !m.Vence.After(hasta) {
			s += m.Monto
		}
	}
	return s
}

// ResultadoPorCentro: neto pagado por lote/libro/curso.
func (l *Libro) ResultadoPorCentro() map[string]int64 {
	out := map[string]int64{}
	for _, m := range l.Movs {
		if m.Vence != nil && !m.Pagado {
			continue
		}
		out[m.Centro] += m.Monto
	}
	return out
}

func FormatoCOP(centavos int64) string {
	signo := ""
	if centavos < 0 {
		signo = "-"
		centavos = -centavos
	}
	pesos := centavos / 100
	cent := centavos % 100
	s := fmt.Sprintf("%d", pesos)
	// miles con punto
	var grupos []string
	for len(s) > 3 {
		grupos = append([]string{s[len(s)-3:]}, grupos...)
		s = s[:len(s)-3]
	}
	grupos = append([]string{s}, grupos...)
	out := signo + "$"
	for i, g := range grupos {
		if i > 0 {
			out += "."
		}
		out += g
	}
	if cent != 0 {
		out += fmt.Sprintf(",%02d", cent)
	}
	return out
}
