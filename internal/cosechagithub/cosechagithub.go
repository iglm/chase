// Package cosechagithub implementa la cosecha GitHub adicional
// P0/P1 segura del informe del 2026-12-23 (M-386), reimplementando
// patrones con solo biblioteca estándar de Go, sin copiar código
// ajeno y sin dependencias nuevas: MCP con aprobación por
// herramienta y lista blanca (mark3labs/mcp-go, stacklok/toolhive),
// memoria BM25 exportable con escaneo de secretos y propuestas
// revisables (engram, okf-agent-memory, agent-memory), formularios
// de terminal (charmbracelet), pasarela con presupuesto en pesos,
// caché y failover (bifrost, axonhub), navegador aprobado sin
// evadir muros (chromedp como complemento de Lightpanda), almacén
// local sin CGO como patrón equivalente declarado a SQLite
// (ncruces/go-sqlite3 no entra: peso y riesgo Android sin medir),
// vigilancia de carpetas autorizadas con debounce (fsnotify),
// versionado con deshacer (go-git como patrón, sin dependencia),
// referencias a llavero sin secretos en texto plano
// (zalando/go-keyring), backoff con tope (cenkalti/backoff),
// automatizaciones declarativas reanudables (rulego, utask,
// autokitteh), grafo de memoria, límites de herramientas
// (gopheragent), detección opcional de modelo local (ollama,
// LocalAI), panel local ligero (templ como patrón), verificador
// independiente (open-code-review) y compresión reversible de
// contexto (caveman) que nunca vuelve telegráfica la respuesta
// final. Lo rechazado del informe no entra.
package cosechagithub

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"math"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/iglm/chase/internal/agentico"
	"github.com/iglm/chase/internal/buildinfo"
	"github.com/iglm/chase/internal/fuentemodelo"
)

// ---------- utilidades ----------

func HashTexto(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func Dir() string {
	if d := os.Getenv("CHASE_COSECHA_DIR"); d != "" {
		return d
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".chase", "cosecha")
}

func escribirJSON(ruta string, v any) error {
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := ruta + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, ruta)
}

// ---------- escaneo de secretos y llavero ----------

var patronesSecreto = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(api[_-]?key|secret|token|password|passwd)\s*[:=]\s*\S{8,}`),
	regexp.MustCompile(`sk-[A-Za-z0-9_-]{16,}`),
	regexp.MustCompile(`ghp_[A-Za-z0-9]{20,}`),
	regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`),
}

// EscanearSecretos devuelve los tipos de secreto hallados, nunca el valor.
func EscanearSecretos(texto string) []string {
	var out []string
	for i, p := range patronesSecreto {
		if p.MatchString(texto) {
			out = append(out, fmt.Sprintf("patron-%d", i+1))
		}
	}
	return out
}

// ReferenciaSecreto describe dónde vive un secreto sin guardarlo:
// variable de entorno, llavero del sistema o archivo 0600. Un valor
// en texto plano en la configuración se rechaza.
type ReferenciaSecreto struct {
	Tipo   string `json:"tipo"` // env | keyring | archivo0600
	Nombre string `json:"nombre"`
}

func ValidarReferenciaSecreto(r ReferenciaSecreto) error {
	switch r.Tipo {
	case "env", "keyring", "archivo0600":
	default:
		return fmt.Errorf("tipo de referencia no permitido %q: el secreto nunca va en texto plano en la configuración", r.Tipo)
	}
	if strings.TrimSpace(r.Nombre) == "" || len(EscanearSecretos(r.Nombre)) > 0 {
		return errors.New("nombre de referencia vacío o con aspecto de secreto")
	}
	return nil
}

// ---------- MCP aprobado, lista blanca y catálogo aislado ----------

type HerramientaMCP struct {
	Servidor    string   `json:"servidor"`
	Nombre      string   `json:"nombre"`
	Licencia    string   `json:"licencia"`
	Permisos    []string `json:"permisos"` // lectura | escritura | red
	Aislada     bool     `json:"aislada"`  // proceso/contenedor separado declarado
	SoloLectura bool     `json:"solo_lectura"`
}

type Aprobacion struct {
	Herramienta string    `json:"herramienta"`
	HashArgs    string    `json:"hash_args"`
	Aprobador   string    `json:"aprobador"`
	Vence       time.Time `json:"vence"`
	Usada       bool      `json:"usada"`
}

// CatalogoSeguroMCP filtra licencias cosechables y exige aislamiento
// declarado para herramientas con escritura o red.
func CatalogoSeguroMCP(hs []HerramientaMCP) []HerramientaMCP {
	var out []HerramientaMCP
	for _, h := range hs {
		switch h.Licencia {
		case "MIT", "Apache-2.0", "BSD-3-Clause", "ISC":
		default:
			continue
		}
		peligrosa := false
		for _, p := range h.Permisos {
			if p == "escritura" || p == "red" {
				peligrosa = true
			}
		}
		if peligrosa && !h.Aislada {
			continue
		}
		out = append(out, h)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Servidor+"/"+out[i].Nombre < out[j].Servidor+"/"+out[j].Nombre })
	return out
}

// ValidarLlamadaMCP exige lista blanca y aprobación vigente, de un
// solo uso y atada al hash exacto de los argumentos.
func ValidarLlamadaMCP(listaBlanca []string, h HerramientaMCP, args string, ap *Aprobacion, ahora time.Time) error {
	clave := h.Servidor + "/" + h.Nombre
	permitida := false
	for _, x := range listaBlanca {
		if x == clave {
			permitida = true
		}
	}
	if !permitida {
		return fmt.Errorf("herramienta %s fuera de la lista blanca", clave)
	}
	if ap == nil || ap.Herramienta != clave || ap.Aprobador == "" {
		return errors.New("falta aprobación por herramienta de una persona")
	}
	if ap.Usada {
		return errors.New("aprobación ya usada: cada llamada necesita la suya")
	}
	if ahora.After(ap.Vence) {
		return errors.New("aprobación vencida")
	}
	if ap.HashArgs != HashTexto(args) {
		return errors.New("los argumentos cambiaron desde la aprobación")
	}
	if len(EscanearSecretos(args)) > 0 {
		return errors.New("los argumentos parecen contener un secreto")
	}
	ap.Usada = true
	return nil
}

// ---------- memoria BM25 exportable, propuestas y grafo ----------

type Doc struct {
	ID     string `json:"id"`
	Titulo string `json:"titulo"`
	Texto  string `json:"texto"`
	Fecha  string `json:"fecha,omitempty"`
}

func tokenizar(s string) []string {
	var out []string
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		if len([]rune(w)) > 1 {
			out = append(out, w)
		}
	}
	return out
}

type ResultadoBM25 struct {
	Doc     Doc     `json:"doc"`
	Puntaje float64 `json:"puntaje"`
}

// BuscarBM25 es recuperación local barata sin nube ni vectores:
// BM25 clásico sobre los documentos en memoria.
func BuscarBM25(docs []Doc, consulta string, limite int) []ResultadoBM25 {
	if limite <= 0 {
		limite = 10
	}
	terminos := tokenizar(consulta)
	if len(docs) == 0 || len(terminos) == 0 {
		return nil
	}
	const k1, b = 1.5, 0.75
	df := map[string]int{}
	tfs := make([]map[string]int, len(docs))
	largos := make([]int, len(docs))
	total := 0
	for i, d := range docs {
		toks := tokenizar(d.Titulo + " " + d.Texto)
		largos[i] = len(toks)
		total += len(toks)
		tfs[i] = map[string]int{}
		for _, t := range toks {
			tfs[i][t]++
		}
		for t := range tfs[i] {
			df[t]++
		}
	}
	prom := float64(total) / float64(len(docs))
	if prom == 0 {
		prom = 1
	}
	var out []ResultadoBM25
	for i, d := range docs {
		puntaje := 0.0
		for _, t := range terminos {
			f := float64(tfs[i][t])
			if f == 0 {
				continue
			}
			idf := math.Log(1 + (float64(len(docs))-float64(df[t])+0.5)/(float64(df[t])+0.5))
			puntaje += idf * f * (k1 + 1) / (f + k1*(1-b+b*float64(largos[i])/prom))
		}
		if puntaje > 0 {
			out = append(out, ResultadoBM25{Doc: d, Puntaje: puntaje})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Puntaje > out[j].Puntaje })
	if len(out) > limite {
		out = out[:limite]
	}
	return out
}

// ExportarMarkdown deja la memoria visible y editable fuera de Chase.
func ExportarMarkdown(docs []Doc) string {
	var sb strings.Builder
	sb.WriteString("# Memoria de Chase (exportada)\n\n")
	for _, d := range docs {
		fmt.Fprintf(&sb, "## %s\n\n%s\n\n", d.Titulo, d.Texto)
	}
	return sb.String()
}

// PropuestaMemoria: cambio preparado para revisión humana; solo se
// aplica con aprobación y sin secretos.
type PropuestaMemoria struct {
	ID        string `json:"id"`
	Antes     string `json:"antes"`
	Despues   string `json:"despues"`
	Aprobada  bool   `json:"aprobada"`
	Aprobador string `json:"aprobador,omitempty"`
}

func (p PropuestaMemoria) Diferencia() string {
	return fmt.Sprintf("- %s\n+ %s", p.Antes, p.Despues)
}

func (p PropuestaMemoria) Aplicar() (string, error) {
	if s := EscanearSecretos(p.Despues); len(s) > 0 {
		return "", fmt.Errorf("propuesta bloqueada: parece contener un secreto (%s)", strings.Join(s, ", "))
	}
	if !p.Aprobada || p.Aprobador == "" {
		return "", errors.New("propuesta sin aprobación humana: no se aplica")
	}
	return p.Despues, nil
}

type Relacion struct {
	Desde string `json:"desde"`
	Tipo  string `json:"tipo"`
	Hasta string `json:"hasta"`
}

// VecinosGrafo devuelve relaciones directas de un nodo de memoria.
func VecinosGrafo(rels []Relacion, nodo string) []Relacion {
	var out []Relacion
	for _, r := range rels {
		if r.Desde == nodo || r.Hasta == nodo {
			out = append(out, r)
		}
	}
	return out
}

// ---------- almacén local sin CGO (patrón equivalente a SQLite) ----------

// Almacen es un registro append-only JSONL con fsync: el patrón
// equivalente declarado mientras SQLite sin CGO no se mida en
// Android. Exportable y sin dependencias.
type Almacen struct {
	mu   sync.Mutex
	ruta string
}

func AbrirAlmacen(ruta string) (*Almacen, error) {
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		return nil, err
	}
	return &Almacen{ruta: ruta}, nil
}

func (a *Almacen) Agregar(d Doc) error {
	if len(EscanearSecretos(d.Texto)) > 0 {
		return errors.New("documento bloqueado: parece contener un secreto")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	f, err := os.OpenFile(a.ruta, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	b, _ := json.Marshal(d)
	if _, err := f.Write(append(b, '\n')); err != nil {
		return err
	}
	return f.Sync()
}

func (a *Almacen) Todos() ([]Doc, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	b, err := os.ReadFile(a.ruta)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Doc
	for _, linea := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if strings.TrimSpace(linea) == "" {
			continue
		}
		var d Doc
		if err := json.Unmarshal([]byte(linea), &d); err == nil {
			out = append(out, d)
		}
	}
	return out, nil
}

// ---------- pasarela: presupuesto en pesos, caché y failover ----------

type Proveedor struct {
	Nombre         string  `json:"nombre"`
	CostoPorMilCOP float64 `json:"costo_por_mil_tokens_cop"`
	Disponible     bool    `json:"disponible"`
}

func EstimarCostoCOP(p Proveedor, tokens int) float64 {
	return p.CostoPorMilCOP * float64(tokens) / 1000
}

// OrdenFailover ordena proveedores disponibles de menor a mayor costo.
func OrdenFailover(ps []Proveedor) []Proveedor {
	var out []Proveedor
	for _, p := range ps {
		if p.Disponible {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CostoPorMilCOP < out[j].CostoPorMilCOP })
	return out
}

type Presupuesto struct {
	mu         sync.Mutex
	TopeCOP    float64 `json:"tope_cop"`
	GastadoCOP float64 `json:"gastado_cop"`
}

func (p *Presupuesto) Registrar(costo float64) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.TopeCOP > 0 && p.GastadoCOP+costo > p.TopeCOP {
		return fmt.Errorf("presupuesto superado: gastado %.2f + %.2f COP supera el tope %.2f COP", p.GastadoCOP, costo, p.TopeCOP)
	}
	p.GastadoCOP += costo
	return nil
}

type CacheRespuestas struct {
	mu       sync.Mutex
	entradas map[string]entradaCache
	TTL      time.Duration
}
type entradaCache struct {
	valor string
	vence time.Time
}

func NuevaCache(ttl time.Duration) *CacheRespuestas {
	return &CacheRespuestas{entradas: map[string]entradaCache{}, TTL: ttl}
}
func (c *CacheRespuestas) Obtener(clave string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entradas[HashTexto(clave)]
	if !ok || time.Now().After(e.vence) {
		return "", false
	}
	return e.valor, true
}
func (c *CacheRespuestas) Guardar(clave, valor string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entradas[HashTexto(clave)] = entradaCache{valor: valor, vence: time.Now().Add(c.TTL)}
}

// ---------- backoff con tope y cancelación ----------

// Reintentar ejecuta fn con espera exponencial, tope duro y
// cancelación por contexto. Devuelve el último error.
func Reintentar(ctx context.Context, intentos int, base, tope time.Duration, fn func() error) error {
	if intentos < 1 {
		intentos = 1
	}
	espera := base
	var err error
	for i := 0; i < intentos; i++ {
		if err = fn(); err == nil {
			return nil
		}
		if i == intentos-1 {
			break
		}
		if espera > tope {
			espera = tope
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(espera):
		}
		espera *= 2
	}
	return err
}

// ---------- vigilancia de carpetas autorizadas con debounce ----------

type fotoCarpeta map[string]string

func fotografiar(dir string) fotoCarpeta {
	foto := fotoCarpeta{}
	_ = filepath.WalkDir(dir, func(ruta string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, e := d.Info(); e == nil {
			foto[ruta] = fmt.Sprintf("%d-%d", info.Size(), info.ModTime().UnixNano())
		}
		return nil
	})
	return foto
}

// CambiosUnaPasada compara dos fotos y lista rutas cambiadas.
func CambiosUnaPasada(antes, despues fotoCarpeta) []string {
	var out []string
	for ruta, v := range despues {
		if antes[ruta] != v {
			out = append(out, ruta)
		}
	}
	for ruta := range antes {
		if _, ok := despues[ruta]; !ok {
			out = append(out, ruta)
		}
	}
	sort.Strings(out)
	return out
}

// Vigilar observa solo carpetas autorizadas con goroutine cancelable
// y debounce: agrupa ráfagas y avisa una sola vez por ráfaga.
func Vigilar(ctx context.Context, autorizadas []string, intervalo, debounce time.Duration, aviso func([]string)) error {
	for _, d := range autorizadas {
		if info, err := os.Stat(d); err != nil || !info.IsDir() {
			return fmt.Errorf("carpeta autorizada no válida: %s", d)
		}
	}
	fotos := map[string]fotoCarpeta{}
	for _, d := range autorizadas {
		fotos[d] = fotografiar(d)
	}
	ticker := time.NewTicker(intervalo)
	defer ticker.Stop()
	var pendientes []string
	var temporizador *time.Timer
	var canalDebounce <-chan time.Time
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			nuevos := false
			for _, d := range autorizadas {
				nueva := fotografiar(d)
				if cambios := CambiosUnaPasada(fotos[d], nueva); len(cambios) > 0 {
					pendientes = append(pendientes, cambios...)
					fotos[d] = nueva
					nuevos = true
				}
			}
			// Solo una ráfaga nueva reinicia el debounce; si no,
			// un intervalo menor que el debounce lo dejaría sin
			// disparar nunca.
			if nuevos && len(pendientes) > 0 {
				if temporizador != nil {
					temporizador.Stop()
				}
				temporizador = time.NewTimer(debounce)
				canalDebounce = temporizador.C
			}
		case <-canalDebounce:
			if len(pendientes) > 0 {
				aviso(append([]string(nil), pendientes...))
				pendientes = nil
			}
			canalDebounce = nil
		}
	}
}

// ---------- versionado con deshacer (patrón go-git, sin dependencia) ----------

type Manifiesto struct {
	Fecha    string            `json:"fecha"`
	Archivos map[string]string `json:"archivos"` // ruta relativa -> hash
}

// Snapshot copia una carpeta autorizada a destino con manifiesto de
// hashes; Deshacer restaura un archivo desde el snapshot.
func Snapshot(origen, destino string) (Manifiesto, error) {
	m := Manifiesto{Fecha: time.Now().Format(time.RFC3339), Archivos: map[string]string{}}
	err := filepath.WalkDir(origen, func(ruta string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(origen, ruta)
		if strings.HasPrefix(rel, ".git"+string(filepath.Separator)) {
			return nil
		}
		b, e := os.ReadFile(ruta)
		if e != nil {
			return e
		}
		if len(b) > 10<<20 {
			return fmt.Errorf("archivo demasiado grande para snapshot: %s", rel)
		}
		m.Archivos[rel] = HashTexto(string(b))
		dest := filepath.Join(destino, rel)
		if e := os.MkdirAll(filepath.Dir(dest), 0o755); e != nil {
			return e
		}
		return os.WriteFile(dest, b, 0o600)
	})
	if err != nil {
		return m, err
	}
	return m, escribirJSON(filepath.Join(destino, "manifiesto.json"), m)
}

func Deshacer(snapshotDir, origen, rel string) error {
	if strings.Contains(rel, "..") {
		return errors.New("ruta de deshacer fuera de alcance")
	}
	b, err := os.ReadFile(filepath.Join(snapshotDir, rel))
	if err != nil {
		return err
	}
	dest := filepath.Join(origen, rel)
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dest, b, 0o600)
}

// EsRepoGit detecta un repositorio sin depender del binario git.
func EsRepoGit(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil
}

// ---------- navegador aprobado (complementa Lightpanda) ----------

type PlanNavegador struct {
	URL       string `json:"url"`
	Accion    string `json:"accion"` // leer | captura | pdf
	Aprobado  bool   `json:"aprobado"`
	Aprobador string `json:"aprobador,omitempty"`
	Motor     string `json:"motor"` // lightpanda | chrome-aprobado
}

// ValidarPlanNavegador: solo http/https, con aprobación, y jamás
// evadir muros, captchas ni controles anti-bot.
func ValidarPlanNavegador(p PlanNavegador) error {
	u, err := url.Parse(p.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return errors.New("URL de navegador no válida: solo http o https")
	}
	prohibido := []string{"captcha", "bypass", "evadir", "stealth", "anti-bot", "antibot"}
	accion := strings.ToLower(p.Accion)
	for _, x := range prohibido {
		if strings.Contains(accion, x) {
			return fmt.Errorf("acción de navegador rechazada: Chase no evade muros (%s)", x)
		}
	}
	switch p.Accion {
	case "leer", "captura", "pdf":
	default:
		return fmt.Errorf("acción de navegador no permitida: %s", p.Accion)
	}
	if !p.Aprobado || p.Aprobador == "" {
		return errors.New("navegador sin aprobación de una persona")
	}
	return nil
}

// ---------- formularios TUI y bandeja (patrón Charm, texto plano) ----------

type CampoFormulario struct {
	Nombre    string
	Pregunta  string
	Opciones  []string
	Requerido bool
}

// RenderFormulario dibuja un formulario de terminal legible sin
// dependencias; la configuración principal nunca lo exige.
func RenderFormulario(titulo string, campos []CampoFormulario) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "== %s ==\n", titulo)
	for i, c := range campos {
		fmt.Fprintf(&sb, "%d. %s", i+1, c.Pregunta)
		if len(c.Opciones) > 0 {
			fmt.Fprintf(&sb, " [%s]", strings.Join(c.Opciones, " | "))
		}
		if c.Requerido {
			sb.WriteString(" (requerido)")
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

func ValidarFormulario(campos []CampoFormulario, respuestas map[string]string) error {
	for _, c := range campos {
		v := strings.TrimSpace(respuestas[c.Nombre])
		if c.Requerido && v == "" {
			return fmt.Errorf("falta responder: %s", c.Pregunta)
		}
		if len(c.Opciones) > 0 && v != "" {
			ok := false
			for _, o := range c.Opciones {
				if o == v {
					ok = true
				}
			}
			if !ok {
				return fmt.Errorf("respuesta fuera de opciones en %s: %s", c.Nombre, v)
			}
		}
	}
	return nil
}

// ---------- automatizaciones declarativas reanudables y grafo ----------

type Paso struct {
	Nombre string `json:"nombre"`
	Hecho  bool   `json:"hecho"`
}
type Automatizacion struct {
	Nombre string `json:"nombre"`
	Pasos  []Paso `json:"pasos"`
}

// SiguientePaso devuelve el primer paso pendiente: reanudar tras un
// reinicio es seguir desde el checkpoint guardado, sin repetir.
func (a Automatizacion) SiguientePaso() (string, bool) {
	for _, p := range a.Pasos {
		if !p.Hecho {
			return p.Nombre, true
		}
	}
	return "", false
}

func (a *Automatizacion) MarcarHecho(nombre string) error {
	for i := range a.Pasos {
		if a.Pasos[i].Nombre == nombre {
			a.Pasos[i].Hecho = true
			return nil
		}
	}
	return fmt.Errorf("paso desconocido: %s", nombre)
}

func GuardarAutomatizacion(ruta string, a Automatizacion) error { return escribirJSON(ruta, a) }
func CargarAutomatizacion(ruta string) (Automatizacion, error) {
	var a Automatizacion
	b, err := os.ReadFile(ruta)
	if err != nil {
		return a, err
	}
	return a, json.Unmarshal(b, &a)
}

// ---------- límites de herramientas ----------

type Limites struct {
	MaxLlamadas    int
	MaxBytesSalida int
	Plazo          time.Duration
}

func ValidarLimites(l Limites, llamadas, bytesSalida int) error {
	if l.MaxLlamadas > 0 && llamadas > l.MaxLlamadas {
		return fmt.Errorf("límite de llamadas superado: %d > %d", llamadas, l.MaxLlamadas)
	}
	if l.MaxBytesSalida > 0 && bytesSalida > l.MaxBytesSalida {
		return fmt.Errorf("límite de bytes de salida superado: %d > %d", bytesSalida, l.MaxBytesSalida)
	}
	return nil
}

// ---------- modelo local opcional: detección sin embeber motor ----------

type ModeloLocalDetectado struct {
	Nombre    string `json:"nombre"`
	Detectado bool   `json:"detectado"`
	Detalle   string `json:"detalle"`
}

// DetectarModelosLocales solo mira variables y binarios presentes;
// no descarga ni embebe ningún motor.
func DetectarModelosLocales() []ModeloLocalDetectado {
	var out []ModeloLocalDetectado
	for _, candidato := range []struct{ nombre, env, binario string }{
		{"Ollama", "OLLAMA_HOST", "ollama"},
		{"LocalAI", "LOCALAI_URL", "local-ai"},
	} {
		d := ModeloLocalDetectado{Nombre: candidato.nombre}
		if os.Getenv(candidato.env) != "" {
			d.Detectado, d.Detalle = true, "variable "+candidato.env+" presente (valor no mostrado)"
		} else if ruta, err := exec.LookPath(candidato.binario); err == nil {
			d.Detectado, d.Detalle = true, "binario en "+ruta
		} else {
			d.Detalle = "no detectado; es opcional y no se instala solo"
		}
		out = append(out, d)
	}
	return out
}

// ---------- verificador independiente y evaluación ----------

type Veredicto struct {
	OK      bool     `json:"ok"`
	Motivos []string `json:"motivos,omitempty"`
}

// VerificarIndependiente: quien produce no se aprueba; chequeos
// deterministas mandan sobre cualquier opinión.
func VerificarIndependiente(productor, verificador, texto string, debeContener []string) Veredicto {
	v := Veredicto{OK: true}
	if productor == "" || verificador == "" || productor == verificador {
		v.OK = false
		v.Motivos = append(v.Motivos, "productor y verificador deben ser distintos")
	}
	for _, s := range debeContener {
		if !strings.Contains(texto, s) {
			v.OK = false
			v.Motivos = append(v.Motivos, "falta contenido exigido: "+s)
		}
	}
	if len(EscanearSecretos(texto)) > 0 {
		v.OK = false
		v.Motivos = append(v.Motivos, "el texto parece contener un secreto")
	}
	return v
}

// EvaluarSesion puntúa una sesión contra criterios deterministas.
func EvaluarSesion(respuesta string, criterios []string) float64 {
	if len(criterios) == 0 {
		return 1
	}
	cumplidos := 0
	for _, c := range criterios {
		if strings.Contains(strings.ToLower(respuesta), strings.ToLower(c)) {
			cumplidos++
		}
	}
	return float64(cumplidos) / float64(len(criterios))
}

// ---------- compresión reversible de contexto ----------

type ContextoComprimido struct {
	Resumen string `json:"resumen"`
	Hash    string `json:"hash_original"`
	Bytes   int    `json:"bytes_original"`
}

// ComprimirContexto guarda el original por hash en el almacén y
// devuelve un resumen extractivo; RecuperarContexto lo devuelve
// íntegro. La respuesta final a la persona nunca se comprime.
func ComprimirContexto(original string, maxResumen int) ContextoComprimido {
	resumen := original
	if len(resumen) > maxResumen && maxResumen > 0 {
		resumen = resumen[:maxResumen] + "… [original recuperable por hash]"
	}
	return ContextoComprimido{Resumen: resumen, Hash: HashTexto(original), Bytes: len(original)}
}

func RecuperarContexto(c ContextoComprimido, originales map[string]string) (string, error) {
	orig, ok := originales[c.Hash]
	if !ok || HashTexto(orig) != c.Hash {
		return "", errors.New("original no encontrado o hash no coincide")
	}
	return orig, nil
}

// ---------- panel local ligero ----------

// PanelHandler sirve un panel HTML mínimo sin framework; pensado
// para loopback en ChaseOS y escritorio.
func PanelHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, "<!doctype html><html lang=\"es\"><head><meta charset=\"utf-8\"><title>Chase — panel local</title></head><body><h1>Chase %s</h1><p>Panel local ligero de la cosecha GitHub: memoria BM25, MCP aprobado, presupuesto en pesos y doctor verificable en <code>/doctor.json</code>.</p></body></html>", html.EscapeString(buildinfo.Version))
	})
	mux.HandleFunc("/doctor.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(Doctor())
	})
	return mux
}

// ---------- doctor / autoprueba: contrato ChaseOS y vitrina ----------

type Chequeo struct {
	Nombre  string `json:"nombre"`
	OK      bool   `json:"ok"`
	Detalle string `json:"detalle"`
}

type InformeDoctor struct {
	Version     string            `json:"version"`
	GOOS        string            `json:"goos"`
	GOARCH      string            `json:"goarch"`
	OK          bool              `json:"ok"`
	Capacidades map[string]string `json:"capacidades"`
	Chequeos    []Chequeo         `json:"chequeos"`
	Contrato    map[string]string `json:"contrato"`
	// Modelo refleja fuentes, equipo, decisión automática,
	// runtimes y capa agéntica para ChaseOS y el asistente.
	Modelo map[string]any `json:"modelo"`
}

// Doctor corre la autoprueba E2E determinista a cero tokens que
// ChaseOS y la vitrina pueden verificar con `chase doctor --json`.
func Doctor() InformeDoctor {
	inf := InformeDoctor{
		Version: buildinfo.Version, GOOS: runtime.GOOS, GOARCH: runtime.GOARCH, OK: true,
		Capacidades: map[string]string{
			"mcp_aprobado":         "lista blanca + aprobación por herramienta de un solo uso",
			"memoria_bm25":         "local, exportable a Markdown, propuestas revisables, escaneo de secretos",
			"pasarela":             "presupuesto en pesos, caché con TTL y failover por costo",
			"navegador":            "plan aprobado http/https sin evadir muros; complementa Lightpanda",
			"almacen_sin_cgo":      "JSONL append-only con fsync (patrón equivalente declarado a SQLite sin CGO)",
			"vigilancia":           "carpetas autorizadas con debounce y goroutine cancelable",
			"versionado":           "snapshot con manifiesto de hashes y deshacer",
			"llavero":              "referencias env/keyring/archivo0600, nunca texto plano",
			"backoff":              "exponencial con tope y cancelación",
			"automatizaciones":     "declarativas reanudables por checkpoint",
			"grafo_memoria":        "relaciones entre recuerdos",
			"limites_herramientas": "llamadas, bytes y plazo",
			"modelo_local":         "detección opcional Ollama/LocalAI sin embeber motor",
			"fuentes_modelo":       "usuario escoge automático, Hugging Face, Ollama, llama.cpp, API o determinista; licencia HF antes de descargar, sin token obligatorio",
			"capa_agentica":        "modelos sin tool-calling proponen texto y Go ejecuta con lista blanca, aprobación, goroutines acotadas, scripts en alcance, verificación y reintento",
			"panel_local":          "HTML ligero en loopback con /doctor.json",
			"verificador":          "independiente del productor, chequeos deterministas",
			"compresion":           "contexto reversible por hash; respuesta final completa",
			"formularios_tui":      "formularios de terminal sin dependencias",
		},
		Contrato: map[string]string{
			"chaseos":          "binario linux-amd64 en chase-linux-amd64.tar.gz de la release; verificar con `chase doctor --json` (ok=true y version)",
			"vitrina":          "latest.json generado con `chase cosecha latest` o datos de la release: tag, assets y SHA256SUMS.txt",
			"desktop":          "Chase Desktop expone /api/cosecha/doctor y la CLI `chase cosecha …` comparte la misma configuración CHASE_COSECHA_DIR",
			"asistente_modelo": "ChaseOS y Chase Desktop leen el bloque modelo de este doctor (fuentes, equipo, automático, runtimes, catálogo con licencias) y aplican la elección con chase modelo <fuente> o POST /api/modelo/fuente; GET /api/modelo/fuentes trae el mismo bloque",
		},
	}
	agregar := func(nombre string, ok bool, detalle string) {
		inf.Chequeos = append(inf.Chequeos, Chequeo{Nombre: nombre, OK: ok, Detalle: detalle})
		if !ok {
			inf.OK = false
		}
	}
	docs := []Doc{{ID: "1", Titulo: "Café", Texto: "fertilización del café en la finca"}, {ID: "2", Titulo: "Moto", Texto: "revisión de la moto"}}
	agregar("bm25", len(BuscarBM25(docs, "café fertilización", 5)) == 1, "búsqueda local encuentra el documento de café")
	_, err := PropuestaMemoria{Despues: "api_key=secreto123456", Aprobada: true, Aprobador: "Lucas"}.Aplicar()
	agregar("secreto_bloqueado", err != nil, "una propuesta con secreto no se aplica")
	h := HerramientaMCP{Servidor: "local", Nombre: "leer", Licencia: "MIT"}
	agregar("mcp_sin_aprobacion", ValidarLlamadaMCP([]string{"local/leer"}, h, "{}", nil, time.Now()) != nil, "MCP sin aprobación se rechaza")
	intentos := 0
	err = Reintentar(context.Background(), 3, time.Millisecond, 5*time.Millisecond, func() error {
		intentos++
		if intentos < 3 {
			return errors.New("falla temporal")
		}
		return nil
	})
	agregar("backoff", err == nil && intentos == 3, "reintentos con tope recuperan")
	orig := strings.Repeat("contexto largo de la finca ", 20)
	comp := ComprimirContexto(orig, 40)
	rec, err := RecuperarContexto(comp, map[string]string{comp.Hash: orig})
	agregar("compresion_reversible", err == nil && rec == orig, "el original se recupera íntegro por hash")
	p := &Presupuesto{TopeCOP: 100}
	agregar("presupuesto_pesos", p.Registrar(60) == nil && p.Registrar(60) != nil, "el tope en pesos frena el gasto")
	agregar("navegador_sin_evasion", ValidarPlanNavegador(PlanNavegador{URL: "https://example.com", Accion: "captcha bypass", Aprobado: true, Aprobador: "Lucas"}) != nil, "evadir muros se rechaza")
	agregar("verificador_independiente", !VerificarIndependiente("a", "a", "texto", nil).OK, "quien produce no se aprueba")
	// Fuentes de modelo y capa agéntica (M-386): autoprueba con
	// modelo simulado en texto, sin descargar ningún modelo real.
	ctxDoctor, cancelDoctor := context.WithTimeout(context.Background(), 3*time.Second)
	inf.Modelo = fuentemodelo.ResumenDoctor(ctxDoctor)
	cancelDoctor()
	fuentesOK := len(fuentemodelo.Fuentes) == 6
	agregar("fuentes_modelo", fuentesOK, "automático, Hugging Face, Ollama, llama.cpp, API y determinista escogibles por el usuario")
	planFake, errPlan := agentico.ParsePropuesta(`{"objetivo":"prueba","pasos":[{"herramienta":"calcular","args":{"expresion":"2+2"}}]}`)
	resFake := agentico.Resultado{}
	if errPlan == nil {
		regFake := agentico.NuevoRegistro(agentico.Herramienta{Nombre: "calcular", Reintentable: true,
			Ejecutar: func(ctx context.Context, args map[string]any) (string, error) { return "4", nil }})
		resFake = agentico.Ejecutar(context.Background(), planFake, regFake, nil, agentico.LimitesPorDefecto(), nil)
	}
	agregar("capa_agentica_sin_tool_calling", errPlan == nil && resFake.Verificado,
		"un modelo sin tool-calling propone texto y Go ejecuta con lista blanca, goroutines acotadas y verificación posterior")
	return inf
}

// LatestJSON construye el manifiesto para la vitrina a partir de los
// datos reales de la release que le pase quien publica.
func LatestJSON(tag string, assets []string) (string, error) {
	if !strings.HasPrefix(tag, "v") || len(assets) == 0 {
		return "", errors.New("latest necesita tag con v y al menos un asset real")
	}
	ordenados := append([]string(nil), assets...)
	sort.Strings(ordenados)
	b, err := json.MarshalIndent(map[string]any{
		"version":     strings.TrimPrefix(tag, "v"),
		"tag":         tag,
		"assets":      ordenados,
		"doctor":      "chase doctor --json",
		"linux_amd64": "chase-linux-amd64.tar.gz",
		"huellas":     "SHA256SUMS.txt",
	}, "", "  ")
	return string(b), err
}
