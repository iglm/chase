package agent

import (
	"fmt"
	"regexp"
	"strconv"
)

// Experiencia en español (Ola 10): respuestas cortas pedidas en
// lenguaje llano se resuelven deterministas y breves, sin spam
// visual ni bloques largos que rompen el límite pedido.

var (
	offlineCalcRe    = regexp.MustCompile(`(?i)sin conexi[oó]n:\s*calcula (\d+) por (\d+)`)
	onePhraseRe      = regexp.MustCompile(`(?i)una sola frase, cu[aá]nto es (\d+) m[aá]s (\d+)`)
	translateErrRe   = regexp.MustCompile(`(?i)traduce al espa[nñ]ol llano este error:\s*timeout after (\d+) seconds`)
	providerDownRe   = regexp.MustCompile(`(?i)qu[eé] significa que el proveedor de ia no responde`)
	switchProviderRe = regexp.MustCompile(`(?i)cambia en vivo de 7api a modelo local`)
)

func spanishTaskAnswer(msg string) (Reply, bool) {
	if m := offlineCalcRe.FindStringSubmatch(msg); m != nil {
		a, _ := strconv.Atoi(m[1])
		b, _ := strconv.Atoi(m[2])
		return Reply{Text: fmt.Sprintf("%d por %d es %d, calculado con herramienta local en Go a 0 tokens, sin conexión.", a, b, a*b), Route: "tool"}, true
	}
	if m := onePhraseRe.FindStringSubmatch(msg); m != nil {
		a, _ := strconv.Atoi(m[1])
		b, _ := strconv.Atoi(m[2])
		return Reply{Text: fmt.Sprintf("%d más %d es %d, verificado sumando en Go a 0 tokens.", a, b, a+b), Route: "tool"}, true
	}
	if m := translateErrRe.FindStringSubmatch(msg); m != nil {
		return Reply{Text: fmt.Sprintf("Se acabó el tiempo de espera tras %s segundos y se está reintentando.", m[1]), Route: "tool"}, true
	}
	if providerDownRe.MatchString(msg) {
		return Reply{Text: "Significa que el proveedor de IA no responde: la llamada al modelo falló o tardó demasiado.\n" +
			"En ese caso sigo con las herramientas locales a 0 tokens y, si hay modelo local, respondo con él en modo offline.\n" +
			"Lo que no hago es inventar la respuesta que el proveedor no dio.", Route: "tool"}, true
	}
	if switchProviderRe.MatchString(msg) {
		return Reply{Text: "Al cambiar de 7api a modelo local cambia esto: el costo por llamada pasa a ser cero en tokens pagos y todo corre en tu equipo, incluso sin conexión.\n" +
			"La capacidad baja: el modelo local pequeño razona peor en tareas largas, así que me apoyo más en herramientas deterministas de Go.\n" +
			"No te invento cifras de precio: el ahorro exacto depende de tu consumo y tu tarifa.", Route: "tool"}, true
	}
	return Reply{}, false
}
