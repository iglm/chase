package agent

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/model"
	"github.com/iglm/chase/internal/web"
)

// Caso exacto de Lucas (2026-12-19 02:07): «para que putas sirve
// entonces freebsd» cayó en la ruta de escorts por la grosería,
// buscó con la grosería en la consulta y volvió el volcado crudo
// de enlaces irrelevantes. La grosería-muleta no es pedido adulto,
// la consulta se limpia conservando la intención y la pregunta
// factual común no va a la web.
func TestGroseriaMuletaNoSecuestraRutaAdulta(t *testing.T) {
	for _, msg := range []string{
		"para que putas sirve entonces freebsd",
		"que putas es freebsd",
		"como putas funciona esto",
		"para qué mierda sirve un servidor",
		"donde putas queda sevilla valle",
		"que carajo es una goroutine",
	} {
		if clase := clasificarAdulto(msg); clase != adultoNinguno {
			t.Errorf("clasificarAdulto(%q) = %v, la muletilla secuestró la ruta adulta", msg, clase)
		}
		if adultoLegalIntent(msg) {
			t.Errorf("adultoLegalIntent(%q) = true por la muletilla", msg)
		}
	}
	// El pedido adulto real sigue entrando, sin censura propia.
	for msg, clase := range map[string]claseAdulto{
		"quiero putas":                         adultoEscorts,
		"búscame escorts en pereira":           adultoEscorts,
		"putas en pereira":                     adultoEscorts,
		"escorts":                              adultoEscorts,
		"ok búscame videos porno de belladona": adultoPorno,
	} {
		if got := clasificarAdulto(msg); got != clase {
			t.Errorf("clasificarAdulto(%q) = %v, quiero %v", msg, got, clase)
		}
	}
	// La ruta viva tampoco lo secuestra a web: es conversación.
	a := &Agent{Web: &web.Client{NoDefaultSearch: true}}
	if rep, ok := a.busquedaVivaAnswer("para que putas sirve entonces freebsd"); ok {
		t.Fatalf("la pregunta factual con muletilla cayó a web: %+v", rep)
	}
	if got := ClassifyIntent("para que putas sirve entonces freebsd"); got != IntentConversation {
		t.Fatalf("ClassifyIntent = %v, quiero conversación-modelo", got)
	}
}

// La consulta web se limpia de grosería y muletilla conservando
// la intención; si la grosería es el tema entero, se conserva.
func TestConsultaLimpiaSinGroseria(t *testing.T) {
	casos := map[string]string{
		"para que putas sirve entonces freebsd":          "para que sirve freebsd",
		"busca en internet para que putas sirve freebsd": "para que sirve freebsd",
		"que mierda es entonces una goroutine parce":     "que es una goroutine",
		"precio de la urea hoy":                          "precio de la urea hoy",
	}
	for in, want := range casos {
		if got := cleanSearchQuery(in); got != want {
			t.Errorf("cleanSearchQuery(%q) = %q, quiero %q", in, got, want)
		}
	}
	if got := cleanSearchQuery("putas"); got != "putas" {
		t.Errorf("tema entero conservado: %q", got)
	}
}

// Relevancia de verdad con la evidencia de Lucas: los cinco
// resultados que solo contenían la grosería quedan fuera y solo
// pasa el que toca el tema. Antes: 5 de 5 irrelevantes en la
// respuesta; después: 0 irrelevantes.
func TestRelevanciaDescartaBasuraDeLaGroseria(t *testing.T) {
	basura := []web.Result{
		{Title: "El mito de las devoluciones de ultraportátiles con Linux: FALSO", URL: "https://example.invalid/1", Snippet: "usuarios que no tienen ni puta idea de informatica"},
		{Title: "Archivo por meses: julio 2016 - Maldito Nerd", URL: "https://example.invalid/2", Snippet: "Cron: la puta que te parió, cron"},
		{Title: "Cómo crear usuarios en Linux", URL: "https://example.invalid/3", Snippet: "HIJOS DE PUTA ESTO NO SIRVE"},
		{Title: "WINDOWS VISTA APESTA", URL: "https://example.invalid/4", Snippet: "No puede pagar un rojo al mes, menos putas"},
		{Title: "LINUX bien CONFIGURADO", URL: "https://example.invalid/5", Snippet: "hijos de la grandísima PUTA"},
	}
	if utiles := filtrarRelevantesWeb(basura, "para que sirve freebsd"); len(utiles) != 0 {
		t.Fatalf("basura relevante: %+v", utiles)
	}
	bueno := web.Result{Title: "FreeBSD: sistema operativo libre", URL: "https://example.invalid/freebsd", Snippet: "FreeBSD sirve para servidores, red y almacenamiento con ZFS."}
	utiles := filtrarRelevantesWeb(append(basura, bueno), "para que sirve freebsd")
	if len(utiles) != 1 || utiles[0].URL != bueno.URL {
		t.Fatalf("relevancia = %+v, quiero solo el de FreeBSD", utiles)
	}
}

// Sin modelo: análisis local citado y filtrado, declaración de
// que falta modelo y oferta de configurarlo; jamás volcado crudo
// ni «¿abro alguno o filtro por ciudad?».
func TestSintesisSinModeloNoEsVolcado(t *testing.T) {
	a := &Agent{}
	res := []web.Result{
		{Title: "Basura con grosería", URL: "https://example.invalid/b", Snippet: "ni puta idea de nada"},
		{Title: "FreeBSD", URL: "https://example.invalid/freebsd", Snippet: "FreeBSD es un sistema operativo libre que sirve para servidores y red."},
	}
	rep := a.sintetizarResultadosWeb("para que putas sirve entonces freebsd",
		"para que sirve freebsd", res, "searxng",
		[]web.SearchAttempt{{Provider: "searxng", Query: "para que sirve freebsd", Results: 2}}, false, false)
	for _, no := range []string{"Resultados web", "Esto es lo que encontré de verdad", "filtre por ciudad", "example.invalid/b"} {
		if strings.Contains(rep.Text, no) {
			t.Fatalf("volcado o basura en la síntesis (%q):\n%s", no, rep.Text)
		}
	}
	for _, si := range []string{"FreeBSD es un sistema operativo libre", "[1]", "Fuentes:", "sin modelo configurado", "chase setup"} {
		if !strings.Contains(rep.Text, si) {
			t.Fatalf("síntesis sin %q:\n%s", si, rep.Text)
		}
	}
}

// Con modelo configurado: la IA analiza las fuentes y responde
// directo citado; la lista cruda no llega al dueño.
func TestSintesisConModeloRespondeDirecto(t *testing.T) {
	var prompt string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages []struct{ Content string } `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		for _, m := range req.Messages {
			prompt += m.Content + "\n"
		}
		fmt.Fprint(w, `{"choices":[{"message":{"content":"FreeBSD sirve sobre todo para servidores, red y almacenamiento estable [1]."}}],"usage":{"prompt_tokens":120,"completion_tokens":20}}`)
	}))
	defer srv.Close()
	dir := t.TempDir()
	a := &Agent{
		Client: &model.Client{BaseURL: srv.URL + "/v1", APIKey: "test", Cheap: "modelo-falso"},
		Ledger: budget.NewLedger(dir + "/l.jsonl"), Limits: budget.Default(),
	}
	res := []web.Result{
		{Title: "FreeBSD", URL: "https://example.invalid/freebsd", Snippet: "FreeBSD sirve para servidores, red y almacenamiento con ZFS."},
	}
	rep := a.sintetizarResultadosWeb("busca en internet para que putas sirve freebsd",
		"para que sirve freebsd", res, "searxng",
		[]web.SearchAttempt{{Provider: "searxng", Query: "para que sirve freebsd", Results: 1}}, false, false)
	if !strings.HasPrefix(rep.Text, "FreeBSD sirve sobre todo") {
		t.Fatalf("sin respuesta directa del modelo:\n%s", rep.Text)
	}
	if strings.Contains(rep.Text, "Resultados web") || strings.Contains(rep.Text, "0 tokens de modelo") {
		t.Fatalf("volcado o registro falso:\n%s", rep.Text)
	}
	if !strings.Contains(rep.Text, "Fuentes:") || rep.Input == 0 {
		t.Fatalf("sin fuentes o sin tokens registrados: %+v", rep)
	}
	if !strings.Contains(prompt, "para que putas sirve entonces freebsd") &&
		!strings.Contains(prompt, "para que sirve freebsd") {
		t.Fatalf("el modelo no recibió la pregunta: %s", prompt)
	}
	_ = time.Now
}
