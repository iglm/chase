// Package offlinesync es la sincronización offline de campo de
// Chase: lo recogido sin señal (GPX/KML, audios, fotos, notas)
// queda en un almacén local direccionado por huella y una
// bandeja de salida con estados; al reconectar se entrega una
// sola vez, reintentar no duplica y ningún original se
// sobrescribe jamás — ni el archivo de origen, ni el objeto
// local, ni el archivo ya presente en el destino.
//
// Contrato:
//   - Almacén por contenido: objects/<sha256>. El mismo blob
//     guardado dos veces es un solo objeto; un objeto existente
//     nunca se reescribe (escritura tmp + link sin sobrescribir,
//     y si su huella no coincide con su nombre se declara
//     corrupto en vez de pisarlo).
//   - Bandeja de salida idempotente: la clave de un registro es
//     nombre+huella. Re-agregar el mismo archivo devuelve el
//     registro existente (created=false), en cualquier estado.
//     Mismo nombre con distinta huella es otro registro: al
//     sincronizar conviven los dos, el segundo con nombre de
//     conflicto determinista (nombre.<huella>.ext).
//   - Estados: pending -> sending -> sent, o failed (reintentable)
//     si la entrega falla. El estado sending se persiste ANTES
//     de entregar; si el proceso muere a mitad, al reabrir con
//     el arriendo vencido vuelve a pending y el reintento
//     encuentra el archivo ya en destino con la misma huella:
//     se marca sent sin crear un segundo registro.
//   - Destino sin sobrescritura: DirDestination escribe con
//     tmp+link; si el nombre ya existe con la misma huella es
//     «ya estaba», si existe con otra huella se conserva el
//     original intacto y el nuevo entra con nombre de conflicto.
//
// Stdlib + statefile (lock entre procesos y escritura atómica),
// 0 tokens, sin red: el destino es una interfaz y la
// implementación de carpeta cubre USB/disco/carpeta sincronizada.
package offlinesync

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/statefile"
)

// State es el estado de un registro de la bandeja de salida.
type State string

const (
	Pending State = "pending" // guardado local, aún no entregado
	Sending State = "sending" // entrega en curso (persistido antes de entregar)
	Sent    State = "sent"    // entregado y confirmado en destino
	Failed  State = "failed"  // entrega fallida, reintentable al reconectar
)

// Entry es un registro de la bandeja: un nombre original y el
// blob (por huella) que lo respalda.
type Entry struct {
	ID          string `json:"id"` // sha256(nombre + "\x00" + huella): clave de idempotencia
	Name        string `json:"name"`
	Kind        string `json:"kind"` // gpx | kml | audio | foto | otro (o el declarado)
	Hash        string `json:"hash"` // sha256 del contenido
	Size        int64  `json:"size"`
	State       State  `json:"state"`
	Attempts    int    `json:"attempts"`
	Seq         uint64 `json:"seq"`
	RemoteName  string `json:"remote_name,omitempty"` // nombre final en destino
	Conflict    bool   `json:"conflict,omitempty"`    // entró con nombre de conflicto
	LastError   string `json:"last_error,omitempty"`
	CreatedUnix int64  `json:"created_unix"`
	UpdatedUnix int64  `json:"updated_unix"`
}

// Options ajusta el almacén. Cero = valores seguros.
type Options struct {
	// SendLease: un registro en sending más viejo que esto se
	// considera huérfano (su proceso murió) y vuelve a pending
	// al abrir. Default 10m.
	SendLease time.Duration
	Now       func() time.Time
}

// Store es el almacén local + bandeja de salida en un
// directorio. Seguro entre goroutines y entre procesos que
// compartan el directorio (lock de archivo por mutación).
type Store struct {
	dir       string
	objects   string
	manifest  string
	sendLease time.Duration
	now       func() time.Time
	mu        sync.Mutex
}

type manifestFile struct {
	Version int     `json:"version"`
	Entries []Entry `json:"entries"`
}

// Open crea o reabre el almacén en dir (0700) y recupera los
// registros sending huérfanos (arriendo vencido) a pending: su
// reintento es idempotente en destino, así que recuperarlos
// nunca duplica.
func Open(dir string, opts Options) (*Store, error) {
	if dir == "" {
		return nil, errors.New("offlinesync: directorio obligatorio")
	}
	if opts.SendLease <= 0 {
		opts.SendLease = 10 * time.Minute
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	s := &Store{
		dir: dir, objects: filepath.Join(dir, "objects"),
		manifest:  filepath.Join(dir, "outbox.json"),
		sendLease: opts.SendLease, now: opts.Now,
	}
	if err := os.MkdirAll(s.objects, 0o700); err != nil {
		return nil, err
	}
	err := s.withLock(func(entries []Entry) ([]Entry, bool, error) {
		changed := false
		now := s.now().Unix()
		for i := range entries {
			if entries[i].State == Sending &&
				now-entries[i].UpdatedUnix >= int64(s.sendLease/time.Second) {
				entries[i].State = Pending
				entries[i].UpdatedUnix = now
				changed = true
			}
		}
		return entries, changed, nil
	})
	if err != nil {
		return nil, err
	}
	return s, nil
}

// withLock recarga el manifiesto bajo lock de archivo, aplica
// fn y lo guarda atómico solo si fn declara cambio.
func (s *Store) withLock(fn func([]Entry) ([]Entry, bool, error)) error {
	return statefile.WithFileLock(s.manifest, 10*time.Second, 30*time.Second, func() error {
		entries, err := s.loadLocked()
		if err != nil {
			return err
		}
		out, changed, err := fn(entries)
		if err != nil || !changed {
			return err
		}
		return s.saveLocked(out)
	})
}

func (s *Store) loadLocked() ([]Entry, error) {
	b, err := os.ReadFile(s.manifest)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if len(strings.TrimSpace(string(b))) == 0 {
		return nil, nil
	}
	var m manifestFile
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("offlinesync: bandeja corrupta en %s: %w", s.manifest, err)
	}
	if m.Version != 1 {
		return nil, fmt.Errorf("offlinesync: versión de bandeja no soportada %d", m.Version)
	}
	sort.Slice(m.Entries, func(i, j int) bool { return m.Entries[i].Seq < m.Entries[j].Seq })
	return m.Entries, nil
}

func (s *Store) saveLocked(entries []Entry) error {
	b, err := json.MarshalIndent(manifestFile{Version: 1, Entries: entries}, "", "  ")
	if err != nil {
		return err
	}
	return statefile.WriteAtomic(s.manifest, append(b, '\n'))
}

// HashOf es la huella SHA-256 de un blob.
func HashOf(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func entryID(name, hash string) string {
	sum := sha256.Sum256([]byte(name + "\x00" + hash))
	return hex.EncodeToString(sum[:])
}

// KindOf clasifica por extensión: lo típico de una semana de
// campo. Lo desconocido es «otro», nunca se rechaza por tipo.
func KindOf(name string) string {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".gpx":
		return "gpx"
	case ".kml", ".kmz":
		return "kml"
	case ".mp3", ".m4a", ".wav", ".ogg", ".opus", ".aac", ".flac":
		return "audio"
	case ".jpg", ".jpeg", ".png", ".heic", ".heif", ".webp", ".gif":
		return "foto"
	default:
		return "otro"
	}
}

func validName(name string) error {
	if name == "" || name != filepath.Base(name) ||
		strings.ContainsAny(name, "/\\\x00") || name == "." || name == ".." {
		return fmt.Errorf("offlinesync: nombre de archivo inválido %q (solo el nombre, sin rutas)", name)
	}
	return nil
}

// writeObject guarda el blob como objects/<huella> sin
// sobrescribir nunca: tmp + link; si ya existe se verifica su
// huella y se conserva tal cual (corrupto se declara, no se pisa).
func (s *Store) writeObject(hash string, data []byte) error {
	dst := filepath.Join(s.objects, hash)
	if _, err := os.Stat(dst); err == nil {
		got, err := hashFile(dst)
		if err != nil {
			return err
		}
		if got != hash {
			return fmt.Errorf("offlinesync: objeto %s corrupto (su huella real es %s); no lo sobrescribo", hash[:12], got[:12])
		}
		return nil
	}
	tmp, err := os.CreateTemp(s.objects, ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Link(tmpName, dst); err != nil {
		if errors.Is(err, os.ErrExist) {
			return nil // otro proceso lo guardó primero: mismo contenido, un objeto
		}
		return err
	}
	return nil
}

func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Add guarda un blob en el almacén y lo encola en la bandeja.
// Idempotente por nombre+huella: re-agregar lo mismo devuelve
// el registro existente con created=false, en cualquier estado
// (ni duplica ni resucita un sent). Mismo nombre con otra
// huella crea un registro nuevo que convivirá con el anterior.
func (s *Store) Add(name, kind string, data []byte) (Entry, bool, error) {
	if err := validName(name); err != nil {
		return Entry{}, false, err
	}
	if kind == "" {
		kind = KindOf(name)
	}
	hash := HashOf(data)
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.writeObject(hash, data); err != nil {
		return Entry{}, false, err
	}
	id := entryID(name, hash)
	var out Entry
	created := false
	err := s.withLock(func(entries []Entry) ([]Entry, bool, error) {
		for _, e := range entries {
			if e.ID == id {
				out = e
				return entries, false, nil
			}
		}
		var maxSeq uint64
		for _, e := range entries {
			if e.Seq > maxSeq {
				maxSeq = e.Seq
			}
		}
		now := s.now().Unix()
		out = Entry{
			ID: id, Name: name, Kind: kind, Hash: hash,
			Size: int64(len(data)), State: Pending, Seq: maxSeq + 1,
			CreatedUnix: now, UpdatedUnix: now,
		}
		created = true
		return append(entries, out), true, nil
	})
	return out, created, err
}

// AddFile encola un archivo de campo leyéndolo: el original no
// se toca (solo lectura; ni contenido ni fecha cambian).
func (s *Store) AddFile(path string) (Entry, bool, error) {
	st, err := os.Stat(path)
	if err != nil {
		return Entry{}, false, err
	}
	if !st.Mode().IsRegular() {
		return Entry{}, false, fmt.Errorf("offlinesync: %s no es un archivo regular", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Entry{}, false, err
	}
	return s.Add(filepath.Base(path), "", data)
}

// List devuelve la bandeja en orden de registro.
func (s *Store) List() ([]Entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Entry
	err := s.withLock(func(entries []Entry) ([]Entry, bool, error) {
		out = append([]Entry(nil), entries...)
		return entries, false, nil
	})
	return out, err
}

// Stats cuenta registros por estado y objetos distintos.
type Stats struct {
	Pending, Sending, Sent, Failed int
	Objects                        int
	Bytes                          int64 // bytes de objetos distintos
}

func (s *Store) Stats() (Stats, error) {
	entries, err := s.List()
	if err != nil {
		return Stats{}, err
	}
	var st Stats
	seen := map[string]int64{}
	for _, e := range entries {
		switch e.State {
		case Pending:
			st.Pending++
		case Sending:
			st.Sending++
		case Sent:
			st.Sent++
		case Failed:
			st.Failed++
		}
		seen[e.Hash] = e.Size
	}
	st.Objects = len(seen)
	for _, n := range seen {
		st.Bytes += n
	}
	return st, nil
}

// Verify comprueba que cada registro tenga su objeto presente
// con tamaño y huella exactos. Devuelve los problemas en llano;
// vacío = almacén íntegro.
func (s *Store) Verify() ([]string, error) {
	entries, err := s.List()
	if err != nil {
		return nil, err
	}
	var problems []string
	checked := map[string]bool{}
	for _, e := range entries {
		if checked[e.Hash] {
			continue
		}
		checked[e.Hash] = true
		path := filepath.Join(s.objects, e.Hash)
		st, err := os.Stat(path)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: objeto %s ausente", e.Name, e.Hash[:12]))
			continue
		}
		if st.Size() != e.Size {
			problems = append(problems, fmt.Sprintf("%s: objeto %s mide %d, esperado %d", e.Name, e.Hash[:12], st.Size(), e.Size))
			continue
		}
		got, err := hashFile(path)
		if err != nil || got != e.Hash {
			problems = append(problems, fmt.Sprintf("%s: objeto %s corrupto (huella real %s)", e.Name, e.Hash[:12], got))
		}
	}
	return problems, nil
}

// --- Destino ---

// PutResult declara cómo quedó un blob en destino.
type PutResult struct {
	RemoteName string
	Existed    bool // ya estaba con la misma huella: no se escribió nada
	Conflict   bool // el nombre estaba ocupado por otra huella: entró con nombre de conflicto
}

// Destination recibe blobs al reconectar. Put debe ser
// idempotente y nunca sobrescribir: mismo nombre+huella =
// Existed; mismo nombre con otra huella = nombre de conflicto
// conservando ambos.
type Destination interface {
	Put(name, hash string, data []byte) (PutResult, error)
}

// DirDestination entrega en una carpeta (USB, disco, carpeta
// sincronizada por otro medio) sin sobrescribir jamás.
type DirDestination struct{ Dir string }

func conflictName(name, hash string, hashLen int) string {
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	return fmt.Sprintf("%s.%s%s", stem, hash[:hashLen], ext)
}

// Put escribe data como name si el nombre está libre; si está
// ocupado por la misma huella declara Existed sin tocarlo; si
// está ocupado por otra huella conserva ese original intacto y
// escribe con nombre de conflicto determinista por huella.
func (d DirDestination) Put(name, hash string, data []byte) (PutResult, error) {
	if err := validName(name); err != nil {
		return PutResult{}, err
	}
	if HashOf(data) != hash {
		return PutResult{}, fmt.Errorf("offlinesync: huella declarada no coincide con el contenido de %s", name)
	}
	if err := os.MkdirAll(d.Dir, 0o755); err != nil {
		return PutResult{}, err
	}
	candidates := []string{name, conflictName(name, hash, 12), conflictName(name, hash, len(hash))}
	for i, cand := range candidates {
		dst := filepath.Join(d.Dir, cand)
		if _, err := os.Stat(dst); err == nil {
			got, err := hashFile(dst)
			if err != nil {
				return PutResult{}, err
			}
			if got == hash {
				return PutResult{RemoteName: cand, Existed: true, Conflict: i > 0}, nil
			}
			continue // ocupado por otro contenido: el original queda intacto
		}
		if err := writeNoOverwrite(d.Dir, dst, data); err != nil {
			if errors.Is(err, os.ErrExist) {
				// Carrera: alguien lo creó entre el Stat y el
				// link. Reevaluar ese candidato sin pisarlo.
				got, herr := hashFile(dst)
				if herr == nil && got == hash {
					return PutResult{RemoteName: cand, Existed: true, Conflict: i > 0}, nil
				}
				continue
			}
			return PutResult{}, err
		}
		return PutResult{RemoteName: cand, Conflict: i > 0}, nil
	}
	return PutResult{}, fmt.Errorf("offlinesync: %s y sus nombres de conflicto están ocupados por otro contenido; no sobrescribo nada", name)
}

// writeNoOverwrite escribe vía tmp en el mismo directorio +
// link: si el destino apareció entretanto, link falla con
// ErrExist en vez de pisarlo (rename sí sobrescribiría).
func writeNoOverwrite(dir, dst string, data []byte) error {
	tmp, err := os.CreateTemp(dir, ".offlinesync-tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Link(tmpName, dst); err != nil {
		return err
	}
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}

// --- Sincronización ---

// Report declara una corrida de Sync en números verificables.
type Report struct {
	Attempted      int // registros intentados en esta corrida
	Sent           int // escritos nuevos en destino
	AlreadyPresent int // ya estaban con la misma huella (reintento idempotente)
	Conflicts      int // entraron con nombre de conflicto, original conservado
	Failed         int // quedaron failed, reintentables
	Remaining      int // pending+failed+sending tras la corrida
	Errors         []string
}

// Sync entrega todo lo pending/failed al destino, en orden de
// registro. Cada registro se marca sending (persistido) antes
// de entregar y sent/failed después; un fallo no detiene a los
// demás. Correr Sync dos veces —o reintentar tras reconectar—
// deja exactamente un registro por blob en destino: la segunda
// corrida no intenta nada ya sent, y un reintento de algo que
// sí llegó encuentra Existed por huella.
func (s *Store) Sync(dest Destination) (Report, error) {
	if dest == nil {
		return Report{}, errors.New("offlinesync: destino obligatorio")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var rep Report
	attempted := map[string]bool{}
	for {
		entry, ok, err := s.claimNext(attempted)
		if err != nil {
			return rep, err
		}
		if !ok {
			break
		}
		attempted[entry.ID] = true
		rep.Attempted++
		data, err := s.readObject(entry)
		var res PutResult
		if err == nil {
			res, err = dest.Put(entry.Name, entry.Hash, data)
		}
		if err != nil {
			rep.Failed++
			rep.Errors = append(rep.Errors, fmt.Sprintf("%s: %v", entry.Name, err))
			if ferr := s.finish(entry.ID, Failed, PutResult{}, err); ferr != nil {
				return rep, ferr
			}
			continue
		}
		if res.Existed {
			rep.AlreadyPresent++
		} else {
			rep.Sent++
		}
		if res.Conflict {
			rep.Conflicts++
		}
		if ferr := s.finish(entry.ID, Sent, res, nil); ferr != nil {
			return rep, ferr
		}
	}
	entries, err := s.listLocked()
	if err != nil {
		return rep, err
	}
	for _, e := range entries {
		if e.State != Sent {
			rep.Remaining++
		}
	}
	return rep, nil
}

func (s *Store) listLocked() ([]Entry, error) {
	var out []Entry
	err := s.withLock(func(entries []Entry) ([]Entry, bool, error) {
		out = append([]Entry(nil), entries...)
		return entries, false, nil
	})
	return out, err
}

// claimNext toma el registro entregable más viejo no intentado
// en esta corrida y lo pasa a sending persistido. Un sending
// fresco de otro proceso se respeta (no se reclama encima); uno
// con el arriendo vencido se reclama como reintento.
func (s *Store) claimNext(attempted map[string]bool) (Entry, bool, error) {
	var out Entry
	found := false
	err := s.withLock(func(entries []Entry) ([]Entry, bool, error) {
		now := s.now().Unix()
		for i := range entries {
			e := &entries[i]
			if attempted[e.ID] || e.State == Sent {
				continue
			}
			claimable := e.State == Pending || e.State == Failed ||
				(e.State == Sending && now-e.UpdatedUnix >= int64(s.sendLease/time.Second))
			if !claimable {
				continue
			}
			e.State = Sending
			e.Attempts++
			e.UpdatedUnix = now
			out, found = *e, true
			return entries, true, nil
		}
		return entries, false, nil
	})
	return out, found, err
}

func (s *Store) finish(id string, state State, res PutResult, cause error) error {
	return s.withLock(func(entries []Entry) ([]Entry, bool, error) {
		for i := range entries {
			if entries[i].ID != id {
				continue
			}
			entries[i].State = state
			entries[i].UpdatedUnix = s.now().Unix()
			if state == Sent {
				entries[i].RemoteName = res.RemoteName
				entries[i].Conflict = res.Conflict
				entries[i].LastError = ""
			} else if cause != nil {
				msg := cause.Error()
				if len(msg) > 300 {
					msg = msg[:300]
				}
				entries[i].LastError = msg
			}
			return entries, true, nil
		}
		return entries, false, fmt.Errorf("offlinesync: registro desconocido %s", id)
	})
}

// readObject lee el blob y verifica su huella antes de
// entregarlo: un objeto corrupto se declara failed, nunca se
// entrega como si fuera el original.
func (s *Store) readObject(e Entry) ([]byte, error) {
	data, err := os.ReadFile(filepath.Join(s.objects, e.Hash))
	if err != nil {
		return nil, fmt.Errorf("objeto de %s ilegible: %w", e.Name, err)
	}
	if HashOf(data) != e.Hash {
		return nil, fmt.Errorf("objeto de %s corrupto: su huella no verifica, no lo entrego", e.Name)
	}
	return data, nil
}
