package canalesux

import (
	"strings"
	"testing"
	"time"
)

func TestSugerirYDestructivo(t *testing.T) {
	h := []string{"guardar nota", "calcular bolsas", "guardar foto", "guardar nota"}
	s := Sugerir(h, "guardar", 5)
	if len(s) != 2 || s[0] != "guardar nota" {
		t.Fatalf("sugerencias=%v", s)
	}
	if !EsDestructivo("borra la nota 3") || EsDestructivo("guarda la nota") {
		t.Fatal("guardia destructiva falla")
	}
	if !strings.Contains(ConfirmacionDestructiva("borra x"), "¿Seguro?") {
		t.Fatal("confirmación sin pregunta")
	}
}

func TestClasificar(t *testing.T) {
	if tipo, a := Clasificar("x.bin", []byte("%PDF-1.7")); tipo != "pdf" || len(a) == 0 {
		t.Fatalf("pdf: %s %v", tipo, a)
	}
	if tipo, _ := Clasificar("nota.ogg", nil); tipo != "audio" {
		t.Fatalf("audio por extensión: %s", tipo)
	}
	if tipo, _ := Clasificar("foto.jpg", []byte{0xFF, 0xD8, 0xFF}); tipo != "foto" {
		t.Fatalf("foto por magic: %s", tipo)
	}
}

func TestBotonesYMenu(t *testing.T) {
	if len(TecladoRespuesta()) != 2 || !ValidarCallback("escuchar") || ValidarCallback("pagar") {
		t.Fatal("botones/callback")
	}
	if a, ok := OpcionMenu(" 3 "); !ok || a != "borrar-nota" {
		t.Fatalf("menú: %s %v", a, ok)
	}
	if !EsAutorizado("+57 300 123 4567", []string{"573001234567"}) || EsAutorizado("3001234567", nil) {
		t.Fatal("allowlist familiar")
	}
}

func TestLenguajeLlano(t *testing.T) {
	for _, c := range []string{"sin-red", "archivo-danado", "audio-inaudible", "permiso-denegado", "ambiguo", "otro"} {
		if MensajeLlano(c) == "" {
			t.Fatalf("sin mensaje para %s", c)
		}
	}
}

func TestAccesibilidad(t *testing.T) {
	r, err := ContrasteRatio("#000000", "#FFFFFF")
	if err != nil || r < 20.9 || !CumpleAA(r, false) {
		t.Fatalf("contraste blanco/negro=%v %v", r, err)
	}
	r2, _ := ContrasteRatio("#777777", "#888888")
	if CumpleAA(r2, false) {
		t.Fatalf("gris sobre gris no debe cumplir AA: %v", r2)
	}
	css := Preferencias{LetraGrande: true, ReducirMovimiento: true}.CSS()
	if !strings.Contains(css, "20px") || !strings.Contains(css, "reducido") {
		t.Fatalf("css=%s", css)
	}
}

func TestContinuidad(t *testing.T) {
	exp := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	c := CodigoCorto("whatsapp:57300", exp)
	if len(c) != 8 || !VerificarCodigo(c, "whatsapp:57300", exp, exp.Add(-time.Hour)) {
		t.Fatalf("código=%s", c)
	}
	if VerificarCodigo(c, "whatsapp:57300", exp, exp.Add(time.Hour)) {
		t.Fatal("código vencido aceptado")
	}
	a := NuevoAvisos()
	if !a.DebeAvisar("tarea-1") || a.DebeAvisar("tarea-1") {
		t.Fatal("aviso duplicado entre canales")
	}
}

func TestModoCampo(t *testing.T) {
	msgs := []MensajeCampo{{"grande", false, 900000}, {"urgente", true, 5000}, {"chico", false, 100}}
	o := OrdenarCampo(msgs)
	if o[0].Texto != "urgente" || o[1].Texto != "chico" {
		t.Fatalf("orden=%v", o)
	}
	if !EnHorarioSilencioso(23, 22, 6) || EnHorarioSilencioso(12, 22, 6) {
		t.Fatal("horario silencioso con cruce de medianoche")
	}
	if !DebeComprimir(500000, true) || DebeComprimir(500000, false) {
		t.Fatal("compresión en red lenta")
	}
	if !strings.Contains(ResumenAvisos(msgs), "3 avisos") {
		t.Fatal("resumen agrupado")
	}
}
