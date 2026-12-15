package tools

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var tzAliases = map[string]string{
	"bogota":       "America/Bogota",
	"bogotá":       "America/Bogota",
	"colombia":     "America/Bogota",
	"cdmx":         "America/Mexico_City",
	"mexico":       "America/Mexico_City",
	"méxico":       "America/Mexico_City",
	"madrid":       "Europe/Madrid",
	"espana":       "Europe/Madrid",
	"españa":       "Europe/Madrid",
	"buenos aires": "America/Argentina/Buenos_Aires",
	"argentina":    "America/Argentina/Buenos_Aires",
	"nueva york":   "America/New_York",
	"new york":     "America/New_York",
	"nyc":          "America/New_York",
	"est":          "America/New_York",
	"pst":          "America/Los_Angeles",
	"los angeles":  "America/Los_Angeles",
	"londres":      "Europe/London",
	"london":       "Europe/London",
	"tokio":        "Asia/Tokyo",
	"tokyo":        "Asia/Tokyo",
	"utc":          "UTC",
	"gmt":          "UTC",
}

func ResolveLocation(name string) (*time.Location, string, error) {
	clean := strings.Trim(strings.TrimSpace(name), " ?!.,")
	for _, pre := range []string{"fecha en ", "hora en ", "fecha a ", "hora a "} {
		if strings.HasPrefix(strings.ToLower(clean), pre) {
			clean = strings.TrimSpace(clean[len(pre):])
		}
	}
	low := strings.ToLower(clean)
	if iana, ok := tzAliases[low]; ok {
		loc, err := time.LoadLocation(iana)
		return loc, iana, err
	}
	loc, err := time.LoadLocation(clean)
	if err != nil {
		return nil, "", fmt.Errorf("zona horaria desconocida: %q", name)
	}
	return loc, clean, nil
}

func ParseUnixAuto(epoch int64) (time.Time, string) {
	abs := epoch
	if abs < 0 {
		abs = -abs
	}
	switch {
	case abs >= 1e17:
		return time.Unix(0, epoch).UTC(), "nanosegundos"
	case abs >= 1e14:
		return time.UnixMicro(epoch).UTC(), "microsegundos"
	case abs >= 1e11:
		return time.UnixMilli(epoch).UTC(), "milisegundos"
	default:
		return time.Unix(epoch, 0).UTC(), "segundos"
	}
}

var reEpoch = regexp.MustCompile(`(?i)(?:timestamp|epoch)\s+(-?\d{9,19})(?:\s+(?:a|en)\s+(.+))?`)

func RunTimezoneEngine(input string) (string, bool) {
	if m := reEpoch.FindStringSubmatch(input); len(m) >= 2 {
		val, err := strconv.ParseInt(m[1], 10, 64)
		if err != nil {
			return "Timestamp inválido.", true
		}
		tUTC, unit := ParseUnixAuto(val)
		target := "UTC"
		if len(m) == 3 && strings.TrimSpace(m[2]) != "" {
			target = strings.TrimSpace(m[2])
		}
		loc, iana, err := ResolveLocation(target)
		if err != nil {
			return "Error: " + err.Error(), true
		}
		tLoc := tUTC.In(loc)
		return fmt.Sprintf("Resultado — %s (%s, offset %s)\n• Desglose: Epoch %d detectado en %s | UTC: %s",
			tLoc.Format("2006-01-02 15:04:05 MST"), iana, tLoc.Format("-07:00"),
			val, unit, tUTC.Format("2006-01-02 15:04:05 MST")), true
	}

	low := strings.ToLower(input)
	if strings.Contains(low, "qué hora es en") || strings.Contains(low, "que hora es en") {
		rePair := regexp.MustCompile(`(?i)(\d{1,2}):(\d{2})\s+en\s+([a-zA-ZáéíóúñÁÉÍÓÚÑ/_ ]+?)\s+(?:qué|que)\s+hora\s+es\s+en\s+([a-zA-ZáéíóúñÁÉÍÓÚÑ/_ ]+)`)
		if m := rePair.FindStringSubmatch(input); len(m) == 5 {
			hh, _ := strconv.Atoi(m[1])
			mm, _ := strconv.Atoi(m[2])
			if hh > 23 || mm > 59 {
				return "Hora inválida (use formato 00:00 a 23:59).", true
			}
			locFrom, ianaFrom, err1 := ResolveLocation(m[3])
			locTo, ianaTo, err2 := ResolveLocation(strings.TrimRight(m[4], "?"))
			if err1 != nil {
				return "Error origen: " + err1.Error(), true
			}
			if err2 != nil {
				return "Error destino: " + err2.Error(), true
			}
			now := time.Now().In(locFrom)
			ref := time.Date(now.Year(), now.Month(), now.Day(), hh, mm, 0, 0, locFrom)
			dst := ref.In(locTo)
			return fmt.Sprintf("Resultado — %s en %s (%s)\n• Referencia: %s en %s (%s) — DST aplicado automáticamente",
				dst.Format("15:04 (2006-01-02)"), ianaTo, dst.Format("MST"),
				ref.Format("15:04"), ianaFrom, ref.Format("MST")), true
		}
	}

	return "", false
}
