package almacen

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func abrirTemp(t *testing.T) *Almacen {
	t.Helper()
	a, err := Abrir(filepath.Join(t.TempDir(), "datos"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.Cerrar() })
	return a
}

func TestParidadOraculoPythonBM25YCoseno(t *testing.T) {
	raw, err := os.ReadFile("testdata/fixtures.json")
	if err != nil {
		t.Fatalf("fixtures (correr oraculo/oraculo.py): %v", err)
	}
	var fx struct {
		Docs []struct {
			ID, Titulo, Texto string
		} `json:"docs"`
		Consulta string             `json:"consulta"`
		BM25     map[string]float64 `json:"bm25"`
		VecA     []float32          `json:"vec_a"`
		VecB     []float32          `json:"vec_b"`
		Coseno   float64            `json:"coseno"`
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	a := abrirTemp(t)
	for _, d := range fx.Docs {
		if err := a.Agregar(Doc{ID: d.ID, Coleccion: "c1", Usuario: "u1", Fuente: "fixture", Titulo: d.Titulo, Texto: d.Texto}); err != nil {
			t.Fatal(err)
		}
	}
	if err := a.ReconstruirIndice(); err != nil {
		t.Fatal(err)
	}
	res, err := a.BuscarBM25(fx.Consulta, Filtro{Coleccion: "c1"}, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != len(fx.BM25) {
		t.Fatalf("aciertos %d != oráculo %d", len(res), len(fx.BM25))
	}
	for _, r := range res {
		if math.Abs(r.Puntaje-fx.BM25[r.Doc.ID]) > 1e-9 {
			t.Fatalf("%s: go %.12f python %.12f", r.Doc.ID, r.Puntaje, fx.BM25[r.Doc.ID])
		}
	}
	c, ok := Coseno(fx.VecA, fx.VecB)
	if !ok || math.Abs(c-fx.Coseno) > 1e-9 {
		t.Fatalf("coseno go %.12f python %.12f", c, fx.Coseno)
	}
}

func TestPerezosoAislamientoYDescargaIdle(t *testing.T) {
	a := abrirTemp(t)
	for _, d := range []Doc{
		{ID: "1", Coleccion: "ana", Usuario: "ana", Fuente: "nota", Texto: "roya del café"},
		{ID: "2", Coleccion: "luis", Usuario: "luis", Fuente: "nota", Texto: "roya del café secreto"},
	} {
		if err := a.Agregar(d); err != nil {
			t.Fatal(err)
		}
	}
	if err := a.ReconstruirIndice(); err != nil {
		t.Fatal(err)
	}
	if a.Cargado() {
		t.Fatal("índice residente tras construir: debe ser perezoso")
	}
	s := a.NuevaSesion("ana", "ana")
	res, err := s.Buscar("roya cafe", 10)
	if err != nil || len(res) != 1 || res[0].Doc.ID != "1" {
		t.Fatalf("aislamiento: %+v %v", res, err)
	}
	if !a.Cargado() {
		t.Fatal("tras consultar debe estar cargado")
	}
	// Idle: adelantar reloj
	a.mu.Lock()
	a.reloj = func() time.Time { return time.Now().Add(time.Hour) }
	a.mu.Unlock()
	if !a.DescargarSiIdle() || a.Cargado() || a.CacheUsada() != 0 {
		t.Fatal("descarga tras idle falló")
	}
	// Vuelve a cargar bajo demanda
	if _, err := s.Buscar("roya", 5); err != nil || !a.Cargado() {
		t.Fatal("recarga perezosa", err)
	}
}

func TestAppendOnlyColaTruncadaYActualizacion(t *testing.T) {
	dir := t.TempDir()
	ruta := filepath.Join(dir, "datos")
	a, err := Abrir(ruta)
	if err != nil {
		t.Fatal(err)
	}
	a.Agregar(Doc{ID: "1", Coleccion: "c", Usuario: "u", Fuente: "f", Texto: "version vieja broca"})
	a.Agregar(Doc{ID: "1", Coleccion: "c", Usuario: "u", Fuente: "f", Texto: "version nueva roya"})
	a.Cerrar()
	// Simular caída a mitad de append: basura al final
	f, _ := os.OpenFile(ruta+".log", os.O_APPEND|os.O_WRONLY, 0o644)
	f.Write([]byte{0xFF, 0xFF, 0x03, 'x'})
	f.Close()
	b, err := Abrir(ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Cerrar()
	if err := b.ReconstruirIndice(); err != nil {
		t.Fatal(err)
	}
	res, _ := b.BuscarBM25("roya", Filtro{Coleccion: "c"}, 5)
	if len(res) != 1 || res[0].Doc.Texto != "version nueva roya" {
		t.Fatalf("actualización/cola truncada: %+v", res)
	}
	res, _ = b.BuscarBM25("broca", Filtro{Coleccion: "c"}, 5)
	if len(res) != 0 {
		t.Fatalf("versión vieja no debe indexarse: %+v", res)
	}
}

func TestVectorYTokenizar(t *testing.T) {
	if got := Tokenizar("¡Roya del CAFÉ, niño! pH 5.5"); len(got) != 7 || got[2] != "cafe" || got[3] != "nino" {
		t.Fatalf("tokenizar: %v", got)
	}
	a := abrirTemp(t)
	a.Agregar(Doc{ID: "v1", Coleccion: "c", Usuario: "u", Fuente: "f", Texto: "uno", Vector: []float32{1, 0}})
	a.Agregar(Doc{ID: "v2", Coleccion: "c", Usuario: "u", Fuente: "f", Texto: "dos", Vector: []float32{0, 1}})
	a.ReconstruirIndice()
	res, err := a.BuscarVector([]float32{0.9, 0.1}, Filtro{Coleccion: "c"}, 1)
	if err != nil || len(res) != 1 || res[0].Doc.ID != "v1" {
		t.Fatalf("vector: %+v %v", res, err)
	}
}
