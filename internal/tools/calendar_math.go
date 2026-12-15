package tools

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// AddBusinessDays suma o resta n días hábiles (lunes a viernes) excluyendo festivos ISO YYYY-MM-DD.
func AddBusinessDays(start time.Time, businessDays int, holidays map[string]bool) time.Time {
	step := 1
	rem := businessDays
	if rem < 0 {
		step = -1
		rem = -rem
	}
	cur := start
	for rem > 0 {
		cur = cur.AddDate(0, 0, step)
		wd := cur.Weekday()
		if wd == time.Saturday || wd == time.Sunday {
			continue
		}
		if holidays != nil && holidays[cur.Format("2006-01-02")] {
			continue
		}
		rem--
	}
	return cur
}

// ParseDurationHMS parsea "HH:MM:SS" o "MM:SS" a time.Duration.
func ParseDurationHMS(s string) (time.Duration, error) {
	parts := strings.Split(strings.TrimSpace(s), ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0, fmt.Errorf("formato de tiempo inválido: %q", s)
	}
	var h, m, sec int
	var err error
	if len(parts) == 3 {
		h, err = strconv.Atoi(parts[0])
		if err != nil {
			return 0, err
		}
		m, err = strconv.Atoi(parts[1])
		if err != nil {
			return 0, err
		}
		sec, err = strconv.Atoi(parts[2])
		if err != nil {
			return 0, err
		}
	} else {
		m, err = strconv.Atoi(parts[0])
		if err != nil {
			return 0, err
		}
		sec, err = strconv.Atoi(parts[1])
		if err != nil {
			return 0, err
		}
	}
	if h < 0 || m < 0 || sec < 0 {
		return 0, errors.New("componentes de tiempo negativos no permitidos")
	}
	return time.Duration(h)*time.Hour + time.Duration(m)*time.Minute + time.Duration(sec)*time.Second, nil
}

func FormatDurationHMS(d time.Duration) string {
	totalSec := int(d.Seconds())
	h := totalSec / 3600
	m := (totalSec % 3600) / 60
	s := totalSec % 60
	return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
}

var (
	reAddBizDays = regexp.MustCompile(`(?i)(suma|resta)\s+(\d+)\s+d[ií]as\s+h[aá]biles\s+(?:al|a|desde)\s+(\d{4}-\d{2}-\d{2})`)
	reISOWeek    = regexp.MustCompile(`(?i)semana\s+del\s+a[nñ]o\s+(?:cae\s+el\s+|de\s+)?(\d{4}-\d{2}-\d{2})`)
	reHMSPair    = regexp.MustCompile(`(\d{1,2}:\d{2}:\d{2})\s*\+\s*(\d{1,2}:\d{2}:\d{2})`)
)

func RunCalendarMath(input string) (string, bool) {
	if m := reAddBizDays.FindStringSubmatch(input); len(m) == 4 {
		op := strings.ToLower(m[1])
		days, _ := strconv.Atoi(m[2])
		if op == "resta" {
			days = -days
		}
		t, err := time.Parse("2006-01-02", m[3])
		if err != nil {
			return "Fecha inválida (use YYYY-MM-DD).", true
		}
		res := AddBusinessDays(t, days, nil)
		return fmt.Sprintf("Resultado — %s (%s)\n• Desglose: Base %s (%s) %+d días hábiles (Lunes-Viernes)",
			res.Format("2006-01-02"), res.Weekday().String(),
			t.Format("2006-01-02"), t.Weekday().String(), days), true
	}

	if m := reISOWeek.FindStringSubmatch(input); len(m) == 2 {
		t, err := time.Parse("2006-01-02", m[1])
		if err != nil {
			return "Fecha inválida (use YYYY-MM-DD).", true
		}
		year, week := t.ISOWeek()
		quarter := (int(t.Month())-1)/3 + 1
		isLeap := (t.Year()%4 == 0 && t.Year()%100 != 0) || (t.Year()%400 == 0)
		return fmt.Sprintf("Resultado — Semana ISO %d de %d\n• Desglose: Trimestre Q%d | Día del año %d | Bisiesto: %v",
			week, year, quarter, t.YearDay(), isLeap), true
	}

	if m := reHMSPair.FindStringSubmatch(input); len(m) == 3 {
		d1, err1 := ParseDurationHMS(m[1])
		d2, err2 := ParseDurationHMS(m[2])
		if err1 == nil && err2 == nil {
			sum := d1 + d2
			return fmt.Sprintf("Resultado — %s (%d segundos totales)\n• Desglose: %s + %s",
				FormatDurationHMS(sum), int(sum.Seconds()), m[1], m[2]), true
		}
	}

	return "", false
}
