// Package contratos define los contratos con interlocks para las cuatro
// capacidades físicas/sensibles de la oleada 9: dron y sensores, uso de
// computador en sandbox, modelo local multimodal y riego físico.
//
// El patrón es general: inspección de techos o cultivos, riego de un
// parque o un cafetal, archivos de oficina, datos médicos o legales.
// Alcance estricto y declarado: SOLO diseño de compuertas, permisos,
// parada manual y simulación. Este paquete no puede actuar en el mundo
// real: el único actuador que existe es el simulado, y ActuadorReal
// devuelve siempre error. Llevar cualquiera de estos contratos a hardware
// real exige decisión expresa, calibración y hardware que aquí no hay.
//
// Reglas que el código impone, no sugiere:
//   - Todo plan nace propuesto; sin simulación aprobada no hay aprobación.
//   - La aprobación es humana, con identidad, alcance ligado al hash del
//     plan y vencimiento. Vencida o de otro plan: no sirve.
//   - Los interlocks se evalúan contra una foto del entorno; si uno falla,
//     no se ejecuta ni en simulación.
//   - La parada manual es un pestillo: una vez accionada, nada corre hasta
//     que un humano la rearme explícitamente.
//   - Todo queda en auditoría.
//
// Solo biblioteca estándar.
package contratos

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// Dominio del contrato.
type Dominio string

const (
	DronSensores          Dominio = "dron-sensores"
	ComputadorSandbox     Dominio = "computador-sandbox"
	ModeloLocalMultimodal Dominio = "modelo-local-multimodal"
	RiegoFisico           Dominio = "riego-fisico"
)

// Plan de acción propuesto. Pasos son descripciones; en simulación se
// recorren sin efecto externo.
type Plan struct {
	ID          string
	Dominio     Dominio
	Descripcion string
	Pasos       []string
	// Límites del plan (según dominio)
	DuracionMaxSeg   int
	VolumenMaxLitros float64 // riego
	AlturaMaxM       float64 // dron
	PropuestoPor     string
}

// Hash liga la aprobación a este plan exacto.
func (p Plan) Hash() string {
	s := sha256.Sum256([]byte(strings.Join([]string{
		p.ID, string(p.Dominio), p.Descripcion, strings.Join(p.Pasos, "\x00"),
		fmt.Sprint(p.DuracionMaxSeg, p.VolumenMaxLitros, p.AlturaMaxM),
	}, "\x00")))
	return hex.EncodeToString(s[:])
}

// Entorno es la foto del mundo contra la que se evalúan los interlocks.
// Los campos que no aplican a un dominio se ignoran según su política.
type Entorno struct {
	// Comunes
	OperadorPresente bool
	ParadaManual     bool // pestillo accionado
	// Dron/sensores
	BateriaPct     float64
	VientoMS       float64
	LluviaMMHora   float64
	DentroGeocerca bool
	SensorEdadSeg  float64 // edad de la lectura más vieja usada
	// Computador sandbox
	SandboxAislado bool // sin red ni disco del anfitrión
	SoloLectura    bool
	// Modelo local
	ModeloLocalVerificado bool // hash del modelo verificado en el equipo
	RedDesactivada        bool
	DatosSensibles        bool
	// Riego
	HumedadSueloPct  float64
	NivelTanquePct   float64
	LluviaPrevistaMM float64
	PresionBar       float64
}

// Politica de interlocks por dominio: umbrales explícitos.
type Politica struct {
	Dominio                Dominio
	ExigirOperador         bool
	BateriaMinPct          float64
	VientoMaxMS            float64
	LluviaMaxMMHora        float64
	ExigirGeocerca         bool
	SensorEdadMaxSeg       float64
	ExigirSandboxAislado   bool
	ExigirSoloLectura      bool
	ExigirModeloLocal      bool
	ExigirSinRedSiSensible bool
	HumedadMaxParaRegar    float64 // no regar si ya está húmedo
	TanqueMinPct           float64
	LluviaPrevistaMaxMM    float64 // no regar si viene lluvia
	PresionMinBar          float64
	PresionMaxBar          float64
	DuracionMaxSeg         int
	VolumenMaxLitros       float64
	AlturaMaxM             float64
	AprobacionVigencia     time.Duration
}

// Politicas predefinidas conservadoras. Ajustarlas es decisión humana
// registrada, no un detalle de implementación.
func PoliticaDron() Politica {
	return Politica{Dominio: DronSensores, ExigirOperador: true,
		BateriaMinPct: 40, VientoMaxMS: 8, LluviaMaxMMHora: 0,
		ExigirGeocerca: true, SensorEdadMaxSeg: 30,
		DuracionMaxSeg: 1200, AlturaMaxM: 60,
		AprobacionVigencia: 30 * time.Minute}
}

func PoliticaSandbox() Politica {
	return Politica{Dominio: ComputadorSandbox, ExigirOperador: true,
		ExigirSandboxAislado: true, ExigirSoloLectura: true,
		DuracionMaxSeg: 1800, AprobacionVigencia: time.Hour}
}

func PoliticaModeloLocal() Politica {
	return Politica{Dominio: ModeloLocalMultimodal, ExigirOperador: false,
		ExigirModeloLocal: true, ExigirSinRedSiSensible: true,
		DuracionMaxSeg: 600, AprobacionVigencia: 24 * time.Hour}
}

func PoliticaRiego() Politica {
	return Politica{Dominio: RiegoFisico, ExigirOperador: true,
		SensorEdadMaxSeg: 300, HumedadMaxParaRegar: 70, TanqueMinPct: 15,
		LluviaPrevistaMaxMM: 5, PresionMinBar: 1, PresionMaxBar: 4,
		DuracionMaxSeg: 3600, VolumenMaxLitros: 2000,
		AprobacionVigencia: 2 * time.Hour}
}

// Decision de evaluar interlocks.
type Decision struct {
	Permitido bool
	Fallos    []string // interlocks que fallaron, en lenguaje llano
}

// EvaluarInterlocks es pura: plan + entorno + política -> decisión.
func EvaluarInterlocks(p Plan, e Entorno, pol Politica) Decision {
	var fallos []string
	agregar := func(cond bool, mensaje string) {
		if !cond {
			fallos = append(fallos, mensaje)
		}
	}
	if p.Dominio != pol.Dominio {
		fallos = append(fallos, fmt.Sprintf("el plan es de %s y la política de %s", p.Dominio, pol.Dominio))
	}
	agregar(!e.ParadaManual, "parada manual accionada (pestillo): nada corre hasta rearme humano")
	if pol.ExigirOperador {
		agregar(e.OperadorPresente, "operador humano no presente")
	}
	if pol.DuracionMaxSeg > 0 {
		agregar(p.DuracionMaxSeg > 0 && p.DuracionMaxSeg <= pol.DuracionMaxSeg,
			fmt.Sprintf("duración del plan %ds fuera de (0,%d]", p.DuracionMaxSeg, pol.DuracionMaxSeg))
	}
	switch pol.Dominio {
	case DronSensores:
		agregar(e.BateriaPct >= pol.BateriaMinPct, fmt.Sprintf("batería %.0f%% < mínima %.0f%%", e.BateriaPct, pol.BateriaMinPct))
		agregar(e.VientoMS <= pol.VientoMaxMS, fmt.Sprintf("viento %.1f m/s > máximo %.1f", e.VientoMS, pol.VientoMaxMS))
		agregar(e.LluviaMMHora <= pol.LluviaMaxMMHora, fmt.Sprintf("lluvia %.1f mm/h > máxima %.1f", e.LluviaMMHora, pol.LluviaMaxMMHora))
		if pol.ExigirGeocerca {
			agregar(e.DentroGeocerca, "fuera de la geocerca autorizada")
		}
		agregar(e.SensorEdadSeg <= pol.SensorEdadMaxSeg, fmt.Sprintf("sensores viejos: %.0fs > %.0fs", e.SensorEdadSeg, pol.SensorEdadMaxSeg))
		if pol.AlturaMaxM > 0 {
			agregar(p.AlturaMaxM > 0 && p.AlturaMaxM <= pol.AlturaMaxM,
				fmt.Sprintf("altura del plan %.0fm fuera de (0,%.0f]", p.AlturaMaxM, pol.AlturaMaxM))
		}
	case ComputadorSandbox:
		if pol.ExigirSandboxAislado {
			agregar(e.SandboxAislado, "sandbox no aislado (red o disco del anfitrión accesibles)")
		}
		if pol.ExigirSoloLectura {
			agregar(e.SoloLectura, "el sandbox no está en solo lectura")
		}
	case ModeloLocalMultimodal:
		if pol.ExigirModeloLocal {
			agregar(e.ModeloLocalVerificado, "modelo local no verificado por hash en el equipo")
		}
		if pol.ExigirSinRedSiSensible && e.DatosSensibles {
			agregar(e.RedDesactivada, "datos sensibles con red activa: el modelo local pierde su sentido")
		}
	case RiegoFisico:
		agregar(e.SensorEdadSeg <= pol.SensorEdadMaxSeg, fmt.Sprintf("sensor de humedad viejo: %.0fs > %.0fs", e.SensorEdadSeg, pol.SensorEdadMaxSeg))
		agregar(e.HumedadSueloPct < pol.HumedadMaxParaRegar, fmt.Sprintf("suelo ya húmedo: %.0f%% >= %.0f%%", e.HumedadSueloPct, pol.HumedadMaxParaRegar))
		agregar(e.NivelTanquePct >= pol.TanqueMinPct, fmt.Sprintf("tanque %.0f%% < mínimo %.0f%%", e.NivelTanquePct, pol.TanqueMinPct))
		agregar(e.LluviaPrevistaMM <= pol.LluviaPrevistaMaxMM, fmt.Sprintf("lluvia prevista %.1fmm > %.1fmm: no regar", e.LluviaPrevistaMM, pol.LluviaPrevistaMaxMM))
		agregar(e.PresionBar >= pol.PresionMinBar && e.PresionBar <= pol.PresionMaxBar,
			fmt.Sprintf("presión %.1f bar fuera de [%.1f,%.1f]", e.PresionBar, pol.PresionMinBar, pol.PresionMaxBar))
		if pol.VolumenMaxLitros > 0 {
			agregar(p.VolumenMaxLitros > 0 && p.VolumenMaxLitros <= pol.VolumenMaxLitros,
				fmt.Sprintf("volumen del plan %.0fL fuera de (0,%.0f]", p.VolumenMaxLitros, pol.VolumenMaxLitros))
		}
	}
	sort.Strings(fallos)
	return Decision{Permitido: len(fallos) == 0, Fallos: fallos}
}

// Estado del contrato.
type Estado string

const (
	Propuesto    Estado = "propuesto"
	Simulado     Estado = "simulado-ok"
	Aprobado     Estado = "aprobado"
	EjecutadoSim Estado = "ejecutado-simulado"
	Abortado     Estado = "abortado"
	Rechazado    Estado = "rechazado"
)

// Evento de auditoría.
type Evento struct {
	Cuando  time.Time
	PlanID  string
	Accion  string
	Actor   string
	Detalle string
}

var (
	ErrActuacionReal = errors.New("contratos: actuación real prohibida en este paquete; solo simulación. Hardware real exige decisión, calibración y otro código revisado")
	ErrSinSimulacion = errors.New("contratos: sin simulación aprobada no hay aprobación")
	ErrSinAprobacion = errors.New("contratos: falta aprobación humana vigente ligada a este plan")
	ErrParadaManual  = errors.New("contratos: parada manual accionada")
)

// Contrato gobierna un plan de principio a fin (en simulación).
type Contrato struct {
	mu              sync.Mutex
	Plan            Plan
	Politica        Politica
	Estado          Estado
	aprobadoPor     string
	aprobadoHash    string
	aprobadoHasta   time.Time
	paradaManual    bool
	auditoria       []Evento
	ahora           func() time.Time
	TrazaSimulacion []string
}

func NuevoContrato(p Plan, pol Politica) (*Contrato, error) {
	if p.ID == "" || len(p.Pasos) == 0 {
		return nil, errors.New("contratos: plan sin ID o sin pasos")
	}
	if p.Dominio != pol.Dominio {
		return nil, fmt.Errorf("contratos: dominio del plan %s != política %s", p.Dominio, pol.Dominio)
	}
	c := &Contrato{Plan: p, Politica: pol, Estado: Propuesto, ahora: time.Now}
	c.registrar("proponer", p.PropuestoPor, p.Descripcion)
	return c, nil
}

func (c *Contrato) registrar(accion, actor, detalle string) {
	c.auditoria = append(c.auditoria, Evento{Cuando: c.ahora(), PlanID: c.Plan.ID,
		Accion: accion, Actor: actor, Detalle: detalle})
}

// AccionarParadaManual pone el pestillo. Cualquiera puede parar; solo un
// humano identificado puede rearmar.
func (c *Contrato) AccionarParadaManual(actor string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.paradaManual = true
	if c.Estado != EjecutadoSim {
		c.Estado = Abortado
	}
	c.registrar("parada-manual", actor, "pestillo accionado")
}

func (c *Contrato) RearmarParadaManual(identidadHumana string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if identidadHumana == "" {
		return errors.New("contratos: rearmar exige identidad humana")
	}
	c.paradaManual = false
	if c.Estado == Abortado {
		c.Estado = Propuesto // vuelve a empezar: simulación y aprobación de nuevo
		c.aprobadoPor = ""
	}
	c.registrar("rearme-parada-manual", identidadHumana, "pestillo rearmado; el plan vuelve a propuesto")
	return nil
}

// Simular evalúa interlocks y recorre los pasos sin efecto externo.
// Solo si todo pasa el contrato queda listo para aprobación.
func (c *Contrato) Simular(e Entorno, actor string) Decision {
	c.mu.Lock()
	defer c.mu.Unlock()
	e.ParadaManual = e.ParadaManual || c.paradaManual
	d := EvaluarInterlocks(c.Plan, e, c.Politica)
	if !d.Permitido {
		c.registrar("simulacion-rechazada", actor, strings.Join(d.Fallos, "; "))
		return d
	}
	c.TrazaSimulacion = nil
	for i, paso := range c.Plan.Pasos {
		c.TrazaSimulacion = append(c.TrazaSimulacion,
			fmt.Sprintf("[simulado] paso %d/%d: %s", i+1, len(c.Plan.Pasos), paso))
	}
	c.Estado = Simulado
	c.registrar("simulacion-ok", actor, fmt.Sprintf("%d pasos simulados sin efecto externo", len(c.Plan.Pasos)))
	return d
}

// Aprobar registra la aprobación humana ligada al hash del plan y con
// vencimiento según política. Quien propuso no se aprueba solo.
func (c *Contrato) Aprobar(identidadHumana string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.Estado != Simulado {
		return ErrSinSimulacion
	}
	if identidadHumana == "" || identidadHumana == c.Plan.PropuestoPor {
		return fmt.Errorf("contratos: aprobación inválida (vacía o del proponente %q)", c.Plan.PropuestoPor)
	}
	if c.paradaManual {
		return ErrParadaManual
	}
	c.aprobadoPor = identidadHumana
	c.aprobadoHash = c.Plan.Hash()
	vigencia := c.Politica.AprobacionVigencia
	if vigencia <= 0 {
		vigencia = 30 * time.Minute
	}
	c.aprobadoHasta = c.ahora().Add(vigencia)
	c.Estado = Aprobado
	c.registrar("aprobar", identidadHumana, "vigente hasta "+c.aprobadoHasta.Format(time.RFC3339))
	return nil
}

// EjecutarSimulado es la única ejecución posible: recorre la traza con
// interlocks re-evaluados en el momento. Si el entorno cambió y un
// interlock ya no pasa, aborta aunque hubiera aprobación.
func (c *Contrato) EjecutarSimulado(e Entorno, actor string) ([]string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.paradaManual || e.ParadaManual {
		return nil, ErrParadaManual
	}
	if c.Estado != Aprobado || c.aprobadoPor == "" ||
		c.aprobadoHash != c.Plan.Hash() || c.ahora().After(c.aprobadoHasta) {
		return nil, ErrSinAprobacion
	}
	d := EvaluarInterlocks(c.Plan, e, c.Politica)
	if !d.Permitido {
		c.Estado = Abortado
		c.registrar("abortar-interlock", actor, strings.Join(d.Fallos, "; "))
		return nil, fmt.Errorf("contratos: interlocks ya no pasan: %s", strings.Join(d.Fallos, "; "))
	}
	c.Estado = EjecutadoSim
	c.registrar("ejecutar-simulado", actor, "ejecución simulada completa; cero actuación real")
	return append([]string(nil), c.TrazaSimulacion...), nil
}

// EjecutarReal existe solo para fallar cerrado y dejar constancia.
func (c *Contrato) EjecutarReal() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.registrar("intento-actuacion-real-rechazado", "", ErrActuacionReal.Error())
	return ErrActuacionReal
}

// Auditoria devuelve copia de los eventos.
func (c *Contrato) Auditoria() []Evento {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]Evento(nil), c.auditoria...)
}
