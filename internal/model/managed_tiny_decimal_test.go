package model

import "testing"

// Regression M-220: a custom loopback runtime serving a decimal
// size like qwen2.5-1.5b-instruct must select the tiny profile.
func TestProfileTinyDecimalSizeCustomLoopback(t *testing.T) {
	t.Setenv("CHASE_MODEL_PROFILE", "")
	for _, name := range []string{"qwen2.5-1.5b-instruct", "llama-3.2-3b", "phi-3.8b", "qwen2.5:1.5b"} {
		c := &Client{Provider: "custom", BaseURL: "http://127.0.0.1:8080/v1", Cheap: name}
		if c.ProfileFor(false) != ProfileTiny {
			t.Fatalf("%s en loopback personalizado debe ser tiny", name)
		}
	}
	// Larger sizes stay normal even on loopback.
	c := &Client{Provider: "custom", BaseURL: "http://127.0.0.1:8080/v1", Cheap: "qwen2.5-14b-instruct"}
	if c.ProfileFor(false) == ProfileTiny {
		t.Fatal("14b no debe ser tiny")
	}
}
