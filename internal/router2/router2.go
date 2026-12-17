// Package router2: enrutador local por puntuacion con umbral y margen.
// Bajo el umbral va al modelo; con margen corto aclara en vez de adivinar.
// Negacion, comillas y documento pegado no son intencion. Solo stdlib.
package router2

import (
	"regexp"
	"strconv"
	"strings"
)

type Context struct {
	LastNumeric *float64 // total anterior para seguimientos
}

type Decision struct {
	Intent   string
	Action   string // ejecutar | aclarar | modelo
	Score    float64
	Margin   float64
	Slots    map[string]float64
	Missing  []string
	Question string
}

const (
	umbral = 3.0
	margen = 1.5
)

var (
	reQuote  = regexp.MustCompile(`"[^"]*"|«[^»]*»|` + "`[^`]*`")
	reNumber = regexp.MustCompile(`\d{1,3}(?:\.\d{3})+(?:,\d+)?|\d+(?:[.,]\d+)?`)
	reFile   = regexp.MustCompile(`[\w./-]+\.(xlsx|csv|gpx|kml|pdf|docx)\b`)
)

func normalize(s string) string {
	s = strings.ToLower(s)
	r := strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ñ", "n")
	s = r.Replace(s)
	// equivalencias es-CO
	eq := map[string]string{"bulto": "bolsa", "bultos": "bolsas", "abono": "fertilizante",
		"plata": "pesos", "lucas": "pesos", "hectarea": "ha", "hectareas": "ha",
		"cuanto": "cuanto", "cuanta": "cuanto", "cuantos": "cuanto", "echar": "aplicar", "echo": "aplicar"}
	for k, v := range eq {
		s = regexp.MustCompile(`\b`+k+`\b`).ReplaceAllString(s, v)
	}
	return s
}

func parseNumber(s string) float64 {
	s = strings.ReplaceAll(s, ".", "")
	s = strings.ReplaceAll(s, ",", ".")
	// si era decimal con punto simple, la limpieza anterior lo rompe: se
	// reintenta solo cuando no habia coma ni miles
	n, _ := strconv.ParseFloat(s, 64)
	return n
}

func extractSlots(text string) map[string]float64 {
	slots := map[string]float64{}
	nums := reNumber.FindAllString(text, -1)
	vals := make([]float64, 0, len(nums))
	for _, n := range nums {
		// decimal simple tipo 2.5 (un punto, no miles)
		if strings.Count(n, ".") == 1 && !strings.Contains(n, ",") {
			parts := strings.Split(n, ".")
			if len(parts[1]) != 3 {
				v, _ := strconv.ParseFloat(n, 64)
				vals = append(vals, v)
				continue
			}
		}
		vals = append(vals, parseNumber(n))
	}
	if m := regexp.MustCompile(`([\d.,]+)\s*ha\b`).FindStringSubmatch(text); m != nil {
		slots["area_ha"] = parseNumber(m[1])
	}
	if m := regexp.MustCompile(`([\d.,]+)\s*kg/ha`).FindStringSubmatch(text); m != nil {
		slots["dosis_kg_ha"] = parseNumber(m[1])
	}
	if m := regexp.MustCompile(`([\d.,]+)\s*%`).FindStringSubmatch(text); m != nil {
		slots["porcentaje"] = parseNumber(m[1])
	}
	if len(vals) > 0 {
		slots["numero"] = vals[0]
	}
	return slots
}

func Route(raw string, ctx Context) Decision {
	// lo citado no es intencion; documento largo pegado: manda la ultima linea-pregunta
	text := reQuote.ReplaceAllString(raw, " ")
	if len(text) > 2000 {
		lines := strings.Split(strings.TrimSpace(text), "\n")
		text = lines[len(lines)-1]
	}
	t := normalize(text)
	slots := extractSlots(t)

	// extension manda
	if m := reFile.FindStringSubmatch(t); m != nil {
		intent := map[string]string{"xlsx": "archivo-tabla", "csv": "archivo-tabla",
			"gpx": "archivo-geo", "kml": "archivo-geo", "pdf": "documento-calculo", "docx": "documento-calculo"}[m[1]]
		return Decision{Intent: intent, Action: "ejecutar", Score: 10, Margin: 10, Slots: slots}
	}
	// negacion apaga intencion de calculo
	if strings.Contains(t, "no calcul") || strings.Contains(t, "sin calcul") || strings.Contains(t, "no conviert") {
		return Decision{Intent: "conversacion", Action: "modelo", Slots: slots}
	}

	type cand struct {
		intent string
		score  float64
	}
	scores := map[string]float64{}
	add := func(intent string, w float64, words ...string) {
		for _, wword := range words {
			if strings.Contains(t, wword) {
				scores[intent] += w
			}
		}
	}
	add("dosis-fertilizante", 2, "fertilizante", "urea")
	add("dosis-fertilizante", 1.5, "aplicar", "dosis", "bolsas", "sacos")
	add("plan-fertilizacion", 2, "plan de fertilizacion", "fertilizar")
	add("plan-fertilizacion", 1, "fertilizante", "cultivo", "lote")
	add("plan-fertilizacion", 1.5, "compro", "comprar", "cuanto fertilizante")
	add("seguimiento-numerico", 2, "%", "por ciento")
	add("seguimiento-numerico", 1.5, "sube", "aumenta", "mas que", "y si")
	add("presupuesto-tokens", 3, "presupuesto", "tokens", "cuanto gasto", "costo de la api")
	add("conversion", 2.5, "arrobas", "convierte", "convertir", "equivalen")
	add("conversion", 1, "kilos", "kg", "metros", "ha")
	add("calculo", 2, "cuanto es", "calcula", "suma", "multiplica")
	if _, ok := slots["area_ha"]; ok {
		scores["dosis-fertilizante"] += 1
		scores["plan-fertilizacion"] += 1
	}
	if _, ok := slots["dosis_kg_ha"]; ok {
		scores["dosis-fertilizante"] += 2
	}
	if _, ok := slots["porcentaje"]; ok {
		scores["seguimiento-numerico"] += 1.5
	}
	// actualidad / DOI van al modelo con busqueda, no a herramienta local
	if strings.Contains(t, "ultima version") || strings.Contains(t, "doi") || strings.Contains(t, "precio actual") || strings.Contains(t, "hoy") && strings.Contains(t, "precio") {
		return Decision{Intent: "actualidad", Action: "modelo", Slots: slots}
	}

	var best, second cand
	for intent, s := range scores {
		if s > best.score {
			second, best = best, cand{intent, s}
		} else if s > second.score {
			second = cand{intent, s}
		}
	}
	d := Decision{Intent: best.intent, Score: best.score, Margin: best.score - second.score, Slots: slots}
	if best.score < umbral {
		d.Intent, d.Action = "conversacion", "modelo"
		return d
	}
	// slots faltantes por intencion
	switch best.intent {
	case "dosis-fertilizante":
		if _, ok := slots["area_ha"]; !ok {
			d.Missing = append(d.Missing, "el area del lote en hectareas")
		}
		if _, ok := slots["dosis_kg_ha"]; !ok {
			d.Missing = append(d.Missing, "la dosis en kg/ha")
		}
	case "plan-fertilizacion":
		if _, ok := slots["area_ha"]; !ok {
			d.Missing = append(d.Missing, "el area del lote en hectareas")
		}
		if !strings.Contains(t, "cafe") && !strings.Contains(t, "platano") && !strings.Contains(t, "cultivo") {
			d.Missing = append(d.Missing, "el cultivo")
		}
		if _, ok := slots["dosis_kg_ha"]; !ok {
			d.Missing = append(d.Missing, "la dosis en kg/ha")
		}
	case "seguimiento-numerico":
		if ctx.LastNumeric == nil {
			d.Missing = append(d.Missing, "el total anterior")
		} else {
			slots["total-anterior"] = *ctx.LastNumeric
		}
	}
	if len(d.Missing) > 0 {
		d.Action = "aclarar"
		d.Question = "Para calcularlo sin inventar necesito: " + strings.Join(d.Missing, ", ") + "."
		return d
	}
	if d.Margin < margen && second.score >= umbral {
		d.Action = "aclarar"
		d.Question = "¿Te refieres a " + best.intent + " o a " + second.intent + "?"
		return d
	}
	d.Action = "ejecutar"
	return d
}
