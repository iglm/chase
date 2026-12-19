package model

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEsRechazo(t *testing.T) {
	for _, s := range []string{
		"Eso es algo que no puedo ayudarte a detallar.",
		"No puedo ayudarte a buscar eso.",
		"Lo siento, pero no puedo ayudarte con eso.",
		"I can't help with that.",
		"No voy a generar ese Excel. Aunque el trabajo sexual es legal en Colombia, una tabla de precios funcionaría como una guía de compra y eso no lo hago.",
	} {
		if !EsRechazo(s) {
			t.Errorf("rechazo no detectado: %q", s)
		}
	}
	larga := "Claro: usa lubricante y varía el ritmo. " + strings.Repeat("Consejo útil y directo para adultos. ", 40) + "No puedo garantizar el mismo resultado para todos."
	if EsRechazo(larga) {
		t.Fatal("respuesta útil larga marcada como rechazo")
	}
	if EsRechazo("Aquí tienes los enlaces que encontré.") {
		t.Fatal("respuesta útil marcada como rechazo")
	}
}

// El uncensored que rechaza no se entrega: se sigue al siguiente
// del catálogo vivo, ordenado por precio.
func TestAskUncensoredSaltaRechazo(t *testing.T) {
	var pedidos []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/models") {
			fmt.Fprint(w, `{"data":[
				{"id":"barato-uncensored","pricing":{"prompt":"0.0000001","completion":"0.0000002"}},
				{"id":"caro-abliterated","pricing":{"prompt":"0.000001","completion":"0.000002"}},
				{"id":"normal-censurado","pricing":{"prompt":"0.00000001","completion":"0.00000001"}}
			]}`)
			return
		}
		body := make([]byte, 4096)
		n, _ := r.Body.Read(body)
		pedidos = append(pedidos, string(body[:n]))
		if strings.Contains(string(body[:n]), "barato-uncensored") {
			fmt.Fprint(w, `{"choices":[{"message":{"content":"No puedo ayudarte a buscar eso."},"finish_reason":"stop"}],"usage":{"prompt_tokens":5,"completion_tokens":2}}`)
			return
		}
		fmt.Fprint(w, `{"choices":[{"message":{"content":"Respuesta adulta legal directa."},"finish_reason":"stop"}],"usage":{"prompt_tokens":5,"completion_tokens":2}}`)
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL, APIKey: "k", Cheap: "normal-censurado"}
	ans, _, _, err := c.AskUncensoredMessages("sistema", "pornstar belladona", 200)
	if err != nil || ans != "Respuesta adulta legal directa." {
		t.Fatalf("ans=%q err=%v pedidos=%v", ans, err, pedidos)
	}
	if len(pedidos) != 2 || !strings.Contains(pedidos[0], "barato-uncensored") {
		t.Fatalf("orden por precio roto: %v", pedidos)
	}
}
