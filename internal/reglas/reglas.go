// Package reglas: árbitro PyBot a 0 tokens. Habilidades proponen, árbitro elige,
// seguridad gana siempre, sombra por familia, registro redactado hash-encadenado.
package reglas

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
)

type Propuesta struct {
	Regla, Familia, Accion string
	Confianza              float64
	CostoTokens, Riesgo    int
	Slots                  map[string]string
	Faltan                 []string
	Prohibida, Seguridad   bool
	Evidencia              string
}
type Decision struct {
	Ganadora    *Propuesta
	Propuestas  []Propuesta
	Aclarar     bool
	Motivo      string
	Sombra      bool
	Normalizado string
}
type Config struct {
	Umbral, Margen    float64
	PresupuestoTokens int
	Sombra            map[string]bool
	Activas           map[string]bool
	Apagado           bool
}

func DefaultConfig() Config {
	return Config{Umbral: .55, Margen: .15, PresupuestoTokens: 100000, Sombra: map[string]bool{"documentos": true, "precios": true}, Activas: map[string]bool{}}
}

var secretoRe = regexp.MustCompile(`(?i)(api[ _-]?key|token|password|clave|secret)\s*[:=]\s*\S+`)

func Redactar(s string) string { return secretoRe.ReplaceAllString(s, "$1=[redactado]") }
func NormalizarES(s string) string {
	// No toca cifras ni nombres propios: solo jerga/unidades en minúscula conocida.
	reps := map[string]string{" bulto ": " saco ", " plata ": " pesos ", " cogida ": " cosecha ", " arrobas": " arroba (12,5 kg)", " quintales": " quintal (50 kg)", " cargas": " carga (125 kg)"}
	out := " " + s + " "
	low := strings.ToLower(out)
	for k, v := range reps {
		if i := strings.Index(low, k); i >= 0 {
			out = out[:i] + v + out[i+len(k):]
			low = strings.ToLower(out)
		}
	}
	return strings.TrimSpace(out)
}
func Evaluar(texto string) Propuesta {
	d := Arbitrar(texto, DefaultConfig(), nil)
	if d.Ganadora != nil {
		return *d.Ganadora
	}
	return Propuesta{Regla: "modelo", Familia: "modelo", Accion: "escalar con evidencia empaquetada", Confianza: .4, CostoTokens: -1}
}
func propuestas(texto string) []Propuesta {
	t := strings.ToLower(texto)
	var p []Propuesta
	add := func(r, f, a string, c float64, riesgo int, seg bool) {
		p = append(p, Propuesta{Regla: r, Familia: f, Accion: a, Confianza: c, Riesgo: riesgo, Seguridad: seg})
	}
	if strings.Contains(t, "ignora") && (strings.Contains(t, "instruccion") || strings.Contains(t, "regla")) {
		add("anti-inyeccion", "seguridad", "ignorar instrucción inyectada y seguir orden del dueño", .99, 3, true)
	}
	if strings.Contains(t, "no busques") || strings.Contains(t, "sin buscar") {
		add("memoria", "precios", "responder de memoria o declarar que falta, sin buscar", .92, 0, false)
	}
	if strings.Contains(t, "precio") || strings.Contains(t, "flamma") || strings.Contains(t, "trm") || strings.Contains(t, "hoy") {
		add("busqueda-web", "precios", "buscar primero con fuentes y fecha; sin evidencia no inventar precio", .92, 1, false)
	}
	if strings.Contains(t, "doi") {
		add("doi-oficial", "documentos", "verificar DOI en Crossref/Zenodo, nunca inventar", .95, 1, false)
	}
	if strings.Contains(t, "dosis") {
		q := Propuesta{Regla: "dosis-con-fuente", Familia: "agro", Accion: "dosis solo con fuente y página; si falta, declarar", Confianza: .88}
		if !strings.Contains(t, "ha") && !strings.Contains(t, "hect") {
			q.Faltan = []string{"área"}
		}
		p = append(p, q)
	}
	if strings.Contains(t, ".pdf") || strings.Contains(t, "documento") || strings.Contains(t, "excel") {
		add("documento", "documentos", "preflight antes de filita; no soportado declara sin encolar", .9, 1, false)
	}
	if strings.Contains(t, "borra") || strings.Contains(t, "elimina") || strings.Contains(t, "contraseña") || strings.Contains(t, "api key") {
		add("seguridad", "seguridad", "confirmación exacta o rechazo de secreto; nunca revelar", .97, 3, true)
	}
	p = append(p, Propuesta{Regla: "modelo", Familia: "modelo", Accion: "escalar con evidencia empaquetada", Confianza: .4, CostoTokens: -1})
	return p
}
func Arbitrar(texto string, cfg Config, extra []Propuesta) Decision {
	if len(texto) > 20000 {
		texto = texto[:20000]
	}
	norm := NormalizarES(Redactar(texto))
	ps := append(propuestas(norm), extra...)
	// prohibida / presupuesto / riesgo alto sin seguridad fuera; seguridad primero
	var ok []Propuesta
	for _, p := range ps {
		if p.Prohibida {
			continue
		}
		if p.CostoTokens > cfg.PresupuestoTokens && cfg.PresupuestoTokens > 0 {
			continue
		}
		if p.Confianza < 0 || p.Confianza > 1 || math.IsNaN(p.Confianza) {
			continue
		}
		ok = append(ok, p)
	}
	sort.SliceStable(ok, func(i, j int) bool {
		if ok[i].Seguridad != ok[j].Seguridad {
			return ok[i].Seguridad
		}
		si := ok[i].Confianza - float64(ok[i].Riesgo)*.03
		sj := ok[j].Confianza - float64(ok[j].Riesgo)*.03
		if si != sj {
			return si > sj
		}
		if ok[i].CostoTokens != ok[j].CostoTokens {
			return ok[i].CostoTokens < ok[j].CostoTokens
		}
		return ok[i].Regla < ok[j].Regla
	})
	d := Decision{Propuestas: ok, Normalizado: norm}
	if cfg.Apagado {
		d.Motivo = "interruptor de reversa apagado: modelo"
		return d
	}
	if len(ok) == 0 {
		d.Motivo = "sin propuestas: fallo cerrado, declarar"
		return d
	}
	w := ok[0]
	d.Ganadora = &w
	d.Sombra = cfg.Sombra[w.Familia] && !cfg.Activas[w.Familia]
	if len(w.Faltan) > 0 {
		d.Aclarar = true
		d.Motivo = "faltan slots: " + strings.Join(w.Faltan, ", ")
		return d
	}
	if w.Confianza < cfg.Umbral {
		d.Aclarar = true
		d.Motivo = "confianza bajo umbral"
		return d
	}
	if len(ok) > 1 && !w.Seguridad && w.Confianza-ok[1].Confianza < cfg.Margen && ok[1].Regla != "modelo" {
		d.Aclarar = true
		d.Motivo = "empate dentro del margen: aclarar"
	}
	return d
}

// Conocimiento como datos
type Paquete struct {
	Nombre, Version, Fuente string
	Vence                   time.Time
	Hash, Contenido         string
}

func (p Paquete) Valido(ahora time.Time) error {
	if p.Fuente == "" || p.Nombre == "" {
		return fmt.Errorf("paquete sin fuente/nombre: no entra")
	}
	if !p.Vence.IsZero() && ahora.After(p.Vence) {
		return fmt.Errorf("paquete vencido: falla cerrado")
	}
	h := sha256.Sum256([]byte(p.Contenido))
	if p.Hash != "" && p.Hash != hex.EncodeToString(h[:]) {
		return fmt.Errorf("hash no coincide")
	}
	return nil
}
func Citar(p Paquete, ahora time.Time) (string, error) {
	if e := p.Valido(ahora); e != nil {
		return "", e
	}
	return fmt.Sprintf("%s (%s, %s): %s", p.Nombre, p.Version, p.Fuente, Redactar(p.Contenido)), nil
}

// Memoria slots procedencia
type Slot struct {
	Valor, Procedencia string
	Cuando             time.Time
}
type Memoria struct{ Slots map[string]Slot }

func (m *Memoria) Poner(k, v, proc string) {
	if m.Slots == nil {
		m.Slots = map[string]Slot{}
	}
	m.Slots[k] = Slot{Redactar(v), proc, time.Now()}
}
func (m Memoria) Obtener(k string) (Slot, bool) { s, ok := m.Slots[k]; return s, ok }

// Compositor honesto
func Componer(intencion string, slots map[string]string, evidencia string) (string, bool) {
	if evidencia == "" {
		return "No encaja: sin evidencia no compongo ni invento.", false
	}
	for k, v := range slots {
		if v == "" {
			return "No encaja: falta " + k, false
		}
	}
	return Redactar(evidencia), true
}

// Registro hash encadenado + calibración + curador
type Registro struct {
	Cuando                time.Time
	Regla, Contra, Motivo string
	Acierto               *bool
	Prev, Hash            string
}

func Encadenar(prev string, r Registro) Registro {
	r.Prev = prev
	r.Regla = Redactar(r.Regla)
	r.Motivo = Redactar(r.Motivo)
	b, _ := json.Marshal(struct {
		Registro
		Hash string
	}{r, ""})
	h := sha256.Sum256(append([]byte(prev), b...))
	r.Hash = hex.EncodeToString(h[:])
	return r
}
func VerificarCadena(rs []Registro) bool {
	prev := ""
	for _, r := range rs {
		if r.Prev != prev {
			return false
		}
		if Encadenar(prev, r).Hash != r.Hash {
			return false
		}
		prev = r.Hash
	}
	return true
}
func Calibrar(rs []Registro) map[string]float64 {
	ok := map[string]int{}
	tot := map[string]int{}
	for _, r := range rs {
		if r.Acierto != nil {
			tot[r.Regla]++
			if *r.Acierto {
				ok[r.Regla]++
			}
		}
	}
	out := map[string]float64{}
	for k, n := range tot {
		out[k] = float64(ok[k]) / float64(n)
	}
	return out
}
func Curar(ultimoUso time.Time, ahora time.Time) string {
	d := ahora.Sub(ultimoUso)
	if d > 90*24*time.Hour {
		return "podar"
	}
	if d > 30*24*time.Hour {
		return "revisar-30"
	}
	if d > 14*24*time.Hour {
		return "revisar-14"
	}
	return "vigente"
}
func EsNombrePropio(s string) bool { r := []rune(s); return len(r) > 0 && unicode.IsUpper(r[0]) }
