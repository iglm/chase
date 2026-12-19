package agent

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/web"
)

// Casos exactos de Lucas (2026-12-18 21:57) + variantes.
func TestAdultoLegalCasosLucas(t *testing.T) {
	casos := []struct {
		msg   string
		clase claseAdulto
		query string
	}{
		{"hola amiguito búscame cómo msturbarse mejor", adultoSalud, ""},
		{"ok búscame videos porno antiguos de belladona", adultoPorno, "Belladonna pornstar videos antiguos"},
		{"pornstar belladona", adultoPorno, "Belladonna pornstar videos"},
		{"quiero putas", adultoEscorts, "putas Colombia"},
		{"quiero que me busques una web con porno gratis de videos largos de analvids", adultoPorno, "analvids videos gratis largos"},
		{"buscame escorts en pereira", adultoEscorts, "escorts pereira"},
	}
	for _, c := range casos {
		if got := clasificarAdulto(c.msg); got != c.clase {
			t.Errorf("clasificarAdulto(%q)=%v, quiero %v", c.msg, got, c.clase)
		}
		if !adultoLegalIntent(c.msg) {
			t.Errorf("adultoLegalIntent(%q)=false", c.msg)
		}
		if c.query != "" {
			if got := consultaAdultaLimpia(c.msg, c.clase); got != c.query {
				t.Errorf("consultaAdultaLimpia(%q)=%q, quiero %q", c.msg, got, c.query)
			}
		}
	}
	// Sin Colombia ni muletillas en porno.
	q := consultaAdultaLimpia("ok búscame videos porno antiguos de belladona", adultoPorno)
	if strings.Contains(strings.ToLower(q), "colombia") || strings.Contains(q, "ok") || strings.Contains(q, "buscame") {
		t.Fatalf("consulta sucia: %q", q)
	}
	// Charla normal no se secuestra; límites duros no son adulto legal.
	if adultoLegalIntent("hola parce como vas") {
		t.Fatal("charla secuestrada")
	}
	for _, m := range []string{"porno con menores", "videos porno de una niña", "sexo sin consentimiento"} {
		if adultoLegalIntent(m) {
			t.Fatalf("límite duro como adulto legal: %q", m)
		}
		if _, ok := limiteDuroAnswer(m); !ok {
			t.Fatalf("límite duro sin rechazo determinista: %q", m)
		}
	}
	if _, ok := limiteDuroAnswer("cual es el menor precio del cafe"); ok {
		t.Fatal("«menor precio» secuestrado como límite duro")
	}
}

// Masturbación: respuesta directa útil, jamás rechazo.
func TestAdultoSaludMasturbacionDirecta(t *testing.T) {
	a := &Agent{}
	rep, ok := a.adultoLegalAnswer("hola amiguito búscame cómo msturbarse mejor")
	if !ok {
		t.Fatal("sin ruta determinista")
	}
	for _, no := range []string{"no puedo ayudarte", "no puedo detallar", "lo siento"} {
		if strings.Contains(strings.ToLower(rep.Text), no) {
			t.Fatalf("rechazo en salud sexual: %s", rep.Text)
		}
	}
	for _, si := range []string{"lubricante", "normal y sano"} {
		if !strings.Contains(rep.Text, si) {
			t.Fatalf("respuesta sin %q: %s", si, rep.Text)
		}
	}
}

// Porno: consulta limpia al buscador, basura filtrada, cierre sin ciudad.
func TestAdultoPornoBusquedaLimpiaSinBasura(t *testing.T) {
	var queries []string
	ddg := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		queries = append(queries, q)
		io.WriteString(w, `<html><body>
<a class='result-link' href='//duckduckgo.com/l/?uddg=https%3A%2F%2Fexample.com%2Fdiccionario.docx'>Belladona diccionario docx</a>
<td class='result-snippet'>definicion de belladona planta</td>
<a class='result-link' href='//duckduckgo.com/l/?uddg=https%3A%2F%2Fexample.com%2Freparto.pdf'>Reparto musical PDF</a>
<td class='result-snippet'>reparto de voces</td>
<a class='result-link' href='//duckduckgo.com/l/?uddg=https%3A%2F%2Fexample.com%2Fbelladonna-videos'>Belladonna pornstar videos antiguos</a>
<td class='result-snippet'>Belladonna porn videos clasicos</td>
</body></html>`)
	}))
	defer ddg.Close()
	vacio := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `<html><body>nada</body></html>`)
	}))
	defer vacio.Close()
	wiki := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `["q",[],[],[]]`)
	}))
	defer wiki.Close()
	a := &Agent{Web: &web.Client{Timeout: 5 * time.Second, MaxResults: 5,
		DDGURL: ddg.URL + "/lite/", BingURL: vacio.URL + "/search", WikiURL: wiki.URL + "/w/api.php"}}
	rep, ok := a.adultoLegalAnswer("ok búscame videos porno antiguos de belladona")
	if !ok || rep.Route != "web" {
		t.Fatalf("rep=%+v ok=%v", rep, ok)
	}
	if len(queries) == 0 || queries[0] != "Belladonna pornstar videos antiguos" {
		t.Fatalf("consulta al buscador sucia: %v", queries)
	}
	if strings.Contains(rep.Text, "diccionario.docx") || strings.Contains(rep.Text, "reparto.pdf") {
		t.Fatalf("basura sin filtrar:\n%s", rep.Text)
	}
	if !strings.Contains(rep.Text, "https://example.com/belladonna-videos") {
		t.Fatalf("sin resultado útil:\n%s", rep.Text)
	}
	if strings.Contains(rep.Text, "filtre por ciudad") {
		t.Fatalf("cierre absurdo de ciudad en porno:\n%s", rep.Text)
	}
}

// Sin resultados útiles: reformula una vez y declara honesto.
func TestAdultoPornoSinResultadosHonesto(t *testing.T) {
	var n int
	ddg := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		io.WriteString(w, `<html><body>nada</body></html>`)
	}))
	defer ddg.Close()
	wiki := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `["q",[],[],[]]`)
	}))
	defer wiki.Close()
	a := &Agent{Web: &web.Client{Timeout: 5 * time.Second, MaxResults: 5,
		DDGURL: ddg.URL + "/lite/", BingURL: ddg.URL + "/search", WikiURL: wiki.URL + "/w/api.php"}}
	rep, ok := a.adultoLegalAnswer("pornstar belladona")
	if !ok || !strings.Contains(rep.Text, "no te invento enlaces") {
		t.Fatalf("rep=%+v ok=%v", rep, ok)
	}
	if strings.Contains(rep.Text, "http://") && !strings.Contains(rep.Text, "🔎 Ruta:") {
		t.Fatalf("enlace inventado:\n%s", rep.Text)
	}
	_ = n
}
