// Package d51d100 implementa los núcleos deterministas (0 tokens) de
// las ideas D51-D100 de Chase Desktop que aún no existían como pieza
// reutilizable: perfiles de modelo, presupuesto en dinero con tope
// duro, caché semántica con invalidación por fuente, comparador de
// modelos, degradación declarada, voz/multimodal, compartir con
// alcance y revocación, nativo/offline y confianza/accesibilidad.
//
// Todo es stdlib y puro o con efectos acotados a archivos que el
// llamador nombra: nada gasta, nada sale a red, ninguna clave se
// crea ni se guarda aquí. La UI de escritorio lo expone vía
// internal/desktop (d51d100.go); el cableado en el mux principal es
// una línea que integra el coordinador (ver PARCHE.md del tramo).
package d51d100

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
)

// ---------- D51: perfiles de modelo por tarea ----------

// PerfilModelo es el perfil visible en el selector del chat. No
// guarda claves: solo nombra proveedor/modelo y el presupuesto de
// tokens que internal/budget ya conoce (frecuente/abierto/profundo).
type PerfilModelo struct {
	Nombre            string  `json:"nombre"` // Rápido|Equilibrado|Profundo|Local
	Proveedor         string  `json:"proveedor"`
	Modelo            string  `json:"modelo"`
	Local             bool    `json:"local"`
	ContextoTokens    int     `json:"contexto_tokens"`
	LatenciaEstMs     int     `json:"latencia_est_ms"`
	CostoPor1kUSD     float64 `json:"costo_por_1k_usd"`
	PerfilPresupuesto string  `json:"perfil_presupuesto"`
}

// PerfilesBase devuelve los cuatro perfiles de D51 con valores por
// defecto declarados; el llamador los rellena con el proveedor real.
func PerfilesBase(proveedor, modeloBarato, modeloFuerte, modeloLocal string) []PerfilModelo {
	return []PerfilModelo{
		{Nombre: "Rápido", Proveedor: proveedor, Modelo: modeloBarato, ContextoTokens: 32000, LatenciaEstMs: 800, PerfilPresupuesto: "frecuente"},
		{Nombre: "Equilibrado", Proveedor: proveedor, Modelo: modeloBarato, ContextoTokens: 128000, LatenciaEstMs: 2000, PerfilPresupuesto: "abierto"},
		{Nombre: "Profundo", Proveedor: proveedor, Modelo: modeloFuerte, ContextoTokens: 200000, LatenciaEstMs: 6000, PerfilPresupuesto: "profundo"},
		{Nombre: "Local", Proveedor: "local", Modelo: modeloLocal, Local: true, ContextoTokens: 8192, LatenciaEstMs: 3000, CostoPor1kUSD: 0, PerfilPresupuesto: "abierto"},
	}
}

// EstimarCostoUSD estima el costo de un turno antes de gastar.
func (p PerfilModelo) EstimarCostoUSD(tokensEntrada, tokensSalida int) float64 {
	if p.Local {
		return 0
	}
	return float64(tokensEntrada+tokensSalida) / 1000.0 * p.CostoPor1kUSD
}

// ---------- D54: presupuesto en dinero con topes que frenan ----------

// PresupuestoUSD lleva gasto por sesión, día y mes con aviso al 80 %
// y tope duro. Complementa el ledger de tokens de internal/budget:
// aquí el límite es dinero, que es lo que el dueño siente.
type PresupuestoUSD struct {
	mu          sync.Mutex
	TopeSesion  float64
	TopeDia     float64
	TopeMes     float64
	gastoSesion float64
	porDia      map[string]float64 // 2006-01-02 -> USD
	porModelo   map[string]float64
	porTarea    map[string]float64
	ahora       func() time.Time
}

func NuevoPresupuestoUSD(topeSesion, topeDia, topeMes float64) *PresupuestoUSD {
	return &PresupuestoUSD{TopeSesion: topeSesion, TopeDia: topeDia, TopeMes: topeMes,
		porDia: map[string]float64{}, porModelo: map[string]float64{}, porTarea: map[string]float64{},
		ahora: time.Now}
}

// VeredictoPresupuesto es la decisión previa a gastar.
type VeredictoPresupuesto struct {
	Permitido bool    `json:"permitido"`
	Aviso80   bool    `json:"aviso_80"`
	Motivo    string  `json:"motivo"`
	Gastado   float64 `json:"gastado_dia"`
	Tope      float64 `json:"tope_dia"`
}

// Autorizar decide si un gasto estimado cabe. Tope <= 0 = sin tope
// en ese nivel. Falla cerrado: si no cabe, no se gasta.
func (p *PresupuestoUSD) Autorizar(estimado float64) VeredictoPresupuesto {
	p.mu.Lock()
	defer p.mu.Unlock()
	hoy := p.ahora().Format("2006-01-02")
	dia := p.porDia[hoy]
	mes := 0.0
	prefijo := p.ahora().Format("2006-01")
	for d, v := range p.porDia {
		if strings.HasPrefix(d, prefijo) {
			mes += v
		}
	}
	v := VeredictoPresupuesto{Permitido: true, Gastado: dia, Tope: p.TopeDia}
	niveles := []struct {
		nombre string
		usado  float64
		tope   float64
	}{{"sesión", p.gastoSesion, p.TopeSesion}, {"día", dia, p.TopeDia}, {"mes", mes, p.TopeMes}}
	for _, n := range niveles {
		if n.tope <= 0 {
			continue
		}
		if n.usado+estimado > n.tope {
			v.Permitido = false
			v.Motivo = fmt.Sprintf("tope de %s alcanzado: US$%.4f de US$%.2f; no gasto sin tu palabra", n.nombre, n.usado, n.tope)
			return v
		}
		if n.usado+estimado >= 0.8*n.tope {
			v.Aviso80 = true
			v.Motivo = fmt.Sprintf("vas en el 80%% o más del tope de %s (US$%.4f de US$%.2f)", n.nombre, n.usado+estimado, n.tope)
		}
	}
	return v
}

// Registrar asienta el gasto real con desglose por modelo y tarea.
func (p *PresupuestoUSD) Registrar(modelo, tarea string, usd float64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.gastoSesion += usd
	p.porDia[p.ahora().Format("2006-01-02")] += usd
	p.porModelo[modelo] += usd
	p.porTarea[tarea] += usd
}

// Desglose devuelve copias ordenables del gasto por modelo y tarea.
func (p *PresupuestoUSD) Desglose() (porModelo, porTarea map[string]float64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	porModelo = map[string]float64{}
	porTarea = map[string]float64{}
	for k, v := range p.porModelo {
		porModelo[k] = v
	}
	for k, v := range p.porTarea {
		porTarea[k] = v
	}
	return
}

// ---------- D52: enrutador costo-calidad explicado ----------

// Ruta es el nivel elegido para un turno, con su porqué auditable.
type Ruta struct {
	Nivel  string `json:"nivel"` // herramienta|local|barata|premium
	Motivo string `json:"motivo"`
}

// Enrutar decide herramienta > local > barata > premium. La
// escalación por dificultad ya vive en internal/model; esto es la
// puerta previa: si una herramienta determinista resuelve, el modelo
// ni se llama.
func Enrutar(herramientaResuelve, hayLocal bool, complejidad int, confianzaLocal float64) Ruta {
	switch {
	case herramientaResuelve:
		return Ruta{"herramienta", "una herramienta local determinista resuelve: 0 tokens"}
	case hayLocal && complejidad <= 3 && confianzaLocal >= 0.7:
		return Ruta{"local", "complejidad baja y modelo local con confianza suficiente: nada sale del equipo"}
	case complejidad <= 6:
		return Ruta{"barata", "complejidad media: API barata primero, escalar solo si la verificación falla"}
	default:
		return Ruta{"premium", "complejidad alta declarada: modelo fuerte, con presupuesto comprobado antes"}
	}
}

// ---------- D56: caché semántica con invalidación por fuente ----------

type entradaCache struct {
	tokens     map[string]bool
	respuesta  string
	huellaSrc  string
	tokensResp int
}

// CacheSemantica reutiliza respuestas a preguntas equivalentes
// (similitud de conjuntos de palabras) solo si la huella de la
// fuente no cambió. Cuenta los tokens ahorrados.
type CacheSemantica struct {
	mu           sync.Mutex
	entradas     []entradaCache
	Umbral       float64 // Jaccard mínimo, defecto 0.8
	AhorroTokens int
	Aciertos     int
}

func palabras(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	}) {
		out[w] = true
	}
	return out
}

func jaccard(a, b map[string]bool) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	inter := 0
	for w := range a {
		if b[w] {
			inter++
		}
	}
	return float64(inter) / float64(len(a)+len(b)-inter)
}

// HuellaFuente es el SHA-256 del contenido fuente: si el documento
// cambia, la respuesta vieja no se sirve.
func HuellaFuente(contenido string) string {
	h := sha256.Sum256([]byte(contenido))
	return hex.EncodeToString(h[:])
}

func (c *CacheSemantica) Guardar(pregunta, respuesta, huellaSrc string, tokensRespuesta int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entradas = append(c.entradas, entradaCache{palabras(pregunta), respuesta, huellaSrc, tokensRespuesta})
}

// Buscar devuelve la respuesta reutilizable y si hubo acierto.
func (c *CacheSemantica) Buscar(pregunta, huellaSrc string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	umbral := c.Umbral
	if umbral <= 0 {
		umbral = 0.8
	}
	q := palabras(pregunta)
	mejor, mejorSim := -1, 0.0
	for i, e := range c.entradas {
		if e.huellaSrc != huellaSrc {
			continue // fuente cambiada: nunca servir lo viejo
		}
		if s := jaccard(q, e.tokens); s > mejorSim {
			mejor, mejorSim = i, s
		}
	}
	if mejor >= 0 && mejorSim >= umbral {
		c.Aciertos++
		c.AhorroTokens += c.entradas[mejor].tokensResp
		return c.entradas[mejor].respuesta, true
	}
	return "", false
}

// ---------- D57: fragmentos relevantes bajo presupuesto ----------

// EstimarTokens aproxima tokens (runas/3.5, redondeo hacia arriba),
// igual criterio conservador que internal/budget.
func EstimarTokens(s string) int {
	n := len([]rune(s))
	if n == 0 {
		return 0
	}
	return (n*2 + 6) / 7
}

// FragmentosRelevantes elige los párrafos más relevantes para la
// pregunta sin pasar del presupuesto de tokens, en orden original.
func FragmentosRelevantes(documento, pregunta string, presupuestoTokens int) (elegidos []string, tokensUsados int) {
	q := palabras(pregunta)
	type frag struct {
		idx, score, tokens int
		texto              string
	}
	var frags []frag
	for i, p := range strings.Split(documento, "\n\n") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		score := 0
		for w := range palabras(p) {
			if q[w] {
				score++
			}
		}
		frags = append(frags, frag{i, score, EstimarTokens(p), p})
	}
	orden := append([]frag(nil), frags...)
	sort.SliceStable(orden, func(i, j int) bool { return orden[i].score > orden[j].score })
	sel := map[int]bool{}
	for _, f := range orden {
		if f.score == 0 {
			break
		}
		if tokensUsados+f.tokens > presupuestoTokens {
			continue
		}
		sel[f.idx] = true
		tokensUsados += f.tokens
	}
	for _, f := range frags {
		if sel[f.idx] {
			elegidos = append(elegidos, f.texto)
		}
	}
	return
}

// ---------- D58: comparador de modelos en la misma tarea ----------

// ResultadoModelo es una corrida comparable.
type ResultadoModelo struct {
	Modelo    string  `json:"modelo"`
	Respuesta string  `json:"respuesta"`
	Exito     bool    `json:"exito"`
	CostoUSD  float64 `json:"costo_usd"`
	Ms        int64   `json:"ms"`
	Evidencia string  `json:"evidencia"`
}

// CompararModelos ordena por éxito, luego costo, luego tiempo, y
// declara el costo total del comparador (comparar también cuesta).
func CompararModelos(rs []ResultadoModelo) (orden []ResultadoModelo, costoTotal float64, ganador string) {
	orden = append([]ResultadoModelo(nil), rs...)
	for _, r := range rs {
		costoTotal += r.CostoUSD
	}
	sort.SliceStable(orden, func(i, j int) bool {
		if orden[i].Exito != orden[j].Exito {
			return orden[i].Exito
		}
		if orden[i].CostoUSD != orden[j].CostoUSD {
			return orden[i].CostoUSD < orden[j].CostoUSD
		}
		return orden[i].Ms < orden[j].Ms
	})
	if len(orden) > 0 && orden[0].Exito {
		ganador = orden[0].Modelo
	}
	return
}

// ---------- D59: degradación elegante declarada ----------

// Degradacion declara qué sigue y qué baja sin red o sin saldo.
type Degradacion struct {
	Modo       string   `json:"modo"` // normal|local|determinista
	Sigue      []string `json:"sigue"`
	Baja       []string `json:"baja"`
	Pendientes []string `json:"pendientes"`
}

func Degradar(hayRed, haySaldo, hayLocal bool, pendientes []string) Degradacion {
	d := Degradacion{Pendientes: pendientes}
	switch {
	case hayRed && haySaldo:
		d.Modo = "normal"
		d.Sigue = []string{"herramientas locales", "modelo local", "API"}
	case hayLocal:
		d.Modo = "local"
		d.Sigue = []string{"herramientas locales", "modelo local", "memoria y búsqueda locales", "transcripción local si está instalada"}
		if !hayRed {
			d.Baja = append(d.Baja, "API y búsqueda web (sin red)")
		}
		if !haySaldo {
			d.Baja = append(d.Baja, "API (presupuesto agotado: no gasto sin tu palabra)")
		}
	default:
		d.Modo = "determinista"
		d.Sigue = []string{"herramientas locales", "memoria y búsqueda locales", "archivos y notas"}
		d.Baja = []string{"modelo (sin red/saldo y sin modelo local)", "búsqueda web"}
	}
	return d
}

// ---------- D60: costo por tarea exitosa, exportable por proyecto ----------

// TareaCosto es una tarea completada o intentada.
type TareaCosto struct {
	Proyecto string
	Tarea    string
	Modelo   string
	Exito    bool
	CostoUSD float64
	Segundos float64
}

// InformeCostoPorExitoCSV agrupa por proyecto: costo total, éxitos y
// costo por éxito (no por intento). CSV listo para Excel.
func InformeCostoPorExitoCSV(tareas []TareaCosto) string {
	type agg struct {
		costo    float64
		exitos   int
		intentos int
		seg      float64
	}
	por := map[string]*agg{}
	var orden []string
	for _, t := range tareas {
		a, ok := por[t.Proyecto]
		if !ok {
			a = &agg{}
			por[t.Proyecto] = a
			orden = append(orden, t.Proyecto)
		}
		a.costo += t.CostoUSD
		a.intentos++
		a.seg += t.Segundos
		if t.Exito {
			a.exitos++
		}
	}
	sort.Strings(orden)
	var b strings.Builder
	w := csv.NewWriter(&b)
	_ = w.Write([]string{"proyecto", "intentos", "exitos", "costo_total_usd", "costo_por_exito_usd", "segundos"})
	for _, p := range orden {
		a := por[p]
		porExito := ""
		if a.exitos > 0 {
			porExito = fmt.Sprintf("%.6f", a.costo/float64(a.exitos))
		}
		_ = w.Write([]string{p, fmt.Sprint(a.intentos), fmt.Sprint(a.exitos),
			fmt.Sprintf("%.6f", a.costo), porExito, fmt.Sprintf("%.1f", a.seg)})
	}
	w.Flush()
	return b.String()
}
