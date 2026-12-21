package campohibrido

// Cola local de aprobaciones: fuente de verdad para SMS,
// llamadas y acciones irreversibles. ApprovalRequestID aprobado
// se consume atómico un solo uso (anti-replay por target+digest):
// en carrera de goroutines gana exactamente una. La notificación
// Termux es opcional y nunca aprueba sola; aprueban el dueño por
// CLI («chase approvals approve <id>»), chat, widget o cola.
// Sin frenos que limiten capacidad legítima: sin cuotas ni
// límites de tasa, solo confirmación exacta del dueño.

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type EstadoAprobacion string

const (
	Pendiente EstadoAprobacion = "pending"
	Aprobada  EstadoAprobacion = "approved"
	Rechazada EstadoAprobacion = "rejected"
	Consumida EstadoAprobacion = "consumed"
	Expirada  EstadoAprobacion = "expired"
)

// ApprovalRequest es una solicitud en la cola local.
type ApprovalRequest struct {
	ID        string           `json:"id"`
	Kind      string           `json:"kind"`   // sms | llamada | otro
	Target    string           `json:"target"` // número o destino exacto
	Digest    string           `json:"digest"` // sha256(kind|target|cuerpo)
	Resumen   string           `json:"resumen,omitempty"`
	Estado    EstadoAprobacion `json:"estado"`
	Actor     string           `json:"actor,omitempty"`
	Creada    int64            `json:"creada_unix"`
	Expira    int64            `json:"expira_unix"`
	Actualiza int64            `json:"actualiza_unix"`
}

// DigestDe calcula el digest anti-replay de una acción.
func DigestDe(kind, target, cuerpo string) string {
	h := sha256.Sum256([]byte(kind + "\x00" + target + "\x00" + cuerpo))
	return hex.EncodeToString(h[:])
}

// QueueStore persiste la cola en un directorio 0700, archivo
// 0600, con auditoría NDJSON de cada transición.
type QueueStore struct {
	dir string
	mu  sync.Mutex
	Now func() time.Time
}

func OpenQueue(dir string) (*QueueStore, error) {
	if dir == "" {
		return nil, errors.New("campohibrido: directorio de aprobaciones obligatorio")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return &QueueStore{dir: dir, Now: time.Now}, nil
}

// DirPorDefecto: CHASE_APPROVALS_DIR o <cerebro>/approvals.
func DirPorDefecto(cerebro string) string {
	if d := os.Getenv("CHASE_APPROVALS_DIR"); d != "" {
		return d
	}
	if cerebro == "" {
		cerebro = "."
	}
	return filepath.Join(cerebro, "approvals")
}

func (q *QueueStore) ruta() string { return filepath.Join(q.dir, "queue.json") }

func (q *QueueStore) cargar() ([]ApprovalRequest, error) {
	raw, err := os.ReadFile(q.ruta())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []ApprovalRequest
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("cola de aprobaciones ilegible: %w", err)
	}
	return out, nil
}

func (q *QueueStore) guardar(reqs []ApprovalRequest) error {
	raw, err := json.MarshalIndent(reqs, "", " ")
	if err != nil {
		return err
	}
	tmp := q.ruta() + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, q.ruta())
}

func (q *QueueStore) auditar(req ApprovalRequest, transicion string) {
	linea, _ := json.Marshal(map[string]any{
		"ts": q.Now().Unix(), "id": req.ID, "kind": req.Kind,
		"target_hash": DigestDe("target", req.Target, "")[:12],
		"digest":      req.Digest[:12], "transicion": transicion,
		"estado": string(req.Estado), "actor": req.Actor,
	})
	f, err := os.OpenFile(filepath.Join(q.dir, "audit.ndjson"),
		os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.Write(append(linea, '\n'))
}

// Crear encola una solicitud pendiente (TTL 15 min por defecto).
func (q *QueueStore) Crear(kind, target, cuerpo, resumen string) (ApprovalRequest, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	reqs, err := q.cargar()
	if err != nil {
		return ApprovalRequest{}, err
	}
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return ApprovalRequest{}, err
	}
	now := q.Now()
	req := ApprovalRequest{
		ID: hex.EncodeToString(b[:]), Kind: kind, Target: target,
		Digest: DigestDe(kind, target, cuerpo), Resumen: resumen,
		Estado: Pendiente, Creada: now.Unix(),
		Expira: now.Add(15 * time.Minute).Unix(), Actualiza: now.Unix(),
	}
	reqs = append(reqs, req)
	if err := q.guardar(reqs); err != nil {
		return ApprovalRequest{}, err
	}
	q.auditar(req, "creada")
	return req, nil
}

func (q *QueueStore) transicionar(id string, desde []EstadoAprobacion, hacia EstadoAprobacion, actor string) (ApprovalRequest, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	reqs, err := q.cargar()
	if err != nil {
		return ApprovalRequest{}, err
	}
	for i := range reqs {
		if reqs[i].ID != id {
			continue
		}
		if reqs[i].Estado == Pendiente && q.Now().Unix() > reqs[i].Expira {
			reqs[i].Estado = Expirada
			reqs[i].Actualiza = q.Now().Unix()
			_ = q.guardar(reqs)
			q.auditar(reqs[i], "expirada")
			return reqs[i], errors.New("aprobación expirada")
		}
		ok := false
		for _, e := range desde {
			if reqs[i].Estado == e {
				ok = true
			}
		}
		if !ok {
			return reqs[i], fmt.Errorf("aprobación %s está %s, no admite %s", id, reqs[i].Estado, hacia)
		}
		reqs[i].Estado = hacia
		reqs[i].Actor = actor
		reqs[i].Actualiza = q.Now().Unix()
		if err := q.guardar(reqs); err != nil {
			return ApprovalRequest{}, err
		}
		q.auditar(reqs[i], string(hacia))
		return reqs[i], nil
	}
	return ApprovalRequest{}, fmt.Errorf("aprobación %s no existe", id)
}

// Aprobar: solo desde pendiente.
func (q *QueueStore) Aprobar(id, actor string) (ApprovalRequest, error) {
	return q.transicionar(id, []EstadoAprobacion{Pendiente}, Aprobada, actor)
}

// Rechazar: desde pendiente o aprobada.
func (q *QueueStore) Rechazar(id, actor string) (ApprovalRequest, error) {
	return q.transicionar(id, []EstadoAprobacion{Pendiente, Aprobada}, Rechazada, actor)
}

// Consumir es atómico un solo uso: exige aprobada y target+
// digest exactos; marca consumida bajo el mismo lock, así en
// carrera de goroutines gana exactamente una y el replay falla.
func (q *QueueStore) Consumir(id, kind, target, cuerpo string) (ApprovalRequest, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	reqs, err := q.cargar()
	if err != nil {
		return ApprovalRequest{}, err
	}
	for i := range reqs {
		if reqs[i].ID != id {
			continue
		}
		r := &reqs[i]
		if r.Estado != Aprobada {
			return *r, fmt.Errorf("aprobación %s está %s: no se puede consumir", id, r.Estado)
		}
		if r.Kind != kind || r.Target != target || r.Digest != DigestDe(kind, target, cuerpo) {
			q.auditar(*r, "replay-rechazado")
			return *r, errors.New("target/digest no coinciden: replay rechazado")
		}
		r.Estado = Consumida
		r.Actualiza = q.Now().Unix()
		if err := q.guardar(reqs); err != nil {
			return ApprovalRequest{}, err
		}
		q.auditar(*r, "consumida")
		return *r, nil
	}
	return ApprovalRequest{}, fmt.Errorf("aprobación %s no existe", id)
}

// Listar devuelve la cola ordenada por creación.
func (q *QueueStore) Listar() ([]ApprovalRequest, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	reqs, err := q.cargar()
	sort.Slice(reqs, func(i, j int) bool { return reqs[i].Creada < reqs[j].Creada })
	return reqs, err
}

// Inspect devuelve una solicitud sin mutarla.
func (q *QueueStore) Inspect(id string) (ApprovalRequest, error) {
	reqs, err := q.Listar()
	if err != nil {
		return ApprovalRequest{}, err
	}
	for _, r := range reqs {
		if r.ID == id {
			return r, nil
		}
	}
	return ApprovalRequest{}, fmt.Errorf("aprobación %s no existe", id)
}

// Prune seguro: borra solo terminales (consumida/rechazada/
// expirada) más viejas que la retención; nunca pendientes ni
// aprobadas vivas.
func (q *QueueStore) Prune(retencion time.Duration) (int, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	reqs, err := q.cargar()
	if err != nil {
		return 0, err
	}
	corte := q.Now().Add(-retencion).Unix()
	var quedan []ApprovalRequest
	borradas := 0
	for _, r := range reqs {
		terminal := r.Estado == Consumida || r.Estado == Rechazada || r.Estado == Expirada
		if terminal && r.Actualiza < corte {
			borradas++
			q.auditar(r, "prune")
			continue
		}
		quedan = append(quedan, r)
	}
	if borradas > 0 {
		if err := q.guardar(quedan); err != nil {
			return 0, err
		}
	}
	return borradas, nil
}

// Approver decide sobre una solicitud; devuelve true solo si
// aprueba de verdad.
type Approver interface {
	Decidir(req ApprovalRequest) bool
}

// NotificacionApprover avisa (Termux opcional) pero NUNCA
// aprueba sola: siempre devuelve false.
type NotificacionApprover struct{ Avisar func(ApprovalRequest) }

func (n NotificacionApprover) Decidir(req ApprovalRequest) bool {
	if n.Avisar != nil {
		n.Avisar(req)
	}
	return false
}

// ChainApprover prueba aprobadores en orden; el primero que
// aprueba gana. La notificación puede ir en la cadena sin riesgo.
type ChainApprover []Approver

func (c ChainApprover) Decidir(req ApprovalRequest) bool {
	for _, a := range c {
		if a != nil && a.Decidir(req) {
			return true
		}
	}
	return false
}

// TextoLista resume la cola para CLI/chat sin secretos.
func TextoLista(reqs []ApprovalRequest) string {
	if len(reqs) == 0 {
		return "Cola de aprobaciones vacía 🐶."
	}
	var b strings.Builder
	b.WriteString("Aprobaciones 🐶 (chase approvals approve|reject|inspect <id>):\n")
	for _, r := range reqs {
		b.WriteString(fmt.Sprintf("• %s %s → %s [%s] %s\n", r.ID, r.Kind, r.Target, r.Estado, r.Resumen))
	}
	return strings.TrimRight(b.String(), "\n")
}
