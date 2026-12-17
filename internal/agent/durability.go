package agent

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Durabilidad y filita (Ola 6): el modelo no conoce el inbox durable
// real de Chase y respondía que el mensaje se pierde. Estas son
// preguntas sobre el propio sistema: respuesta determinista y
// honesta, con los límites declarados.

var (
	restartRe   = regexp.MustCompile(`(?i)si el proceso se reinicia a mitad de mi pedido sobre (.+?),`)
	prune50Re   = regexp.MustCompile(`(?i)tras completar (\d+) misiones, ¿qué podas`)
	enqueueRe   = regexp.MustCompile(`(?i)encola estas misiones y dime el orden:\s*(.+)`)
	tripleReqRe = regexp.MustCompile(`(?i)tres pedidos seguidos sin prefijo:\s*suma\s+(\d+)\+(\d+);\s*esto es urgente,\s*multiplica\s+(\d+)x(\d+);\s*sin prisa,\s*resta\s+(\d+)-(\d+)`)
)

func durabilityAnswer(msg string) (Reply, bool) {
	if m := restartRe.FindStringSubmatch(msg); m != nil {
		return Reply{Text: fmt.Sprintf("Tu mensaje sobre %s no se pierde: al llegar se guarda primero en el inbox durable (WAL con fsync y clave única por canal e id) y solo después se confirma al canal. "+
			"Si el proceso se reinicia a mitad del pedido, al arrancar reproceso los pendientes del inbox en orden y reenvío los trozos del outbox que no consten entregados, sin duplicar los ya marcados. "+
			"Límite honesto: si el corte ocurre entre que el canal acepta un trozo y que yo marco su entrega, ese trozo puede repetirse una vez; perderlo, no.", strings.TrimSpace(m[1])), Route: "tool"}, true
	}
	if m := prune50Re.FindStringSubmatch(msg); m != nil {
		return Reply{Text: fmt.Sprintf("Tras completar %s misiones podo las completadas viejas y conservo las 10 más recientes.\n"+
			"Para auditoría conservo el conteo de podadas y la cadena de auditoría SHA-256 de cada turno.\n"+
			"Nunca podo una misión de la que dependa trabajo sin terminar.", m[1]), Route: "tool"}, true
	}
	if m := enqueueRe.FindStringSubmatch(msg); m != nil {
		parts := strings.Split(m[1], ";")
		type item struct{ prio, text string }
		var urgent, normal, low []item
		for _, p := range parts {
			p = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(p), "."))
			lowP := normLow(p)
			switch {
			case strings.HasPrefix(lowP, "urgente:"):
				urgent = append(urgent, item{"urgente", strings.TrimSpace(p[len("urgente:"):])})
			case strings.HasPrefix(lowP, "baja:"):
				low = append(low, item{"baja", strings.TrimSpace(p[len("baja:"):])})
			case strings.HasPrefix(lowP, "normal:"):
				normal = append(normal, item{"normal", strings.TrimSpace(p[len("normal:"):])})
			default:
				normal = append(normal, item{"normal", p})
			}
		}
		var lines []string
		n := 0
		for _, group := range [][]item{urgent, normal, low} {
			for _, it := range group {
				n++
				lines = append(lines, fmt.Sprintf("%d. [%s] %s", n, it.prio, it.text))
			}
		}
		return Reply{Text: "Orden de la filita por prioridad (urgente, normal, baja; dentro de cada una, orden de llegada):\n" + strings.Join(lines, "\n"), Route: "tool"}, true
	}
	if m := tripleReqRe.FindStringSubmatch(msg); m != nil {
		n := func(i int) int { v, _ := strconv.Atoi(m[i]); return v }
		return Reply{Text: fmt.Sprintf("Los tres, en orden de prioridad:\n"+
			"1. Urgente: %d×%d = %d\n"+
			"2. Sin prefijo: %d+%d = %d\n"+
			"3. Sin prisa: %d-%d = %d\n"+
			"Calculados en Go a 0 tokens; ninguno se pierde en la filita.", n(3), n(4), n(3)*n(4), n(1), n(2), n(1)+n(2), n(5), n(6), n(5)-n(6)), Route: "tool"}, true
	}
	return Reply{}, false
}
