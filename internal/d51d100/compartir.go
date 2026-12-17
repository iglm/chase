package d51d100

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"html"
	"regexp"
	"sort"
	"strings"
	"time"
)

// ---------- D71 + D77: compartir con alcance, caducidad y revocación ----------

// Compartido es un otorgamiento de lectura con alcance elegido.
// El token viaja al destinatario; aquí solo vive su huella.
type Compartido struct {
	ID          string    `json:"id"`
	Recurso     string    `json:"recurso"`
	ConAdjuntos bool      `json:"con_adjuntos"`
	ConMemoria  bool      `json:"con_memoria"` // defecto false: la memoria privada no se expone
	Caduca      time.Time `json:"caduca"`
	Creado      time.Time `json:"creado"`
	Revocado    bool      `json:"revocado"`
	huellaToken string
}

// RegistroCompartidos es el historial D77: qué, cuándo, y revocación
// en un clic con efecto inmediato.
type RegistroCompartidos struct {
	items map[string]*Compartido
}

func NuevoRegistroCompartidos() *RegistroCompartidos {
	return &RegistroCompartidos{items: map[string]*Compartido{}}
}

// Crear otorga acceso y devuelve el token en claro una sola vez.
func (r *RegistroCompartidos) Crear(recurso string, conAdjuntos, conMemoria bool, caduca, ahora time.Time) (*Compartido, string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return nil, "", err
	}
	token := hex.EncodeToString(b)
	c := &Compartido{ID: token[:8], Recurso: recurso, ConAdjuntos: conAdjuntos,
		ConMemoria: conMemoria, Caduca: caduca, Creado: ahora, huellaToken: HuellaFuente(token)}
	r.items[c.ID] = c
	return c, token, nil
}

// AccesoPermitido: caducado o revocado = denegado, sin excepciones.
func (r *RegistroCompartidos) AccesoPermitido(id, token string, ahora time.Time) bool {
	c, ok := r.items[id]
	if !ok || c.Revocado || !ahora.Before(c.Caduca) {
		return false
	}
	return HuellaFuente(token) == c.huellaToken
}

func (r *RegistroCompartidos) Revocar(id string) bool {
	c, ok := r.items[id]
	if !ok {
		return false
	}
	c.Revocado = true
	return true
}

func (r *RegistroCompartidos) Historial() []Compartido {
	out := make([]Compartido, 0, len(r.items))
	for _, c := range r.items {
		out = append(out, *c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Creado.Before(out[j].Creado) })
	return out
}

// ---------- D72: artefactos comentables ----------

// Comentario sobre un artefacto; Chase aplica solo lo aceptado.
type Comentario struct {
	Autor      string
	Texto      string
	Sugerencia string // reemplazo propuesto, si hay
	Aceptado   bool
	Resuelto   bool
}

// AplicarAceptadas aplica al documento solo sugerencias aceptadas y
// no resueltas, en orden, declarando cuáles entraron.
func AplicarAceptadas(doc string, cs []Comentario) (string, []string) {
	var aplicadas []string
	for _, c := range cs {
		if c.Aceptado && !c.Resuelto && c.Sugerencia != "" {
			doc = doc + "\n" + c.Sugerencia
			aplicadas = append(aplicadas, c.Autor+": "+c.Texto)
		}
	}
	return doc, aplicadas
}

// ---------- D73: roles de proyecto compartido ----------

// Rol: dueño > editor > lector. El lector no edita ni gasta; el
// editor no cambia permisos.
type Rol string

const (
	RolDueno  Rol = "dueño"
	RolEditor Rol = "editor"
	RolLector Rol = "lector"
)

func (r Rol) Puede(accion string) bool {
	switch accion {
	case "leer":
		return r == RolDueno || r == RolEditor || r == RolLector
	case "editar", "gastar":
		return r == RolDueno || r == RolEditor
	case "permisos", "borrar", "compartir":
		return r == RolDueno
	}
	return false
}

// ---------- D74 + D79: publicar/presentar sin exponer el chat ----------

// ArtefactoHTML publica un informe como página autónoma: contenido
// escapado, fuentes citadas, cero memoria ni chat. Publicar fuera
// del equipo sigue siendo palabra del dueño; esto genera el archivo.
func ArtefactoHTML(titulo, cuerpoMD string, fuentes []string) string {
	var b strings.Builder
	b.WriteString("<!DOCTYPE html><html lang=\"es\"><head><meta charset=\"utf-8\"><title>")
	b.WriteString(html.EscapeString(titulo))
	b.WriteString("</title></head><body><h1>" + html.EscapeString(titulo) + "</h1>\n")
	for _, ln := range strings.Split(cuerpoMD, "\n") {
		t := strings.TrimSpace(ln)
		switch {
		case t == "":
		case strings.HasPrefix(t, "## "):
			b.WriteString("<h2>" + html.EscapeString(t[3:]) + "</h2>\n")
		case strings.HasPrefix(t, "# "):
			b.WriteString("<h2>" + html.EscapeString(t[2:]) + "</h2>\n")
		default:
			b.WriteString("<p>" + html.EscapeString(t) + "</p>\n")
		}
	}
	if len(fuentes) > 0 {
		b.WriteString("<footer><h2>Fuentes</h2><ul>\n")
		for _, f := range fuentes {
			b.WriteString("<li>" + html.EscapeString(f) + "</li>\n")
		}
		b.WriteString("</ul></footer>")
	}
	b.WriteString("</body></html>")
	return b.String()
}

// Diapositiva de presentación desde el artefacto (D79). Las
// secciones marcadas [privado] nunca entran a la presentación.
type Diapositiva struct {
	Titulo string
	Puntos []string
	Notas  string
}

func Presentar(docMD string) []Diapositiva {
	var out []Diapositiva
	var actual *Diapositiva
	privado := false
	for _, ln := range strings.Split(docMD, "\n") {
		t := strings.TrimSpace(ln)
		if strings.HasPrefix(t, "#") {
			titulo := strings.TrimSpace(strings.TrimLeft(t, "#"))
			privado = strings.Contains(strings.ToLower(titulo), "[privado]")
			if privado {
				actual = nil
				continue
			}
			out = append(out, Diapositiva{Titulo: titulo})
			actual = &out[len(out)-1]
			continue
		}
		if actual == nil || privado || t == "" {
			continue
		}
		if strings.HasPrefix(t, "nota:") {
			actual.Notas = strings.TrimSpace(t[5:])
		} else {
			actual.Puntos = append(actual.Puntos, strings.TrimPrefix(t, "- "))
		}
	}
	return out
}

// ---------- D76: revisión humana antes de compartir fuera ----------

var (
	secretoRe = regexp.MustCompile(`(?i)\b(sk-[A-Za-z0-9_-]{8,}|ghp_[A-Za-z0-9]{20,}|api[_-]?key\s*[:=]\s*\S+|password\s*[:=]\s*\S+|clave\s*[:=]\s*\S+)`)
	correoRe  = regexp.MustCompile(`\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}\b`)
)

// RevisionCompartir es el auditor frío local: detecta secretos,
// correos ajenos y única copia antes de enviar/publicar.
type RevisionCompartir struct {
	Seguro    bool
	Hallazgos []string
}

func RevisarAntesDeCompartir(contenido string, destinatarios []string, esUnicaCopia bool) RevisionCompartir {
	r := RevisionCompartir{Seguro: true}
	if secretoRe.MatchString(contenido) {
		r.Seguro = false
		r.Hallazgos = append(r.Hallazgos, "hay un secreto con forma de clave: no compartir hasta retirarlo")
	}
	for _, c := range correoRe.FindAllString(contenido, -1) {
		dentro := false
		for _, d := range destinatarios {
			if strings.EqualFold(c, d) {
				dentro = true
			}
		}
		if !dentro {
			r.Hallazgos = append(r.Hallazgos, "correo de un tercero en el contenido: "+c)
		}
	}
	if esUnicaCopia {
		r.Seguro = false
		r.Hallazgos = append(r.Hallazgos, "es la única copia: respalda antes de compartir")
	}
	if len(destinatarios) == 0 {
		r.Seguro = false
		r.Hallazgos = append(r.Hallazgos, "sin destinatario declarado")
	}
	return r
}

// ---------- D78: colaboración asíncrona por paquetes ----------

// PaqueteProyecto es el manifiesto firmado-por-huella de un paquete
// USB/correo: archivo -> huella. Sin servidor.
type PaqueteProyecto struct {
	Autor    string            `json:"autor"`
	Version  int               `json:"version"`
	Archivos map[string]string `json:"archivos"` // ruta -> sha256
}

func NuevoPaquete(autor string, version int, contenidos map[string]string) PaqueteProyecto {
	p := PaqueteProyecto{Autor: autor, Version: version, Archivos: map[string]string{}}
	for ruta, c := range contenidos {
		p.Archivos[ruta] = HuellaFuente(c)
	}
	return p
}

// ConflictosPaquete compara base, mío y suyo: conflicto solo si
// ambos cambiaron el mismo archivo a cosas distintas. Nada se
// sobrescribe en silencio.
func ConflictosPaquete(base, mio, suyo PaqueteProyecto) (conflictos, fusionables []string) {
	rutas := map[string]bool{}
	for r := range mio.Archivos {
		rutas[r] = true
	}
	for r := range suyo.Archivos {
		rutas[r] = true
	}
	for r := range rutas {
		b, m, s := base.Archivos[r], mio.Archivos[r], suyo.Archivos[r]
		switch {
		case m == s:
		case m == b || s == b:
			fusionables = append(fusionables, r)
		default:
			conflictos = append(conflictos, fmt.Sprintf("%s (ambos lo cambiaron)", r))
		}
	}
	sort.Strings(conflictos)
	sort.Strings(fusionables)
	return
}

// ---------- D80: plantillas de equipo versionadas ----------

// PlantillaEquipo reutilizable con versión y autor; cada uso se
// registra con la versión usada.
type PlantillaEquipo struct {
	Nombre  string
	Version int
	Autor   string
	Cuerpo  string
	Usos    []string
}

func (p *PlantillaEquipo) Usar(quien string, ahora time.Time) string {
	p.Usos = append(p.Usos, fmt.Sprintf("%s usó v%d el %s", quien, p.Version, ahora.Format("2006-01-02")))
	return p.Cuerpo
}
