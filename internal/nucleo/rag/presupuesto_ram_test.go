package rag_test

// Compuerta RAM de la oleada 5 medida en proceso real: corpus en
// disco, reapertura sin consultar (nada residente), primera
// consulta RAG y coste marginal 1 vs 10 sesiones sobre el mismo
// almacén inmutable compartido. presupuesto.Declarado.Verificar
// debe devolver vacío.

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/iglm/chase/internal/nucleo/almacen"
	"github.com/iglm/chase/internal/nucleo/presupuesto"
	"github.com/iglm/chase/internal/nucleo/rag"
)

func TestPresupuestoRAMBinarioReal(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "coleccion")
	alm, err := almacen.Abrir(ruta)
	if err != nil {
		t.Fatal(err)
	}
	g := rag.NuevoGestor(alm)
	if err := g.CrearColeccion(rag.Coleccion{ID: "c1", Dueno: "ana", Nombre: "Apuntes de Ana"}); err != nil {
		t.Fatal(err)
	}
	temas := []string{"cafe roya hoja", "factura negocio ventas", "apuntes historia examen", "manual motor mantenimiento", "notas hogar mercado"}
	for i := 0; i < 2000; i++ {
		texto := fmt.Sprintf("Documento %d sobre %s con detalle suficiente para indexar terminos variados numero %d y contexto general del tema tratado en cada fragmento.", i, temas[i%len(temas)], i)
		if _, err := g.IngerirTexto("c1", "ana", fmt.Sprintf("doc-%d", i), "", "", texto); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.Reconstruir(); err != nil {
		t.Fatal(err)
	}
	if err := alm.Cerrar(); err != nil {
		t.Fatal(err)
	}

	antes := presupuesto.HeapAlloc()
	alm2, err := almacen.Abrir(ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer alm2.Cerrar()
	trasArranque := presupuesto.HeapAlloc()
	if alm2.Cargado() {
		t.Fatal("índice cargado al arrancar: viola carga perezosa")
	}
	g2 := rag.NuevoGestor(alm2)
	if err := g2.CrearColeccion(rag.Coleccion{ID: "c1", Dueno: "ana", Nombre: "Apuntes de Ana"}); err != nil {
		t.Fatal(err)
	}
	resp, err := g2.Consultar("c1", "ana", "cafe roya hoja", 3)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Abstenida || len(resp.Citas) == 0 {
		t.Fatalf("primera consulta sin evidencia: %+v", resp)
	}
	trasPrimera := presupuesto.HeapAlloc()

	s1 := alm2.NuevaSesion("ana", "c1")
	if _, err := s1.Buscar("factura negocio", 3); err != nil {
		t.Fatal(err)
	}
	una := presupuesto.HeapAlloc()
	sesiones := []*almacen.Sesion{s1}
	for i := 0; i < 9; i++ {
		s := alm2.NuevaSesion("ana", "c1")
		if _, err := s.Buscar("manual motor", 3); err != nil {
			t.Fatal(err)
		}
		sesiones = append(sesiones, s)
	}
	diez := presupuesto.HeapAlloc()
	_ = sesiones

	m := presupuesto.Medicion{
		AntesArranque: antes, TrasArranque: trasArranque,
		TrasPrimeraConsulta: trasPrimera,
		UnaSesion:           una, DiezSesiones: diez,
		CacheBytes: alm2.CacheUsada(),
	}
	t.Logf("RAM heap: arranque %+d B, primera consulta %+d B, 1 sesion %d B, 10 sesiones %d B (%+d B/sesion extra), cache %d B",
		trasArranque-antes, trasPrimera-trasArranque, una, diez, (diez-una)/9, m.CacheBytes)
	if v := presupuesto.Declarado.Verificar(m); len(v) > 0 {
		t.Fatalf("presupuesto RAM violado: %v", v)
	}
}
