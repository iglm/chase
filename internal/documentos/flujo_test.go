package documentos

import (
	"github.com/iglm/chase/internal/filita"
	"testing"
)

type ocrFalso struct{}

func (ocrFalso) Leer(b []byte) (string, float64, error) { return "total 8.469,12", 0.95, nil }
func TestClienteNoSeEncola(t *testing.T) {
	f := &Flujo{Cola: filita.Nueva()}
	f.Recibir("x.bin", []byte{1, 2, 3})
	if f.Cola.Resumen() != "pendientes 0, listas 0, fallidas 0" {
		t.Fatal(f.Cola.Resumen())
	}
}
func TestSinOCRDeclara(t *testing.T) {
	f := &Flujo{Cola: filita.Nueva()}
	r, _ := f.Preflight("f.jpg", []byte{0xff, 0xd8, 1})
	if r != RutaRechazo {
		t.Fatal(r)
	}
}
func TestConOCR(t *testing.T) {
	f := &Flujo{Cola: filita.Nueva(), MotorOCR: ocrFalso{}}
	r, _ := f.Preflight("f.jpg", []byte{0xff, 0xd8, 1})
	if r != RutaOCR {
		t.Fatal(r)
	}
}

// El preflight solo promete lo que el lector real abre: ods/json/
// html/gpx sí; pptx y zip genérico no; extensión mentirosa tampoco.
func TestPreflightCompatibilidadLectorReal(t *testing.T) {
	f := &Flujo{Cola: filita.Nueva()}
	zip := []byte{0x50, 0x4b, 0x03, 0x04, 1}
	casos := []struct {
		nombre string
		b      []byte
		ruta   Ruta
	}{
		{"libro.ods", odsValido(t), RutaTabla},
		{"acta.odt", odtValido(t), RutaTabla},
		{"falso.ods", zip, RutaRechazo},
		{"renombrado.odt", odsValido(t), RutaRechazo},
		{"renombrado.ods", odtValido(t), RutaRechazo},
		{"datos.json", []byte("{}"), RutaTexto},
		{"pagina.html", []byte("<p>hola</p>"), RutaTexto},
		{"ruta.gpx", []byte("<gpx/>"), RutaGeo},
		{"presentacion.pptx", zip, RutaRechazo},
		{"archivo.zip", zip, RutaRechazo},
		{"falso.xlsx", []byte("no soy zip"), RutaRechazo},
		{"falsa.jpg", []byte("no soy imagen"), RutaRechazo},
		{"renombrado.txt", []byte("%PDF-1.4"), RutaPDF},
	}
	for _, c := range casos {
		if r, _ := f.Preflight(c.nombre, c.b); r != c.ruta {
			t.Errorf("%s: ruta %s, esperaba %s", c.nombre, r, c.ruta)
		}
	}
}

// «Ya lo leí» exige resultado: una completada sin texto se declara.
func TestRecibirCompletadaSinTextoNoDiceYaLei(t *testing.T) {
	f := &Flujo{Cola: filita.Nueva()}
	b := []byte("hola")
	m, _ := f.Cola.Encolar("nota.txt", string(RutaTexto), b)
	m.Estado = filita.Completada // completada a mano, sin resultado
	msg := f.Recibir("nota.txt", b)
	if msg == "Ya lo leí: " || len(msg) < 10 {
		t.Fatalf("dijo ya lo leí sin texto: %q", msg)
	}
}
