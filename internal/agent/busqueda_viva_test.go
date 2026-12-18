package agent

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/web"
)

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

// Reformulación única según clase: precio/comparativa a comprar en
// Colombia, general a la consulta simplificada, adulta a directorio;
// sin giro distinto no se repite la misma consulta.
func TestReformularConsultaPorClase(t *testing.T) {
	casos := []struct {
		query       string
		clase       ClaseEvidencia
		comparativa bool
		adult       bool
		esperada    string
		ok          bool
	}{
		{"Flamma precio", EvidenciaPrecio, true, false, "flamma comprar Colombia", true},
		{"precios de Flamma 500 mas barata", EvidenciaPrecio, true, false, "flamma 500 comprar Colombia", true},
		{"ultima version de Go hoy", EvidenciaGeneral, false, false, "version go", true},
		{"clima hoy en Sevilla", EvidenciaGeneral, false, false, "clima sevilla", true},
		{"putas Colombia", EvidenciaGeneral, false, true, "escorts colombia directorio", true},
		{"cafe colombia", EvidenciaGeneral, false, false, "", false},
	}
	for _, c := range casos {
		alt, ok := reformularConsulta(c.query, c.clase, c.comparativa, c.adult)
		if ok != c.ok || alt != c.esperada {
			t.Errorf("reformularConsulta(%q)=%q,%v; esperaba %q,%v", c.query, alt, ok, c.esperada, c.ok)
		}
	}
}

// El registro muestra motor, consulta y conteo por intento, declara
// 0 tokens y jamás lleva enlaces: una búsqueda vacía no debe
// parecer citada.
func TestRegistroRutaVisibleSinEnlaces(t *testing.T) {
	r := registroRuta([]web.SearchAttempt{
		{Provider: "duckduckgo", Query: "flamma precio", Results: 0, Err: "sin resultados"},
		{Provider: "bing", Query: "flamma comprar Colombia", Results: 3},
		{Provider: "wikipedia", Query: "ver https://example.com/x", Results: 0, Err: "dial https://example.com: timeout"},
	})
	for _, want := range []string{"🔎 Ruta:", "duckduckgo «flamma precio» → 0 resultados",
		"bing «flamma comprar Colombia» → 3 resultados", "0 tokens de modelo"} {
		if !strings.Contains(r, want) {
			t.Fatalf("registro sin %q:\n%s", want, r)
		}
	}
	if strings.Contains(r, "http://") || strings.Contains(r, "https://") {
		t.Fatalf("registro con enlace (parecería citado):\n%s", r)
	}
	if registroRuta(nil) != "" {
		t.Fatal("sin intentos no hay registro")
	}
}

// Tabla de precios: versión/presentación, envío y fecha solo si el
// fragmento los trae; lo ausente es «no consta», nunca relleno.
func TestTablaPreciosVersionEnvioFechaONoConsta(t *testing.T) {
	res := []web.Result{
		{Title: "Flamma 500 ml tienda A", URL: "https://example.com/a",
			Snippet: "Flamma presentación 500 ml a $45.900 con envío gratis, actualizado el 18/12/2026."},
		{Title: "Flamma tienda B", URL: "https://example.com/b",
			Snippet: "Flamma a $62.500 en vitrina."},
	}
	intentos := []web.SearchAttempt{{Provider: "bing", Query: "flamma comprar Colombia", Results: 2}}
	tabla := tablaComparativaPreciosRuta(res, "bing", intentos)
	for _, want := range []string{
		"| Precio visible | Versión/presentación | Envío | Fecha |",
		"$45.900", "500 ml", "envío gratis", "18/12/2026",
		"$62.500", "no consta",
		"bing «flamma comprar Colombia» → 2 resultados", "0 tokens de modelo",
	} {
		if !strings.Contains(tabla, want) {
			t.Fatalf("tabla sin %q:\n%s", want, tabla)
		}
	}
	// La fila B no trae versión, envío ni fecha: tres «no consta».
	filaB := ""
	for _, linea := range strings.Split(tabla, "\n") {
		if strings.HasPrefix(linea, "| 2 |") {
			filaB = linea
		}
	}
	if strings.Count(filaB, "no consta") != 3 {
		t.Fatalf("fila B debía declarar 3 no consta: %q", filaB)
	}
}

// Integración: primera consulta vacía en los tres motores,
// reformulación una sola vez («comprar Colombia») y Bing responde;
// el registro deja ver ambas consultas y cada motor.
func TestBusquedaVivaReformulaUnaVezYRegistraRuta(t *testing.T) {
	var ddgQ, bingQ, wikiQ []string
	vacio := func(dst *[]string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			*dst = append(*dst, r.URL.Query().Get("q"))
			io.WriteString(w, `<html><body>nada</body></html>`)
		}
	}
	ddg := httptest.NewServer(vacio(&ddgQ))
	defer ddg.Close()
	bing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		bingQ = append(bingQ, q)
		if !strings.Contains(q, "comprar Colombia") {
			io.WriteString(w, `<html><body>nada</body></html>`)
			return
		}
		fmt.Fprint(w, `<ol><li class="b_algo"><h2><a href="https://example.com/flammaxyz123">Flammaxyz123 tienda</a></h2>`+
			`<div class="b_caption"><p>Flammaxyz123 a $45.900 con envío gratis.</p></div></li></ol>`)
	}))
	defer bing.Close()
	wiki := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wikiQ = append(wikiQ, r.URL.Query().Get("search"))
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `["q",[],[],[]]`)
	}))
	defer wiki.Close()

	a := &Agent{Web: &web.Client{Timeout: 5 * time.Second, MaxResults: 5,
		DDGURL: ddg.URL + "/lite/", BingURL: bing.URL + "/search", WikiURL: wiki.URL + "/w/api.php"}}
	rep, ok := a.busquedaVivaAnswer("precios de Flammaxyz123, cuál es la más barata y cuál la más cara")
	if !ok || rep.Route != "web" || rep.Input != 0 || rep.Output != 0 {
		t.Fatalf("rep=%+v ok=%v", rep, ok)
	}
	if len(ddgQ) != 2 || len(bingQ) != 2 || len(wikiQ) != 1 {
		t.Fatalf("consultas ddg=%v bing=%v wiki=%v (reformulación debe ser una sola)", ddgQ, bingQ, wikiQ)
	}
	if !strings.Contains(bingQ[1], "comprar Colombia") {
		t.Fatalf("segunda consulta no reformulada a comprar Colombia: %v", bingQ)
	}
	for _, want := range []string{"https://example.com/flammaxyz123", "🔎 Ruta:",
		"duckduckgo", "bing", "wikipedia", "comprar Colombia", "0 tokens de modelo", "no consta"} {
		if !strings.Contains(rep.Text, want) {
			t.Fatalf("respuesta sin %q:\n%s", want, rep.Text)
		}
	}
}
