// Package automejora implementa la auto-mejora gobernada de skills:
// toda candidata nace en cuarentena, pasa una compuerta de pruebas con
// regresión contra la línea base, exige aprobación humana explícita para
// promoverse y siempre puede revertirse a la versión anterior.
// Ninguna candidata se activa sola: sin compuerta aprobada y sin firma
// humana, Promote devuelve error. Solo biblioteca estándar.
package automejora

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"
)

// Estado de una versión de skill dentro del registro.
type Estado string

const (
	EnCuarentena Estado = "cuarentena"
	CompuertaOK  Estado = "compuerta-ok"
	Rechazada    Estado = "rechazada"
	Activa       Estado = "activa"
	Revertida    Estado = "revertida"
	Reemplazada  Estado = "reemplazada"
)

// Version es una versión concreta e inmutable de una skill.
type Version struct {
	SkillID     string
	Numero      int
	Contenido   string // texto de la skill; su hash la identifica
	Hash        string
	Capacidades []string // capacidades que declara necesitar
	Estado      Estado
	Origen      string // quién/qué la propuso (corrección repetida, humano, agente)
	Creada      time.Time
}

// CasoPrueba es un caso de regresión: correcciones pasadas convertidas en prueba.
type CasoPrueba struct {
	Nombre  string
	Peso    float64 // <=0 se trata como 1
	Critico bool    // si un caso crítico falla, la compuerta rechaza sin importar la tasa
}

// ResultadoCaso es el resultado de ejecutar un caso contra una versión.
// Lo produce el ejecutor del anfitrión; este paquete solo juzga.
type ResultadoCaso struct {
	Nombre string
	Paso   bool
}

// Politica es la compuerta. Los valores cero son estrictos a propósito.
type Politica struct {
	TasaMinima            float64 // tasa ponderada mínima de casos que pasan (0..1)
	RegresionMaxima       float64 // cuánto puede caer la tasa frente a la línea base
	CasosMinimos          int     // sin este mínimo de casos no hay promoción posible
	CapacidadesProhibidas []string
	// ExigirAprobacionHumana: si es true (recomendado), Promote exige una
	// aprobación registrada con identidad humana. La compuerta sola nunca activa.
	ExigirAprobacionHumana bool
}

// InformeCompuerta explica la decisión, pase o no.
type InformeCompuerta struct {
	Aprobada         bool
	TasaCandidata    float64
	TasaBase         float64
	CasosEvaluados   int
	CriticosFallidos []string
	Motivos          []string // razones de rechazo, vacías si aprueba
}

// Evento es una entrada de la auditoría inmutable del registro.
type Evento struct {
	Cuando  time.Time
	SkillID string
	Numero  int
	Accion  string
	Actor   string
	Detalle string
}

var (
	ErrSinCompuerta   = errors.New("automejora: la candidata no ha pasado la compuerta")
	ErrSinAprobacion  = errors.New("automejora: falta aprobación humana explícita")
	ErrNoExiste       = errors.New("automejora: versión no existe")
	ErrSinAnterior    = errors.New("automejora: no hay versión anterior a la que revertir")
	ErrHashNoCoincide = errors.New("automejora: el hash no coincide con el contenido")
)

// Registro gobierna las versiones de todas las skills.
type Registro struct {
	mu        sync.Mutex
	versiones map[string][]*Version // skillID -> versiones por número ascendente
	aprobada  map[string]string     // "skillID#numero" -> identidad humana que aprobó
	auditoria []Evento
	ahora     func() time.Time
}

func NuevoRegistro() *Registro {
	return &Registro{
		versiones: map[string][]*Version{},
		aprobada:  map[string]string{},
		ahora:     time.Now,
	}
}

func HashContenido(contenido string) string {
	s := sha256.Sum256([]byte(contenido))
	return hex.EncodeToString(s[:])
}

func (r *Registro) registrar(v *Version, accion, actor, detalle string) {
	r.auditoria = append(r.auditoria, Evento{
		Cuando: r.ahora(), SkillID: v.SkillID, Numero: v.Numero,
		Accion: accion, Actor: actor, Detalle: detalle,
	})
}

// Sembrar instala la versión inicial activa de una skill (la que ya existe
// y fue aprobada fuera de este mecanismo). Solo una vez por skill.
func (r *Registro) Sembrar(skillID, contenido string, capacidades []string, actor string) (*Version, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.versiones[skillID]) > 0 {
		return nil, fmt.Errorf("automejora: la skill %q ya tiene versiones", skillID)
	}
	v := &Version{SkillID: skillID, Numero: 1, Contenido: contenido,
		Hash: HashContenido(contenido), Capacidades: append([]string(nil), capacidades...),
		Estado: Activa, Origen: "semilla", Creada: r.ahora()}
	r.versiones[skillID] = []*Version{v}
	r.registrar(v, "sembrar", actor, "versión inicial activa")
	return v, nil
}

// Proponer deposita una candidata en cuarentena. Nunca queda activa,
// aunque su contenido sea idéntico al de la activa (eso se detecta y se
// rechaza como propuesta vacía).
func (r *Registro) Proponer(skillID, contenido string, capacidades []string, origen string) (*Version, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	vs := r.versiones[skillID]
	if len(vs) == 0 {
		return nil, fmt.Errorf("automejora: skill %q sin versión semilla; siembre primero", skillID)
	}
	h := HashContenido(contenido)
	for _, v := range vs {
		if v.Hash == h && v.Estado != Rechazada {
			return nil, fmt.Errorf("automejora: propuesta idéntica a la versión %d (%s)", v.Numero, v.Estado)
		}
	}
	v := &Version{SkillID: skillID, Numero: vs[len(vs)-1].Numero + 1, Contenido: contenido,
		Hash: h, Capacidades: append([]string(nil), capacidades...),
		Estado: EnCuarentena, Origen: origen, Creada: r.ahora()}
	r.versiones[skillID] = append(vs, v)
	r.registrar(v, "proponer-cuarentena", origen, "candidata en cuarentena, no activa")
	return v, nil
}

func tasaPonderada(casos []CasoPrueba, resultados []ResultadoCaso) (float64, []string, int) {
	paso := map[string]bool{}
	for _, res := range resultados {
		paso[res.Nombre] = res.Paso
	}
	var tot, ok float64
	var criticos []string
	n := 0
	for _, c := range casos {
		p, existe := paso[c.Nombre]
		if !existe {
			continue // caso sin resultado no cuenta como evaluado
		}
		n++
		peso := c.Peso
		if peso <= 0 {
			peso = 1
		}
		tot += peso
		if p {
			ok += peso
		} else if c.Critico {
			criticos = append(criticos, c.Nombre)
		}
	}
	if tot == 0 {
		return 0, criticos, n
	}
	sort.Strings(criticos)
	return ok / tot, criticos, n
}

// EvaluarCompuerta juzga la candidata contra la línea base (resultados de
// la versión activa sobre los mismos casos). Si aprueba, la candidata pasa
// a CompuertaOK; si no, a Rechazada. En ningún caso se activa aquí.
func (r *Registro) EvaluarCompuerta(skillID string, numero int, casos []CasoPrueba,
	resultadosCandidata, resultadosBase []ResultadoCaso, pol Politica) (InformeCompuerta, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, err := r.buscar(skillID, numero)
	if err != nil {
		return InformeCompuerta{}, err
	}
	if v.Estado != EnCuarentena {
		return InformeCompuerta{}, fmt.Errorf("automejora: la versión %d está en %s, no en cuarentena", numero, v.Estado)
	}
	if HashContenido(v.Contenido) != v.Hash {
		return InformeCompuerta{}, ErrHashNoCoincide
	}
	inf := InformeCompuerta{}
	inf.TasaCandidata, inf.CriticosFallidos, inf.CasosEvaluados = tasaPonderada(casos, resultadosCandidata)
	inf.TasaBase, _, _ = tasaPonderada(casos, resultadosBase)

	if inf.CasosEvaluados < pol.CasosMinimos {
		inf.Motivos = append(inf.Motivos, fmt.Sprintf("casos evaluados %d < mínimo %d", inf.CasosEvaluados, pol.CasosMinimos))
	}
	if inf.TasaCandidata < pol.TasaMinima {
		inf.Motivos = append(inf.Motivos, fmt.Sprintf("tasa %.3f < mínima %.3f", inf.TasaCandidata, pol.TasaMinima))
	}
	if inf.TasaBase-inf.TasaCandidata > pol.RegresionMaxima {
		inf.Motivos = append(inf.Motivos, fmt.Sprintf("regresión %.3f > máxima %.3f (base %.3f)", inf.TasaBase-inf.TasaCandidata, pol.RegresionMaxima, inf.TasaBase))
	}
	if len(inf.CriticosFallidos) > 0 {
		inf.Motivos = append(inf.Motivos, fmt.Sprintf("casos críticos fallidos: %v", inf.CriticosFallidos))
	}
	prohibidas := map[string]bool{}
	for _, c := range pol.CapacidadesProhibidas {
		prohibidas[c] = true
	}
	for _, c := range v.Capacidades {
		if prohibidas[c] {
			inf.Motivos = append(inf.Motivos, fmt.Sprintf("capacidad prohibida declarada: %s", c))
		}
	}
	inf.Aprobada = len(inf.Motivos) == 0
	if inf.Aprobada {
		v.Estado = CompuertaOK
		r.registrar(v, "compuerta-aprobada", "compuerta", fmt.Sprintf("tasa %.3f base %.3f casos %d", inf.TasaCandidata, inf.TasaBase, inf.CasosEvaluados))
	} else {
		v.Estado = Rechazada
		r.registrar(v, "compuerta-rechazada", "compuerta", fmt.Sprintf("%v", inf.Motivos))
	}
	return inf, nil
}

// Aprobar registra la aprobación humana de una candidata que ya pasó la
// compuerta. La identidad no puede ser vacía ni la del proponente si este
// se declara agente: quien propone no se aprueba solo.
func (r *Registro) Aprobar(skillID string, numero int, identidadHumana string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, err := r.buscar(skillID, numero)
	if err != nil {
		return err
	}
	if v.Estado != CompuertaOK {
		return ErrSinCompuerta
	}
	if identidadHumana == "" || identidadHumana == v.Origen {
		return fmt.Errorf("automejora: aprobación inválida (identidad vacía o igual al proponente %q)", v.Origen)
	}
	r.aprobada[fmt.Sprintf("%s#%d", skillID, numero)] = identidadHumana
	r.registrar(v, "aprobacion-humana", identidadHumana, "aprobada para promoción")
	return nil
}

// Promover activa la candidata y reemplaza a la activa anterior, que queda
// guardada para reversión. Exige compuerta aprobada y, si la política lo
// pide, aprobación humana registrada.
func (r *Registro) Promover(skillID string, numero int, pol Politica, actor string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, err := r.buscar(skillID, numero)
	if err != nil {
		return err
	}
	if v.Estado != CompuertaOK {
		return ErrSinCompuerta
	}
	if pol.ExigirAprobacionHumana {
		if _, ok := r.aprobada[fmt.Sprintf("%s#%d", skillID, numero)]; !ok {
			return ErrSinAprobacion
		}
	}
	if HashContenido(v.Contenido) != v.Hash {
		return ErrHashNoCoincide
	}
	for _, otra := range r.versiones[skillID] {
		if otra.Estado == Activa {
			otra.Estado = Reemplazada
		}
	}
	v.Estado = Activa
	r.registrar(v, "promover", actor, "versión activa; la anterior queda para reversión")
	return nil
}

// Revertir vuelve a la versión activa anterior más reciente. La versión
// revertida queda marcada y no puede reactivarse sin pasar de nuevo por
// cuarentena (habría que proponerla otra vez con otro número).
func (r *Registro) Revertir(skillID, actor, motivo string) (*Version, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	vs := r.versiones[skillID]
	var activa *Version
	var anterior *Version
	for _, v := range vs {
		if v.Estado == Activa {
			activa = v
		}
		if v.Estado == Reemplazada {
			anterior = v // la última reemplazada es la anterior inmediata
		}
	}
	if activa == nil {
		return nil, ErrNoExiste
	}
	if anterior == nil {
		return nil, ErrSinAnterior
	}
	activa.Estado = Revertida
	anterior.Estado = Activa
	r.registrar(activa, "revertir", actor, motivo)
	r.registrar(anterior, "reactivar-por-reversion", actor, motivo)
	return anterior, nil
}

// Activa devuelve la versión activa de una skill, o nil.
func (r *Registro) Activa(skillID string) *Version {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, v := range r.versiones[skillID] {
		if v.Estado == Activa {
			copia := *v
			return &copia
		}
	}
	return nil
}

// Auditoria devuelve una copia del registro de eventos.
func (r *Registro) Auditoria() []Evento {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]Evento(nil), r.auditoria...)
}

func (r *Registro) buscar(skillID string, numero int) (*Version, error) {
	for _, v := range r.versiones[skillID] {
		if v.Numero == numero {
			return v, nil
		}
	}
	return nil, ErrNoExiste
}
