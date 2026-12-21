package correo

import (
	"strings"
	"testing"
	"time"
)

func TestComponerYParsearConAdjunto(t *testing.T) {
	eml, err := Componer(Mensaje{
		De: "lucas@ejemplo.co", Para: []string{"caficultor@ejemplo.co"},
		Asunto: "Informe de café — lote 3", Fecha: time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC),
		Texto:    "Hola, va el informe del lote.\nSaludos.",
		HTML:     "<p>Hola, va el <b>informe</b> del lote.</p>",
		Adjuntos: []Adjunto{{Nombre: "informe.pdf", Tipo: "application/pdf", Datos: []byte("%PDF-fixture")}},
	})
	if err != nil {
		t.Fatal(err)
	}
	leido, err := Parsear(eml)
	if err != nil {
		t.Fatal(err)
	}
	if leido.Asunto != "Informe de café — lote 3" {
		t.Fatalf("asunto %q", leido.Asunto)
	}
	if !strings.Contains(leido.Texto, "informe del lote") || !strings.Contains(leido.HTML, "<b>informe</b>") {
		t.Fatalf("cuerpos texto=%q html=%q", leido.Texto, leido.HTML)
	}
	if len(leido.Adjuntos) != 1 || leido.Adjuntos[0].Nombre != "informe.pdf" || string(leido.Adjuntos[0].Datos) != "%PDF-fixture" {
		t.Fatalf("adjuntos %+v", leido.Adjuntos)
	}
	if len(leido.Para) != 1 || leido.Para[0] != "caficultor@ejemplo.co" {
		t.Fatalf("para %v", leido.Para)
	}
}

func TestSoloTextoYErrores(t *testing.T) {
	eml, err := Componer(Mensaje{De: "a@ejemplo.co", Para: []string{"b@ejemplo.co"}, Asunto: "Hola", Texto: "Cuerpo con ñ y acentos: café."})
	if err != nil {
		t.Fatal(err)
	}
	leido, err := Parsear(eml)
	if err != nil || !strings.Contains(leido.Texto, "café") {
		t.Fatalf("texto %q err=%v", leido.Texto, err)
	}
	if _, err := Componer(Mensaje{De: "no-es-correo", Para: []string{"b@ejemplo.co"}}); err == nil {
		t.Fatal("dirección inválida debe fallar")
	}
	// Parseo de un correo estilo Python email (base64 + encoded-word).
	externo := "From: a@ejemplo.co\r\nTo: b@ejemplo.co\r\nSubject: =?utf-8?q?Caf=C3=A9?=\r\n" +
		"MIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n" +
		"Content-Transfer-Encoding: base64\r\n\r\nSG9sYSBtdW5kbw==\r\n"
	leido, err = Parsear([]byte(externo))
	if err != nil || leido.Asunto != "Café" || leido.Texto != "Hola mundo" {
		t.Fatalf("externo asunto=%q texto=%q err=%v", leido.Asunto, leido.Texto, err)
	}
}
