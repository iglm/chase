package agent

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/office"
	"github.com/iglm/chase/internal/web"
)

// Regresión exacta del fallo vivo 2026-12-20: «crea un Excel
// sobre precios de repuestos de la moto vstrong 250 y mandamelo»
// devolvió la tarea. Ahora Go busca por familia, lee la página
// sin precio en el fragmento y adjunta el .xlsx con huecos.
func TestExcelPreciosVStrong250NoDevuelveTarea(t *testing.T) {
	var srv *httptest.Server
	mux := http.NewServeMux()
	mux.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(q, "filtro") {
			fmt.Fprintf(w, `{"results":[{"title":"Filtro de aceite Suzuki V-Strom 250","url":%q,"content":"Filtro original $ 45.900 envío a todo el país"}]}`, srv.URL+"/filtro")
			return
		}
		if strings.Contains(q, "pastillas") {
			// Catálogo sin precio en el fragmento: obliga a leer.
			fmt.Fprintf(w, `{"results":[{"title":"Pastillas de freno V-Strom 250","url":%q,"content":"Catálogo de repuestos Suzuki"}]}`, srv.URL+"/pastillas")
			return
		}
		fmt.Fprint(w, `{"results":[]}`)
	})
	mux.HandleFunc("/filtro", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><head><title>Filtro de aceite Suzuki V-Strom 250</title></head><body><p>Precio $ 45.900</p></body></html>`)
	})
	mux.HandleFunc("/pastillas", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><head><title>Pastillas de freno V-Strom 250</title></head><body><p>Pastillas delanteras originales. Precio: $ 89.900 pesos. Envío gratis.</p></body></html>`)
	})
	srv = httptest.NewServer(mux)
	defer srv.Close()

	t.Setenv("CHASE_OUTPUT_DIR", t.TempDir())
	a := &Agent{Web: &web.Client{SearXNGURL: srv.URL, MaxResults: 5, Timeout: 5 * time.Second, NoDefaultSearch: true, AllowPrivate: true}}
	rep, err := a.Answer("crea un Excel sobre precios de repuestos de la moto vstrong 250 y mandamelo", false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Route != "excel-precios" {
		t.Fatalf("ruta=%q texto=%s", rep.Route, rep.Text)
	}
	if len(rep.Files) != 1 || !strings.HasSuffix(rep.Files[0].Name, ".xlsx") {
		t.Fatalf("sin Excel adjunto: %+v", rep.Files)
	}
	for _, prohibido := range []string{"Envíame los ítems", "envíame los ítems", "una fuente con valores"} {
		if strings.Contains(rep.Text, prohibido) {
			t.Fatalf("devolvió la tarea: %s", rep.Text)
		}
	}
	data, err := os.ReadFile(rep.Files[0].Path)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := office.ExtractBytes(rep.Files[0].Name, data)
	if err != nil {
		t.Fatal(err)
	}
	joined := ""
	for _, sh := range doc.Sheets {
		joined += "HOJA " + sh.Name + "\n"
		for _, row := range sh.Rows {
			joined += strings.Join(row, "|") + "\n"
		}
	}
	for _, want := range []string{"45900", "89900", "/filtro", "/pastillas", "huecos", "suzuki v-strom"} {
		if !strings.Contains(strings.ToLower(joined), want) {
			t.Fatalf("falta %q en el Excel:\n%s", want, joined)
		}
	}
}

func TestEsOrdenExcelPreciosGuardas(t *testing.T) {
	if !esOrdenExcelPrecios("crea un Excel sobre precios de repuestos de la moto vstrong 250 y mandamelo") {
		t.Fatal("la orden exacta debe reclamar")
	}
	for _, no := range []string{
		"¿cuánto cuestan los repuestos de la V-Strom 250?",
		"crea un Excel con mis gastos del mes",
		"revisa ese Excel de precios que te pasé",
		"no busques, crea un Excel de precios de memoria",
		"cada día crea un Excel de precios y mándamelo",
		"¿puedes crear un Excel de precios?",
		"haz un Excel con los precios de mi inventario",
		"no quiero un Excel de precios",
		"hola, ¿cómo estás?",
	} {
		if esOrdenExcelPrecios(no) {
			t.Errorf("no debe reclamar: %q", no)
		}
	}
	if tema := temaExcelPrecios("crea un Excel sobre precios de repuestos de la moto vstrong 250 y mandamelo"); !strings.Contains(tema, "suzuki v-strom 250") {
		t.Fatalf("tema sin corregir: %q", tema)
	}
}
