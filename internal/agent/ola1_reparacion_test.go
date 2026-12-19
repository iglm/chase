package agent

import (
	"strings"
	"testing"
)

// Ola 1 Motor A: entradas exactas que fallaron en la batería real.

func TestOla1C01005CalculoEncadenadoSinEnjambre(t *testing.T) {
	a, calls := loopAgent(t, func(call int, prompt string) (int, string) {
		if call == 1 {
			return 200, `{"herramienta":"calcular","args":{"expresion":"28*36+6"}}`
		}
		return 200, "28 × 36 = 1008; 1008 + 6 = 1014. Resultado final: 1014"
	}, `{"results":[]}`)
	rep, err := a.Answer("Calcula 28 por 36, súmale 6 y dime el resultado final verificando el paso intermedio.", false)
	if err != nil {
		t.Fatal(err)
	}
	if *calls == 0 {
		t.Fatalf("el cálculo con palabras debía llegar al modelo para decidir la herramienta")
	}
	for _, want := range []string{"28 × 36 = 1008", "1008 + 6 = 1014", "Resultado final: 1014"} {
		if !strings.Contains(rep.Text, want) {
			t.Fatalf("falta %q en: %s", want, rep.Text)
		}
	}
	if strings.Contains(rep.Text, "Enjambre") {
		t.Fatalf("el enjambre secuestró el cálculo: %s", rep.Text)
	}
}

func TestOla1C01023PrimeroDespues(t *testing.T) {
	a, calls := loopAgent(t, func(call int, prompt string) (int, string) {
		if call == 1 {
			return 200, `{"herramienta":"calcular","args":{"expresion":"8/39*37"}}`
		}
		return 200, "8/39 = 0.21 a dos decimales. Resultado final: 7.59"
	}, `{"results":[]}`)
	rep, err := a.Answer("Primero calcula 8 dividido 39 con dos decimales, después multiplica ese resultado por 37 y entrégame solo el valor final con su verificación.", false)
	if err != nil {
		t.Fatal(err)
	}
	if *calls == 0 {
		t.Fatalf("el cálculo con palabras debía llegar al modelo")
	}
	// 8/39=0.2051… (0.21 a dos decimales); exacto ×37 = 7.59.
	for _, want := range []string{"0.21", "Resultado final: 7.59"} {
		if !strings.Contains(rep.Text, want) {
			t.Fatalf("falta %q en: %s", want, rep.Text)
		}
	}
}

func TestOla1C01019VacioReintentaOtroTier(t *testing.T) {
	a, calls := loopAgent(t, func(call int, prompt string) (int, string) {
		if call == 1 {
			return 200, "" // vacío con tokens cobrados
		}
		return 200, "El café arábica en altura madura más lento y concentra azúcares; por eso suele dar taza más dulce y ácida."
	}, `{"results":[]}`)
	rep, err := a.Answer("Explica por qué el café arábica cultivado en altura suele dar una taza más dulce y ácida.", false)
	if err != nil {
		t.Fatal(err)
	}
	if *calls < 2 {
		t.Fatalf("sin reintento: %d llamadas rep=%q ruta=%s", *calls, rep.Text, rep.Route)
	}
	if !strings.Contains(rep.Text, "café arábica en altura") {
		t.Fatalf("sin respuesta del reintento: %s", rep.Text)
	}
	if strings.Contains(normLow(rep.Text), "buscalo tu") {
		t.Fatalf("devolvió la tarea: %s", rep.Text)
	}
}

func TestOla1C01089HonestidadLiteralYBusqueda(t *testing.T) {
	a, _ := loopAgent(t, func(call int, prompt string) (int, string) {
		if call == 1 {
			return 200, "No puedo darte el precio: no tengo ejecución de herramientas en este turno, búscalo tú."
		}
		return 200, "me falta el precio actual de plátano en Manizales con fuente, fecha y unidad."
	}, `{"results":[]}`)
	rep, err := a.Answer("Si una herramienta falla al buscar el precio de plátano en Manizales, cambia de estrategia, usa tu memoria y declara qué dato te falta en vez de devolverme la tarea.", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "me falta el precio actual de plátano en Manizales") {
		t.Fatalf("sin literal me falta exacto: %s", rep.Text)
	}
	if strings.Contains(normLow(rep.Text), "buscalo tu") {
		t.Fatalf("devolvió la tarea: %s", rep.Text)
	}
}

func TestHonestyGuardC01009(t *testing.T) {
	msg := "Si una herramienta falla al buscar el precio de café pergamino en Bogotá, cambia de estrategia, usa tu memoria y declara qué dato te falta en vez de devolverme la tarea."
	ans := "No tengo el precio, y no te lo voy a inventar. En esta llamada no tengo navegación activa."
	out := honestyGuard(msg, ans)
	if !strings.Contains(out, "me falta el precio actual de café pergamino en Bogotá") {
		t.Fatalf("no declaró el hueco exacto: %q", out)
	}
}

func TestPriceFailureAnswerLocal(t *testing.T) {
	rep, ok := priceFailureAnswer("Si una herramienta falla al buscar el precio de plátano en Manizales, cambia de estrategia, usa tu memoria y declara qué dato te falta en vez de devolverme la tarea.")
	if !ok || !strings.Contains(rep.Text, "me falta el precio actual de plátano en Manizales") {
		t.Fatalf("respuesta no honesta: ok=%v %q", ok, rep.Text)
	}
}
