// Paquete contactos: capacidad 89. vCard 3.0/4.0 propia:
// generar y parsear nombre, teléfonos, correos, organización, nota.
package contactos

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Contacto de agenda.
type Contacto struct {
	Nombre       string // FN
	Apellido     string
	NombrePila   string
	Telefonos    []Telefono
	Correos      []string
	Organizacion string
	Cargo        string
	Nota         string
	Direccion    string
}

// Telefono con tipo (CELL, WORK, HOME...).
type Telefono struct {
	Numero string
	Tipo   string
}

// Generar produce una vCard 3.0 (CRLF, plegado a 75 octetos).
func Generar(c Contacto) (string, error) {
	if c.Nombre == "" && c.NombrePila == "" && c.Apellido == "" {
		return "", fmt.Errorf("contactos: contacto sin nombre")
	}
	nombre := c.Nombre
	if nombre == "" {
		nombre = strings.TrimSpace(c.NombrePila + " " + c.Apellido)
	}
	lineas := []string{"BEGIN:VCARD", "VERSION:3.0",
		"N:" + escapar(c.Apellido) + ";" + escapar(c.NombrePila) + ";;;",
		"FN:" + escapar(nombre)}
	if c.Organizacion != "" {
		lineas = append(lineas, "ORG:"+escapar(c.Organizacion))
	}
	if c.Cargo != "" {
		lineas = append(lineas, "TITLE:"+escapar(c.Cargo))
	}
	for _, t := range c.Telefonos {
		tipo := t.Tipo
		if tipo == "" {
			tipo = "CELL"
		}
		lineas = append(lineas, fmt.Sprintf("TEL;TYPE=%s:%s", strings.ToUpper(tipo), t.Numero))
	}
	for _, correo := range c.Correos {
		lineas = append(lineas, "EMAIL;TYPE=INTERNET:"+correo)
	}
	if c.Direccion != "" {
		lineas = append(lineas, "ADR:;;"+escapar(c.Direccion)+";;;;")
	}
	if c.Nota != "" {
		lineas = append(lineas, "NOTE:"+escapar(c.Nota))
	}
	lineas = append(lineas, "END:VCARD")
	var b strings.Builder
	for _, l := range lineas {
		b.WriteString(plegar(l) + "\r\n")
	}
	return b.String(), nil
}

// GenerarVarias concatena varias vCards en un solo .vcf.
func GenerarVarias(cs []Contacto) (string, error) {
	var b strings.Builder
	for _, c := range cs {
		v, err := Generar(c)
		if err != nil {
			return "", err
		}
		b.WriteString(v)
	}
	return b.String(), nil
}

func escapar(s string) string {
	r := strings.NewReplacer("\\", "\\\\", ";", "\\;", ",", "\\,", "\r\n", "\\n", "\n", "\\n")
	return r.Replace(s)
}
func desescapar(s string) string {
	r := strings.NewReplacer("\\n", "\n", "\\N", "\n", "\\;", ";", "\\,", ",", "\\\\", "\\")
	return r.Replace(s)
}
func plegar(linea string) string {
	if len(linea) <= 75 {
		return linea
	}
	var partes []string
	actual, limite := "", 75
	for _, r := range linea {
		if len(actual)+utf8.RuneLen(r) > limite {
			partes = append(partes, actual)
			actual = " "
		}
		actual += string(r)
	}
	return strings.Join(append(partes, actual), "\r\n")
}

// Parsear extrae todos los contactos de un .vcf (3.0 y 4.0).
func Parsear(texto string) ([]Contacto, error) {
	texto = strings.ReplaceAll(texto, "\r\n", "\n")
	var lineas []string
	for _, l := range strings.Split(texto, "\n") {
		if (strings.HasPrefix(l, " ") || strings.HasPrefix(l, "\t")) && len(lineas) > 0 {
			lineas[len(lineas)-1] += l[1:]
		} else if l != "" {
			lineas = append(lineas, l)
		}
	}
	var contactos []Contacto
	var actual *Contacto
	for _, linea := range lineas {
		nombre, valor := linea, ""
		if i := strings.Index(linea, ":"); i >= 0 {
			nombre, valor = linea[:i], linea[i+1:]
		}
		params := ""
		if i := strings.Index(nombre, ";"); i >= 0 {
			params = nombre[i+1:]
			nombre = nombre[:i]
		}
		// Quitar prefijo de grupo "item1.TEL".
		if i := strings.LastIndex(nombre, "."); i >= 0 {
			nombre = nombre[i+1:]
		}
		switch strings.ToUpper(nombre) {
		case "BEGIN":
			if strings.EqualFold(valor, "VCARD") {
				actual = &Contacto{}
			}
		case "END":
			if strings.EqualFold(valor, "VCARD") && actual != nil {
				contactos = append(contactos, *actual)
				actual = nil
			}
		default:
			if actual == nil {
				continue
			}
			switch strings.ToUpper(nombre) {
			case "FN":
				actual.Nombre = desescapar(valor)
			case "N":
				partes := dividirEscapado(valor, ';')
				if len(partes) > 0 {
					actual.Apellido = desescapar(partes[0])
				}
				if len(partes) > 1 {
					actual.NombrePila = desescapar(partes[1])
				}
			case "ORG":
				actual.Organizacion = desescapar(strings.Split(valor, ";")[0])
			case "TITLE":
				actual.Cargo = desescapar(valor)
			case "NOTE":
				actual.Nota = desescapar(valor)
			case "ADR":
				partes := dividirEscapado(valor, ';')
				var utiles []string
				for _, p := range partes {
					if p = desescapar(p); p != "" {
						utiles = append(utiles, p)
					}
				}
				actual.Direccion = strings.Join(utiles, ", ")
			case "TEL":
				tipo := ""
				for _, p := range strings.Split(params, ";") {
					if strings.HasPrefix(strings.ToUpper(p), "TYPE=") {
						tipo = strings.Split(p[5:], ",")[0]
					}
				}
				numero := strings.TrimPrefix(valor, "tel:")
				actual.Telefonos = append(actual.Telefonos, Telefono{Numero: numero, Tipo: tipo})
			case "EMAIL":
				actual.Correos = append(actual.Correos, valor)
			}
		}
	}
	return contactos, nil
}

func dividirEscapado(s string, sep byte) []string {
	var partes []string
	actual := ""
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			actual += s[i : i+2]
			i++
		} else if s[i] == sep {
			partes = append(partes, actual)
			actual = ""
		} else {
			actual += s[i : i+1] // byte a byte sin romper UTF-8
		}
	}
	return append(partes, actual)
}
