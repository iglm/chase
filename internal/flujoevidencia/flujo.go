// Package flujoevidencia implementa la estructura general de flujo
// de agente cosechada el 2026-12-19: bandeja de documentos,
// extracción con fuente, clasificación, conciliación de diferencias,
// faltantes y vencimientos, totales con evidencia, Excel con
// fórmulas vivas, explicación sencilla, aprobación humana y
// privacidad local. Es genérico para cualquier dominio (campo,
// libros, taller, salud documental, proyectos): no es un módulo
// contable, no presenta nada ante terceros y nunca inventa un dato
// que el documento no traiga.
package flujoevidencia

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Documento es una pieza de la bandeja, venga de un archivo local o
// de texto pegado por la persona.
type Documento struct {
	ID     string
	Nombre string
	Texto  string
}

// Registro es lo extraído de un documento, con la evidencia de cada
// campo: documento y línea exacta de donde salió.
type Registro struct {
	DocumentoID string
	Nombre      string
	Referencia  string
	Categoria   string
	Fecha       string
	Vencimiento string
	Responsable string
	Estado      string
	Valor       float64
	TieneValor  bool
	Evidencia   map[string]string
	Faltantes   []string
}

// Diferencia es una conciliación que no cuadra entre documentos que
// comparten referencia, o un duplicado exacto.
type Diferencia struct {
	Referencia string
	Tipo       string
	Detalle    string
	Documentos []string
}

// TotalCategoria suma valores por categoría conservando qué
// documentos aportan cada cifra.
type TotalCategoria struct {
	Categoria  string
	Total      float64
	Documentos []string
}

// Resultado es el paquete completo listo para revisión humana.
type Resultado struct {
	Registros    []Registro
	Diferencias  []Diferencia
	Totales      []TotalCategoria
	Vencidos     []Registro
	PorVencer    []Registro
	SinCategoria int
	// Aprobacion nunca es automática: el flujo prepara y la persona
	// decide cualquier acto consecuente.
	Aprobacion string
}

var aliasCampo = map[string]string{
	"referencia": "referencia", "id": "referencia", "codigo": "referencia", "código": "referencia",
	"categoria": "categoria", "categoría": "categoria", "tipo": "categoria", "clase": "categoria",
	"fecha":       "fecha",
	"vencimiento": "vencimiento", "vence": "vencimiento", "fecha_limite": "vencimiento", "fecha límite": "vencimiento",
	"valor": "valor", "monto": "valor", "cantidad": "valor", "total": "valor",
	"responsable": "responsable", "estado": "estado",
	"titulo": "titulo", "título": "titulo", "nombre": "titulo",
}

var secretoRe = regexp.MustCompile(`(?i)(password|contraseña|clave|token|secret|api[_-]?key)\s*[:=]\s*\S+`)

// Redactar quita secretos obvios antes de mostrar o guardar salida.
func Redactar(s string) string {
	return secretoRe.ReplaceAllString(s, "$1: [redactado]")
}

func normalizarClave(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	var b strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == ' ' {
			b.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func parseValor(s string) (float64, bool) {
	s = strings.TrimSpace(strings.ReplaceAll(s, "$", ""))
	s = strings.ReplaceAll(s, " ", "")
	// Formato colombiano 1.234.567,89 y formato simple 1234.56.
	if strings.Contains(s, ",") {
		s = strings.ReplaceAll(s, ".", "")
		s = strings.ReplaceAll(s, ",", ".")
	}
	v, err := strconv.ParseFloat(s, 64)
	return v, err == nil && !math.IsNaN(v) && !math.IsInf(v, 0)
}

func parseFecha(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	for _, layout := range []string{"2006-01-02", "02/01/2006", "2006/01/02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// Extraer lee campos «clave: valor» de un documento y guarda la
// evidencia línea por línea. Lo que no consta queda faltante.
func Extraer(doc Documento) Registro {
	r := Registro{DocumentoID: doc.ID, Nombre: doc.Nombre, Evidencia: map[string]string{}}
	for i, linea := range strings.Split(doc.Texto, "\n") {
		clave, valor, ok := strings.Cut(linea, ":")
		if !ok {
			continue
		}
		campo, conocido := aliasCampo[normalizarClave(clave)]
		valor = strings.TrimSpace(valor)
		if !conocido || valor == "" {
			continue
		}
		ev := fmt.Sprintf("%s línea %d: %s", doc.ID, i+1, Redactar(strings.TrimSpace(linea)))
		switch campo {
		case "referencia":
			r.Referencia = valor
		case "categoria":
			r.Categoria = valor
		case "fecha":
			r.Fecha = valor
		case "vencimiento":
			r.Vencimiento = valor
		case "responsable":
			r.Responsable = valor
		case "estado":
			r.Estado = valor
		case "valor":
			if v, ok := parseValor(valor); ok {
				r.Valor, r.TieneValor = v, true
			}
		}
		if _, ya := r.Evidencia[campo]; !ya {
			r.Evidencia[campo] = ev
		}
	}
	if r.Referencia == "" {
		r.Faltantes = append(r.Faltantes, "referencia")
	}
	if r.Categoria == "" {
		r.Faltantes = append(r.Faltantes, "categoria")
	}
	if r.Fecha == "" {
		r.Faltantes = append(r.Faltantes, "fecha")
	}
	if !r.TieneValor {
		r.Faltantes = append(r.Faltantes, "valor")
	}
	return r
}

// Procesar corre la estructura completa sobre la bandeja.
func Procesar(docs []Documento, hoy time.Time) Resultado {
	res := Resultado{}
	porRef := map[string][]Registro{}
	totales := map[string]*TotalCategoria{}
	for _, doc := range docs {
		r := Extraer(doc)
		res.Registros = append(res.Registros, r)
		if r.Referencia != "" {
			porRef[r.Referencia] = append(porRef[r.Referencia], r)
		}
		if r.Categoria == "" {
			res.SinCategoria++
		} else if r.TieneValor {
			t, ok := totales[r.Categoria]
			if !ok {
				t = &TotalCategoria{Categoria: r.Categoria}
				totales[r.Categoria] = t
			}
			t.Total += r.Valor
			t.Documentos = append(t.Documentos, r.DocumentoID)
		}
		if v, ok := parseFecha(r.Vencimiento); ok {
			dias := int(v.Sub(hoy.Truncate(24*time.Hour)).Hours() / 24)
			if dias < 0 {
				res.Vencidos = append(res.Vencidos, r)
			} else if dias <= 30 {
				res.PorVencer = append(res.PorVencer, r)
			}
		}
	}
	refs := make([]string, 0, len(porRef))
	for ref := range porRef {
		refs = append(refs, ref)
	}
	sort.Strings(refs)
	for _, ref := range refs {
		grupo := porRef[ref]
		if len(grupo) < 2 {
			continue
		}
		ids := []string{}
		for _, r := range grupo {
			ids = append(ids, r.DocumentoID)
		}
		primero := grupo[0]
		identicos := true
		for _, r := range grupo[1:] {
			if r.Categoria != primero.Categoria || r.Fecha != primero.Fecha ||
				r.TieneValor != primero.TieneValor || (r.TieneValor && r.Valor != primero.Valor) {
				identicos = false
				res.Diferencias = append(res.Diferencias, Diferencia{
					Referencia: ref, Tipo: "no_cuadra", Documentos: ids,
					Detalle: fmt.Sprintf("%s dice categoría %q fecha %q valor %v; %s dice categoría %q fecha %q valor %v",
						primero.DocumentoID, primero.Categoria, primero.Fecha, primero.Valor,
						r.DocumentoID, r.Categoria, r.Fecha, r.Valor),
				})
			}
		}
		if identicos {
			res.Diferencias = append(res.Diferencias, Diferencia{
				Referencia: ref, Tipo: "duplicado", Documentos: ids,
				Detalle: "misma referencia y mismos datos en varios documentos; revisar si es copia",
			})
		}
	}
	for _, t := range totales {
		res.Totales = append(res.Totales, *t)
	}
	sort.Slice(res.Totales, func(i, j int) bool { return res.Totales[i].Categoria < res.Totales[j].Categoria })
	faltantes := 0
	for _, r := range res.Registros {
		faltantes += len(r.Faltantes)
	}
	if len(res.Diferencias) > 0 || faltantes > 0 || len(res.Vencidos) > 0 {
		res.Aprobacion = "pendiente_aprobacion_humana"
	} else {
		res.Aprobacion = "listo_para_revision_humana"
	}
	return res
}

// Explicar devuelve la explicación sencilla, con evidencia por cifra
// y la puerta de aprobación explícita.
func (res Resultado) Explicar() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Flujo de documentos con evidencia: procesé %d documento(s) en local, sin enviar nada a terceros.\n", len(res.Registros))
	if len(res.Totales) > 0 {
		b.WriteString("Totales por categoría (cada cifra con sus documentos):\n")
		for _, t := range res.Totales {
			fmt.Fprintf(&b, "- %s: %.2f, aportado por %s\n", t.Categoria, t.Total, strings.Join(t.Documentos, ", "))
		}
	}
	if len(res.Diferencias) > 0 {
		fmt.Fprintf(&b, "Diferencias que no cuadran (%d):\n", len(res.Diferencias))
		for _, d := range res.Diferencias {
			fmt.Fprintf(&b, "- Referencia %s (%s): %s\n", d.Referencia, d.Tipo, d.Detalle)
		}
	}
	faltantes := []string{}
	for _, r := range res.Registros {
		if len(r.Faltantes) > 0 {
			faltantes = append(faltantes, fmt.Sprintf("%s sin %s", r.DocumentoID, strings.Join(r.Faltantes, ", ")))
		}
	}
	if len(faltantes) > 0 {
		fmt.Fprintf(&b, "Documentos con datos faltantes (%d), sin inventar lo que no consta: %s\n", len(faltantes), strings.Join(faltantes, "; "))
	}
	if len(res.Vencidos) > 0 {
		ids := []string{}
		for _, r := range res.Vencidos {
			ids = append(ids, r.DocumentoID+" venció el "+r.Vencimiento)
		}
		fmt.Fprintf(&b, "Vencidos: %s\n", strings.Join(ids, "; "))
	}
	if len(res.PorVencer) > 0 {
		ids := []string{}
		for _, r := range res.PorVencer {
			ids = append(ids, r.DocumentoID+" vence el "+r.Vencimiento)
		}
		fmt.Fprintf(&b, "Por vencer en 30 días: %s\n", strings.Join(ids, "; "))
	}
	fmt.Fprintf(&b, "Estado: %s. Nada se envía, se paga, se firma ni se presenta sin aprobación humana expresa.\n", res.Aprobacion)
	return Redactar(b.String())
}

// SepararTexto parte texto pegado en documentos por la línea
// ---DOCUMENTO---.
func SepararTexto(texto string) []Documento {
	partes := strings.Split(texto, "---DOCUMENTO---")
	docs := []Documento{}
	for _, p := range partes {
		if strings.TrimSpace(p) == "" {
			continue
		}
		id := fmt.Sprintf("doc-%d", len(docs)+1)
		docs = append(docs, Documento{ID: id, Nombre: id, Texto: strings.TrimSpace(p)})
	}
	return docs
}

var extensionesBandeja = map[string]bool{".txt": true, ".md": true, ".csv": true, ".json": true, ".log": true}

// LeerCarpeta lee la bandeja local con límites duros y sin seguir
// enlaces simbólicos: privacidad local primero.
func LeerCarpeta(ruta string) ([]Documento, error) {
	info, err := os.Lstat(ruta)
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("no sigo enlaces simbólicos en la bandeja")
	}
	if !info.IsDir() {
		data, err := os.ReadFile(ruta)
		if err != nil {
			return nil, err
		}
		if len(data) > 1<<20 {
			return nil, fmt.Errorf("archivo demasiado grande para la bandeja")
		}
		return []Documento{{ID: filepath.Base(ruta), Nombre: filepath.Base(ruta), Texto: string(data)}}, nil
	}
	entradas, err := os.ReadDir(ruta)
	if err != nil {
		return nil, err
	}
	docs := []Documento{}
	for _, e := range entradas {
		if len(docs) >= 200 {
			break
		}
		if e.IsDir() || e.Type()&os.ModeSymlink != 0 {
			continue
		}
		if !extensionesBandeja[strings.ToLower(filepath.Ext(e.Name()))] {
			continue
		}
		fi, err := e.Info()
		if err != nil || fi.Size() > 256<<10 {
			continue
		}
		data, err := os.ReadFile(filepath.Join(ruta, e.Name()))
		if err != nil {
			continue
		}
		docs = append(docs, Documento{ID: e.Name(), Nombre: e.Name(), Texto: string(data)})
	}
	sort.Slice(docs, func(i, j int) bool { return docs[i].ID < docs[j].ID })
	if len(docs) == 0 {
		return nil, fmt.Errorf("bandeja sin documentos legibles (.txt, .md, .csv, .json, .log)")
	}
	return docs, nil
}
