package agent

import "testing"

func TestBusquedaVivaIntent(t *testing.T) {
	for _, m := range []string{"quiero putas", "buscame escorts en pereira", "por que no tienes conexion a la web?", "tienes internet o no?"} {
		n := normalizeChatTokens(m)
		if !adultSearchRe.MatchString(n) && !liveSearchRe.MatchString(n) && !webStatusRe.MatchString(n) {
			t.Fatalf("sin intención: %q -> %q", m, n)
		}
	}
	if adultSearchRe.MatchString(normalizeChatTokens("hola parce como vas")) {
		t.Fatal("charla secuestrada")
	}
}
