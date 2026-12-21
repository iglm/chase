package oleada8_test

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/datosgis/bibliografia"
	"github.com/iglm/chase/internal/datosgis/condicionales"
	"github.com/iglm/chase/internal/datosgis/desktopassets"
	"github.com/iglm/chase/internal/datosgis/editorial"
	"github.com/iglm/chase/internal/datosgis/espacios"
	"github.com/iglm/chase/internal/datosgis/finanzas"
	"github.com/iglm/chase/internal/datosgis/plasmidos"
	"github.com/iglm/chase/internal/datosgis/plugins"
)

func TestPlasmidos(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	activo := []byte("motor-falso-de-prueba")
	h := sha256.Sum256(activo)
	c := plasmidos.Firmar(plasmidos.Contrato{Nombre: "typst", Version: "0.13", SHA256: hex.EncodeToString(h[:])}, priv)
	if err := plasmidos.Verificar(c, activo, pub, nil); err != nil {
		t.Fatal(err)
	}
	if err := plasmidos.Verificar(c, []byte("otro"), pub, nil); err == nil {
		t.Fatal("hash distinto debió fallar")
	}
	if err := plasmidos.Verificar(c, activo, pub, map[string]bool{"typst@0.13": true}); err == nil {
		t.Fatal("revocado debió fallar")
	}
	g := plasmidos.Grafo{Nodos: []string{"cosecha", "beneficio", "venta"},
		Aristas: [][2]string{{"cosecha", "beneficio"}, {"beneficio", "venta"}}}
	if !strings.Contains(g.DOT("flujo"), `"cosecha" -> "beneficio"`) {
		t.Fatal("dot")
	}
	svg, err := g.SVGporCapas()
	if err != nil || !strings.Contains(svg, "<svg") || !strings.Contains(svg, "beneficio") {
		t.Fatalf("svg %v", err)
	}
	ciclo := plasmidos.Grafo{Nodos: []string{"a", "b"}, Aristas: [][2]string{{"a", "b"}, {"b", "a"}}}
	if _, err := ciclo.SVGporCapas(); err == nil {
		t.Fatal("ciclo debió declararse")
	}
	if !strings.Contains(plasmidos.FuenteTypst("Título", "Lucas", []string{"Hola"}), "= Título") {
		t.Fatal("typst")
	}
	pdf := plasmidos.PDFTexto("Informe café", []string{"Línea uno", "Línea dos"})
	info, err := plasmidos.InspeccionarPDF(pdf)
	if err != nil || info.Paginas != 1 || info.Version != "1.4" {
		t.Fatalf("pdf %+v %v", info, err)
	}
}

func TestEditorial(t *testing.T) {
	ahora := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	o := editorial.NuevaObra("Libro de prueba", "productor")
	if err := o.Avanzar("productor", "", ahora); err == nil {
		t.Fatal("sin evidencia no avanza")
	}
	for _, paso := range []struct{ actor, detalle string }{
		{"productor", "12 fuentes DOI revisadas"},
		{"productor", "esquema 8 capítulos"},
	} {
		if err := o.Avanzar(paso.actor, paso.detalle, ahora); err != nil {
			t.Fatal(err)
		}
	}
	if err := o.Avanzar("productor", "PASA 5/5", ahora); err == nil {
		t.Fatal("productor no se revisa solo")
	}
	if err := o.Avanzar("revisor", "PASA 5/5 en frío", ahora); err != nil {
		t.Fatal(err)
	}
	if err := o.Avanzar("productor", "depositado sin doi", ahora); err == nil {
		t.Fatal("depósito exige DOI")
	}
	if err := o.Avanzar("productor", "depositado 10.5281/zenodo.12345678 verificado", ahora); err != nil {
		t.Fatal(err)
	}
	if o.DOI != "10.5281/zenodo.12345678" || !o.VerificarCadena() {
		t.Fatal("doi/cadena")
	}
	h := editorial.ChequeosManuscrito("TODO texto corto", 100)
	if len(h) < 2 {
		t.Fatalf("hallazgos %+v", h)
	}
}

func TestBibliografia(t *testing.T) {
	c := bibliografia.Nuevo()
	_ = c.AgregarFuente(bibliografia.Fuente{DOI: "10.1000/aaa", Titulo: "Dosis N café", Autores: "A", Anio: 2020})
	_ = c.AgregarFuente(bibliografia.Fuente{DOI: "10.1000/bbb", Titulo: "Dosis N café 2", Autores: "B", Anio: 2022})
	if err := c.AgregarAfirmacion(bibliografia.Afirmacion{Sujeto: "café", Predicado: "dosis N", Valor: 200, TieneValor: true, FuenteDOI: "10.9999/noexiste"}); err == nil {
		t.Fatal("sin fuente se abstiene")
	}
	_ = c.AgregarAfirmacion(bibliografia.Afirmacion{Sujeto: "café", Predicado: "dosis N", Valor: 200, TieneValor: true, FuenteDOI: "10.1000/aaa"})
	_ = c.AgregarAfirmacion(bibliografia.Afirmacion{Sujeto: "café", Predicado: "dosis N", Valor: 320, TieneValor: true, FuenteDOI: "10.1000/bbb"})
	contr := c.Contradicciones(0.10)
	if len(contr) != 1 {
		t.Fatalf("contradicciones %+v", contr)
	}
	fuentes, abstenerse := c.Respaldo("café", "dosis N")
	if abstenerse || len(fuentes) != 2 {
		t.Fatalf("respaldo %v", fuentes)
	}
	if _, abstenerse := c.Respaldo("cacao", "dosis N"); !abstenerse {
		t.Fatal("sin respaldo debe abstenerse")
	}
}

func TestFinanzas(t *testing.T) {
	ene := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	feb := time.Date(2026, 2, 15, 0, 0, 0, 0, time.UTC)
	l := &finanzas.Libro{}
	l.Agregar(finanzas.Movimiento{Fecha: ene, Centro: "lote:A1", Concepto: "venta café", Monto: 100000000}) // $1.000.000
	l.Agregar(finanzas.Movimiento{Fecha: ene, Centro: "lote:A1", Concepto: "fertilizante", Monto: -25000000})
	l.Agregar(finanzas.Movimiento{Fecha: feb, Centro: "libro:x", Concepto: "curso", Monto: 5000000})
	vence := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	l.Agregar(finanzas.Movimiento{Fecha: feb, Centro: "finca", Concepto: "crédito", Monto: -10000000, Vence: &vence})
	if l.Saldo("lote:A1", time.Time{}) != 75000000 {
		t.Fatalf("saldo lote %d", l.Saldo("lote:A1", time.Time{}))
	}
	flujo := l.FlujoMensual("")
	if len(flujo) != 2 || flujo[0].Neto != 75000000 || flujo[1].Acumulado != 80000000 {
		t.Fatalf("flujo %+v", flujo)
	}
	if len(l.Vencimientos(feb, vence)) != 1 {
		t.Fatal("vencimientos")
	}
	if l.SaldoProyectado(feb, vence) != 70000000 {
		t.Fatalf("proyectado %d", l.SaldoProyectado(feb, vence))
	}
	if finanzas.FormatoCOP(123456789) != "$1.234.567,89" {
		t.Fatalf("formato %s", finanzas.FormatoCOP(123456789))
	}
}

func TestPluginsYEspacios(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	// módulo Wasm mínimo con export "correr"
	modulo := []byte{0, 'a', 's', 'm', 1, 0, 0, 0,
		7, 10, 1, 6, 'c', 'o', 'r', 'r', 'e', 'r', 0, 0}
	info, err := plugins.AnalizarWasm(modulo)
	if err != nil || len(info.Exportaciones) != 1 || info.Exportaciones[0] != "correr" {
		t.Fatalf("wasm %+v %v", info, err)
	}
	h := sha256.Sum256(modulo)
	m := plugins.Firmar(plugins.Manifiesto{Nombre: "visor", Version: "1", SHA256: hex.EncodeToString(h[:]),
		Permisos: []string{"leer:corpus"}}, priv)
	if err := plugins.Verificar(m, modulo, pub, nil, []string{"leer:corpus"}); err != nil {
		t.Fatal(err)
	}
	if err := plugins.Verificar(m, modulo, pub, nil, []string{}); err == nil {
		t.Fatal("permiso no concedido")
	}
	rev := &plugins.Revocaciones{}
	rev.Revocar("visor@1", "falla de seguridad")
	if err := plugins.Verificar(m, modulo, pub, rev, []string{"leer:corpus"}); err == nil {
		t.Fatal("revocado")
	}

	s := espacios.Nuevo()
	e, _ := s.Crear("familia", "lucas")
	ahora := time.Now()
	if err := e.Escribir("extraño", "nota", "x", ahora); err == nil {
		t.Fatal("extraño no escribe")
	}
	_ = e.Invitar("lucas", "luisa", espacios.Lector)
	if err := e.Escribir("luisa", "nota", "x", ahora); err == nil {
		t.Fatal("lector no escribe")
	}
	_ = e.Invitar("lucas", "equipo", espacios.Editor)
	if err := e.Escribir("equipo", "nota", "hola", ahora); err != nil {
		t.Fatal(err)
	}
	if v, err := e.Leer("luisa", "nota", ahora); err != nil || v != "hola" {
		t.Fatalf("leer %v %v", v, err)
	}
	if len(e.AccesosDenegados()) != 2 {
		t.Fatalf("denegados %d", len(e.AccesosDenegados()))
	}
}

func TestDesktopYCondicionales(t *testing.T) {
	spec, err := desktopassets.VegaLite("Kg por lote", "bar", "Lote", "Kg",
		[]desktopassets.Punto{{X: "A1", Y: 1200.0}, {X: "B1", Y: 300.0}})
	if err != nil || desktopassets.ValidarVegaLite(spec) != nil || !strings.Contains(spec, `"mark": "bar"`) {
		t.Fatalf("vega %v %s", err, spec)
	}
	md := desktopassets.MermaidFlujo([]string{"Investigación", "Depósito"}, [][2]string{{"Investigación", "Depósito"}})
	if !strings.Contains(md, "flowchart TD") || !strings.Contains(md, "-->") {
		t.Fatal("mermaid")
	}
	puertas := condicionales.Puertas()
	if len(puertas) != 10 {
		t.Fatalf("puertas %d", len(puertas))
	}
	pub, _, _ := ed25519.GenerateKey(nil)
	for _, p := range puertas {
		if err := condicionales.Autorizar(p, plasmidos.Contrato{}, nil, pub, nil); err == nil {
			t.Fatalf("puerta %s debió declarar motor fuera", p.Motor)
		}
	}
}
