package model

import (
	"sync"
	"testing"
)

// Frente A (2026-12-21): el Client compartido tiene un solo dueño.
// Cambios de proveedor/modelo/motor local concurrentes con
// lecturas snapshot, cadena, intentos y perfil no corren en
// carrera (esta prueba manda bajo -race) y ningún snapshot sale
// desgarrado: proveedor y base siempre casan.
func TestClientDuenoUnicoConcurrente(t *testing.T) {
	c := &Client{Provider: "openrouter", BaseURL: "https://openrouter.ai/api/v1",
		APIKey: "k", Cheap: "modelo-a", Strong: "modelo-b"}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				switch (n + j) % 6 {
				case 0:
					c.SetDaily("modelo-a")
					c.SetStrong("modelo-b")
				case 1:
					snap := c.Snapshot()
					// ApplyLocalEngine es un solo movimiento:
					// llamacpp jamás convive con clave API.
					if snap.Provider == "llamacpp" && snap.HasKey {
						t.Errorf("snapshot desgarrado: %+v", snap)
						return
					}
					_ = c.ChainNames()
					_ = c.Available()
				case 2:
					c.ApplyLocalEngine("llamacpp", "http://127.0.0.1:8080/v1", "local.gguf")
				case 3:
					_ = c.attempts(j%2 == 0)
					_ = c.ProfileFor(j%2 == 0)
					_ = c.CurrentProviderName()
					_ = c.ProviderOptions()
				case 4:
					c.AddOfflineFallback("http://127.0.0.1:8080/v1", "local.gguf")
					c.SetBaseURL("https://openrouter.ai/api/v1")
				case 5:
					_, _ = c.auxEndpoint(AuxDecision)
					_ = c.LastSnapshot()
				}
			}
		}(i)
	}
	wg.Wait()
	snap := c.Snapshot()
	if snap.Cheap == "" {
		t.Fatalf("configuración final vacía: %+v", snap)
	}
}
