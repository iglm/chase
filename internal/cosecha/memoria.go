// Memoria local de Chase (chunk cosecha): relevo, correcciones, cerebro de
// proyecto, hechos editables, perfiles, checkpoints e indice de habilidades.
// Todo es local y determinista: buscar en los indices cuesta 0 tokens porque
// no interviene ningun modelo, solo conteo de terminos sobre archivos texto.
//
// Todos los identificadores exportados llevan prefijo de su area
// (Relevo/Correccion/Proyecto/Hecho/Perfil/Mision) para no chocar con los
// demas chunks del paquete cosecha.
package cosecha

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"
)

// ---------------------------------------------------------------------------
// Utilidades internas (prefijo memoria para no chocar con otros chunks)
// ---------------------------------------------------------------------------

// memoriaNormalizar pasa a minusculas y quita acentos para comparar/buscar.
func memoriaNormalizar(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		switch r {
		case 'á', 'à', 'ä', 'â':
			r = 'a'
		case 'é', 'è', 'ë', 'ê':
			r = 'e'
		case 'í', 'ì', 'ï', 'î':
			r = 'i'
		case 'ó', 'ò', 'ö', 'ô':
			r = 'o'
		case 'ú', 'ù', 'ü', 'û':
			r = 'u'
		case 'ñ':
			r = 'n'
		}
		b.WriteRune(r)
	}
	return b.String()
}

// memoriaTokenizar parte el texto en terminos normalizados de 2+ letras/digitos.
func memoriaTokenizar(s string) []string {
	campos := strings.FieldsFunc(memoriaNormalizar(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	out := campos[:0]
	for _, c := range campos {
		if len(c) >= 2 {
			out = append(out, c)
		}
	}
	return out
}

func memoriaSlug(s string) string {
	partes := memoriaTokenizar(s)
	if len(partes) == 0 {
		return "sin-nombre"
	}
	slug := strings.Join(partes, "-")
	if len(slug) > 60 {
		slug = strings.TrimRight(slug[:60], "-")
	}
	return slug
}

// memoriaEscribirAtomico escribe via temporal + rename: un corte a mitad de
// escritura nunca deja el archivo destino corrupto.
func memoriaEscribirAtomico(ruta string, datos []byte) error {
	dir := filepath.Dir(ruta)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".memoria-*.tmp")
	if err != nil {
		return err
	}
	nombreTmp := tmp.Name()
	defer os.Remove(nombreTmp) // no-op si el rename ya ocurrio
	if _, err := tmp.Write(datos); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(nombreTmp, ruta)
}

func memoriaGuardarJSON(ruta string, v any) error {
	datos, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return memoriaEscribirAtomico(ruta, append(datos, '\n'))
}

// ---------------------------------------------------------------------------
// Relevo deja-vu: markdown con objetivo/decisiones/archivos/pruebas/abierto
// ---------------------------------------------------------------------------

// Relevo es el traspaso entre sesiones: quien retoma lee esto y sabe donde
// iba el trabajo sin re-descubrirlo (deja-vu operativo).
type Relevo struct {
	Objetivo   string    `json:"objetivo"`
	Decisiones []string  `json:"decisiones,omitempty"`
	Archivos   []string  `json:"archivos,omitempty"`
	Pruebas    []string  `json:"pruebas,omitempty"`
	Abierto    []string  `json:"abierto,omitempty"`
	Fecha      time.Time `json:"fecha,omitempty"`
}

// RelevoValidar exige al menos el objetivo: un relevo sin objetivo no releva.
func RelevoValidar(r Relevo) error {
	if strings.TrimSpace(r.Objetivo) == "" {
		return errors.New("relevo: objetivo vacio")
	}
	return nil
}

func relevoSeccion(b *strings.Builder, titulo string, items []string) {
	fmt.Fprintf(b, "\n## %s\n\n", titulo)
	if len(items) == 0 {
		b.WriteString("- (ninguno)\n")
		return
	}
	for _, it := range items {
		fmt.Fprintf(b, "- %s\n", strings.TrimSpace(it))
	}
}

// RelevoRenderMarkdown produce el markdown canonico del relevo.
func RelevoRenderMarkdown(r Relevo) string {
	var b strings.Builder
	b.WriteString("# Relevo\n")
	if !r.Fecha.IsZero() {
		fmt.Fprintf(&b, "\nFecha: %s\n", r.Fecha.Format("2006-01-02 15:04"))
	}
	fmt.Fprintf(&b, "\n## Objetivo\n\n%s\n", strings.TrimSpace(r.Objetivo))
	relevoSeccion(&b, "Decisiones", r.Decisiones)
	relevoSeccion(&b, "Archivos", r.Archivos)
	relevoSeccion(&b, "Pruebas", r.Pruebas)
	relevoSeccion(&b, "Abierto", r.Abierto)
	return b.String()
}

// RelevoParseMarkdown es el parseo basico e inverso de RelevoRenderMarkdown:
// reconoce encabezados ## Objetivo/Decisiones/Archivos/Pruebas/Abierto y
// vinetas "- ", "* " o "- [ ] ". Tolera acentos y mayusculas en titulos.
func RelevoParseMarkdown(texto string) (Relevo, error) {
	var r Relevo
	seccion := ""
	var objetivo []string
	for _, linea := range strings.Split(texto, "\n") {
		recortada := strings.TrimSpace(linea)
		if strings.HasPrefix(recortada, "## ") {
			switch memoriaNormalizar(strings.TrimPrefix(recortada, "## ")) {
			case "objetivo":
				seccion = "objetivo"
			case "decisiones":
				seccion = "decisiones"
			case "archivos":
				seccion = "archivos"
			case "pruebas":
				seccion = "pruebas"
			case "abierto", "pendiente", "pendientes":
				seccion = "abierto"
			default:
				seccion = ""
			}
			continue
		}
		if strings.HasPrefix(recortada, "# ") || recortada == "" {
			continue
		}
		if seccion == "" && strings.HasPrefix(memoriaNormalizar(recortada), "fecha:") {
			valor := strings.TrimSpace(recortada[len("Fecha:"):])
			if f, err := time.Parse("2006-01-02 15:04", valor); err == nil {
				r.Fecha = f
			}
			continue
		}
		item := recortada
		for _, prefijo := range []string{"- [ ] ", "- [x] ", "- [X] ", "- ", "* "} {
			if strings.HasPrefix(item, prefijo) {
				item = strings.TrimSpace(strings.TrimPrefix(item, prefijo))
				break
			}
		}
		if item == "" || item == "(ninguno)" || item == "(ninguna)" {
			continue
		}
		switch seccion {
		case "objetivo":
			objetivo = append(objetivo, item)
		case "decisiones":
			r.Decisiones = append(r.Decisiones, item)
		case "archivos":
			r.Archivos = append(r.Archivos, item)
		case "pruebas":
			r.Pruebas = append(r.Pruebas, item)
		case "abierto":
			r.Abierto = append(r.Abierto, item)
		}
	}
	r.Objetivo = strings.Join(objetivo, " ")
	if err := RelevoValidar(r); err != nil {
		return Relevo{}, err
	}
	return r, nil
}

// RelevoGuardarArchivo escribe el relevo en markdown de forma atomica.
func RelevoGuardarArchivo(ruta string, r Relevo) error {
	if err := RelevoValidar(r); err != nil {
		return err
	}
	return memoriaEscribirAtomico(ruta, []byte(RelevoRenderMarkdown(r)))
}

// RelevoCargarArchivo lee y parsea un relevo markdown.
func RelevoCargarArchivo(ruta string) (Relevo, error) {
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return Relevo{}, err
	}
	return RelevoParseMarkdown(string(datos))
}

// ---------------------------------------------------------------------------
// Correccion -> regla propuesta (MEIS): nunca activa sin aprobacion humana
// ---------------------------------------------------------------------------

const (
	CorreccionEstadoPropuesta = "propuesta"
	CorreccionEstadoActiva    = "activa"
	CorreccionEstadoRechazada = "rechazada"
	CorreccionEstadoVencida   = "vencida"
)

// CorreccionVigenciaDefecto es la caducidad si no se pide otra: 90 dias.
const CorreccionVigenciaDefecto = 90 * 24 * time.Hour

var CorreccionErrorSinAprobacion = errors.New("correccion: la regla necesita aprobacion de una persona antes de activarse")

// Correccion es una correccion recibida de la persona.
type Correccion struct {
	ID        string    `json:"id,omitempty"`
	Original  string    `json:"original,omitempty"`
	Corregido string    `json:"corregido"`
	Contexto  string    `json:"contexto,omitempty"`
	Fecha     time.Time `json:"fecha,omitempty"`
	Confianza float64   `json:"confianza"` // 0..1; 0 = sin declarar (se asume 0.5 al proponer)
}

// CorreccionRegla es la regla derivada de una correccion. Nace SIEMPRE en
// estado propuesta; solo CorreccionAprobarRegla con una persona la activa.
type CorreccionRegla struct {
	ID              string    `json:"id"`
	Regla           string    `json:"regla"`
	OrigenID        string    `json:"origen_id,omitempty"`
	Fecha           time.Time `json:"fecha"`
	Confianza       float64   `json:"confianza"`
	Caducidad       time.Time `json:"caducidad"`
	Estado          string    `json:"estado"`
	AprobadaPor     string    `json:"aprobada_por,omitempty"`
	FechaAprobacion time.Time `json:"fecha_aprobacion,omitempty"`
}

// CorreccionProponerRegla convierte una correccion en regla PROPUESTA (no
// activa), con fecha, confianza y caducidad. vigencia <= 0 usa el defecto.
func CorreccionProponerRegla(c Correccion, ahora time.Time, vigencia time.Duration) (CorreccionRegla, error) {
	corregido := strings.TrimSpace(c.Corregido)
	if corregido == "" {
		return CorreccionRegla{}, errors.New("correccion: texto corregido vacio")
	}
	if c.Confianza < 0 || c.Confianza > 1 {
		return CorreccionRegla{}, fmt.Errorf("correccion: confianza %v fuera de 0..1", c.Confianza)
	}
	confianza := c.Confianza
	if confianza == 0 {
		confianza = 0.5
	}
	if vigencia <= 0 {
		vigencia = CorreccionVigenciaDefecto
	}
	fecha := c.Fecha
	if fecha.IsZero() {
		fecha = ahora
	}
	regla := corregido
	if ctx := strings.TrimSpace(c.Contexto); ctx != "" {
		regla = fmt.Sprintf("En %s: %s", ctx, corregido)
	}
	if orig := strings.TrimSpace(c.Original); orig != "" {
		regla = fmt.Sprintf("%s (no: %s)", regla, orig)
	}
	base := c.ID
	if base == "" {
		base = corregido
	}
	return CorreccionRegla{
		ID:        "regla-" + memoriaSlug(base),
		Regla:     regla,
		OrigenID:  c.ID,
		Fecha:     fecha,
		Confianza: confianza,
		Caducidad: ahora.Add(vigencia),
		Estado:    CorreccionEstadoPropuesta,
	}, nil
}

// CorreccionReglaVencida dice si la regla ya paso su caducidad.
func CorreccionReglaVencida(r CorreccionRegla, ahora time.Time) bool {
	return !r.Caducidad.IsZero() && ahora.After(r.Caducidad)
}

// CorreccionAprobarRegla activa la regla solo con aprobacion de una persona
// identificada y antes de su caducidad.
func CorreccionAprobarRegla(r *CorreccionRegla, persona string, ahora time.Time) error {
	if strings.TrimSpace(persona) == "" {
		return CorreccionErrorSinAprobacion
	}
	if r.Estado != CorreccionEstadoPropuesta {
		return fmt.Errorf("correccion: regla %s en estado %q, no propuesta", r.ID, r.Estado)
	}
	if CorreccionReglaVencida(*r, ahora) {
		r.Estado = CorreccionEstadoVencida
		return fmt.Errorf("correccion: regla %s vencida el %s", r.ID, r.Caducidad.Format("2006-01-02"))
	}
	r.Estado = CorreccionEstadoActiva
	r.AprobadaPor = strings.TrimSpace(persona)
	r.FechaAprobacion = ahora
	return nil
}

// CorreccionRechazarRegla descarta una propuesta (o desactiva una activa).
func CorreccionRechazarRegla(r *CorreccionRegla, persona string) error {
	if strings.TrimSpace(persona) == "" {
		return CorreccionErrorSinAprobacion
	}
	if r.Estado == CorreccionEstadoRechazada {
		return nil
	}
	r.Estado = CorreccionEstadoRechazada
	r.AprobadaPor = ""
	r.FechaAprobacion = time.Time{}
	return nil
}

// CorreccionReglaActiva es la unica puerta de uso: activa, aprobada por una
// persona y no vencida. Una propuesta jamas cuenta como activa.
func CorreccionReglaActiva(r CorreccionRegla, ahora time.Time) bool {
	return r.Estado == CorreccionEstadoActiva &&
		strings.TrimSpace(r.AprobadaPor) != "" &&
		!CorreccionReglaVencida(r, ahora)
}

// CorreccionReglasActivas filtra las reglas utilizables ahora.
func CorreccionReglasActivas(reglas []CorreccionRegla, ahora time.Time) []CorreccionRegla {
	var out []CorreccionRegla
	for _, r := range reglas {
		if CorreccionReglaActiva(r, ahora) {
			out = append(out, r)
		}
	}
	return out
}

// ---------------------------------------------------------------------------
// Proyecto (project-brain): indice local de archivos texto, busqueda 0 tokens
// ---------------------------------------------------------------------------

const (
	ProyectoTipoMapa       = "mapa"
	ProyectoTipoDecisiones = "decisiones"
	ProyectoTipoEstado     = "estado"
	ProyectoTipoTexto      = "texto"
)

// ProyectoArchivo es una entrada del indice: ruta relativa, tipo
// (mapa/decisiones/estado/texto), terminos contados y primer fragmento util.
type ProyectoArchivo struct {
	Ruta      string         `json:"ruta"`
	Tipo      string         `json:"tipo"`
	Bytes     int64          `json:"bytes"`
	Terminos  map[string]int `json:"terminos,omitempty"`
	Fragmento string         `json:"fragmento,omitempty"`
}

// ProyectoIndice es el cerebro local de un proyecto.
type ProyectoIndice struct {
	Proyecto   string            `json:"proyecto"`
	Raiz       string            `json:"raiz"`
	IndexadoEn time.Time         `json:"indexado_en"`
	Archivos   []ProyectoArchivo `json:"archivos"`
}

// ProyectoResultado es un acierto de busqueda local.
type ProyectoResultado struct {
	Ruta      string `json:"ruta"`
	Tipo      string `json:"tipo"`
	Puntaje   int    `json:"puntaje"`
	Fragmento string `json:"fragmento,omitempty"`
}

var proyectoExtensionesTexto = map[string]bool{
	".md": true, ".txt": true, ".go": true, ".json": true,
	".yaml": true, ".yml": true, ".toml": true, ".csv": true,
}

const proyectoMaxBytesPorArchivo = 1 << 20 // 1 MiB por archivo indexado

func proyectoClasificar(rutaRel string) string {
	base := memoriaNormalizar(filepath.Base(rutaRel))
	switch {
	case strings.Contains(base, "decision"):
		return ProyectoTipoDecisiones
	case strings.Contains(base, "estado"), strings.Contains(base, "handoff"),
		strings.Contains(base, "relevo"), strings.Contains(base, "checkpoint"):
		return ProyectoTipoEstado
	case strings.Contains(base, "mapa"), strings.Contains(base, "arquitectura"),
		strings.Contains(base, "indice"), strings.Contains(base, "readme"):
		return ProyectoTipoMapa
	default:
		return ProyectoTipoTexto
	}
}

// ProyectoIndexar recorre raiz y construye el indice local del proyecto.
// Salta directorios ocultos y archivos no-texto o enormes (se indexa el
// primer MiB). Sin red ni modelo: 0 tokens.
func ProyectoIndexar(raiz, proyecto string) (ProyectoIndice, error) {
	info, err := os.Stat(raiz)
	if err != nil {
		return ProyectoIndice{}, err
	}
	if !info.IsDir() {
		return ProyectoIndice{}, fmt.Errorf("proyecto: %s no es un directorio", raiz)
	}
	if strings.TrimSpace(proyecto) == "" {
		proyecto = filepath.Base(raiz)
	}
	indice := ProyectoIndice{Proyecto: proyecto, Raiz: raiz, IndexadoEn: time.Now()}
	err = filepath.WalkDir(raiz, func(ruta string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if ruta != raiz && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || !proyectoExtensionesTexto[strings.ToLower(filepath.Ext(d.Name()))] {
			return nil
		}
		f, err := os.Open(ruta)
		if err != nil {
			return nil // archivo ilegible: se salta, no tumba el indice
		}
		contenido, err := io.ReadAll(io.LimitReader(f, proyectoMaxBytesPorArchivo))
		f.Close()
		if err != nil {
			return nil
		}
		rel, err := filepath.Rel(raiz, ruta)
		if err != nil {
			rel = ruta
		}
		terminos := map[string]int{}
		for _, t := range memoriaTokenizar(string(contenido)) {
			terminos[t]++
		}
		for _, t := range memoriaTokenizar(d.Name()) { // el nombre pesa x3
			terminos[t] += 3
		}
		fragmento := ""
		for _, linea := range strings.Split(string(contenido), "\n") {
			if l := strings.TrimSpace(strings.TrimLeft(linea, "#- ")); l != "" {
				fragmento = l
				break
			}
		}
		if len(fragmento) > 160 {
			fragmento = fragmento[:160]
		}
		indice.Archivos = append(indice.Archivos, ProyectoArchivo{
			Ruta: filepath.ToSlash(rel), Tipo: proyectoClasificar(rel),
			Bytes: int64(len(contenido)), Terminos: terminos, Fragmento: fragmento,
		})
		return nil
	})
	if err != nil {
		return ProyectoIndice{}, err
	}
	sort.Slice(indice.Archivos, func(i, j int) bool {
		return indice.Archivos[i].Ruta < indice.Archivos[j].Ruta
	})
	return indice, nil
}

// ProyectoBuscar busca terminos en el indice local (0 tokens) y ordena por
// puntaje descendente. max <= 0 devuelve hasta 10.
func ProyectoBuscar(indice ProyectoIndice, consulta string, max int) []ProyectoResultado {
	terminos := memoriaTokenizar(consulta)
	if len(terminos) == 0 {
		return nil
	}
	if max <= 0 {
		max = 10
	}
	var out []ProyectoResultado
	for _, a := range indice.Archivos {
		puntaje := 0
		for _, t := range terminos {
			puntaje += a.Terminos[t]
		}
		if puntaje > 0 {
			out = append(out, ProyectoResultado{
				Ruta: a.Ruta, Tipo: a.Tipo, Puntaje: puntaje, Fragmento: a.Fragmento,
			})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Puntaje != out[j].Puntaje {
			return out[i].Puntaje > out[j].Puntaje
		}
		return out[i].Ruta < out[j].Ruta
	})
	if len(out) > max {
		out = out[:max]
	}
	return out
}

// ProyectoResumen cuenta archivos por tipo (mapa/decisiones/estado/texto).
func ProyectoResumen(indice ProyectoIndice) map[string]int {
	resumen := map[string]int{}
	for _, a := range indice.Archivos {
		resumen[a.Tipo]++
	}
	return resumen
}

// ProyectoGuardarIndice / ProyectoCargarIndice persisten el indice en JSON.
func ProyectoGuardarIndice(ruta string, indice ProyectoIndice) error {
	return memoriaGuardarJSON(ruta, indice)
}

func ProyectoCargarIndice(ruta string) (ProyectoIndice, error) {
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return ProyectoIndice{}, err
	}
	var indice ProyectoIndice
	if err := json.Unmarshal(datos, &indice); err != nil {
		return ProyectoIndice{}, err
	}
	return indice, nil
}

// --- Indice de habilidades buscable (0 tokens) ------------------------------

// ProyectoHabilidad es una habilidad (SKILL.md) indexada.
type ProyectoHabilidad struct {
	Nombre      string   `json:"nombre"`
	Descripcion string   `json:"descripcion,omitempty"`
	Ruta        string   `json:"ruta"`
	Etiquetas   []string `json:"etiquetas,omitempty"`
}

// ProyectoIndiceHabilidades agrupa las habilidades encontradas bajo una raiz.
type ProyectoIndiceHabilidades struct {
	Raiz        string              `json:"raiz"`
	Habilidades []ProyectoHabilidad `json:"habilidades"`
}

// ProyectoIndexarHabilidades busca SKILL.md bajo raiz y parsea su frontmatter
// basico (name/description/tags); sin frontmatter usa el titulo o la carpeta.
func ProyectoIndexarHabilidades(raiz string) (ProyectoIndiceHabilidades, error) {
	indice := ProyectoIndiceHabilidades{Raiz: raiz}
	err := filepath.WalkDir(raiz, func(ruta string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if ruta != raiz && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.EqualFold(d.Name(), "SKILL.md") {
			return nil
		}
		datos, err := os.ReadFile(ruta)
		if err != nil {
			return nil
		}
		h := ProyectoHabilidad{Ruta: ruta}
		enFrontmatter := false
		for i, linea := range strings.Split(string(datos), "\n") {
			l := strings.TrimSpace(linea)
			if i == 0 && l == "---" {
				enFrontmatter = true
				continue
			}
			if enFrontmatter {
				if l == "---" {
					enFrontmatter = false
					continue
				}
				clave, valor, ok := strings.Cut(l, ":")
				if !ok {
					continue
				}
				valor = strings.Trim(strings.TrimSpace(valor), `"'`)
				switch memoriaNormalizar(clave) {
				case "name", "nombre":
					h.Nombre = valor
				case "description", "descripcion":
					h.Descripcion = valor
				case "tags", "etiquetas":
					for _, t := range strings.Split(valor, ",") {
						if t = strings.TrimSpace(t); t != "" {
							h.Etiquetas = append(h.Etiquetas, t)
						}
					}
				}
				continue
			}
			if h.Nombre == "" && strings.HasPrefix(l, "# ") {
				h.Nombre = strings.TrimSpace(strings.TrimPrefix(l, "# "))
			}
		}
		if h.Nombre == "" {
			h.Nombre = filepath.Base(filepath.Dir(ruta))
		}
		indice.Habilidades = append(indice.Habilidades, h)
		return nil
	})
	if err != nil {
		return ProyectoIndiceHabilidades{}, err
	}
	sort.Slice(indice.Habilidades, func(i, j int) bool {
		return indice.Habilidades[i].Nombre < indice.Habilidades[j].Nombre
	})
	return indice, nil
}

// ProyectoBuscarHabilidades puntua nombre (x5), etiquetas (x4) y descripcion
// (x1) contra la consulta, todo local: 0 tokens.
func ProyectoBuscarHabilidades(indice ProyectoIndiceHabilidades, consulta string) []ProyectoHabilidad {
	terminos := memoriaTokenizar(consulta)
	if len(terminos) == 0 {
		return nil
	}
	type puntuada struct {
		h       ProyectoHabilidad
		puntaje int
	}
	var candidatas []puntuada
	for _, h := range indice.Habilidades {
		nombre := map[string]bool{}
		for _, t := range memoriaTokenizar(h.Nombre) {
			nombre[t] = true
		}
		etiquetas := map[string]bool{}
		for _, e := range h.Etiquetas {
			for _, t := range memoriaTokenizar(e) {
				etiquetas[t] = true
			}
		}
		descripcion := map[string]bool{}
		for _, t := range memoriaTokenizar(h.Descripcion) {
			descripcion[t] = true
		}
		puntaje := 0
		for _, t := range terminos {
			if nombre[t] {
				puntaje += 5
			}
			if etiquetas[t] {
				puntaje += 4
			}
			if descripcion[t] {
				puntaje++
			}
		}
		if puntaje > 0 {
			candidatas = append(candidatas, puntuada{h, puntaje})
		}
	}
	sort.Slice(candidatas, func(i, j int) bool {
		if candidatas[i].puntaje != candidatas[j].puntaje {
			return candidatas[i].puntaje > candidatas[j].puntaje
		}
		return candidatas[i].h.Nombre < candidatas[j].h.Nombre
	})
	out := make([]ProyectoHabilidad, len(candidatas))
	for i, c := range candidatas {
		out[i] = c.h
	}
	return out
}

// ---------------------------------------------------------------------------
// Hechos editables (ViceNET): finca/persona con fuente/fecha/confianza, JSON
// ---------------------------------------------------------------------------

const (
	HechoAmbitoFinca   = "finca"
	HechoAmbitoPersona = "persona"
)

var HechoErrorNoEncontrado = errors.New("hecho: no encontrado")

// Hecho es un dato editable y trazable: quien lo dijo (fuente), cuando y con
// que confianza. Nada de hechos anonimos.
type Hecho struct {
	ID        string    `json:"id"`
	Ambito    string    `json:"ambito"` // finca | persona
	Sujeto    string    `json:"sujeto"`
	Clave     string    `json:"clave"`
	Valor     string    `json:"valor"`
	Fuente    string    `json:"fuente"`
	Fecha     time.Time `json:"fecha"`
	Confianza float64   `json:"confianza"` // 0..1
}

// HechoAlmacen es la coleccion persistible en JSON.
type HechoAlmacen struct {
	Hechos []Hecho `json:"hechos"`
}

func hechoValidar(h Hecho) error {
	if h.Ambito != HechoAmbitoFinca && h.Ambito != HechoAmbitoPersona {
		return fmt.Errorf("hecho: ambito %q invalido (finca|persona)", h.Ambito)
	}
	for nombre, valor := range map[string]string{
		"sujeto": h.Sujeto, "clave": h.Clave, "valor": h.Valor, "fuente": h.Fuente,
	} {
		if strings.TrimSpace(valor) == "" {
			return fmt.Errorf("hecho: %s vacio", nombre)
		}
	}
	if h.Confianza < 0 || h.Confianza > 1 {
		return fmt.Errorf("hecho: confianza %v fuera de 0..1", h.Confianza)
	}
	return nil
}

// HechoAgregar valida y agrega; si el ID viene vacio lo genera del
// sujeto+clave (con sufijo si ya existe). ID explicito duplicado = error.
func HechoAgregar(a *HechoAlmacen, h Hecho) (Hecho, error) {
	if err := hechoValidar(h); err != nil {
		return Hecho{}, err
	}
	if h.Fecha.IsZero() {
		h.Fecha = time.Now()
	}
	existe := func(id string) bool {
		for _, otro := range a.Hechos {
			if otro.ID == id {
				return true
			}
		}
		return false
	}
	if h.ID == "" {
		base := memoriaSlug(h.Sujeto + "-" + h.Clave)
		h.ID = base
		for n := 2; existe(h.ID); n++ {
			h.ID = fmt.Sprintf("%s-%d", base, n)
		}
	} else if existe(h.ID) {
		return Hecho{}, fmt.Errorf("hecho: ID %q duplicado", h.ID)
	}
	a.Hechos = append(a.Hechos, h)
	return h, nil
}

// HechoVer devuelve un hecho por ID.
func HechoVer(a HechoAlmacen, id string) (Hecho, bool) {
	for _, h := range a.Hechos {
		if h.ID == id {
			return h, true
		}
	}
	return Hecho{}, false
}

// HechoListar filtra por ambito y/o sujeto (vacio = todos), ordenado.
func HechoListar(a HechoAlmacen, ambito, sujeto string) []Hecho {
	var out []Hecho
	for _, h := range a.Hechos {
		if ambito != "" && h.Ambito != ambito {
			continue
		}
		if sujeto != "" && memoriaNormalizar(h.Sujeto) != memoriaNormalizar(sujeto) {
			continue
		}
		out = append(out, h)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Sujeto != out[j].Sujeto {
			return out[i].Sujeto < out[j].Sujeto
		}
		return out[i].Clave < out[j].Clave
	})
	return out
}

// HechoCorregir edita valor/fuente/confianza/fecha de un hecho existente:
// corregir deja rastro de quien corrigio y cuando, no reescribe en silencio.
func HechoCorregir(a *HechoAlmacen, id, nuevoValor, fuente string, confianza float64, fecha time.Time) (Hecho, error) {
	for i := range a.Hechos {
		if a.Hechos[i].ID != id {
			continue
		}
		corregido := a.Hechos[i]
		corregido.Valor = nuevoValor
		corregido.Fuente = fuente
		corregido.Confianza = confianza
		if !fecha.IsZero() {
			corregido.Fecha = fecha
		}
		if err := hechoValidar(corregido); err != nil {
			return Hecho{}, err
		}
		a.Hechos[i] = corregido
		return corregido, nil
	}
	return Hecho{}, fmt.Errorf("%w: %s", HechoErrorNoEncontrado, id)
}

// HechoBorrar elimina un hecho por ID; devuelve si existia.
func HechoBorrar(a *HechoAlmacen, id string) bool {
	for i, h := range a.Hechos {
		if h.ID == id {
			a.Hechos = append(a.Hechos[:i], a.Hechos[i+1:]...)
			return true
		}
	}
	return false
}

// HechoCodificarJSON / HechoDecodificarJSON serializan el almacen.
func HechoCodificarJSON(a HechoAlmacen) ([]byte, error) {
	if a.Hechos == nil {
		a.Hechos = []Hecho{}
	}
	return json.MarshalIndent(a, "", "  ")
}

func HechoDecodificarJSON(datos []byte) (HechoAlmacen, error) {
	var a HechoAlmacen
	if err := json.Unmarshal(datos, &a); err != nil {
		return HechoAlmacen{}, err
	}
	for _, h := range a.Hechos {
		if err := hechoValidar(h); err != nil {
			return HechoAlmacen{}, err
		}
	}
	return a, nil
}

// HechoGuardarJSON escribe el almacen de forma atomica.
func HechoGuardarJSON(ruta string, a HechoAlmacen) error {
	datos, err := HechoCodificarJSON(a)
	if err != nil {
		return err
	}
	return memoriaEscribirAtomico(ruta, append(datos, '\n'))
}

// HechoCargarJSON lee el almacen; si el archivo no existe devuelve uno vacio
// sin error (primera vez), para que el arranque no necesite caso especial.
func HechoCargarJSON(ruta string) (HechoAlmacen, error) {
	datos, err := os.ReadFile(ruta)
	if errors.Is(err, fs.ErrNotExist) {
		return HechoAlmacen{Hechos: []Hecho{}}, nil
	}
	if err != nil {
		return HechoAlmacen{}, err
	}
	return HechoDecodificarJSON(datos)
}

// ---------------------------------------------------------------------------
// Perfiles campo/casa/trabajo con permisos separados
// ---------------------------------------------------------------------------

const (
	PerfilAccionLeer     = "leer"
	PerfilAccionEscribir = "escribir"
	PerfilAccionEjecutar = "ejecutar"
	PerfilAccionRed      = "red"
	PerfilAccionEnviar   = "enviar"
	PerfilAccionGastar   = "gastar"
)

var PerfilErrorAccionDesconocida = errors.New("perfil: accion desconocida")

// Perfil separa permisos por contexto. Gastar nunca viene activo de fabrica.
type Perfil struct {
	Nombre   string `json:"nombre"`
	Leer     bool   `json:"leer"`
	Escribir bool   `json:"escribir"`
	Ejecutar bool   `json:"ejecutar"`
	Red      bool   `json:"red"`
	Enviar   bool   `json:"enviar"`
	Gastar   bool   `json:"gastar"`
}

// PerfilCampo: trabajo de campo offline; sin red, sin enviar, sin gastar.
func PerfilCampo() Perfil {
	return Perfil{Nombre: "campo", Leer: true, Escribir: true, Ejecutar: true}
}

// PerfilCasa: lectura/escritura y red para consultar; no ejecuta ni envia.
func PerfilCasa() Perfil {
	return Perfil{Nombre: "casa", Leer: true, Escribir: true, Red: true}
}

// PerfilTrabajo: completo salvo gastar, que exige acto expreso por pieza.
func PerfilTrabajo() Perfil {
	return Perfil{Nombre: "trabajo", Leer: true, Escribir: true, Ejecutar: true, Red: true, Enviar: true}
}

// PerfilPorNombre devuelve el perfil de fabrica campo|casa|trabajo.
func PerfilPorNombre(nombre string) (Perfil, error) {
	switch memoriaNormalizar(nombre) {
	case "campo":
		return PerfilCampo(), nil
	case "casa":
		return PerfilCasa(), nil
	case "trabajo":
		return PerfilTrabajo(), nil
	default:
		return Perfil{}, fmt.Errorf("perfil: %q desconocido (campo|casa|trabajo)", nombre)
	}
}

// PerfilValidar impone el invariante enviar => red (no se envia sin red).
func PerfilValidar(p Perfil) error {
	if strings.TrimSpace(p.Nombre) == "" {
		return errors.New("perfil: nombre vacio")
	}
	if p.Enviar && !p.Red {
		return errors.New("perfil: enviar requiere red")
	}
	return nil
}

// PerfilPuede consulta un permiso por accion; accion desconocida = false.
func PerfilPuede(p Perfil, accion string) bool {
	switch memoriaNormalizar(accion) {
	case PerfilAccionLeer:
		return p.Leer
	case PerfilAccionEscribir:
		return p.Escribir
	case PerfilAccionEjecutar:
		return p.Ejecutar
	case PerfilAccionRed:
		return p.Red
	case PerfilAccionEnviar:
		return p.Enviar
	case PerfilAccionGastar:
		return p.Gastar
	default:
		return false
	}
}

// PerfilConPermiso devuelve una copia con un permiso cambiado; el original
// no se toca. Activar gastar/enviar por aqui es el acto expreso.
func PerfilConPermiso(p Perfil, accion string, permitido bool) (Perfil, error) {
	copia := p
	switch memoriaNormalizar(accion) {
	case PerfilAccionLeer:
		copia.Leer = permitido
	case PerfilAccionEscribir:
		copia.Escribir = permitido
	case PerfilAccionEjecutar:
		copia.Ejecutar = permitido
	case PerfilAccionRed:
		copia.Red = permitido
	case PerfilAccionEnviar:
		copia.Enviar = permitido
	case PerfilAccionGastar:
		copia.Gastar = permitido
	default:
		return Perfil{}, fmt.Errorf("%w: %s", PerfilErrorAccionDesconocida, accion)
	}
	if err := PerfilValidar(copia); err != nil {
		return Perfil{}, err
	}
	return copia, nil
}

// ---------------------------------------------------------------------------
// Mision: checkpoint reanudable con pasos verificados en orden
// ---------------------------------------------------------------------------

var MisionErrorSinEvidencia = errors.New("mision: un paso solo se verifica con evidencia")

// MisionPaso es un paso del checkpoint; verificado exige evidencia.
type MisionPaso struct {
	Nombre     string    `json:"nombre"`
	Verificado bool      `json:"verificado"`
	Evidencia  string    `json:"evidencia,omitempty"`
	Fecha      time.Time `json:"fecha,omitempty"`
}

// MisionCheckpoint permite retomar una mision donde quedo, sin repetir lo ya
// verificado ni saltarse pasos.
type MisionCheckpoint struct {
	ID          string       `json:"id"`
	Objetivo    string       `json:"objetivo"`
	Pasos       []MisionPaso `json:"pasos"`
	Actualizado time.Time    `json:"actualizado,omitempty"`
}

// MisionNuevoCheckpoint crea el checkpoint con pasos unicos y no vacios.
func MisionNuevoCheckpoint(id, objetivo string, pasos []string) (MisionCheckpoint, error) {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(objetivo) == "" {
		return MisionCheckpoint{}, errors.New("mision: id y objetivo son obligatorios")
	}
	if len(pasos) == 0 {
		return MisionCheckpoint{}, errors.New("mision: al menos un paso")
	}
	vistos := map[string]bool{}
	c := MisionCheckpoint{ID: id, Objetivo: objetivo}
	for _, nombre := range pasos {
		nombre = strings.TrimSpace(nombre)
		if nombre == "" {
			return MisionCheckpoint{}, errors.New("mision: paso vacio")
		}
		if vistos[memoriaNormalizar(nombre)] {
			return MisionCheckpoint{}, fmt.Errorf("mision: paso duplicado %q", nombre)
		}
		vistos[memoriaNormalizar(nombre)] = true
		c.Pasos = append(c.Pasos, MisionPaso{Nombre: nombre})
	}
	return c, nil
}

// MisionMarcarPasoVerificado verifica un paso con evidencia, en orden: no se
// puede verificar un paso si uno anterior sigue sin verificar. Re-verificar
// un paso ya verificado es idempotente (seguro al reanudar).
func MisionMarcarPasoVerificado(c *MisionCheckpoint, nombre, evidencia string, ahora time.Time) error {
	if strings.TrimSpace(evidencia) == "" {
		return MisionErrorSinEvidencia
	}
	for i := range c.Pasos {
		if memoriaNormalizar(c.Pasos[i].Nombre) != memoriaNormalizar(nombre) {
			continue
		}
		if c.Pasos[i].Verificado {
			return nil
		}
		for j := 0; j < i; j++ {
			if !c.Pasos[j].Verificado {
				return fmt.Errorf("mision: paso %q bloqueado por %q sin verificar",
					c.Pasos[i].Nombre, c.Pasos[j].Nombre)
			}
		}
		c.Pasos[i].Verificado = true
		c.Pasos[i].Evidencia = strings.TrimSpace(evidencia)
		c.Pasos[i].Fecha = ahora
		c.Actualizado = ahora
		return nil
	}
	return fmt.Errorf("mision: paso %q no existe en %s", nombre, c.ID)
}

// MisionSiguientePaso es el primer paso sin verificar (donde reanudar).
func MisionSiguientePaso(c MisionCheckpoint) (string, bool) {
	for _, p := range c.Pasos {
		if !p.Verificado {
			return p.Nombre, true
		}
	}
	return "", false
}

// MisionCompleta dice si todos los pasos estan verificados.
func MisionCompleta(c MisionCheckpoint) bool {
	_, queda := MisionSiguientePaso(c)
	return len(c.Pasos) > 0 && !queda
}

// MisionProgreso devuelve verificados, total y porcentaje (0..100).
func MisionProgreso(c MisionCheckpoint) (verificados, total int, porcentaje float64) {
	total = len(c.Pasos)
	for _, p := range c.Pasos {
		if p.Verificado {
			verificados++
		}
	}
	if total > 0 {
		porcentaje = float64(verificados) * 100 / float64(total)
	}
	return verificados, total, porcentaje
}

// MisionGuardarCheckpoint / MisionCargarCheckpoint persisten en JSON atomico.
func MisionGuardarCheckpoint(ruta string, c MisionCheckpoint) error {
	return memoriaGuardarJSON(ruta, c)
}

func MisionCargarCheckpoint(ruta string) (MisionCheckpoint, error) {
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return MisionCheckpoint{}, err
	}
	var c MisionCheckpoint
	if err := json.Unmarshal(datos, &c); err != nil {
		return MisionCheckpoint{}, err
	}
	if strings.TrimSpace(c.ID) == "" || len(c.Pasos) == 0 {
		return MisionCheckpoint{}, errors.New("mision: checkpoint invalido (sin id o sin pasos)")
	}
	return c, nil
}
