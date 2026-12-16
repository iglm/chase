package model

import "testing"

// Chemotaxis wiring (M-258): healthy endpoints climb the gradient,
// an endpoint in circuit-breaker cooldown sinks, configured order
// is preserved when all are healthy, and the offline reserve
// stays pinned last (M-315).
func TestChemotaxisOrdersFallbackChain(t *testing.T) {
	c := &Client{
		BaseURL: "https://api.example/v1", APIKey: "k", Cheap: "primario",
		Fallbacks: []Endpoint{
			{BaseURL: "https://api.example/v1", Model: "respaldo", APIKey: "k"},
			{BaseURL: "http://127.0.0.1:9/v1", Model: "local", Offline: true},
		},
	}
	att := c.attempts(false)
	if len(att) != 3 || att[0].Model != "primario" || att[1].Model != "respaldo" || att[2].Model != "local" {
		t.Fatalf("orden configurado sano debe conservarse, reserva última: %+v", att)
	}
	// Primary fails retryably -> cooldown repels it below the
	// healthy fallback; reserve still last.
	c.tripBreaker(Endpoint{BaseURL: c.BaseURL, Model: "primario"})
	att = c.attempts(false)
	if att[0].Model != "respaldo" || att[1].Model != "primario" || att[2].Model != "local" {
		t.Fatalf("quimiotaxis: sano primero, enfriamiento hunde, reserva última: %+v", att)
	}
	// Recovery clears the repellent and the gradient restores order.
	c.clearBreaker(Endpoint{BaseURL: c.BaseURL, Model: "primario"})
	att = c.attempts(false)
	if att[0].Model != "primario" {
		t.Fatalf("al sanar vuelve el orden configurado: %+v", att)
	}
}
