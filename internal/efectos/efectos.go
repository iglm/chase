// Package efectos es el registro durable de efectos externos
// inciertos (Frente B, fortalecimiento 0.44): antes de despachar
// cualquier efecto que sale de la máquina (SMS, llamada, mensaje a
// un canal, escritura en un conector) queda asentado en un WAL
// JSONL append-only con fsync por transición, de modo que un
// timeout, un reintento o la muerte del proceso en cualquier
// frontera nunca produzcan el efecto dos veces ni lo reintenten a
// ciegas.
//
// Ciclo de vida:
//
//		prepared -> dispatched -> confirmed | absent | unknown -> quarantine
//
//	  - prepared: clave de idempotencia estable ya persistida, el
//	    efecto todavía NO salió; despacharlo es seguro.
//	  - dispatched: se asentó (fsync) ANTES de ejecutar; si el
//	    proceso muere aquí, al reabrir pasa a unknown (o quarantine
//	    si no hay sonda), nunca vuelve a prepared: re-despachar sería
//	    el reintento ciego que duplica SMS y mensajes.
//	  - confirmed: el destino aceptó y hay recibo/evidencia; repetir
//	    el paso devuelve el resultado guardado sin re-ejecutar.
//	  - absent: solo con negativo autoritativo de la sonda tras la
//	    ventana de consistencia, o rechazo definitivo del destino
//	    (el efecto no ocurrió); recién entonces se puede re-despachar
//	    con la misma clave.
//	  - unknown: salió y no se sabe si llegó; no se reintenta.
//	  - quarantine: unknown sin sonda que lo resuelva; bloquea a sus
//	    dependientes, las ramas independientes avanzan, y solo lo
//	    resuelve el dueño con confirmación exacta (patrón
//	    «chase approvals») o una compensación explícita enlazada.
//	  - compensated: terminal; una compensación enlazada confirmada
//	    deshizo el efecto original.
//
// Reglas duras:
//   - Irreversible sin sonda NO corre en automático: exige la
//     confirmación exacta del dueño ya obtenida (ManualConfirmado)
//     y, si el resultado queda incierto, va a cuarentena manual.
//   - La poda solo borra terminales viejos (confirmed/absent/
//     compensated); unknown/quarantine/prepared/dispatched nunca.
//   - Secretos nunca entran al WAL: resumen, evidencia y resultado
//     se redactan antes de tocar disco.
//   - Corrupción intermedia del WAL = fallo cerrado; solo se
//     ignora una cola rasgada final (corte de energía a mitad de
//     append, nunca confirmada a nadie).
//   - Directorio 0700, WAL 0600, lock entre procesos (statefile).
//
// Fuera de este registro, declarado: lecturas puras, inferencia
// del modelo, escrituras locales atómicas (statefile) y navegación
// sin recibo ni sonda. Esas rutas no producen efecto externo
// incierto o no ofrecen forma honesta de registrarlo.
package efectos

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/statefile"
)

// Estado es el ciclo de vida de un efecto externo.
type Estado string

const (
	Prepared    Estado = "prepared"
	Dispatched  Estado = "dispatched"
	Confirmed   Estado = "confirmed"
	Absent      Estado = "absent"
	Unknown     Estado = "unknown"
	Quarantine  Estado = "quarantine"
	Compensated Estado = "compensated"
)

// Terminal dice si el efecto ya no puede cambiar por sí solo.
func (e Estado) Terminal() bool {
	return e == Confirmed || e == Absent || e == Compensated
}

var (
	// ErrSinSonda: irreversible sin sonda en automático.
	ErrSinSonda = errors.New("efectos: efecto irreversible sin sonda no corre en automático; exige confirmación exacta del dueño")
	// ErrCuarentena: el efecto quedó incierto y bloqueado.
	ErrCuarentena = errors.New("efectos: efecto incierto en cuarentena; no se reintenta a ciegas")
	// ErrDependencia: un dependiente espera a un efecto no resuelto.
	ErrDependencia = errors.New("efectos: dependencia sin resolver; el paso dependiente no avanza")
	// ErrConflicto: mismo id de paso con otra clave/args.
	ErrConflicto = errors.New("efectos: el id de paso ya existe con otra clave de idempotencia")
	// ErrNoEncontrado: id desconocido.
	ErrNoEncontrado = errors.New("efectos: efecto no encontrado")
	// ErrTransicion: transición de estado no permitida.
	ErrTransicion = errors.New("efectos: transición de estado no permitida")
	// ErrDefinitivo lo envuelve el llamador cuando el destino
	// rechazó de forma definitiva y el efecto NO ocurrió (HTTP
	// 4xx, validación, permiso negado antes de actuar). Solo con
	// ese envoltorio un error de despacho se asienta absent; todo
	// lo demás (timeout, red caída, 5xx ambiguo) es unknown.
	ErrDefinitivo = errors.New("efectos: rechazo definitivo del destino, el efecto no ocurrió")
)

// Definitivo marca err como rechazo definitivo del destino.
func Definitivo(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%w: %v", ErrDefinitivo, err)
}

// Ficha declara un efecto externo antes de despacharlo. ID es la
// identidad estable del paso (id de aprobación, id de trozo del
// outbox, id de nodo del plan): el mismo paso reintentado tras un
// reinicio trae el mismo ID y la misma clave, y por eso no se
// duplica. Un paso nuevo trae un ID nuevo aunque el texto coincida.
type Ficha struct {
	ID          string // identidad estable del paso, obligatoria
	Herramienta string // p. ej. "termuxapi.sms-enviar", "telegram.sendMessage"
	Destino     string // destino exacto (número, chat, conector); sin secretos
	Resumen     string // qué se va a hacer, redactado antes de disco
	// ClaveIdempotencia: la clave nativa del destino si la tiene;
	// si viene vacía se deriva estable de ID+herramienta+argsHash.
	// Se persiste en prepared, ANTES de despachar.
	ClaveIdempotencia string
	ClaveNativa       bool   // el destino deduplica por esta clave
	ArgsHash          string // hash de los argumentos exactos
	Irreversible      bool   // no se puede deshacer (SMS, llamada, pago, borrado)
	TieneSonda        bool   // hay sonda de solo lectura para este destino
	// VentanaConsistencia: cuánto debe pasar desde el despacho
	// para que un negativo de la sonda sea autoritativo.
	VentanaConsistencia time.Duration
	// ManualConfirmado: el dueño ya dio su confirmación exacta
	// para ESTE efecto (frase exacta SMS/llamada, aprobación
	// consumida). Es lo único que habilita irreversible sin sonda.
	ManualConfirmado bool
	DependeDe        []string // ids de efectos que deben resolverse antes
	CompensaA        string   // id del efecto que esta compensación deshace
}

// Efecto es el asiento durable de un efecto externo.
type Efecto struct {
	ID                  string    `json:"id"`
	Herramienta         string    `json:"herramienta"`
	Destino             string    `json:"destino,omitempty"`
	Resumen             string    `json:"resumen,omitempty"`
	ClaveIdempotencia   string    `json:"clave_idempotencia"`
	ClaveNativa         bool      `json:"clave_nativa,omitempty"`
	ArgsHash            string    `json:"args_hash,omitempty"`
	Irreversible        bool      `json:"irreversible,omitempty"`
	TieneSonda          bool      `json:"tiene_sonda,omitempty"`
	VentanaConsistencia int64     `json:"ventana_consistencia_ns,omitempty"`
	DependeDe           []string  `json:"depende_de,omitempty"`
	CompensaA           string    `json:"compensa_a,omitempty"`
	Estado              Estado    `json:"estado"`
	Resultado           string    `json:"resultado,omitempty"` // redactado, acotado
	ResultadoHash       string    `json:"resultado_hash,omitempty"`
	Evidencia           string    `json:"evidencia,omitempty"` // redactada
	Intentos            int       `json:"intentos"`
	Creado              time.Time `json:"creado"`
	Despachado          time.Time `json:"despachado,omitempty"`
	Actualizado         time.Time `json:"actualizado"`
}

// SondaResultado es el veredicto de una sonda de solo lectura.
type SondaResultado struct {
	Presente   bool   // el efecto está en el destino
	Autitativo bool   // el negativo es concluyente (no «no lo vi»)
	Evidencia  string // qué miró la sonda, sin secretos
}

// Sonda pregunta al destino, solo leyendo, si el efecto ocurrió.
// Nunca debe producir el efecto ni otro efecto externo.
type Sonda func(ctx context.Context, e Efecto) (SondaResultado, error)

// Despacho ejecuta el efecto una vez. Devuelve el recibo del
// destino (id de mensaje, salida del comando) o error: envuelto
// en Definitivo si el destino rechazó sin actuar; cualquier otro
// error se trata como resultado incierto.
type Despacho func(ctx context.Context, claveIdempotencia string) (recibo string, err error)

// Store es el WAL de efectos de un directorio. Seguro entre
// goroutines y entre procesos que comparten el directorio: cada
// operación recarga bajo lock de archivo, como el inbox.
type Store struct {
	dir string
	wal string
	now func() time.Time
	mu  sync.Mutex
	// idMu serializa Execute del mismo paso dentro del proceso:
	// dos goroutines del mismo paso no se cuarentenan entre sí;
	// entre procesos manda el WAL (dispatched ajeno = incierto).
	idMu    sync.Mutex
	idLocks map[string]*sync.Mutex
	// estado en memoria tras la última recarga bajo lock
	efectos map[string]*Efecto
	orden   []string
}

// Options ajusta el store. Now inyectable para pruebas.
type Options struct {
	Now func() time.Time
}

type record struct {
	V      int     `json:"v"`
	Efecto *Efecto `json:"efecto"`
}

// DirPorDefecto: CHASE_EFECTOS_DIR o <cerebro>/efectos.
func DirPorDefecto(cerebro string) string {
	if d := os.Getenv("CHASE_EFECTOS_DIR"); d != "" {
		return d
	}
	if cerebro == "" {
		cerebro = "."
	}
	return filepath.Join(cerebro, "efectos")
}

// Open crea o reproduce el WAL en dir (0700/0600) y recupera lo
// que quedó a mitad de camino: un dispatched sin confirmar es
// incierto por definición (el proceso que lo despachó murió o
// perdió la respuesta), así que pasa a unknown, y a quarantine si
// no hay sonda que pueda resolverlo. Nunca vuelve a prepared.
func Open(dir string, opts Options) (*Store, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, errors.New("efectos: directorio obligatorio")
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	_ = os.Chmod(dir, 0o700)
	s := &Store{
		dir: dir, wal: filepath.Join(dir, "efectos.wal.jsonl"),
		now: opts.Now, efectos: map[string]*Efecto{},
		idLocks: map[string]*sync.Mutex{},
	}
	err := s.withLock(func() error {
		if err := s.reloadLocked(); err != nil {
			return err
		}
		for _, id := range s.orden {
			e := s.efectos[id]
			if e.Estado != Dispatched {
				continue
			}
			if e.TieneSonda {
				e.Estado = Unknown
				e.Evidencia = "recuperado tras reinicio: despachado sin confirmar; la sonda decide, no se reintenta"
			} else {
				e.Estado = Quarantine
				e.Evidencia = "recuperado tras reinicio: despachado sin confirmar y sin sonda; cuarentena para resolución manual"
			}
			e.Actualizado = s.now()
			if err := s.appendLocked(e); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) withLock(fn func() error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return statefile.WithFileLock(s.wal, 10*time.Second, 30*time.Second, fn)
}

// reloadLocked reproduce el WAL. Cola rasgada final se ignora
// (nunca se confirmó); corrupción intermedia falla cerrado.
func (s *Store) reloadLocked() error {
	s.efectos = map[string]*Efecto{}
	s.orden = nil
	f, err := os.Open(s.wal)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	var lines [][]byte
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) > 0 {
			lines = append(lines, append([]byte(nil), line...))
		}
	}
	if err := sc.Err(); err != nil {
		return err
	}
	for i, line := range lines {
		var r record
		if err := json.Unmarshal(line, &r); err != nil || r.Efecto == nil || r.Efecto.ID == "" {
			if i == len(lines)-1 {
				break // cola rasgada de un corte: nunca se confirmó
			}
			return fmt.Errorf("efectos: WAL corrupto en línea %d; fallo cerrado, no se despacha nada", i+1)
		}
		if _, ok := s.efectos[r.Efecto.ID]; !ok {
			s.orden = append(s.orden, r.Efecto.ID)
		}
		s.efectos[r.Efecto.ID] = r.Efecto
	}
	return nil
}

// appendLocked asienta una transición y hace fsync antes de
// volver: confirmado a nadie hasta que está en disco.
func (s *Store) appendLocked(e *Efecto) error {
	data, err := json.Marshal(record{V: 1, Efecto: e})
	if err != nil {
		return err
	}
	f, err := os.OpenFile(s.wal, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	_ = f.Chmod(0o600)
	if _, err := f.Write(append(data, '\n')); err != nil {
		return err
	}
	return f.Sync()
}

// transicionLocked aplica un cambio de estado duradero.
func (s *Store) transicionLocked(e *Efecto, hacia Estado, evidencia string) error {
	e.Estado = hacia
	if evidencia != "" {
		e.Evidencia = Redactar(evidencia)
	}
	e.Actualizado = s.now()
	return s.appendLocked(e)
}

// ClaveEstable deriva la clave de idempotencia cuando el destino
// no tiene una nativa: misma identidad de paso, misma clave,
// entre reintentos y reinicios.
func ClaveEstable(id, herramienta, argsHash string) string {
	sum := sha256.Sum256([]byte(id + "\x00" + herramienta + "\x00" + argsHash))
	return hex.EncodeToString(sum[:])
}

// HashArgs resume argumentos exactos sin guardarlos.
func HashArgs(partes ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(partes, "\x00")))
	return hex.EncodeToString(sum[:])
}

// NuevoID genera identidad de paso para efectos sin identidad
// natural (cada llamada nueva es un paso nuevo).
func NuevoID(prefijo string) string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%s-%d", prefijo, time.Now().UnixNano())
	}
	return prefijo + "-" + hex.EncodeToString(b[:])
}

// Prepare asienta el efecto en prepared con su clave ANTES de
// despachar. Idempotente: el mismo paso con la misma clave
// devuelve el asiento existente en el estado que esté; el mismo
// id con otra clave es conflicto y no se despacha nada.
func (s *Store) Prepare(f Ficha) (Efecto, error) {
	if strings.TrimSpace(f.ID) == "" || strings.TrimSpace(f.Herramienta) == "" {
		return Efecto{}, errors.New("efectos: ficha sin id o sin herramienta")
	}
	clave := f.ClaveIdempotencia
	if clave == "" {
		clave = ClaveEstable(f.ID, f.Herramienta, f.ArgsHash)
	}
	var out Efecto
	err := s.withLock(func() error {
		if err := s.reloadLocked(); err != nil {
			return err
		}
		if e, ok := s.efectos[f.ID]; ok {
			if e.ClaveIdempotencia != clave {
				return fmt.Errorf("%w: %s", ErrConflicto, f.ID)
			}
			out = *e
			return nil
		}
		now := s.now()
		e := &Efecto{
			ID: f.ID, Herramienta: f.Herramienta, Destino: Redactar(f.Destino),
			Resumen: Redactar(f.Resumen), ClaveIdempotencia: clave,
			ClaveNativa: f.ClaveNativa, ArgsHash: f.ArgsHash,
			Irreversible: f.Irreversible, TieneSonda: f.TieneSonda,
			VentanaConsistencia: int64(f.VentanaConsistencia),
			DependeDe:           append([]string(nil), f.DependeDe...),
			CompensaA:           f.CompensaA,
			Estado:              Prepared, Creado: now, Actualizado: now,
		}
		if err := s.appendLocked(e); err != nil {
			return err
		}
		s.efectos[e.ID] = e
		s.orden = append(s.orden, e.ID)
		out = *e
		return nil
	})
	return out, err
}

// Get devuelve el asiento vigente de un efecto.
func (s *Store) Get(id string) (Efecto, bool, error) {
	var out Efecto
	ok := false
	err := s.withLock(func() error {
		if err := s.reloadLocked(); err != nil {
			return err
		}
		if e, existe := s.efectos[id]; existe {
			out, ok = *e, true
		}
		return nil
	})
	return out, ok, err
}

// List devuelve todos los efectos en orden de creación.
func (s *Store) List() ([]Efecto, error) {
	var out []Efecto
	err := s.withLock(func() error {
		if err := s.reloadLocked(); err != nil {
			return err
		}
		for _, id := range s.orden {
			out = append(out, *s.efectos[id])
		}
		return nil
	})
	return out, err
}

// Cuarentena lista lo que espera resolución del dueño, con su
// evidencia: unknown y quarantine.
func (s *Store) Cuarentena() ([]Efecto, error) {
	todos, err := s.List()
	if err != nil {
		return nil, err
	}
	var out []Efecto
	for _, e := range todos {
		if e.Estado == Unknown || e.Estado == Quarantine {
			out = append(out, e)
		}
	}
	return out, nil
}

// TextoCuarentena es la superficie para Lucas: qué quedó incierto,
// con qué evidencia, y la frase exacta para resolverlo.
func TextoCuarentena(lista []Efecto) string {
	if len(lista) == 0 {
		return "Sin efectos inciertos en cuarentena 🐶. Todo lo que salió quedó confirmado o ausente con evidencia."
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Efectos inciertos en cuarentena (%d) 🐶: salieron y no consta si llegaron; NO se reintentaron a ciegas.\n", len(lista))
	for _, e := range lista {
		fmt.Fprintf(&b, "• %s [%s] %s → %s (intentos %d, despachado %s)\n  evidencia: %s\n  resolver: chase efectos resolver %s confirmado|ausente --confirmo \"RESOLVER %s CONFIRMADO|AUSENTE\"\n",
			e.ID, e.Estado, e.Herramienta, e.Destino, e.Intentos,
			e.Despachado.Format("2006-01-02 15:04:05"), e.Evidencia, e.ID, e.ID)
	}
	return strings.TrimRight(b.String(), "\n")
}

// dependenciasOKLocked: un paso solo avanza si cada dependencia
// está resuelta (confirmed/absent/compensated). Una dependencia
// en cuarentena bloquea a sus dependientes y a nadie más.
func (s *Store) dependenciasOKLocked(e *Efecto) error {
	for _, dep := range e.DependeDe {
		d, ok := s.efectos[dep]
		if !ok {
			return fmt.Errorf("%w: %s depende de %s, que no existe", ErrDependencia, e.ID, dep)
		}
		if !d.Estado.Terminal() {
			return fmt.Errorf("%w: %s espera a %s [%s]", ErrDependencia, e.ID, dep, d.Estado)
		}
	}
	return nil
}

// BloqueadosPor devuelve los efectos que una cuarentena frena:
// dependientes transitivos no terminales de efectos inciertos.
func (s *Store) BloqueadosPor() (map[string][]string, error) {
	todos, err := s.List()
	if err != nil {
		return nil, err
	}
	porID := map[string]Efecto{}
	for _, e := range todos {
		porID[e.ID] = e
	}
	out := map[string][]string{}
	for _, e := range todos {
		if e.Estado.Terminal() {
			continue
		}
		for _, dep := range e.DependeDe {
			if d, ok := porID[dep]; ok && !d.Estado.Terminal() {
				out[dep] = append(out[dep], e.ID)
			}
		}
	}
	return out, nil
}

// aplicarVeredictoLocked asienta el veredicto de una sonda ya
// corrida FUERA del lock (la sonda puede tardar; el lock no se
// retiene esperándola). absent exige negativo autoritativo Y
// ventana de consistencia cumplida; un «no lo vi» temprano no
// prueba ausencia.
func (s *Store) aplicarVeredictoLocked(e *Efecto, res SondaResultado, sondaErr error, haySonda bool) (Estado, error) {
	if !haySonda {
		if e.Estado == Unknown {
			if err := s.transicionLocked(e, Quarantine, "sin sonda para resolver lo incierto; cuarentena manual"); err != nil {
				return e.Estado, err
			}
		}
		return e.Estado, nil
	}
	if sondaErr != nil {
		if e.Estado == Unknown || e.Estado == Dispatched {
			_ = s.transicionLocked(e, Quarantine, "la sonda no pudo decidir: "+sondaErr.Error())
		}
		return e.Estado, nil
	}
	switch {
	case res.Presente:
		e.ResultadoHash = HashArgs("sonda-presente", e.ClaveIdempotencia)
		if err := s.transicionLocked(e, Confirmed, "sonda: presente en el destino. "+res.Evidencia); err != nil {
			return e.Estado, err
		}
	case res.Autitativo && !s.now().Before(e.Despachado.Add(time.Duration(e.VentanaConsistencia))):
		if err := s.transicionLocked(e, Absent, "sonda: negativo autoritativo tras la ventana de consistencia. "+res.Evidencia); err != nil {
			return e.Estado, err
		}
	default:
		if e.Estado == Dispatched {
			if err := s.transicionLocked(e, Unknown, "sonda sin veredicto concluyente. "+res.Evidencia); err != nil {
				return e.Estado, err
			}
		}
	}
	return e.Estado, nil
}

// sondear corre la sonda fuera del lock sobre una foto del efecto
// y asienta su veredicto bajo lock, solo si el efecto sigue
// incierto (otro proceso pudo resolverlo entretanto).
func (s *Store) sondear(ctx context.Context, id string, sonda Sonda) (Efecto, error) {
	actual, ok, err := s.Get(id)
	if err != nil {
		return Efecto{}, err
	}
	if !ok {
		return Efecto{}, fmt.Errorf("%w: %s", ErrNoEncontrado, id)
	}
	if actual.Estado != Unknown && actual.Estado != Dispatched && actual.Estado != Quarantine {
		return actual, nil
	}
	var res SondaResultado
	var sondaErr error
	if sonda != nil {
		res, sondaErr = sonda(ctx, actual)
	}
	var out Efecto
	err = s.withLock(func() error {
		if err := s.reloadLocked(); err != nil {
			return err
		}
		e, ok := s.efectos[id]
		if !ok {
			return fmt.Errorf("%w: %s", ErrNoEncontrado, id)
		}
		if e.Estado == Unknown || e.Estado == Dispatched || e.Estado == Quarantine {
			if _, err := s.aplicarVeredictoLocked(e, res, sondaErr, sonda != nil); err != nil {
				return err
			}
		}
		out = *e
		return nil
	})
	return out, err
}

// Sondear resuelve un efecto incierto con su sonda, si puede.
// Una cuarentena con sonda nueva sí puede resolverse por sonda.
func (s *Store) Sondear(ctx context.Context, id string, sonda Sonda) (Efecto, error) {
	return s.sondear(ctx, id, sonda)
}

// Resultado de Execute: el efecto final y si el despacho corrió
// en esta llamada (false = ya estaba confirmado, se devolvió el
// recibo guardado sin repetir el efecto).
type Resultado struct {
	Efecto    Efecto
	Ejecutado bool
}

// Execute es el punto de estrangulamiento: prepara (clave
// persistida), despacha una sola vez por paso y asienta el
// desenlace. Reintentar el mismo paso tras timeout, reinicio o
// muerte en cualquier frontera devuelve el estado asentado, pasa
// por la sonda o cae en cuarentena; jamás despacha dos veces un
// efecto cuyo desenlace no consta ausente con evidencia.
func (s *Store) lockID(id string) func() {
	s.idMu.Lock()
	if s.idLocks == nil {
		s.idLocks = map[string]*sync.Mutex{}
	}
	m, ok := s.idLocks[id]
	if !ok {
		m = &sync.Mutex{}
		s.idLocks[id] = m
	}
	s.idMu.Unlock()
	m.Lock()
	return m.Unlock
}

func (s *Store) Execute(ctx context.Context, f Ficha, despacho Despacho, sonda Sonda) (Resultado, error) {
	if despacho == nil {
		return Resultado{}, errors.New("efectos: despacho obligatorio")
	}
	if f.Irreversible && !f.TieneSonda && sonda == nil && !f.ManualConfirmado {
		return Resultado{}, fmt.Errorf("%w: %s", ErrSinSonda, f.Herramienta)
	}
	defer s.lockID(f.ID)()
	if _, err := s.Prepare(f); err != nil {
		return Resultado{}, err
	}
	// Si el paso ya quedó incierto en un intento anterior, la
	// sonda (fuera del lock) decide antes de cualquier despacho:
	// presente = confirmado sin repetir; ausente autoritativo =
	// se puede re-despachar con la misma clave; sin veredicto =
	// cuarentena y no sale nada.
	if previo, ok, err := s.Get(f.ID); err == nil && ok &&
		(previo.Estado == Dispatched || previo.Estado == Unknown || previo.Estado == Quarantine) {
		if _, err := s.sondear(ctx, f.ID, sonda); err != nil {
			return Resultado{}, err
		}
	}
	// Fase de decisión bajo lock: ¿se puede despachar, ya está
	// hecho, o está incierto? El despacho en sí corre fuera del
	// lock (puede tardar), pero el asiento dispatched con fsync
	// queda ANTES de que el efecto salga.
	var e *Efecto
	var clave string
	despachar := false
	err := s.withLock(func() error {
		if err := s.reloadLocked(); err != nil {
			return err
		}
		actual, ok := s.efectos[f.ID]
		if !ok {
			return fmt.Errorf("%w: %s", ErrNoEncontrado, f.ID)
		}
		e = actual
		switch e.Estado {
		case Confirmed, Compensated:
			return nil // ya hecho: se devuelve el recibo guardado
		case Prepared, Absent:
			if err := s.dependenciasOKLocked(e); err != nil {
				return err
			}
			e.Intentos++
			e.Despachado = s.now()
			if err := s.transicionLocked(e, Dispatched, "despachando con clave persistida"); err != nil {
				return err
			}
			clave = e.ClaveIdempotencia
			despachar = true
			return nil
		case Dispatched, Unknown, Quarantine:
			// Incierto y la sonda no lo resolvió: no se despacha.
			return nil
		}
		return fmt.Errorf("%w: %s en %s", ErrTransicion, e.ID, e.Estado)
	})
	if err != nil {
		return Resultado{}, err
	}
	if !despachar {
		// Ya confirmado o incierto en cuarentena.
		actual, _, gerr := s.Get(f.ID)
		if gerr != nil {
			return Resultado{}, gerr
		}
		if actual.Estado == Confirmed || actual.Estado == Compensated {
			return Resultado{Efecto: actual, Ejecutado: false}, nil
		}
		return Resultado{Efecto: actual, Ejecutado: false},
			fmt.Errorf("%w: %s [%s] %s", ErrCuarentena, actual.ID, actual.Estado, actual.Evidencia)
	}

	recibo, derr := despacho(ctx, clave)

	// Asentar el desenlace. Si este proceso muere entre el
	// despacho y este asiento, el WAL dice dispatched y la
	// recuperación lo trata como incierto: nunca se repite.
	var out Efecto
	err = s.withLock(func() error {
		if err := s.reloadLocked(); err != nil {
			return err
		}
		actual, ok := s.efectos[f.ID]
		if !ok {
			return fmt.Errorf("%w: %s", ErrNoEncontrado, f.ID)
		}
		e = actual
		switch {
		case derr == nil:
			e.Resultado = Redactar(acotar(recibo, 2000))
			e.ResultadoHash = HashArgs(recibo)
			if err := s.transicionLocked(e, Confirmed, "recibo del destino asentado"); err != nil {
				return err
			}
		case errors.Is(derr, ErrDefinitivo):
			if err := s.transicionLocked(e, Absent, "rechazo definitivo: "+derr.Error()); err != nil {
				return err
			}
		default:
			// Timeout/red/ambiguo: incierto. Se asienta unknown;
			// la sonda decide fuera del lock, abajo.
			if err := s.transicionLocked(e, Unknown, "despacho sin desenlace conocido: "+derr.Error()); err != nil {
				return err
			}
		}
		out = *e
		return nil
	})
	if err != nil {
		return Resultado{}, err
	}
	if derr != nil && !errors.Is(derr, ErrDefinitivo) && out.Estado == Unknown {
		// La sonda puede cerrar lo incierto ya (presente o
		// ausente autoritativo); sin veredicto concluyente queda
		// en cuarentena visible, resoluble luego con Sondear o
		// con la palabra exacta del dueño.
		sondeado, serr := s.sondear(ctx, f.ID, sonda)
		if serr != nil {
			return Resultado{}, serr
		}
		out = sondeado
		if out.Estado == Unknown {
			err = s.withLock(func() error {
				if err := s.reloadLocked(); err != nil {
					return err
				}
				e, ok := s.efectos[f.ID]
				if !ok {
					return fmt.Errorf("%w: %s", ErrNoEncontrado, f.ID)
				}
				if e.Estado == Unknown {
					if err := s.transicionLocked(e, Quarantine, e.Evidencia+" (cuarentena hasta que la sonda concluya o el dueño resuelva)"); err != nil {
						return err
					}
				}
				out = *e
				return nil
			})
			if err != nil {
				return Resultado{}, err
			}
		}
	}
	if derr != nil {
		if out.Estado == Confirmed {
			// La sonda probó que el efecto sí ocurrió pese al
			// error de despacho (timeout tras aplicar): éxito.
			return Resultado{Efecto: out, Ejecutado: true}, nil
		}
		if out.Estado == Absent {
			return Resultado{Efecto: out, Ejecutado: true}, derr
		}
		return Resultado{Efecto: out, Ejecutado: true},
			fmt.Errorf("%w: %s [%s]: %v", ErrCuarentena, out.ID, out.Estado, derr)
	}
	return Resultado{Efecto: out, Ejecutado: true}, nil
}

// ResolverManual cierra una cuarentena con la palabra exacta del
// dueño, patrón chase approvals: la confirmación debe ser
// literalmente «RESOLVER <id> CONFIRMADO» o «RESOLVER <id>
// AUSENTE». Sin esa frase no se toca nada.
func (s *Store) ResolverManual(id string, confirmado bool, confirmacionExacta string) (Efecto, error) {
	esperada := "RESOLVER " + id + " AUSENTE"
	hacia := Absent
	if confirmado {
		esperada = "RESOLVER " + id + " CONFIRMADO"
		hacia = Confirmed
	}
	if confirmacionExacta != esperada {
		return Efecto{}, fmt.Errorf("efectos: resolución manual exige la confirmación exacta %q", esperada)
	}
	var out Efecto
	err := s.withLock(func() error {
		if err := s.reloadLocked(); err != nil {
			return err
		}
		e, ok := s.efectos[id]
		if !ok {
			return fmt.Errorf("%w: %s", ErrNoEncontrado, id)
		}
		if e.Estado != Unknown && e.Estado != Quarantine && e.Estado != Dispatched {
			return fmt.Errorf("%w: %s está %s, no incierto", ErrTransicion, id, e.Estado)
		}
		if err := s.transicionLocked(e, hacia, "resolución manual del dueño con confirmación exacta"); err != nil {
			return err
		}
		out = *e
		return nil
	})
	return out, err
}

// Compensar ejecuta la compensación como efecto explícito
// enlazado al original (CompensaA). Solo si la compensación se
// confirma, el original pasa a compensated; si la compensación
// queda incierta, ella misma va a cuarentena y el original no se
// finge deshecho.
func (s *Store) Compensar(ctx context.Context, originalID string, f Ficha, despacho Despacho, sonda Sonda) (Resultado, error) {
	orig, ok, err := s.Get(originalID)
	if err != nil {
		return Resultado{}, err
	}
	if !ok {
		return Resultado{}, fmt.Errorf("%w: %s", ErrNoEncontrado, originalID)
	}
	if orig.Estado == Compensated {
		return Resultado{Efecto: orig, Ejecutado: false}, nil
	}
	f.CompensaA = originalID
	res, err := s.Execute(ctx, f, despacho, sonda)
	if err != nil {
		return res, err
	}
	if res.Efecto.Estado != Confirmed {
		return res, fmt.Errorf("%w: compensación %s en %s", ErrCuarentena, res.Efecto.ID, res.Efecto.Estado)
	}
	err = s.withLock(func() error {
		if err := s.reloadLocked(); err != nil {
			return err
		}
		e, ok := s.efectos[originalID]
		if !ok {
			return fmt.Errorf("%w: %s", ErrNoEncontrado, originalID)
		}
		if e.Estado == Compensated {
			return nil
		}
		return s.transicionLocked(e, Compensated, "compensado por el efecto enlazado "+res.Efecto.ID)
	})
	if err != nil {
		return res, err
	}
	actual, _, err := s.Get(originalID)
	return Resultado{Efecto: actual, Ejecutado: res.Ejecutado}, err
}

// Prune poda solo terminales viejos reescribiendo el WAL
// atómicamente. unknown/quarantine/prepared/dispatched jamás se
// podan: son justo los que protegen contra el duplicado.
func (s *Store) Prune(antesDe time.Time) (int, error) {
	podados := 0
	err := s.withLock(func() error {
		if err := s.reloadLocked(); err != nil {
			return err
		}
		var buf bytes.Buffer
		for _, id := range s.orden {
			e := s.efectos[id]
			if e.Estado.Terminal() && e.Actualizado.Before(antesDe) {
				podados++
				continue
			}
			data, err := json.Marshal(record{V: 1, Efecto: e})
			if err != nil {
				return err
			}
			buf.Write(data)
			buf.WriteByte('\n')
		}
		if podados == 0 {
			return nil
		}
		return statefile.WriteAtomic(s.wal, buf.Bytes())
	})
	return podados, err
}

// OrdenarPorFecha ayuda a superficies que listan.
func OrdenarPorFecha(lista []Efecto) {
	sort.Slice(lista, func(i, j int) bool { return lista[i].Creado.Before(lista[j].Creado) })
}

func acotar(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…[recortado]"
}

var (
	reSecretoKV   = regexp.MustCompile(`(?i)(api[_-]?key|token|secret|password|passwd|clave|authorization|bearer)\s*[:=]?\s*\S+`)
	reTokenLargo  = regexp.MustCompile(`\b[A-Za-z0-9_\-]{32,}\b`)
	reHexLargo    = regexp.MustCompile(`\b[0-9a-fA-F]{40,}\b`)
	reURLConClave = regexp.MustCompile(`(?i)(https?://)[^/\s@]+@`)
)

// Redactar quita secretos de cualquier texto antes de que toque
// el WAL o una superficie: pares clave=valor sensibles, tokens
// largos, hex largos y credenciales en URL. La clave de
// idempotencia NO pasa por aquí: es un hash, no un secreto, y es
// la evidencia que ata el asiento al destino.
func Redactar(texto string) string {
	out := reURLConClave.ReplaceAllString(texto, "$1[redactado]@")
	out = reSecretoKV.ReplaceAllString(out, "$1=[redactado]")
	out = reHexLargo.ReplaceAllString(out, "[redactado]")
	out = reTokenLargo.ReplaceAllString(out, "[redactado]")
	return out
}

// --- Store por defecto del proceso ---

var (
	defectoMu    sync.Mutex
	defectoCache = map[string]*Store{}
)

// AbrirPorDefecto abre (cacheado por directorio) el WAL que
// fijan CHASE_EFECTOS_DIR o CHASE_CEREBRO/efectos. Sin ninguna
// de las dos devuelve nil, nil: el llamador sigue sin WAL y lo
// declara (pruebas, procesos sin estado durable). El binario
// chase fija CHASE_EFECTOS_DIR al arrancar junto al cerebro, así
// en producción las rutas cableadas siempre tienen registro.
func AbrirPorDefecto() (*Store, error) {
	dir := os.Getenv("CHASE_EFECTOS_DIR")
	if dir == "" {
		if cerebro := os.Getenv("CHASE_CEREBRO"); cerebro != "" {
			dir = filepath.Join(cerebro, "efectos")
		}
	}
	if dir == "" {
		return nil, nil
	}
	defectoMu.Lock()
	defer defectoMu.Unlock()
	if s, ok := defectoCache[dir]; ok {
		return s, nil
	}
	s, err := Open(dir, Options{})
	if err != nil {
		return nil, err
	}
	defectoCache[dir] = s
	return s, nil
}

// EjecutarExterno es el atajo de cableado para rutas de salida
// con identidad de paso nueva por llamada (conectores MCP, CLI):
// si hay WAL por defecto, el efecto se asienta antes de salir y
// lo incierto va a cuarentena; sin WAL corre directo y el
// llamador lo declara. Devuelve el recibo crudo del despacho.
func EjecutarExterno(ctx context.Context, ficha Ficha, despacho Despacho) (string, error) {
	store, err := AbrirPorDefecto()
	if err != nil {
		return "", fmt.Errorf("efectos: registro no disponible, no despacho a ciegas: %w", err)
	}
	if store == nil {
		clave := ficha.ClaveIdempotencia
		if clave == "" {
			clave = ClaveEstable(ficha.ID, ficha.Herramienta, ficha.ArgsHash)
		}
		return despacho(ctx, clave)
	}
	var crudo string
	res, err := store.Execute(ctx, ficha, func(ctx context.Context, clave string) (string, error) {
		recibo, err := despacho(ctx, clave)
		crudo = recibo
		return recibo, err
	}, nil)
	if err != nil {
		return "", err
	}
	if res.Ejecutado {
		return crudo, nil
	}
	return res.Efecto.Resultado, nil
}
