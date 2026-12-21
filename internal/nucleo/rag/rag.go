// Package rag: RAG general para cualquier usuario (Chase es para el
// planeta, no solo para Lucas). Cada usuario construye su propio índice
// desde sus documentos, carpetas, web y notas, en colecciones aisladas con
// permisos por colección; los libros de Lucas son solo una colección más.
// Toda respuesta cita fuente/página/fragmento (y DOI si existe) y el
// sistema se abstiene sin evidencia suficiente: nunca inventa.
package rag

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/iglm/chase/internal/nucleo/almacen"
	"github.com/iglm/chase/internal/nucleo/vectores"
)

// Rol dentro de una colección.
type Rol string

const (
	RolDueno  Rol = "dueno"
	RolEditor Rol = "editor"
	RolLector Rol = "lector"
)

// Coleccion aislada por usuario con permisos propios.
type Coleccion struct {
	ID       string
	Dueno    string
	Nombre   string
	Permisos map[string]Rol // usuario -> rol (el dueño siempre puede)
}

func (c Coleccion) puede(usuario string, escribir bool) bool {
	if usuario == c.Dueno {
		return true
	}
	r, ok := c.Permisos[usuario]
	if !ok {
		return false
	}
	if escribir {
		return r == RolEditor || r == RolDueno
	}
	return true
}

// Gestor multiusuario: colecciones + almacén compartido (inmutable) con
// aislamiento por filtro de colección en cada consulta e ingesta.
type Gestor struct {
	almacen     *almacen.Almacen
	colecciones map[string]Coleccion
	// Embedder opcional inyectado por el integrador (modelo local/API);
	// nil = solo BM25 léxico explicable.
	Embedder func(texto string) ([]float32, error)
	// Fetcher web inyectado (el núcleo no hace red por su cuenta);
	// devuelve título y texto plano de una URL autorizada por el usuario.
	Fetcher func(url string) (titulo, texto string, err error)
	// UmbralMinimo de puntaje BM25 para no abstenerse.
	UmbralMinimo float64
}

func NuevoGestor(a *almacen.Almacen) *Gestor {
	return &Gestor{almacen: a, colecciones: map[string]Coleccion{}, UmbralMinimo: 0.5}
}

func (g *Gestor) CrearColeccion(c Coleccion) error {
	if c.ID == "" || c.Dueno == "" {
		return errors.New("rag: colección sin id/dueño")
	}
	if _, existe := g.colecciones[c.ID]; existe {
		return errors.New("rag: colección ya existe")
	}
	if c.Permisos == nil {
		c.Permisos = map[string]Rol{}
	}
	g.colecciones[c.ID] = c
	return nil
}

// Compartir concede un rol (solo el dueño).
func (g *Gestor) Compartir(coleccion, dueno, usuario string, rol Rol) error {
	c, ok := g.colecciones[coleccion]
	if !ok || c.Dueno != dueno {
		return errors.New("rag: solo el dueño comparte")
	}
	c.Permisos[usuario] = rol
	g.colecciones[coleccion] = c
	return nil
}

func (g *Gestor) autorizar(coleccion, usuario string, escribir bool) (Coleccion, error) {
	c, ok := g.colecciones[coleccion]
	if !ok {
		return c, errors.New("rag: colección inexistente")
	}
	if !c.puede(usuario, escribir) {
		return c, fmt.Errorf("rag: %s sin permiso en colección %s", usuario, coleccion)
	}
	return c, nil
}

// Trocear parte texto en fragmentos de ~maxRunas con solape, respetando
// saltos de párrafo cuando puede. Devuelve (inicio en runas, texto).
func Trocear(texto string, maxRunas, solape int) [][2]any {
	if maxRunas <= 0 {
		maxRunas = 1200
	}
	if solape < 0 || solape >= maxRunas {
		solape = maxRunas / 6
	}
	runas := []rune(texto)
	var out [][2]any
	for inicio := 0; inicio < len(runas); {
		fin := inicio + maxRunas
		if fin >= len(runas) {
			fin = len(runas)
		} else {
			// retroceder al último salto de párrafo/frase razonable
			for i := fin; i > inicio+maxRunas/2; i-- {
				if runas[i-1] == '\n' || runas[i-1] == '.' {
					fin = i
					break
				}
			}
		}
		trozo := strings.TrimSpace(string(runas[inicio:fin]))
		if trozo != "" {
			out = append(out, [2]any{inicio, trozo})
		}
		if fin >= len(runas) {
			break
		}
		inicio = fin - solape
	}
	return out
}

func idDoc(coleccion, fuente string, fragmento int) string {
	h := sha256.Sum256([]byte(coleccion + "\x00" + fuente + "\x00" + fmt.Sprint(fragmento)))
	return hex.EncodeToString(h[:12])
}

// IngerirTexto ingiere un documento/nota con procedencia. Las páginas se
// detectan por saltos de página (\f) si el extractor los dejó.
func (g *Gestor) IngerirTexto(coleccion, usuario, fuente, doi, titulo, texto string) (int, error) {
	c, err := g.autorizar(coleccion, usuario, true)
	if err != nil {
		return 0, err
	}
	_ = c
	paginas := strings.Split(texto, "\f")
	n := 0
	frag := 0
	for pi, pagina := range paginas {
		for _, t := range Trocear(pagina, 1200, 200) {
			d := almacen.Doc{ID: idDoc(coleccion, fuente, frag), Coleccion: coleccion,
				Usuario: usuario, Fuente: fuente, DOI: doi, Titulo: titulo,
				Pagina: pi + 1, Fragmento: frag, Inicio: t[0].(int),
				Texto: t[1].(string), IngeridoEn: time.Now()}
			if g.Embedder != nil {
				if v, err := g.Embedder(d.Texto); err == nil {
					d.Vector = v
				}
			}
			if err := g.almacen.Agregar(d); err != nil {
				return n, err
			}
			n++
			frag++
		}
	}
	return n, nil
}

// IngerirCarpeta ingiere .txt/.md de una carpeta (recursivo, acotado).
func (g *Gestor) IngerirCarpeta(coleccion, usuario, carpeta string, maxArchivos int) (archivos, fragmentos int, err error) {
	if _, err := g.autorizar(coleccion, usuario, true); err != nil {
		return 0, 0, err
	}
	if maxArchivos <= 0 {
		maxArchivos = 1000
	}
	err = filepath.WalkDir(carpeta, func(ruta string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		ext := strings.ToLower(filepath.Ext(ruta))
		if ext != ".txt" && ext != ".md" {
			return nil
		}
		if archivos >= maxArchivos {
			return filepath.SkipAll
		}
		raw, err := os.ReadFile(ruta)
		if err != nil || !utf8.Valid(raw) {
			return nil
		}
		n, err := g.IngerirTexto(coleccion, usuario, ruta, "", filepath.Base(ruta), string(raw))
		if err != nil {
			return err
		}
		archivos++
		fragmentos += n
		return nil
	})
	return archivos, fragmentos, err
}

// IngerirWeb ingiere una URL vía el Fetcher inyectado (con procedencia URL).
func (g *Gestor) IngerirWeb(coleccion, usuario, url string) (int, error) {
	if g.Fetcher == nil {
		return 0, errors.New("rag: sin Fetcher web inyectado")
	}
	if _, err := g.autorizar(coleccion, usuario, true); err != nil {
		return 0, err
	}
	titulo, texto, err := g.Fetcher(url)
	if err != nil {
		return 0, err
	}
	return g.IngerirTexto(coleccion, usuario, url, "", titulo, texto)
}

// Reconstruir regenera el índice en disco tras ingerir.
func (g *Gestor) Reconstruir() error { return g.almacen.ReconstruirIndice() }

// Cita es la procedencia verificable de un fragmento usado.
type Cita struct {
	Fuente    string
	DOI       string
	Pagina    int
	Fragmento int
	Titulo    string
	Extracto  string
	Puntaje   float64
}

// String formatea la cita para humanos: fuente, DOI, página, fragmento.
func (c Cita) String() string {
	partes := []string{c.Fuente}
	if c.DOI != "" {
		partes = append(partes, "DOI "+c.DOI)
	}
	if c.Pagina > 0 {
		partes = append(partes, fmt.Sprintf("p. %d", c.Pagina))
	}
	partes = append(partes, fmt.Sprintf("fragmento %d", c.Fragmento))
	return "[" + strings.Join(partes, ", ") + "]"
}

// Respuesta: evidencia citada o abstención explícita.
type Respuesta struct {
	Abstenida bool
	Motivo    string
	Citas     []Cita
}

// Consultar busca SOLO en la colección autorizada (híbrido si hay
// Embedder) y se abstiene si la mejor evidencia no supera el umbral.
func (g *Gestor) Consultar(coleccion, usuario, pregunta string, topK int) (Respuesta, error) {
	if _, err := g.autorizar(coleccion, usuario, false); err != nil {
		return Respuesta{}, err
	}
	if topK <= 0 {
		topK = 5
	}
	filtro := almacen.Filtro{Coleccion: coleccion}
	lexico, err := g.almacen.BuscarBM25(pregunta, filtro, topK*2)
	if err != nil {
		return Respuesta{}, err
	}
	resultados := lexico
	if g.Embedder != nil {
		if v, err := g.Embedder(pregunta); err == nil {
			if vec, err := g.almacen.BuscarVector(v, filtro, topK*2); err == nil && len(vec) > 0 {
				resultados = vectores.Hibrido(lexico, vec, topK)
			}
		}
	}
	if len(resultados) > topK {
		resultados = resultados[:topK]
	}
	// Abstención: sin aciertos o mejor BM25 bajo el umbral (en híbrido se
	// exige además acierto léxico, para no responder solo por parecido).
	if len(lexico) == 0 || lexico[0].Puntaje < g.UmbralMinimo || !terminoSustantivoEn(pregunta, lexico[0].Doc.Texto) {
		return Respuesta{Abstenida: true,
			Motivo: "sin evidencia suficiente en esta colección; no invento"}, nil
	}
	resp := Respuesta{}
	for _, r := range resultados {
		extracto := r.Doc.Texto
		if rs := []rune(extracto); len(rs) > 400 {
			extracto = string(rs[:400]) + "…"
		}
		resp.Citas = append(resp.Citas, Cita{Fuente: r.Doc.Fuente, DOI: r.Doc.DOI,
			Pagina: r.Doc.Pagina, Fragmento: r.Doc.Fragmento, Titulo: r.Doc.Titulo,
			Extracto: extracto, Puntaje: r.Puntaje})
	}
	sort.Slice(resp.Citas, func(i, j int) bool { return resp.Citas[i].Puntaje > resp.Citas[j].Puntaje })
	return resp, nil
}

// terminoSustantivoEn exige que al menos un término con contenido de
// la pregunta (no artículo/preposición) aparezca en la mejor
// evidencia: coincidir solo en «la/de/el» no es evidencia.
func terminoSustantivoEn(pregunta, texto string) bool {
	vacias := map[string]bool{"el": true, "la": true, "los": true, "las": true, "un": true, "una": true, "de": true, "del": true, "en": true, "a": true, "y": true, "o": true, "que": true, "es": true, "se": true, "cual": true, "donde": true, "como": true, "cuando": true, "por": true, "para": true, "con": true, "the": true, "of": true, "is": true, "what": true, "where": true}
	enTexto := map[string]bool{}
	for _, t := range almacen.Tokenizar(texto) {
		enTexto[t] = true
	}
	for _, t := range almacen.Tokenizar(pregunta) {
		if !vacias[t] && enTexto[t] {
			return true
		}
	}
	return false
}
