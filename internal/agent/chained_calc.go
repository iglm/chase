package agent

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Cálculo verbal encadenado (Ola 1, C01-005/C01-023): «Calcula 28
// por 36, súmale 6» lo secuestraba el enjambre y «Primero calcula 8
// dividido 39…, después multiplica ese resultado por 37» caía al
// modelo. Es aritmética secuencial pura: Go la resuelve a 0 tokens
// antes de enjambre/modelo, con cada paso intermedio verificado
// recomputándolo. Solo reclama mensajes cuyo contenido es el
// cálculo (con su pedido de verificación), nunca tareas compuestas.

var (
	chainNumRe  = regexp.MustCompile(`\d+(?:[.,]\d+)?`)
	chainCalcRe = regexp.MustCompile(`(?i)\b(calcula|calcular|cuanto es|cuánto es)\b`)
	// verbos de otra tarea: si aparecen, no es cálculo único
	chainOtherRe = regexp.MustCompile(`(?i)\b(busca|buscar|investiga|revisa|escribe|redacta|compara|analiza|precio|clima|noticias|resume|explica|traduce|envia|envía|crea|haz|dime el precio|cuentame|cuéntame)\b`)
)

type chainStep struct {
	op      string // × ÷ + −
	operand float64
}

// chainedCalcAnswer parsea: primer binario A op B y luego pasos
// «súmale/restale/multiplícalo por/divídelo entre/más/menos N» o
// «después multiplica ese resultado por N». Devuelve ok=false si
// no hay al menos dos operaciones encadenadas claras.
func chainedCalcAnswer(msg string) (Reply, bool) {
	low := normLow(msg)
	if strings.ContainsAny(msg, ";\n") || swarmPrefixRe.MatchString(strings.TrimSpace(msg)) {
		return Reply{}, false // lista/enjambre explícito: no es cálculo único
	}
	if !regexp.MustCompile(`\bcalcula(r)?\b`).MatchString(low) ||
		!regexp.MustCompile(`\b(por|dividido|sumale|restale|multiplica|entre)\b`).MatchString(low) ||
		chainOtherRe.MatchString(low) {
		return Reply{}, false
	}
	// Normaliza operadores verbales a símbolos con operandos.
	s := " " + low + " "
	repl := []struct{ from, to string }{
		{" dividido entre ", " ÷ "}, {" dividido por ", " ÷ "}, {" dividido ", " ÷ "},
		{" multiplicado por ", " × "}, {" multiplica ese resultado por ", " × "},
		{" multiplicalo por ", " × "}, {" multiplicado ", " × "},
		{" sumale ", " + "}, {" súmale ", " + "}, {" sumarle ", " + "},
		{" restale ", " − "}, {" réstale ", " − "}, {" restarle ", " − "},
		{" dividelo entre ", " ÷ "}, {" divídelo entre ", " ÷ "},
		{" por ", " × "}, {" entre ", " ÷ "}, {" mas ", " + "}, {" más ", " + "},
		{" menos ", " − "}, {" x ", " × "}, {" * ", " × "}, {" / ", " ÷ "},
	}
	for _, r := range repl {
		s = strings.ReplaceAll(s, r.from, r.to)
	}
	// Extrae secuencia número (op número)+ en orden de aparición.
	tokRe := regexp.MustCompile(`\d+(?:[.,]\d+)?|[×÷+−-]`)
	toks := tokRe.FindAllString(s, -1)
	// Debe alternar número/op/número…; descarta ruido inicial.
	var nums []float64
	var ops []string
	expectNum := true
	for _, t := range toks {
		if expectNum {
			if v, err := strconv.ParseFloat(strings.Replace(t, ",", ".", 1), 64); err == nil {
				nums = append(nums, v)
				expectNum = false
			}
			continue
		}
		if t == "×" || t == "÷" || t == "+" || t == "−" || t == "-" {
			if t == "-" {
				t = "−"
			}
			ops = append(ops, t)
			expectNum = true
		}
	}
	if len(ops) < 2 || len(nums) != len(ops)+1 {
		return Reply{}, false
	}
	decimals := -1
	if strings.Contains(low, "dos decimales") {
		decimals = 2
	} else if strings.Contains(low, "un decimal") {
		decimals = 1
	} else if strings.Contains(low, "tres decimales") {
		decimals = 3
	}
	acc := nums[0]
	var lines []string
	for i, op := range ops {
		b := nums[i+1]
		var r float64
		switch op {
		case "×":
			r = acc * b
		case "÷":
			if b == 0 {
				return Reply{Text: "No puedo dividir entre cero: ese paso no tiene resultado válido y no te invento uno.", Route: "tool"}, true
			}
			r = acc / b
		case "+":
			r = acc + b
		case "−":
			r = acc - b
		}
		// Verificación del paso: operación inversa recomputada.
		if !verifyStep(acc, op, b, r) {
			return Reply{}, false
		}
		step := fmt.Sprintf("Paso %d: %s %s %s = %s", i+1, fmtChainNum(acc), op, fmtChainNum(b), fmtChainNum(r))
		if decimals >= 0 && i == 0 {
			step += fmt.Sprintf(" (a %d decimales: %.*f; sigo con el valor exacto para no arrastrar el redondeo)", decimals, decimals, r)
		}
		lines = append(lines, step)
		acc = r
	}
	final := fmtChainNum(acc)
	if decimals >= 0 {
		final = fmt.Sprintf("%.*f", decimals, acc)
	}
	text := "🧮 Cálculo encadenado resuelto localmente en Go, a 0 tokens, paso a paso y verificado:\n" +
		strings.Join(lines, "\n") +
		"\nResultado final: " + final
	return Reply{Text: text, Route: "tool"}, true
}

func verifyStep(a float64, op string, b, r float64) bool {
	const eps = 1e-9
	switch op {
	case "×":
		return b == 0 || math.Abs(r/b-a) < eps*math.Max(1, math.Abs(a))
	case "÷":
		return math.Abs(r*b-a) < eps*math.Max(1, math.Abs(a))
	case "+":
		return math.Abs(r-b-a) < eps
	case "−":
		return math.Abs(r+b-a) < eps
	}
	return false
}

func fmtChainNum(v float64) string {
	if v == math.Trunc(v) && math.Abs(v) < 1e15 {
		return strconv.FormatInt(int64(v), 10)
	}
	s := strconv.FormatFloat(v, 'f', 4, 64)
	return strings.TrimRight(strings.TrimRight(s, "0"), ".")
}
