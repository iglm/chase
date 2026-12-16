package microbe

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
	"time"
)

func TestSporeRevivesAndRejectsTampering(t *testing.T) {
	now := time.Date(2026, 12, 15, 22, 35, 0, 0, time.UTC)
	sp, err := Sporulate("usb-demo", "standby", map[string]string{"cerebro": "notas", "idioma": "es"}, now)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := sp.Marshal()
	back, err := UnmarshalSpore(b)
	if err != nil || back.Instance != "usb-demo" {
		t.Fatalf("la espora sana debe revivir: %v %+v", err, back)
	}
	sp.State["cerebro"] = "otro"
	if err := sp.Germinate(); err == nil {
		t.Fatal("una espora alterada no debe revivir")
	}
}

func TestSporeRefusesSecrets(t *testing.T) {
	if _, err := Sporulate("x", "active", map[string]string{"api_key": "demo"}, time.Now()); err == nil {
		t.Fatal("una espora nunca viaja con credenciales")
	}
}

func TestPlasmidRestriction(t *testing.T) {
	payload := []byte("habilidad demo")
	sum := sha256.Sum256(payload)
	p := Plasmid{Name: "graficos", Version: "1.0", Capabilities: []string{"charts"}, PayloadHash: hex.EncodeToString(sum[:])}
	if err := AcceptPlasmid(p, payload, map[string]bool{"charts": true}); err != nil {
		t.Fatalf("plasmido permitido debe entrar: %v", err)
	}
	if err := AcceptPlasmid(p, payload, map[string]bool{}); err == nil {
		t.Fatal("capacidad no permitida debe cortarse (restriccion)")
	}
	if err := AcceptPlasmid(p, []byte("alterado"), map[string]bool{"charts": true}); err == nil {
		t.Fatal("hash distinto debe cortarse (restriccion)")
	}
}

func TestQuorumNeedsIndependentSignals(t *testing.T) {
	q := NewQuorum(2)
	if q.Signal("servidor") {
		t.Fatal("una sola senal no es quorum")
	}
	if q.Signal("servidor") {
		t.Fatal("la misma fuente dos veces no finge poblacion")
	}
	if !q.Signal("usb") {
		t.Fatal("dos fuentes independientes si alcanzan quorum")
	}
}

func TestCRISPRRemembersBadPattern(t *testing.T) {
	c := NewCRISPR()
	c.Learn("patron-malo-demo", "ejemplo sintetico")
	label, hit := c.Match("texto con PATRON-MALO-DEMO dentro", map[string]string{"patron-malo-demo": "ejemplo sintetico"})
	if !hit || label != "ejemplo sintetico" {
		t.Fatalf("CRISPR debe reconocer lo aprendido: %q %v", label, hit)
	}
	if _, hit := c.Match("texto limpio", map[string]string{"patron-malo-demo": "x"}); hit {
		t.Fatal("texto limpio no debe disparar CRISPR")
	}
}

func TestChemotaxisClimbsNetGradient(t *testing.T) {
	best, ok := Chemotaxis([]Gradient{
		{Name: "caro", Score: 10, Cost: 9},
		{Name: "barato", Score: 6, Cost: 1},
	})
	if !ok || best.Name != "barato" {
		t.Fatalf("debe subir por gradiente neto, no por score bruto: %+v", best)
	}
	if _, ok := Chemotaxis(nil); ok {
		t.Fatal("sin gradientes no hay movimiento")
	}
}

func TestRankGradientsFullOrdering(t *testing.T) {
	ranked := RankGradients([]Gradient{
		{Name: "enfriando", Score: 3, Cost: 100},
		{Name: "primario", Score: 3, Cost: 0},
		{Name: "respaldo", Score: 2, Cost: 0},
	})
	if ranked[0].Name != "primario" || ranked[1].Name != "respaldo" || ranked[2].Name != "enfriando" {
		t.Fatalf("gradiente neto ordena sano > respaldo > enfriando: %+v", ranked)
	}
	best, ok := Chemotaxis(ranked)
	if !ok || best.Name != ranked[0].Name {
		t.Fatalf("Chemotaxis es la cabeza del ranking: %+v", best)
	}
}

func TestCRISPRSpacersPersistHashesOnly(t *testing.T) {
	c := NewCRISPR()
	c.Learn("patron-malo-demo", "ejemplo sintetico")
	spacers := c.Spacers()
	for h := range spacers {
		if h == "patron-malo-demo" || len(h) != 64 {
			t.Fatalf("solo hashes SHA-256 viajan: %q", h)
		}
	}
	restored := NewCRISPR()
	restored.LoadSpacers(spacers)
	if restored.Count() != 1 {
		t.Fatalf("restaurado debe recordar 1 firma: %d", restored.Count())
	}
	if _, hit := restored.Match("con PATRON-MALO-DEMO dentro", map[string]string{"patron-malo-demo": "x"}); !hit {
		t.Fatal("la memoria restaurada debe reconocer el patrón")
	}
}
