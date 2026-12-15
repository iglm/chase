package tools

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Date tools over ISO dates (AAAA-MM-DD) and the common Colombian
// written form (DD/MM/AAAA). All arithmetic is calendar days in UTC
// so daylight-saving never shifts a result.

var (
	isoDateRe   = regexp.MustCompile(`\b(\d{4})-(\d{1,2})-(\d{1,2})\b`)
	slashDateRe = regexp.MustCompile(`\b(\d{1,2})/(\d{1,2})/(\d{4})\b`)
)

var weekdayES = []string{
	"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado",
}

var monthES = []string{
	"", "enero", "febrero", "marzo", "abril", "mayo", "junio",
	"julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre",
}

// findDates extracts every valid date in folded text, in order.
// Invalid calendar dates (2026-02-30) are reported via the second
// return so a clear date question gets a clear error.
func findDates(folded string) (dates []time.Time, invalid bool) {
	type hit struct {
		at int
		t  time.Time
		ok bool
	}
	var hits []hit
	for _, m := range isoDateRe.FindAllStringSubmatchIndex(folded, -1) {
		y, mo, d := atoi(folded[m[2]:m[3]]), atoi(folded[m[4]:m[5]]), atoi(folded[m[6]:m[7]])
		t, ok := makeDate(y, mo, d)
		hits = append(hits, hit{m[0], t, ok})
	}
	for _, m := range slashDateRe.FindAllStringSubmatchIndex(folded, -1) {
		d, mo, y := atoi(folded[m[2]:m[3]]), atoi(folded[m[4]:m[5]]), atoi(folded[m[6]:m[7]])
		t, ok := makeDate(y, mo, d)
		hits = append(hits, hit{m[0], t, ok})
	}
	// Merge both formats in textual order (insertion sort: few hits).
	for i := 1; i < len(hits); i++ {
		for j := i; j > 0 && hits[j].at < hits[j-1].at; j-- {
			hits[j], hits[j-1] = hits[j-1], hits[j]
		}
	}
	for _, h := range hits {
		if !h.ok {
			invalid = true
			continue
		}
		dates = append(dates, h.t)
	}
	return dates, invalid
}

func makeDate(y, mo, d int) (time.Time, bool) {
	if y < 1 || y > 9999 || mo < 1 || mo > 12 || d < 1 || d > 31 {
		return time.Time{}, false
	}
	t := time.Date(y, time.Month(mo), d, 0, 0, 0, 0, time.UTC)
	if t.Year() != y || int(t.Month()) != mo || t.Day() != d {
		return time.Time{}, false // e.g. 30 de febrero se desborda
	}
	return t, true
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		n = n*10 + int(c-'0')
	}
	return n
}

func formatDateES(t time.Time) string {
	return fmt.Sprintf("%s %d de %s de %d (%s)",
		weekdayES[int(t.Weekday())], t.Day(), monthES[int(t.Month())],
		t.Year(), t.Format("2006-01-02"))
}

// tryDates handles:
//   - "días entre A y B" / "days between A and B"
//   - "qué día (de la semana) es/cae A"
//   - "suma/resta N días a/de A", "A más/menos N días"
//   - "cuántos días faltan para A" (desde hoy)
//   - "cuántos días han pasado desde A"
//   - "qué fecha es hoy" / "fecha de hoy"
func tryDates(orig, folded string) (string, bool) {
	if folded == "que fecha es hoy" || folded == "fecha de hoy" ||
		folded == "que dia es hoy" || folded == "what is today's date" {
		now := time.Now()
		return "Hoy es " + formatDateES(time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)) + ".", true
	}

	dates, invalid := findDates(folded)
	mentionsDays := strings.Contains(folded, "dia") || strings.Contains(folded, "day")
	if len(dates) == 0 {
		if invalid && mentionsDays {
			return "Esa fecha no existe en el calendario (revisa día y mes). Uso AAAA-MM-DD o DD/MM/AAAA.", true
		}
		return "", false
	}

	switch {
	case strings.Contains(folded, "entre") || strings.Contains(folded, "between"):
		if invalid {
			return "Una de esas fechas no existe en el calendario (revisa día y mes). Uso AAAA-MM-DD o DD/MM/AAAA.", true
		}
		if len(dates) < 2 {
			return "", false
		}
		d := int(dates[1].Sub(dates[0]).Hours() / 24)
		abs := d
		if abs < 0 {
			abs = -abs
		}
		return fmt.Sprintf("Entre el %s y el %s hay %s días.",
			dates[0].Format("2006-01-02"), dates[1].Format("2006-01-02"),
			formatNumber(float64(abs))), true

	case strings.Contains(folded, "faltan") || strings.Contains(folded, "falta para") ||
		strings.Contains(folded, "days until"):
		now := time.Now()
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		d := int(dates[0].Sub(today).Hours() / 24)
		switch {
		case d == 0:
			return fmt.Sprintf("El %s es hoy.", dates[0].Format("2006-01-02")), true
		case d > 0:
			return fmt.Sprintf("Faltan %s días para el %s.", formatNumber(float64(d)), formatDateES(dates[0])), true
		default:
			return fmt.Sprintf("El %s ya pasó hace %s días.", formatDateES(dates[0]), formatNumber(float64(-d))), true
		}

	case strings.Contains(folded, "han pasado") || strings.Contains(folded, "pasaron desde") ||
		strings.Contains(folded, "days since"):
		now := time.Now()
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		d := int(today.Sub(dates[0]).Hours() / 24)
		return fmt.Sprintf("Desde el %s han pasado %s días.", formatDateES(dates[0]), formatNumber(float64(d))), true

	case mentionsDays && (strings.Contains(folded, "suma") || strings.Contains(folded, "resta") ||
		strings.Contains(folded, "mas") || strings.Contains(folded, "menos") ||
		strings.Contains(folded, "add") || strings.Contains(folded, "subtract")):
		// The day count is the number that is not part of the date:
		// strip the date text, then take the first remaining number.
		rest := isoDateRe.ReplaceAllString(folded, " ")
		rest = slashDateRe.ReplaceAllString(rest, " ")
		nums := numbersIn(rest)
		if len(nums) == 0 {
			return "", false
		}
		n := int(nums[0])
		if strings.Contains(folded, "resta") || strings.Contains(folded, "menos") ||
			strings.Contains(folded, "subtract") {
			n = -n
		}
		if n > 365000 || n < -365000 {
			return "Ese salto de días es demasiado grande (máximo 365.000).", true
		}
		result := dates[0].AddDate(0, 0, n)
		sign := "+"
		if n < 0 {
			sign = "−"
		}
		return fmt.Sprintf("%s %s %s días = %s.",
			dates[0].Format("2006-01-02"), sign,
			formatNumber(float64(absInt(n))), formatDateES(result)), true

	case strings.Contains(folded, "que dia") || strings.Contains(folded, "dia de la semana") ||
		strings.Contains(folded, "what day"):
		return "El " + formatDateES(dates[0]) + ".", true
	}
	return "", false
}

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
