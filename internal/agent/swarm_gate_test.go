package agent

import "testing"

// Frente 5, comprobación del PDF: pedido incompleto y
// seguimiento despliegan cero subagentes. El enjambre solo se
// despliega con slots completos e independencia real.
func TestSwarmGateIncompleteAndFollowupZeroSubagents(t *testing.T) {
	blocked := []string{
		// Incompleto: cálculo en varias partes sin un solo dato.
		"calcula la dosis y el costo y los sacos",
		"cuánto cuesta la urea y cuántos sacos compro",
		"convierte las arrobas a kilos y a cargas",
		"calcula la dosis; calcula el costo; calcula los sacos",
		// Incompleto declarado por el dueño.
		"calcula la dosis de 2 hectáreas y el costo, todavía no tengo el dato del precio",
		"cuando tenga el dato calculamos la dosis y el costo",
		// Frase cortada en un conector.
		"calcula la dosis de 200 kg/ha en 2 hectáreas y",
		// Seguimiento: depende del hilo anterior.
		"y si son 3 hectáreas y cuánto cuesta además",
		"y eso en arrobas cuánto es y en cargas cuánto es",
		"con ese total calcula el costo y los sacos",
		"lo mismo pero con 4 hectáreas y además el costo",
		"súmale el transporte y dime el total y los sacos",
		"entonces cuánto sale y cuántos bultos son",
		"y en kilos cuánto es y en arrobas cuánto es",
	}
	for _, msg := range blocked {
		if tasks, reason := autoSwarmTasks(msg); len(tasks) != 0 {
			t.Errorf("compuerta debió dar cero subagentes: %q -> %v (%s)", msg, tasks, reason)
		}
	}
	// Completo e independiente sí despliega (la compuerta no
	// apaga el enjambre legítimo).
	allowed := []string{
		"cuánto es 2+2 y cuánto es 3+3 y cuánto es 4+4",
		"calcula 200 kg/ha en 2 hectáreas; convierte 10 arrobas a kg; cuánto es 15% de 200",
	}
	for _, msg := range allowed {
		if tasks, _ := autoSwarmTasks(msg); len(tasks) < 2 {
			t.Errorf("pedido completo e independiente debe desplegar: %q -> %v", msg, tasks)
		}
	}
}
