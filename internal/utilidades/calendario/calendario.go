// Paquete calendario: capacidad 88. iCalendar (ICS, RFC 5545) propio:
// generar y parsear VEVENT con plegado de líneas, escapes y RRULE
// como texto (la expansión de recurrencias es la capacidad 64).
package calendario

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Evento de calendario.
type Evento struct {
	UID         string
	Titulo      string
	Descripcion string
	Lugar       string
	Inicio      time.Time
	Fin         time.Time // cero = sin fin explícito
	TodoElDia   bool
	RRULE       string // p. ej. "FREQ=WEEKLY;COUNT=4" (sin expandir)
	Organizador string // correo
}

// Generar produce un VCALENDAR con los eventos (CRLF, líneas <=75 octetos).
func Generar(eventos []Evento, nombreCalendario string) string {
	var lineas []string
	lineas = append(lineas, "BEGIN:VCALENDAR", "VERSION:2.0", "PRODID:-//Chase//Oleada3//ES")
	if nombreCalendario != "" {
		lineas = append(lineas, "X-WR-CALNAME:"+escapar(nombreCalendario))
	}
	ahora := time.Now().UTC().Format("20060102T150405Z")
	for _, e := range eventos {
		lineas = append(lineas, "BEGIN:VEVENT")
		uid := e.UID
		if uid == "" {
			uid = fmt.Sprintf("%d@chase", e.Inicio.UnixNano())
		}
		lineas = append(lineas, "UID:"+uid, "DTSTAMP:"+ahora)
		if e.TodoElDia {
			lineas = append(lineas, "DTSTART;VALUE=DATE:"+e.Inicio.Format("20060102"))
			if !e.Fin.IsZero() {
				lineas = append(lineas, "DTEND;VALUE=DATE:"+e.Fin.Format("20060102"))
			}
		} else {
			lineas = append(lineas, "DTSTART:"+e.Inicio.UTC().Format("20060102T150405Z"))
			if !e.Fin.IsZero() {
				lineas = append(lineas, "DTEND:"+e.Fin.UTC().Format("20060102T150405Z"))
			}
		}
		lineas = append(lineas, "SUMMARY:"+escapar(e.Titulo))
		if e.Descripcion != "" {
			lineas = append(lineas, "DESCRIPTION:"+escapar(e.Descripcion))
		}
		if e.Lugar != "" {
			lineas = append(lineas, "LOCATION:"+escapar(e.Lugar))
		}
		if e.RRULE != "" {
			lineas = append(lineas, "RRULE:"+e.RRULE)
		}
		if e.Organizador != "" {
			lineas = append(lineas, "ORGANIZER:mailto:"+e.Organizador)
		}
		lineas = append(lineas, "END:VEVENT")
	}
	lineas = append(lineas, "END:VCALENDAR")
	var b strings.Builder
	for _, l := range lineas {
		b.WriteString(plegar(l))
		b.WriteString("\r\n")
	}
	return b.String()
}

func escapar(s string) string {
	r := strings.NewReplacer("\\", "\\\\", ";", "\\;", ",", "\\,", "\r\n", "\\n", "\n", "\\n")
	return r.Replace(s)
}

func desescapar(s string) string {
	r := strings.NewReplacer("\\n", "\n", "\\N", "\n", "\\;", ";", "\\,", ",", "\\\\", "\\")
	return r.Replace(s)
}

// plegar corta a 75 octetos sin partir runas UTF-8 (continuación: CRLF+espacio).
func plegar(linea string) string {
	if len(linea) <= 75 {
		return linea
	}
	var partes []string
	actual := ""
	limite := 75
	for _, r := range linea {
		if len(actual)+utf8.RuneLen(r) > limite {
			partes = append(partes, actual)
			actual = " "
			limite = 75
		}
		actual += string(r)
	}
	partes = append(partes, actual)
	return strings.Join(partes, "\r\n")
}

func desplegar(texto string) []string {
	texto = strings.ReplaceAll(texto, "\r\n", "\n")
	var lineas []string
	for _, l := range strings.Split(texto, "\n") {
		if (strings.HasPrefix(l, " ") || strings.HasPrefix(l, "\t")) && len(lineas) > 0 {
			lineas[len(lineas)-1] += l[1:]
		} else if l != "" {
			lineas = append(lineas, l)
		}
	}
	return lineas
}

// Parsear extrae los VEVENT de un ICS. Fechas UTC (Z), flotantes (hora
// local) y VALUE=DATE; TZID se interpreta como hora local declarada
// (sin base de zonas: limitación explícita).
func Parsear(texto string) ([]Evento, error) {
	var eventos []Evento
	var actual *Evento
	for _, linea := range desplegar(texto) {
		nombre, valor := linea, ""
		if i := strings.Index(linea, ":"); i >= 0 {
			nombre, valor = linea[:i], linea[i+1:]
		}
		params := ""
		if i := strings.Index(nombre, ";"); i >= 0 {
			params = nombre[i+1:]
			nombre = nombre[:i]
		}
		switch strings.ToUpper(nombre) {
		case "BEGIN":
			if strings.EqualFold(valor, "VEVENT") {
				actual = &Evento{}
			}
		case "END":
			if strings.EqualFold(valor, "VEVENT") && actual != nil {
				eventos = append(eventos, *actual)
				actual = nil
			}
		default:
			if actual == nil {
				continue
			}
			switch strings.ToUpper(nombre) {
			case "UID":
				actual.UID = valor
			case "SUMMARY":
				actual.Titulo = desescapar(valor)
			case "DESCRIPTION":
				actual.Descripcion = desescapar(valor)
			case "LOCATION":
				actual.Lugar = desescapar(valor)
			case "RRULE":
				actual.RRULE = valor
			case "ORGANIZER":
				actual.Organizador = strings.TrimPrefix(valor, "mailto:")
			case "DTSTART":
				t, todoDia, err := parseFechaICS(valor, params)
				if err != nil {
					return nil, err
				}
				actual.Inicio, actual.TodoElDia = t, todoDia
			case "DTEND":
				t, _, err := parseFechaICS(valor, params)
				if err != nil {
					return nil, err
				}
				actual.Fin = t
			case "DURATION":
				if d, err := parseDuracionICS(valor); err == nil && !actual.Inicio.IsZero() {
					actual.Fin = actual.Inicio.Add(d)
				}
			}
		}
	}
	return eventos, nil
}

func parseFechaICS(valor, params string) (time.Time, bool, error) {
	if strings.Contains(params, "VALUE=DATE") || len(valor) == 8 {
		t, err := time.ParseInLocation("20060102", valor, time.Local)
		return t, true, err
	}
	if strings.HasSuffix(valor, "Z") {
		t, err := time.Parse("20060102T150405Z", valor)
		return t, false, err
	}
	t, err := time.ParseInLocation("20060102T150405", valor, time.Local)
	return t, false, err
}

// parseDuracionICS: subconjunto PnDTnHnMnS / PTnHnM.
func parseDuracionICS(s string) (time.Duration, error) {
	if !strings.HasPrefix(s, "P") {
		return 0, fmt.Errorf("calendario: duración inválida %q", s)
	}
	s = s[1:]
	var total time.Duration
	enTiempo := false
	num := ""
	for _, c := range s {
		switch {
		case c >= '0' && c <= '9':
			num += string(c)
		case c == 'T':
			enTiempo = true
		default:
			n, _ := strconv.Atoi(num)
			num = ""
			switch {
			case c == 'W':
				total += time.Duration(n) * 7 * 24 * time.Hour
			case c == 'D':
				total += time.Duration(n) * 24 * time.Hour
			case c == 'H' && enTiempo:
				total += time.Duration(n) * time.Hour
			case c == 'M' && enTiempo:
				total += time.Duration(n) * time.Minute
			case c == 'S' && enTiempo:
				total += time.Duration(n) * time.Second
			default:
				return 0, fmt.Errorf("calendario: duración no soportada %q", s)
			}
		}
	}
	return total, nil
}
