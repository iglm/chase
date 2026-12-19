package packer

import (
	"strings"
	"testing"
)

// Fallo real: un turno corto quemó 18.447 tokens de entrada
// porque el hilo viajaba entero sin tope. El hilo se recorta a
// su cola reciente dentro del presupuesto del turno.
func TestHiloNuncaSeComeElPresupuesto(t *testing.T) {
	hilo := strings.Repeat("conversación previa muy larga con muchos detalles. ", 4000)
	_, user, est := PackMessagesAsContext("¿y eso?", nil, 4000, "", hilo)
	if est > 4000 {
		t.Fatalf("est=%d supera el tope de 4000 con hilo enorme", est)
	}
	if !strings.Contains(user, "hilo recortado") {
		t.Fatalf("debe declarar el recorte: %.200q", user)
	}
}
