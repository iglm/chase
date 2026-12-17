package desktopbackend

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// D41+D47+D48: crear, corregir con propagación, fijar/pausar, historial con
// diff y restauración exacta, olvidar sin resurrección ni valor viejo.
func TestD41D47D48Memoria(t *testing.T) {
	m := NuevaMemoria()
	if err := m.Crear(Recuerdo{ID: "dosis", Texto: "dosis 200 g", Origen: "lucas", Confianza: 0.9, Ambito: "finca"}); err != nil {
		t.Fatal(err)
	}
	m.RegistrarDerivado(Derivado{ID: "resumen", Tipo: "resumen", Contenido: "Aplicar dosis 200 g en el lote"})
	m.RegistrarDerivado(Derivado{ID: "rutina", Tipo: "rutina", Contenido: "cada mes: dosis 200 g"})
	c, err := m.Corregir("dosis", "dosis 250 g", "lucas")
	if err != nil || len(c.Derivados) != 2 {
		t.Fatalf("propagación: %v %+v", err, c)
	}
	if donde := m.BuscarValor("200 g"); len(donde) != 0 {
		t.Fatalf("valor viejo sigue en %v", donde)
	}
	if donde := m.BuscarValor("250 g"); len(donde) != 3 {
		t.Fatalf("valor nuevo debía estar en recuerdo+2 derivados: %v", donde)
	}
	// Historial y diff (D48).
	h := m.Historial("dosis")
	if len(h) != 2 || h[0].Accion != "crear" || h[1].Accion != "corregir" {
		t.Fatalf("historial: %+v", h)
	}
	diff, err := m.DiffHistorial("dosis", 1, 2)
	if err != nil || !strings.Contains(diff, "-dosis 200 g") || !strings.Contains(diff, "+dosis 250 g") {
		t.Fatalf("diff memoria: %v %q", err, diff)
	}
	// Restaurar versión exacta y propagar de vuelta.
	if err := m.RestaurarMemoria("dosis", 1, "lucas"); err != nil {
		t.Fatal(err)
	}
	if r, _ := m.Obtener("dosis"); r.Texto != "dosis 200 g" {
		t.Fatalf("restaurado: %q", r.Texto)
	}
	// Fijar y pausar (D41).
	m.Crear(Recuerdo{ID: "otro", Texto: "x", Ambito: "finca"})
	m.Fijar("dosis", true)
	m.Pausar("otro", true)
	activos := m.Activos("finca")
	if len(activos) != 1 || activos[0].ID != "dosis" || !activos[0].Fijado {
		t.Fatalf("activos: %+v", activos)
	}
	// Olvidar: no queda valor, no resucita, constancia registrada.
	c, err = m.Olvidar("dosis", "lucas")
	if err != nil || len(c.Derivados) != 2 {
		t.Fatalf("olvido: %v %+v", err, c)
	}
	if donde := m.BuscarValor("200 g"); len(donde) != 0 {
		t.Fatalf("tras olvidar sigue en %v", donde)
	}
	if err := m.Crear(Recuerdo{ID: "dosis", Texto: "dosis 200 g"}); err == nil {
		t.Fatal("recuerdo olvidado resucitó")
	}
	if len(m.Constancias()) != 3 {
		t.Fatalf("constancias: %d", len(m.Constancias()))
	}
}

// D43: perfiles con aislamiento de datos y permisos e indicador visible.
func TestD43Perfiles(t *testing.T) {
	p := NuevosPerfiles()
	p.Definir(Perfil{Nombre: "finca", Modelo: "m-finca", Permisos: []string{"sensores"}})
	p.Definir(Perfil{Nombre: "personal", Modelo: "m-personal"})
	if err := p.Cambiar("finca"); err != nil {
		t.Fatal(err)
	}
	p.GuardarDato("lote", "A-1")
	if !p.Permitido("sensores") || !strings.Contains(p.Indicador(), "perfil: finca") {
		t.Fatal("indicador/permiso finca")
	}
	if err := p.Cambiar("personal"); err != nil {
		t.Fatal(err)
	}
	if _, ok := p.LeerDato("lote"); ok {
		t.Fatal("dato de finca visible en personal")
	}
	if p.Permitido("sensores") {
		t.Fatal("permiso de finca filtrado a personal")
	}
	if err := p.Cambiar("inexistente"); err == nil {
		t.Fatal("perfil inexistente debe fallar")
	}
	if len(p.Nombres()) != 3 {
		t.Fatalf("perfiles base: %v", p.Nombres())
	}
}

// D46: incógnito backend no guarda sesión ni memoria; caducidad y cierre.
func TestD46Incognito(t *testing.T) {
	s := NuevaSesionIncognito(AlCerrar, time.Time{})
	if err := s.GuardarSesion(); err == nil {
		t.Fatal("incógnito guardó sesión")
	}
	if err := s.GuardarMemoriaPermanente("k", "v"); err == nil {
		t.Fatal("incógnito guardó memoria permanente")
	}
	if gs, gm := DecidirPersistencia(AlCerrar); gs || gm {
		t.Fatal("compuerta de persistencia abierta en incógnito")
	}
	if gs, gm := DecidirPersistencia(Permanente); !gs || !gm {
		t.Fatal("permanente debe guardar")
	}
	s.AgregarTurno("dato secreto de la sesión")
	if len(s.Turnos()) != 1 {
		t.Fatal("turno volátil ausente")
	}
	s.Cerrar()
	if len(s.Turnos()) != 0 {
		t.Fatal("dato reaparece tras cerrar")
	}
	// Caducidad en fecha con reloj inyectado.
	ahora := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	s2 := NuevaSesionIncognito(EnFecha, ahora.Add(time.Hour))
	s2.Ahora = func() time.Time { return ahora }
	s2.AgregarTurno("temporal")
	ahora = ahora.Add(2 * time.Hour)
	if !s2.Expirada() || len(s2.Turnos()) != 0 {
		t.Fatal("caducidad no borró")
	}
}

// Handlers HTTP del tramo (cableado desktop).
func TestHandlers(t *testing.T) {
	b := NuevoBackend()
	b.Proyectos.Registrar(Proyecto{Nombre: "finca", Carpeta: "/datos/finca"})
	b.Memoria.Crear(Recuerdo{ID: "r1", Texto: "valor viejo", Ambito: "global"})
	srv := httptest.NewServer(b.Handler())
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/api/notas/guardar", "application/json",
		strings.NewReader(`{"ID":"n1","Contenido":"hola\n","Autor":"lucas"}`))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("guardar nota: %v %v", err, resp.Status)
	}
	resp.Body.Close()

	resp, err = http.Post(srv.URL+"/api/preview?nombre=x.gpx", "application/gpx+xml",
		strings.NewReader(`<gpx><trk><name>R</name><trkseg><trkpt lat="1" lon="2"><ele>10</ele></trkpt></trkseg></trk></gpx>`))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("preview: %v %v", err, resp.Status)
	}
	var vp VistaPrevia
	json.NewDecoder(resp.Body).Decode(&vp)
	resp.Body.Close()
	if vp.Tipo != "gpx" {
		t.Fatalf("preview tipo %q", vp.Tipo)
	}

	resp, err = http.Get(srv.URL + "/api/proyecto?ruta=/datos/finca/nota.md")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("proyecto: %v %v", err, resp.Status)
	}
	resp.Body.Close()

	resp, err = http.Post(srv.URL+"/api/memoria/corregir", "application/json",
		strings.NewReader(`{"ID":"r1","Texto":"valor nuevo","Autor":"lucas"}`))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("corregir: %v %v", err, resp.Status)
	}
	resp.Body.Close()
	if r, _ := b.Memoria.Obtener("r1"); r.Texto != "valor nuevo" {
		t.Fatalf("memoria no corregida vía HTTP: %q", r.Texto)
	}

	resp, err = http.Post(srv.URL+"/api/perfil", "application/json", strings.NewReader(`{"Nombre":"finca"}`))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("perfil: %v %v", err, resp.Status)
	}
	resp.Body.Close()
}
