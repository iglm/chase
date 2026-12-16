package tools

import (
	"strings"
	"testing"
)

func TestBizTradingChat(t *testing.T) {
	cases := []struct{ in, want string }{
		{"valor ganado: bac=100 pv=50 ev=40 ac=50", "CPI=0,8"},
		{"¿cómo va el valor ganado?", "bac="},
		{"ruta crítica: permiso:3; obra:5>permiso; apertura:1>obra; pintura:2", "duración mínima 9"},
		{"pert: optimista=2 probable=5 pesimista=14", "esperada 6"},
		{"salud del proyecto: spi=0,78 cpi=1,04", "ROJO"},
		{"punto de equilibrio: fijos=1000 precio=50 variable=30", "50 unidades"},
		{"margen bruto: ingreso=1000 costo=700", "30%"},
		{"kpi margen_bruto_pct ingreso=1000 costo=700", "semáforo verde"},
		{"kpi", "margen_bruto_pct"},
		{"pareto: cafe=80 panela=15 cacao=5", "[A] cafe"},
		{"correlación: 1 2 3 4 5 | 2 4 6 8 10", "Pearson 1"},
		{"franja de trading XAUUSD", "PRECAUCIÓN"},
		{"línea base ar: 100 101 102", "NO es ARIMA"},
		{"rfm:\ncliente,fecha,monto\nAna,2026-12-01,100\nAna,2026-12-10,50\nLuis,2026-06-01,20", "Ana"},
	}
	for _, c := range cases {
		out, ok := Try(c.in)
		if !ok {
			t.Errorf("Try(%q) no reclamado", c.in)
			continue
		}
		if !strings.Contains(out, c.want) {
			t.Errorf("Try(%q) = %q, quiero que contenga %q", c.in, out, c.want)
		}
	}
	// Conversación ordinaria no se reclama: «despertar» contiene
	// «pert» pero no es la palabra PERT.
	for _, in := range []string{"me voy a despertar temprano mañana", "hola, ¿cómo estás?", "cuéntame un chiste"} {
		if out, ok := Try(in); ok {
			t.Errorf("Try(%q) = %q, no debía reclamarlo", in, out)
		}
	}
	// Catálogo expone las dos herramientas nuevas.
	found := map[string]bool{}
	for _, tool := range Catalog() {
		found[tool.Name] = true
	}
	if !found["chase-negocios"] || !found["chase-trading-analitico-paper"] {
		t.Error("faltan chase-negocios / chase-trading-analitico-paper en el catálogo")
	}
}
