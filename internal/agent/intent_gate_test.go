package agent

import "testing"

func TestStructuredRequestGate(t *testing.T) {
	structured := []string{
		"puntúa esta idea: vender huevos por whatsapp",
		"calcula 28 por 36, súmale 6",
		"una sola frase, cuánto es 4 más 5",
		"revisa /tmp/datos.xlsx y dime el total",
		"clasifica estas tareas en manual, automatizable o eliminable: regar. justifica",
	}
	for _, m := range structured {
		if !structuredRequest(m) {
			t.Errorf("estructurado no detectado: %q", m)
		}
	}
	open := []string{
		"quiero putas",
		"quiero que me busques una web con porno gratis",
		"hola parce, como vas hoy?",
		"que opinas de mi finca",
		"como te cambio de roveesor de api?",
		"cuentame algo de Sevilla",
	}
	for _, m := range open {
		if structuredRequest(m) {
			t.Errorf("abierto marcado estructurado: %q", m)
		}
	}
}

func TestExplicitSearchBeatsDocument(t *testing.T) {
	if !explicitSearchIntent("hazme una búsqueda de quién es Lucas mateo tabares") {
		t.Fatal("búsqueda explícita no detectada")
	}
	if explicitSearchIntent("qué dice el documento de Lucas") {
		// contiene no busca: no debe marcarse
		t.Fatal("pregunta de documento marcada búsqueda")
	}
}
