package cosechagithub

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestBM25YExportar(t *testing.T) {
	docs := []Doc{{ID: "1", Titulo: "Café", Texto: "fertilización café finca"}, {ID: "2", Titulo: "Moto", Texto: "aceite moto"}}
	res := BuscarBM25(docs, "café", 5)
	if len(res) != 1 || res[0].Doc.ID != "1" {
		t.Fatalf("BM25 inesperado: %+v", res)
	}
	if !strings.Contains(ExportarMarkdown(docs), "## Café") {
		t.Fatal("exportación Markdown sin título")
	}
}

func TestPropuestaSecretoYAprobacion(t *testing.T) {
	if _, err := (PropuestaMemoria{Despues: "token=abcdefgh12345678", Aprobada: true, Aprobador: "Lucas"}).Aplicar(); err == nil {
		t.Fatal("secreto debió bloquear")
	}
	if _, err := (PropuestaMemoria{Despues: "dato limpio"}).Aplicar(); err == nil {
		t.Fatal("sin aprobación debió bloquear")
	}
	if v, err := (PropuestaMemoria{Despues: "dato limpio", Aprobada: true, Aprobador: "Lucas"}).Aplicar(); err != nil || v != "dato limpio" {
		t.Fatalf("propuesta limpia falló: %q %v", v, err)
	}
}

func TestMCPListaBlancaAprobacionUnUso(t *testing.T) {
	h := HerramientaMCP{Servidor: "local", Nombre: "leer", Licencia: "MIT"}
	ap := &Aprobacion{Herramienta: "local/leer", HashArgs: HashTexto("{}"), Aprobador: "Lucas", Vence: time.Now().Add(time.Hour)}
	if err := ValidarLlamadaMCP([]string{"local/leer"}, h, "{}", ap, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := ValidarLlamadaMCP([]string{"local/leer"}, h, "{}", ap, time.Now()); err == nil {
		t.Fatal("segundo uso debió fallar")
	}
	cat := CatalogoSeguroMCP([]HerramientaMCP{h, {Servidor: "x", Nombre: "y", Licencia: "AGPL-3.0"}, {Servidor: "x", Nombre: "z", Licencia: "MIT", Permisos: []string{"red"}}})
	if len(cat) != 1 {
		t.Fatalf("catálogo seguro inesperado: %+v", cat)
	}
}

func TestPasarelaPresupuestoCacheFailover(t *testing.T) {
	orden := OrdenFailover([]Proveedor{{Nombre: "caro", CostoPorMilCOP: 100, Disponible: true}, {Nombre: "barato", CostoPorMilCOP: 10, Disponible: true}, {Nombre: "caido", CostoPorMilCOP: 1}})
	if len(orden) != 2 || orden[0].Nombre != "barato" {
		t.Fatalf("failover inesperado: %+v", orden)
	}
	if EstimarCostoCOP(orden[0], 2000) != 20 {
		t.Fatal("costo en pesos mal calculado")
	}
	p := &Presupuesto{TopeCOP: 50}
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _ = p.Registrar(10) }()
	}
	wg.Wait()
	if p.GastadoCOP != 50 {
		t.Fatalf("presupuesto concurrente gastó %v, esperaba 50", p.GastadoCOP)
	}
	c := NuevaCache(time.Minute)
	c.Guardar("pregunta", "respuesta")
	if v, ok := c.Obtener("pregunta"); !ok || v != "respuesta" {
		t.Fatal("caché falló")
	}
}

func TestBackoffYCancelacion(t *testing.T) {
	n := 0
	err := Reintentar(context.Background(), 3, time.Millisecond, 2*time.Millisecond, func() error {
		n++
		if n < 3 {
			return errors.New("temporal")
		}
		return nil
	})
	if err != nil || n != 3 {
		t.Fatalf("backoff: %v %d", err, n)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := Reintentar(ctx, 5, time.Second, time.Second, func() error { return errors.New("x") }); err == nil {
		t.Fatal("cancelación debió cortar")
	}
}

func TestAlmacenSnapshotDeshacer(t *testing.T) {
	dir := t.TempDir()
	a, err := AbrirAlmacen(filepath.Join(dir, "memoria.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Agregar(Doc{ID: "1", Titulo: "Finca", Texto: "café listo"}); err != nil {
		t.Fatal(err)
	}
	if err := a.Agregar(Doc{ID: "2", Titulo: "X", Texto: "api_key=abcdefgh123456"}); err == nil {
		t.Fatal("almacén debió bloquear secreto")
	}
	docs, _ := a.Todos()
	if len(docs) != 1 {
		t.Fatalf("docs=%d", len(docs))
	}
	origen := filepath.Join(dir, "origen")
	_ = os.MkdirAll(origen, 0o755)
	_ = os.WriteFile(filepath.Join(origen, "nota.txt"), []byte("original"), 0o600)
	snap := filepath.Join(dir, "snap")
	m, err := Snapshot(origen, snap)
	if err != nil || len(m.Archivos) != 1 {
		t.Fatalf("snapshot: %+v %v", m, err)
	}
	_ = os.WriteFile(filepath.Join(origen, "nota.txt"), []byte("cambiado"), 0o600)
	if err := Deshacer(snap, origen, "nota.txt"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(origen, "nota.txt"))
	if string(b) != "original" {
		t.Fatalf("deshacer dejó %q", b)
	}
}

func TestVigilanciaDebounce(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	avisos := make(chan []string, 4)
	go func() {
		_ = Vigilar(ctx, []string{dir}, 20*time.Millisecond, 50*time.Millisecond, func(c []string) { avisos <- c })
	}()
	time.Sleep(60 * time.Millisecond)
	_ = os.WriteFile(filepath.Join(dir, "nuevo.txt"), []byte("hola"), 0o600)
	select {
	case c := <-avisos:
		if len(c) == 0 {
			t.Fatal("aviso vacío")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("vigilancia no avisó")
	}
}

func TestNavegadorFormularioAutomatizacionLimites(t *testing.T) {
	if err := ValidarPlanNavegador(PlanNavegador{URL: "https://example.com", Accion: "leer", Aprobado: true, Aprobador: "Lucas"}); err != nil {
		t.Fatal(err)
	}
	if err := ValidarPlanNavegador(PlanNavegador{URL: "https://example.com", Accion: "stealth bypass", Aprobado: true, Aprobador: "Lucas"}); err == nil {
		t.Fatal("evasión debió rechazarse")
	}
	campos := []CampoFormulario{{Nombre: "tope", Pregunta: "¿Tope?", Requerido: true}}
	if err := ValidarFormulario(campos, map[string]string{}); err == nil {
		t.Fatal("formulario incompleto debió fallar")
	}
	a := Automatizacion{Nombre: "x", Pasos: []Paso{{Nombre: "a", Hecho: true}, {Nombre: "b"}}}
	if sig, ok := a.SiguientePaso(); !ok || sig != "b" {
		t.Fatalf("siguiente paso %q %v", sig, ok)
	}
	if err := ValidarLimites(Limites{MaxLlamadas: 2}, 3, 0); err == nil {
		t.Fatal("límite debió frenar")
	}
}

func TestDoctorPanelLatestVerificadorCompresion(t *testing.T) {
	inf := Doctor()
	if !inf.OK || inf.Version == "" || len(inf.Chequeos) < 8 {
		t.Fatalf("doctor no verde: %+v", inf)
	}
	rec := httptest.NewRecorder()
	PanelHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/doctor.json", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"ok":true`) {
		t.Fatalf("panel doctor: %d %s", rec.Code, rec.Body.String())
	}
	latest, err := LatestJSON("v0.57", []string{"chase-linux-amd64.tar.gz", "SHA256SUMS.txt"})
	if err != nil || !strings.Contains(latest, `"version": "0.57"`) {
		t.Fatalf("latest: %s %v", latest, err)
	}
	if VerificarIndependiente("productor", "verificador", "informe completo", []string{"completo"}).OK != true {
		t.Fatal("verificador independiente debió aprobar")
	}
	orig := strings.Repeat("dato ", 100)
	comp := ComprimirContexto(orig, 20)
	if rec2, err := RecuperarContexto(comp, map[string]string{comp.Hash: orig}); err != nil || rec2 != orig {
		t.Fatal("compresión no reversible")
	}
	if err := ValidarReferenciaSecreto(ReferenciaSecreto{Tipo: "texto-plano", Nombre: "clave"}); err == nil {
		t.Fatal("texto plano debió rechazarse")
	}
	if len(VecinosGrafo([]Relacion{{Desde: "cafe", Tipo: "crece-en", Hasta: "finca"}}, "cafe")) != 1 {
		t.Fatal("grafo falló")
	}
	if EvaluarSesion("respuesta completa y clara", []string{"completa", "clara"}) != 1 {
		t.Fatal("evaluación falló")
	}
}

func TestCLI(t *testing.T) {
	t.Setenv("CHASE_COSECHA_DIR", t.TempDir())
	out, err := Run([]string{"memoria", "agregar", "Café | fertilización de la finca"})
	if err != nil || !strings.Contains(out, "guardado") {
		t.Fatalf("cli agregar: %q %v", out, err)
	}
	out, err = Run([]string{"memoria", "buscar", "café"})
	if err != nil || !strings.Contains(out, "Café") {
		t.Fatalf("cli buscar: %q %v", out, err)
	}
	out, err = Run([]string{"doctor"})
	if err != nil || !strings.Contains(out, "todo verde") {
		t.Fatalf("cli doctor: %q %v", out, err)
	}
}
