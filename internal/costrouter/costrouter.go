// Package router cosecha OmniRoute y ClawRouter (ambos MIT): enrutado
// consciente de cuota, fallback y costo visible antes de gastar.
package costrouter

import "sort"

type Provider struct {
	Name         string
	QuotaLeft    int
	CostPer1kCOP float64
	Quality      int // 0-100
	Available    bool
}
type Decision struct {
	Provider string
	EstCOP   float64
	Reason   string
}

// Choose elige el proveedor disponible con cuota y calidad mínima,
// menor costo; si ninguno cumple, devuelve ok=false sin gastar.
func Choose(ps []Provider, estTokens, minQuality int) (Decision, bool) {
	var c []Provider
	for _, p := range ps {
		if p.Available && p.QuotaLeft >= estTokens && p.Quality >= minQuality {
			c = append(c, p)
		}
	}
	if len(c) == 0 {
		return Decision{}, false
	}
	sort.Slice(c, func(i, j int) bool { return c[i].CostPer1kCOP < c[j].CostPer1kCOP })
	p := c[0]
	return Decision{p.Name, p.CostPer1kCOP * float64(estTokens) / 1000, "menor costo con cuota y calidad suficientes"}, true
}
