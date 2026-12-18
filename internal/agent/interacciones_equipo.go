package agent

import (
	"fmt"
	"math"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/iglm/chase/internal/session"
	"github.com/iglm/chase/internal/taskstate"
)

// Caso caficultor del equipo (2026-12-18): dosis en lenguaje
// natural («2,6 hectáreas, 260 kg por hectárea, sacos de 50 kg a
// 180.000») se calcula determinista a 0 tokens, y el seguimiento
// («¿y si fueran 3 hectáreas?») reutiliza dosis/saco/precio del
// hilo sin re-preguntar lo ya dado.
var (
	equipoAreaRe   = regexp.MustCompile(`(?i)(\d+(?:[.,]\d+)?)\s*(?:ha\b|hect[aá]reas?\b)`)
	equipoDosisRe  = regexp.MustCompile(`(?i)(\d+(?:[.,]\d+)?)\s*kg\s*(?:/\s*ha\b|por\s+hect[aá]rea\b|por\s+ha\b)`)
	equipoSacoRe   = regexp.MustCompile(`(?i)sacos?\s+de\s+(\d+(?:[.,]\d+)?)\s*kg`)
	equipoPrecioRe = regexp.MustCompile(`(?i)(?:a|\$|precio(?:\s+de)?)\s*\$?\s*(\d{1,3}(?:\.\d{3})+|\d{4,})(?:\s*pesos)?`)
)

func equipoNum(s string) float64 {
	v, _ := parseNum(s)
	return v
}

func (a *Agent) dosisEquipoAnswer(msg string, sess *session.Session) (Reply, bool) {
	low := normLow(msg)
	areaM := equipoAreaRe.FindStringSubmatch(msg)
	if areaM == nil {
		return Reply{}, false
	}
	area := equipoNum(areaM[1])
	dosisM := equipoDosisRe.FindStringSubmatch(msg)
	followUp := dosisM == nil && (strings.Contains(low, "si fueran") || strings.Contains(low, "si fueran") || strings.Contains(low, "y si") || strings.Contains(low, "ahora con") || len(strings.Fields(low)) <= 6)
	if dosisM == nil && !followUp {
		return Reply{}, false
	}
	ctx := ""
	if sess != nil {
		ctx = sess.Context()
	}
	src := msg
	if dosisM == nil {
		src = ctx
		dosisM = equipoDosisRe.FindStringSubmatch(src)
		if dosisM == nil {
			return Reply{}, false
		}
	}
	dosis := equipoNum(dosisM[1])
	sacoKg := 50.0
	if m := equipoSacoRe.FindStringSubmatch(msg); m != nil {
		sacoKg = equipoNum(m[1])
	} else if m := equipoSacoRe.FindStringSubmatch(ctx); m != nil {
		sacoKg = equipoNum(m[1])
	}
	precio := 0.0
	if m := equipoPrecioRe.FindStringSubmatch(msg); m != nil {
		precio = equipoNum(m[1])
	}
	if precio == 0 {
		if m := equipoPrecioRe.FindStringSubmatch(ctx); m != nil {
			precio = equipoNum(m[1])
		}
	}
	if area <= 0 || dosis <= 0 || sacoKg <= 0 {
		return Reply{}, false
	}
	if a.LedgerPath != "" {
		task := "principal"
		if sess != nil && sess.ID != "" {
			task = sess.ID
		}
		if st, err := taskstate.Open(filepath.Join(filepath.Dir(a.LedgerPath), "taskstate.jsonl")); err == nil {
			_ = st.SetFact(task, "area", taskstate.Num(area, "ha"), "usuario")
			_ = st.SetFact(task, "dosis", taskstate.Num(dosis, "kg/ha"), "usuario")
			_ = st.SetDerived(task, "total", "area*dosis", []string{"area", "dosis"}, taskstate.Num(area*dosis, "kg"))
			_ = st.Close()
		}
	}
	kilos := area * dosis
	sacos := int(math.Ceil(kilos / sacoKg))
	text := fmt.Sprintf("Para %s ha a %s kg/ha necesitas %s kg, es decir %d sacos de %s kg (redondeo hacia arriba para comprar completo, calculado local a 0 tokens).",
		fmtPlanNum(area), fmtPlanNum(dosis), fmtPlanNum(kilos), sacos, fmtPlanNum(sacoKg))
	if precio > 0 {
		text += fmt.Sprintf(" Costo: %d sacos × %s = %s pesos.", sacos, equipoPesos(precio), equipoPesos(float64(sacos)*precio))
	} else {
		text += " Me falta el precio por saco para darte el costo en pesos."
	}
	return Reply{Text: text, Route: "deterministic"}, true
}

// equipoPesos formatea pesos es-CO con miles por punto: 2520000 → 2.520.000.
func equipoPesos(v float64) string {
	n := int64(math.Round(v))
	s := fmt.Sprintf("%d", n)
	var out []byte
	for i, c := range []byte(s) {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, '.')
		}
		out = append(out, c)
	}
	return string(out)
}
