package promptfix

import (
	"strings"
	"testing"
)

func TestCorrigeTyposComunes(t *testing.T) {
	r := Improve("quiero que peobes este promo y me lo expliques tambien por wasap")
	for _, fragmento := range []string{"pruebes", "prompt", "también", "WhatsApp"} {
		if !strings.Contains(r.Mejorado, fragmento) {
			t.Errorf("Mejorado no trae %q:\n%s", fragmento, r.Mejorado)
		}
	}
	// Cada corrección queda registrada.
	joined := strings.Join(r.Cambios, " | ")
	for _, fragmento := range []string{"«peobes» → «pruebes»", "«promo» → «prompt»"} {
		if !strings.Contains(joined, fragmento) {
			t.Errorf("Cambios no trae %q: %s", fragmento, joined)
		}
	}
	if r.Original != "quiero que peobes este promo y me lo expliques tambien por wasap" {
		t.Errorf("Original alterado: %q", r.Original)
	}
}

func TestEstructuraSinInventarDatos(t *testing.T) {
	r := Improve("haz un informe del lote")
	for _, seccion := range []string{"Objetivo:", "Contexto:", "Restricciones:", "Salida:", "Verificación:"} {
		if !strings.Contains(r.Mejorado, seccion) {
			t.Errorf("falta la sección %q:\n%s", seccion, r.Mejorado)
		}
	}
	if !strings.Contains(r.Mejorado, "Sin especificar") {
		t.Errorf("lo no dicho debe quedar sin especificar, no inventado:\n%s", r.Mejorado)
	}
	if !strings.Contains(r.Mejorado, "Haz un informe del lote.") {
		t.Errorf("objetivo no conservado:\n%s", r.Mejorado)
	}
	// "un informe" sí se detecta como salida pedida.
	if !strings.Contains(r.Mejorado, "Entregar como informe") {
		t.Errorf("salida no extraída:\n%s", r.Mejorado)
	}
}

func TestExtraeRestriccionesDichas(t *testing.T) {
	r := Improve("explicame eso en espanol, paso a paso y sin gastar tokens, en un pdf")
	for _, fragmento := range []string{"Explícame", "en español", "En español", "paso a paso", "Sin gastar tokens", "Entregar en PDF"} {
		if !strings.Contains(r.Mejorado, fragmento) {
			t.Errorf("Mejorado no trae %q:\n%s", fragmento, r.Mejorado)
		}
	}
}

func TestAmbiguedadPreguntaEnVezDeAdivinar(t *testing.T) {
	r := Improve("arregla eso grande pronto")
	if len(r.Preguntas) < 3 {
		t.Fatalf("preguntas = %v, quiero eso + medida + plazo", r.Preguntas)
	}
	if !strings.Contains(r.Mejorado, "Preguntas por aclarar:") {
		t.Errorf("las preguntas deben ir también en el texto:\n%s", r.Mejorado)
	}
	// Con medida y fecha no hay ambigüedad que preguntar.
	r = Improve("arregla el lote 3 de 2 hectáreas mañana")
	if len(r.Preguntas) != 0 {
		t.Errorf("pedido concreto con preguntas de más: %v", r.Preguntas)
	}
}

func TestNoTocaEnlacesNiCodigoNiPalabrasValidas(t *testing.T) {
	r := Improve("abre https://ejemplo.com/promo y corre `peobar --promo` que el echo de eso se oye")
	if !strings.Contains(r.Mejorado, "https://ejemplo.com/promo") {
		t.Errorf("enlace alterado:\n%s", r.Mejorado)
	}
	if !strings.Contains(r.Mejorado, "`peobar --promo`") {
		t.Errorf("código alterado:\n%s", r.Mejorado)
	}
	// "echo" es una palabra válida: el diccionario prudente no la toca.
	if !strings.Contains(r.Mejorado, "el echo de eso") {
		t.Errorf("palabra válida «corregida»:\n%s", r.Mejorado)
	}
}

func TestCapitalizacionConservada(t *testing.T) {
	r := Improve("Promo nuevo, PROMO viejo")
	if !strings.Contains(r.Mejorado, "Prompt nuevo, PROMPT viejo") {
		t.Errorf("capitalización no conservada:\n%s", r.Mejorado)
	}
}

func TestYaEstructuradoNoSeEnvuelveDosVeces(t *testing.T) {
	texto := "Objetivo:\nProbar el promo\n\nContexto:\n- el lote\n\nVerificación:\n- que funcione"
	r := Improve(texto)
	if strings.Count(r.Mejorado, "Objetivo:") != 1 {
		t.Errorf("se envolvió dos veces:\n%s", r.Mejorado)
	}
	if !strings.Contains(r.Mejorado, "Probar el prompt") {
		t.Errorf("typo no corregido en texto estructurado:\n%s", r.Mejorado)
	}
}

func TestVacioPreguntaSinInventar(t *testing.T) {
	r := Improve("   ")
	if r.Mejorado != "" || len(r.Preguntas) != 1 {
		t.Fatalf("vacío = %+v", r)
	}
}

func TestEspaciosYPuntuacion(t *testing.T) {
	r := Improve("hola ,  quiero   el informe .")
	if !strings.Contains(r.Mejorado, "Hola, quiero el informe.") {
		t.Errorf("espacios no ordenados:\n%s", r.Mejorado)
	}
}
