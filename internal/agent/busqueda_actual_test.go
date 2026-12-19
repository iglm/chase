package agent

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/model"
	"github.com/iglm/chase/internal/web"
)

// Detector de intención actual: precio/hoy/última versión/clima/
// TRM/disponibilidad/más barata-cara/noticias/horarios/stock van a
// la web antes que al modelo; no busques, documento/pdf, cálculo
// puro, memoria personal y comillas citando no disparan.

func TestIntencionActualDispara(t *testing.T) {
	for _, msg := range []string{
		// precio
		"precio de Flamma en Colombia",
		"¿cuánto cuesta el Flamma 500?",
		"a cómo está el café pergamino",
		"cuanto vale el dolar",
		// hoy con dato externo
		"¿cómo está el clima hoy en Sevilla?",
		"valor del dólar hoy",
		// última versión
		"¿cuál es la última versión de Go?",
		"ultima version de chase",
		"qué versión de Python hay",
		// clima
		"clima en Sevilla Valle",
		"¿va a llover mañana en Pereira?",
		"pronóstico del tiempo para mañana",
		// TRM / divisas
		"TRM de hoy",
		"¿a cuánto está la TRM?",
		"tasa de cambio del euro hoy",
		// disponibilidad / stock
		"¿hay disponibilidad de Flamma en Sevilla?",
		"¿está disponible el Flamma 500?",
		"¿hay stock de urea en el almacén?",
		"stock de Flamma",
		"¿quedan unidades del fertilizante?",
		// más barata / más cara
		"busca los precios de Flamma y dime cuál es la más barata y cuál la más cara",
		"¿dónde es más barato el Flamma?",
		"cuál es la presentación más cara de Flamma",
		// noticias
		"noticias de hoy en Colombia",
		"últimas noticias del café",
		"¿qué pasó hoy en Sevilla?",
		// horarios
		"horario de atención del banco en Sevilla",
		"¿a qué hora abre la cooperativa?",
		"¿está abierto el almacén ahora?",
		"horario del almacén agropecuario",
		// entidad entre comillas, señal fuera: sí dispara
		`busca el precio de "Flamma 500" hoy`,
		// busca: con dato actual fuerte sale a web
		"busca: TRM de hoy",
	} {
		actual, _ := intencionActual(msg)
		if !actual {
			t.Errorf("intencionActual(%q) = false, quiero disparo a web", msg)
		}
	}
	// La comparativa se marca como tal para la tabla de enlaces.
	if actual, comp := intencionActual("precios de Flamma, la más barata y la más cara"); !actual || !comp {
		t.Errorf("comparativa Flamma no marcada: actual=%v comp=%v", actual, comp)
	}
}

func TestIntencionActualNoDispara(t *testing.T) {
	for _, msg := range []string{
		// no busques
		"no busques el precio de hoy, respóndeme de memoria",
		"sin buscar en internet, ¿cuánto vale el dólar hoy?",
		"no uses internet para el clima de hoy",
		// busca en ese pdf/documento
		"busca en ese pdf el precio de Flamma",
		"busca en el documento la última versión del precio",
		"según ese documento, ¿cuál es el horario?",
		"en el archivo que te pasé está el stock, revísalo",
		// cálculo puro con cifras dadas
		"calcula el precio total: 3 por 45000",
		"¿cuánto es el 19% de 100000?",
		"si el precio es 100000 y sube 10 por ciento de 100000, ¿cuánto queda?",
		"suma 45000 mas 12000 del precio",
		// memoria personal
		"¿qué recuerdas del precio que te dije ayer?",
		"busca en tu memoria el precio de Flamma",
		"¿cómo me llamo?",
		"¿cuánto pagué por el Flamma la vez pasada?",
		"mi horario de trabajo de hoy",
		"estoy disponible hoy para la visita",
		// comillas citando: la señal está dentro de la cita
		`explica la frase "el precio de hoy subió mucho"`,
		"traduce «la última versión del clima de hoy» al inglés",
		`corrige este texto: "noticias de hoy, horario y stock"`,
		// definición, no dato actual
		"¿qué es el precio de equilibrio?",
		"¿qué es la TRM?",
		"¿qué son las noticias falsas?",
		// histórico / creación / recordatorio / charla
		"precio del café en 2020",
		"noticias de la semana pasada",
		"hazme un horario de estudio para hoy",
		"recuérdame mañana revisar el precio del café",
		"hoy estoy cansado, parce",
		"hola, ¿cómo vas hoy?",
		// opinión, programación y meta-instrucción no son el dato
		"¿qué opinas del clima de mañana en la finca?",
		"cada día a las 7 dime el precio del café",
		"crea automatización diaria a las 7 clima",
		"Si una herramienta falla al buscar el precio de plátano en Manizales, cambia de estrategia y declara qué dato te falta",
		// busca: de tema propio sigue siendo memoria
		"busca: precio que anoté en mi nota",
	} {
		if actual, _ := intencionActual(msg); actual {
			t.Errorf("intencionActual(%q) = true, no debe disparar a web", msg)
		}
	}
}

// Caso Flamma de punta a punta por el router completo: va a la web
// con 0 tokens y 0 llamadas al modelo, y entrega tabla de enlaces
// reales con el menor/mayor entre los precios visibles.
func TestFlammaPreciosMasBarataCaraVaAWebSinModelo(t *testing.T) {
	a, _ := searchCaptureAgent(t, false)
	modelHits := 0
	modelSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		modelHits++
		body, _ := io.ReadAll(r.Body)
		if strings.Contains(string(body), "flamma-a") {
			fmt.Fprint(w, `{"choices":[{"message":{"content":"| # | Fuente | Enlace | Dato visible |\n| 1 | A | https://example.invalid/flamma-a | $45.900 |\n| 2 | B | https://example.invalid/flamma-b | $62.500 |\nel menor es $45.900 y el mayor es $62.500"}}],"usage":{"prompt_tokens":100,"completion_tokens":40}}`)
			return
		}
		fmt.Fprint(w, `{"choices":[{"message":{"content":"{\"herramienta\":\"buscar_web\",\"args\":{\"consulta\":\"precios Flamma\"}}"}}],"usage":{"prompt_tokens":100,"completion_tokens":20}}`)
	}))
	defer modelSrv.Close()
	a.Client = &model.Client{BaseURL: modelSrv.URL + "/v1", APIKey: "test", Cheap: "modelo-falso"}

	var queries []string
	search := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		queries = append(queries, r.URL.Query().Get("q"))
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"results":[
			{"title":"Flamma 500 en tienda A","url":"https://example.invalid/flamma-a","content":"Flamma 500 a $45.900 con envío."},
			{"title":"Flamma 500 en tienda B","url":"https://example.invalid/flamma-b","content":"Flamma 500 a $62.500 en vitrina."},
			{"title":"Flamma ficha","url":"https://example.invalid/flamma-ficha","content":"Ficha técnica sin precio visible."}
		]}`)
	}))
	defer search.Close()
	a.Web = &web.Client{SearXNGURL: search.URL, MaxResults: 5, Timeout: 2 * time.Second, NoDefaultSearch: true}

	rep, err := a.Answer("busca los precios de Flamma y dime cuál es la más barata y cuál la más cara", false)
	if err != nil {
		t.Fatal(err)
	}
	if modelHits == 0 {
		t.Fatalf("Flamma no llegó al modelo para decidir la búsqueda")
	}
	if len(queries) != 1 || !strings.Contains(queries[0], "Flamma") {
		t.Fatalf("Flamma no fue a web con entidad limpia: route=%q queries=%v", rep.Route, queries)
	}
	for _, want := range []string{
		"| # | Fuente | Enlace | Dato visible |",
		"https://example.invalid/flamma-a",
		"https://example.invalid/flamma-b",
		"el menor es $45.900",
		"el mayor es $62.500",
	} {
		if !strings.Contains(rep.Text, want) {
			t.Fatalf("respuesta Flamma sin %q:\n%s", want, rep.Text)
		}
	}
}

// Sin evidencia del buscador: declaración honesta, sin precios ni
// enlaces inventados y sin desviarse al modelo.
func TestFlammaSinResultadosDeclaracionHonesta(t *testing.T) {
	a, _ := searchCaptureAgent(t, false)
	modelHits := 0
	modelSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		modelHits++
		body, _ := io.ReadAll(r.Body)
		if strings.Contains(string(body), "TRANSIENT") || strings.Contains(string(body), "NOT_FOUND") {
			fmt.Fprint(w, `{"choices":[{"message":{"content":"me falta evidencia de precios de Flamma y no te invento precios ni enlaces."}}],"usage":{"prompt_tokens":100,"completion_tokens":20}}`)
			return
		}
		fmt.Fprint(w, `{"choices":[{"message":{"content":"{\"herramienta\":\"buscar_web\",\"args\":{\"consulta\":\"precios Flamma\"}}"}}],"usage":{"prompt_tokens":100,"completion_tokens":20}}`)
	}))
	defer modelSrv.Close()
	a.Client = &model.Client{BaseURL: modelSrv.URL + "/v1", APIKey: "test", Cheap: "modelo-falso"}
	a.Web = &web.Client{NoDefaultSearch: true} // buscador apagado: fallo honesto

	rep, err := a.Answer("precios de Flamma, ¿cuál es la más barata y cuál la más cara?", false)
	if err != nil {
		t.Fatal(err)
	}
	if modelHits == 0 {
		t.Fatalf("sin resultados no llegó al modelo: hits=%d rep=%+v", modelHits, rep)
	}
	if !strings.Contains(rep.Text, "no te invento precios ni enlaces") ||
		strings.Contains(rep.Text, "http") || strings.Contains(rep.Text, "$") {
		t.Fatalf("declaración no honesta sin evidencia:\n%s", rep.Text)
	}
}

// Precedencia: las guardas devuelven el mensaje a su ruta propia
// (la ruta viva no lo secuestra) y la señal actual sí la toma.
func TestBusquedaVivaPrecedenciaGuardas(t *testing.T) {
	a, queries := searchCaptureAgent(t, false)
	a.Web = &web.Client{NoDefaultSearch: true}
	for _, msg := range []string{
		"no busques el precio de hoy",
		"busca en ese pdf el precio de Flamma",
		"calcula el precio total: 3 por 45000",
		"busca en tu memoria el precio de Flamma",
		`explica la frase "el precio de hoy subió"`,
	} {
		if _, ok := a.busquedaVivaAnswer(msg); ok {
			t.Errorf("busquedaVivaAnswer(%q) secuestró una guarda", msg)
		}
	}
	if len(*queries) != 0 {
		t.Fatalf("las guardas no deben buscar: %v", *queries)
	}
	if rep, ok := a.busquedaVivaAnswer("¿cuál es la última versión de Go?"); !ok || rep.Route != "web" {
		t.Fatalf("intención actual no tomó la ruta web: ok=%v rep=%+v", ok, rep)
	}
}
