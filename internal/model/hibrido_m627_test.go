package model

import "testing"

// M-627: híbrido local+API. Lo diario corre local; el fuerte vive
// en la API paga (nunca se manda su nombre al motor local) y la
// API queda como primer respaldo si el local falla.
func TestHibridoLocalAPI(t *testing.T) {
	c := &Client{Provider: "legacy", BaseURL: "https://api.example.com/v1", APIKey: "k", Cheap: "api-diaria", Strong: "api-fuerte"}
	c.ApplyHybridLocalEngine("llamacpp", "http://127.0.0.1:49152/v1", "granite-3.1-8b-instruct",
		"https://api.example.com/v1", "k", "api-diaria", "api-fuerte")
	snap := c.Snapshot()
	if !snap.Hybrid || snap.Cheap != "granite-3.1-8b-instruct" || snap.Strong != "api-fuerte" || snap.APIModel != "api-diaria" {
		t.Fatalf("snapshot híbrido malo: %+v", snap)
	}
	daily := c.attempts(false)
	if len(daily) < 2 || daily[0].Model != "granite-3.1-8b-instruct" || !isLoopbackBase(daily[0].BaseURL) {
		t.Fatalf("diario debe ir local primero: %+v", daily)
	}
	if daily[1].Model != "api-diaria" || isLoopbackBase(daily[1].BaseURL) {
		t.Fatalf("primer respaldo debe ser la API paga: %+v", daily)
	}
	strong := c.attempts(true)
	if len(strong) < 2 || strong[0].Model != "api-fuerte" || isLoopbackBase(strong[0].BaseURL) {
		t.Fatalf("fuerte debe ir a la API, no al motor local: %+v", strong)
	}
	if strong[1].Model != "granite-3.1-8b-instruct" {
		t.Fatalf("tras el fuerte cae al local: %+v", strong)
	}
	// Sin API previa no hay híbrido fingido.
	c2 := &Client{}
	c2.ApplyHybridLocalEngine("llamacpp", "http://127.0.0.1:1/v1", "local", "", "", "", "")
	if c2.Snapshot().Hybrid {
		t.Fatal("híbrido sin API es mentira")
	}
}

func TestHibridoDesdeEnv(t *testing.T) {
	t.Setenv("CHASE_PROVIDER", "llamacpp")
	t.Setenv("CHASE_MODEL_CHEAP", "granite-3.1-8b-instruct")
	t.Setenv("CHASE_HYBRID", "local-api")
	t.Setenv("CHASE_HYBRID_API_BASE", "https://api.example.com/v1")
	t.Setenv("CHASE_HYBRID_API_MODEL", "api-diaria")
	t.Setenv("CHASE_HYBRID_STRONG", "api-fuerte")
	t.Setenv("CHASE_API_KEY", "k")
	c := FromEnv()
	snap := c.Snapshot()
	if !snap.Hybrid || snap.Strong != "api-fuerte" || snap.APIModel != "api-diaria" {
		t.Fatalf("híbrido desde env malo: %+v", snap)
	}
}
