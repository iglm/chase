// Package inbox is the durable inbox/outbox for Chase channels:
// zero message loss across restarts, at 0 tokens, stdlib only.
//
// Why not SQLite: Chase ships as one light static Go binary for
// humble hardware (old PCs, USB, Termux). Every SQLite driver for
// Go either needs cgo (breaks the static cross-compiled binary)
// or drags in a large pure-Go engine (breaks the light-binary
// philosophy). The load here is tiny — one owner's chats — so an
// append-only JSONL write-ahead log with fsync per record gives
// the same durability contract that matters: a message is on disk
// before it is acknowledged, state transitions are replayed on
// open, and a torn last line from a power cut is ignored instead
// of corrupting the store. Pruning rewrites the WAL atomically.
//
// Contract:
//   - Inbox key is channel + external id: re-delivery by the
//     channel (Telegram offset replay, WhatsApp webhook retry)
//     deduplicates instead of answering twice.
//   - States: pending -> processing -> done, or dead_letter after
//     MaxAttempts failures. A processing message whose lock has
//     expired returns to pending on open (its owner died).
//   - Lock per chat: at most one processing message per chat, so
//     a chat is answered in order even with parallel workers.
//   - Outbox key is turn + chunk: a long reply split in chunks is
//     delivered chunk by chunk, each marked delivered durably, so
//     a restart resumes at the first undelivered chunk instead of
//     repeating or losing the reply.
//   - Secrets never enter the WAL: text is redacted with
//     memory.LooksSecretText/RedactSecrets before enqueue.
package inbox

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/memory"
	"github.com/iglm/chase/internal/semsearch"
	"github.com/iglm/chase/internal/statefile"
)

// Status is the inbox message state.
type Status string

const (
	Pending    Status = "pending"
	Processing Status = "processing"
	Done       Status = "done"
	DeadLetter Status = "dead_letter"
)

// Message is one inbound channel message.
type Message struct {
	ID         string    `json:"id"` // channel + "\x00" + external id
	Channel    string    `json:"channel"`
	ExternalID string    `json:"external_id"`
	ChatID     string    `json:"chat_id"`
	Text       string    `json:"text"` // redacted before it ever reaches disk
	Status     Status    `json:"status"`
	Attempts   int       `json:"attempts"`
	Seq        uint64    `json:"seq"`
	EnqueuedAt time.Time `json:"enqueued_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	LockUntil  time.Time `json:"lock_until,omitempty"`
	LastError  string    `json:"last_error,omitempty"`
}

// Outbound is one chunk of an outbound reply.
type Outbound struct {
	ID          string    `json:"id"` // turn + "\x00" + chunk
	TurnID      string    `json:"turn_id"`
	Chunk       int       `json:"chunk"`
	Channel     string    `json:"channel"`
	ChatID      string    `json:"chat_id"`
	Text        string    `json:"text"` // redacted before it ever reaches disk
	Delivered   bool      `json:"delivered"`
	Seq         uint64    `json:"seq"`
	CreatedAt   time.Time `json:"created_at"`
	DeliveredAt time.Time `json:"delivered_at,omitempty"`
}

// Options tunes the store. Zero values get safe defaults.
type Options struct {
	LockTTL     time.Duration // processing lock; default 5m
	MaxAttempts int           // failures before dead_letter; default 5
	Now         func() time.Time
	// Poda automática del WAL (P1): al superar AutoPruneAt
	// registros se reescribe conservando AutoPruneKeep
	// terminales recientes. 0 = 4000/500; negativo desactiva.
	// Antes Prune existía sin llamador y el WAL crecía siempre.
	AutoPruneAt   int
	AutoPruneKeep int
}

// Store is a WAL-backed inbox/outbox in one directory. Safe for
// concurrent goroutines and for several Chase processes sharing
// the directory: every operation reloads under a file lock.
type Store struct {
	dir      string
	wal      string
	lockTTL  time.Duration
	maxAtt   int
	now      func() time.Time
	mu       sync.Mutex
	inbox    map[string]*Message
	outbox   map[string]*Outbound
	maxSeq   uint64
	loadedOK bool
	// Caché de replay (P1): cada operación re-parseaba el WAL
	// entero bajo lock — O(N) por mensaje, O(N²) en la vida del
	// canal. Con el sello del archivo (mismo inode, tamaño y
	// mtime) se salta el replay; cualquier escritura ajena
	// cambia el sello y fuerza recarga. Todo bajo el file lock,
	// así que el archivo no cambia entre stat y lectura.
	walInfo    os.FileInfo
	walRecords int
	autoAt     int
	autoKeep   int
	pruneFloor int
}

type record struct {
	V   int       `json:"v"`
	In  *Message  `json:"in,omitempty"`
	Out *Outbound `json:"out,omitempty"`
}

// Open creates or replays the store in dir (0700, WAL 0600) and
// recovers processing messages whose lock already expired.
func Open(dir string, opts Options) (*Store, error) {
	if opts.LockTTL <= 0 {
		opts.LockTTL = 5 * time.Minute
	}
	if opts.MaxAttempts <= 0 {
		opts.MaxAttempts = 5
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.AutoPruneAt == 0 {
		opts.AutoPruneAt = 4000
	}
	if opts.AutoPruneKeep == 0 {
		opts.AutoPruneKeep = 500
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	s := &Store{
		dir: dir, wal: filepath.Join(dir, "inbox-outbox.wal.jsonl"),
		lockTTL: opts.LockTTL, maxAtt: opts.MaxAttempts, now: opts.Now,
		inbox: map[string]*Message{}, outbox: map[string]*Outbound{},
		autoAt: opts.AutoPruneAt, autoKeep: opts.AutoPruneKeep,
	}
	err := s.withLock(func() error {
		if err := s.reloadLocked(); err != nil {
			return err
		}
		// Recovery: a processing lock that expired means its owner
		// process died mid-turn. Return it to pending durably so
		// the message is answered, not lost.
		now := s.now()
		for _, m := range s.sortedInbox() {
			if m.Status == Processing && !m.LockUntil.After(now) {
				m.Status = Pending
				m.LockUntil = time.Time{}
				m.UpdatedAt = now
				if err := s.appendLocked(record{V: 1, In: cloneMsg(m)}); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s, nil
}

func cloneMsg(m *Message) *Message   { c := *m; return &c }
func cloneOut(o *Outbound) *Outbound { c := *o; return &c }
func inboxKey(channel, ext string) string {
	return channel + "\x00" + ext
}
func outboxKey(turn string, chunk int) string {
	return fmt.Sprintf("%s\x00%d", turn, chunk)
}

// redact keeps secrets out of the WAL: prose credentials via
// memory.RedactSecrets, then any remaining secret-shaped word
// (token shapes) replaced whole.
func redact(text string) string {
	out := memory.RedactSecrets(text)
	if !memory.LooksSecretText(out) {
		return out
	}
	fields := strings.Fields(out)
	for i, w := range fields {
		if semsearch.LooksSecret(w) || memory.LooksSecretText(w) {
			fields[i] = "[redactado]"
		}
	}
	out = strings.Join(fields, " ")
	if memory.LooksSecretText(out) {
		// Still secret-shaped as a whole: keep the shape of the
		// message, drop the content. Never write it raw.
		return "[redactado]"
	}
	return out
}

func (s *Store) withLock(fn func() error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return statefile.WithFileLock(s.wal, 10*time.Second, 30*time.Second, func() error {
		if err := fn(); err != nil {
			return err
		}
		s.maybeAutoPruneLocked()
		return nil
	})
}

// maybeAutoPruneLocked poda el WAL cuando supera el umbral. Un
// fallo de poda no tumba la operación ya durable: se reintenta
// en la siguiente. Si no había nada podable (todo pendiente),
// no se reescribe en cada operación: piso hasta +1000 registros.
func (s *Store) maybeAutoPruneLocked() {
	if s.autoAt <= 0 || s.walRecords <= s.autoAt || s.walRecords <= s.pruneFloor {
		return
	}
	removed, err := s.pruneLocked(s.autoKeep)
	if err == nil && removed == 0 {
		s.pruneFloor = s.walRecords + 1000
	}
}

// reloadLocked replays the WAL. A torn final line (power cut
// mid-append) is ignored; corruption anywhere else fails closed.
func (s *Store) reloadLocked() error {
	info, err := os.Stat(s.wal)
	if errors.Is(err, os.ErrNotExist) {
		if s.loadedOK && s.walInfo == nil {
			return nil
		}
		s.inbox = map[string]*Message{}
		s.outbox = map[string]*Outbound{}
		s.maxSeq = 0
		s.walInfo = nil
		s.walRecords = 0
		s.loadedOK = true
		return nil
	}
	if err != nil {
		return err
	}
	if s.loadedOK && s.walInfo != nil && os.SameFile(info, s.walInfo) &&
		info.Size() == s.walInfo.Size() && info.ModTime().Equal(s.walInfo.ModTime()) {
		return nil // sin cambios desde el último replay
	}
	s.inbox = map[string]*Message{}
	s.outbox = map[string]*Outbound{}
	s.maxSeq = 0
	s.walRecords = 0
	f, err := os.Open(s.wal)
	if err != nil {
		return err
	}
	defer f.Close()
	// Replay en streaming (sin cargar todas las líneas): se
	// procesa cada línea al llegar la siguiente; la última se
	// tolera rota (corte de energía), el resto falla cerrado.
	apply := func(line []byte) error {
		var r record
		if err := json.Unmarshal(line, &r); err != nil {
			return err
		}
		s.walRecords++
		if r.In != nil {
			s.inbox[r.In.ID] = r.In
			if r.In.Seq > s.maxSeq {
				s.maxSeq = r.In.Seq
			}
		}
		if r.Out != nil {
			s.outbox[r.Out.ID] = r.Out
			if r.Out.Seq > s.maxSeq {
				s.maxSeq = r.Out.Seq
			}
		}
		return nil
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	var prev []byte
	lineNo := 0
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		lineNo++
		if prev != nil {
			if err := apply(prev); err != nil {
				return fmt.Errorf("inbox: WAL corrupto en línea %d: %w", lineNo-1, err)
			}
		}
		prev = append(prev[:0], line...)
	}
	if err := sc.Err(); err != nil {
		return err
	}
	if prev != nil {
		_ = apply(prev) // cola rota de un corte: nunca se confirmó
	}
	s.walInfo = info
	s.loadedOK = true
	return nil
}

// appendLocked writes one record and fsyncs before returning:
// acknowledged means on disk.
func (s *Store) appendLocked(r record) error {
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(s.wal, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(append(data, '\n')); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	_ = os.Chmod(s.wal, 0o600)
	if d, err := os.Open(s.dir); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	s.walRecords++
	if info, err := os.Stat(s.wal); err == nil {
		s.walInfo = info
	}
	return nil
}

func (s *Store) sortedInbox() []*Message {
	out := make([]*Message, 0, len(s.inbox))
	for _, m := range s.inbox {
		out = append(out, m)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Seq < out[j].Seq })
	return out
}

func (s *Store) sortedOutbox() []*Outbound {
	out := make([]*Outbound, 0, len(s.outbox))
	for _, o := range s.outbox {
		out = append(out, o)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Seq < out[j].Seq })
	return out
}

// Enqueue stores an inbound message durably before the channel is
// acknowledged. created=false means this channel+external id was
// already known (re-delivery): the existing message is returned
// and nothing is duplicated.
func (s *Store) Enqueue(channel, externalID, chatID, text string) (msg Message, created bool, err error) {
	if channel == "" || externalID == "" || chatID == "" {
		return Message{}, false, errors.New("inbox: canal, id externo y chat son obligatorios")
	}
	err = s.withLock(func() error {
		if err := s.reloadLocked(); err != nil {
			return err
		}
		id := inboxKey(channel, externalID)
		if old, ok := s.inbox[id]; ok {
			msg = *old
			return nil
		}
		now := s.now()
		s.maxSeq++
		m := &Message{
			ID: id, Channel: channel, ExternalID: externalID, ChatID: chatID,
			Text: redact(text), Status: Pending, Seq: s.maxSeq,
			EnqueuedAt: now, UpdatedAt: now,
		}
		if err := s.appendLocked(record{V: 1, In: cloneMsg(m)}); err != nil {
			return err
		}
		s.inbox[id] = m
		msg = *m
		created = true
		return nil
	})
	return msg, created, err
}

// ClaimNext takes the oldest pending message whose chat has no
// unexpired processing message (lock per chat, order preserved).
// chatID="" claims across chats. ok=false: nothing claimable now.
func (s *Store) ClaimNext(chatID string) (msg Message, ok bool, err error) {
	err = s.withLock(func() error {
		if err := s.reloadLocked(); err != nil {
			return err
		}
		now := s.now()
		busy := map[string]bool{}
		for _, m := range s.inbox {
			if m.Status == Processing && m.LockUntil.After(now) {
				busy[m.ChatID] = true
			}
		}
		for _, m := range s.sortedInbox() {
			claimable := m.Status == Pending ||
				(m.Status == Processing && !m.LockUntil.After(now))
			if !claimable || busy[m.ChatID] {
				continue
			}
			if chatID != "" && m.ChatID != chatID {
				continue
			}
			m.Status = Processing
			m.LockUntil = now.Add(s.lockTTL)
			m.UpdatedAt = now
			if err := s.appendLocked(record{V: 1, In: cloneMsg(m)}); err != nil {
				return err
			}
			msg, ok = *m, true
			return nil
		}
		return nil
	})
	return msg, ok, err
}

// Complete marks a message done durably.
func (s *Store) Complete(id string) error {
	return s.transition(id, func(m *Message, now time.Time) {
		m.Status = Done
		m.LockUntil = time.Time{}
		m.LastError = ""
	})
}

// Fail records a failed attempt: back to pending, or dead_letter
// once MaxAttempts is reached. The error text is redacted too.
func (s *Store) Fail(id string, cause error) (Status, error) {
	var st Status
	err := s.transition(id, func(m *Message, now time.Time) {
		m.Attempts++
		m.LockUntil = time.Time{}
		if cause != nil {
			m.LastError = redact(cause.Error())
		}
		if m.Attempts >= s.maxAtt {
			m.Status = DeadLetter
		} else {
			m.Status = Pending
		}
		st = m.Status
	})
	return st, err
}

// DeadLetter parks a message that must never be retried as-is.
func (s *Store) DeadLetter(id, reason string) error {
	return s.transition(id, func(m *Message, now time.Time) {
		m.Status = DeadLetter
		m.LockUntil = time.Time{}
		m.LastError = redact(reason)
	})
}

func (s *Store) transition(id string, apply func(*Message, time.Time)) error {
	return s.withLock(func() error {
		if err := s.reloadLocked(); err != nil {
			return err
		}
		m, ok := s.inbox[id]
		if !ok {
			return fmt.Errorf("inbox: mensaje desconocido %q", id)
		}
		now := s.now()
		apply(m, now)
		m.UpdatedAt = now
		return s.appendLocked(record{V: 1, In: cloneMsg(m)})
	})
}

// EnqueueOutbound stores one reply chunk durably, deduplicated by
// turn+chunk so re-running a turn never duplicates a chunk.
func (s *Store) EnqueueOutbound(turnID string, chunk int, channel, chatID, text string) (out Outbound, created bool, err error) {
	if turnID == "" || chunk < 0 || channel == "" || chatID == "" {
		return Outbound{}, false, errors.New("inbox: turno, trozo, canal y chat son obligatorios")
	}
	err = s.withLock(func() error {
		if err := s.reloadLocked(); err != nil {
			return err
		}
		id := outboxKey(turnID, chunk)
		if old, ok := s.outbox[id]; ok {
			out = *old
			return nil
		}
		s.maxSeq++
		o := &Outbound{
			ID: id, TurnID: turnID, Chunk: chunk, Channel: channel,
			ChatID: chatID, Text: redact(text), Seq: s.maxSeq,
			CreatedAt: s.now(),
		}
		if err := s.appendLocked(record{V: 1, Out: cloneOut(o)}); err != nil {
			return err
		}
		s.outbox[id] = o
		out, created = *o, true
		return nil
	})
	return out, created, err
}

// PendingOutbound returns undelivered chunks in enqueue order:
// after a restart, delivery resumes exactly here.
func (s *Store) PendingOutbound() ([]Outbound, error) {
	var out []Outbound
	err := s.withLock(func() error {
		if err := s.reloadLocked(); err != nil {
			return err
		}
		for _, o := range s.sortedOutbox() {
			if !o.Delivered {
				out = append(out, *o)
			}
		}
		return nil
	})
	return out, err
}

// MarkDelivered records chunk delivery durably. Idempotent.
func (s *Store) MarkDelivered(id string) error {
	return s.withLock(func() error {
		if err := s.reloadLocked(); err != nil {
			return err
		}
		o, ok := s.outbox[id]
		if !ok {
			return fmt.Errorf("inbox: trozo desconocido %q", id)
		}
		if o.Delivered {
			return nil
		}
		o.Delivered = true
		o.DeliveredAt = s.now()
		return s.appendLocked(record{V: 1, Out: cloneOut(o)})
	})
}

// Stats counts messages by state, for status answers at 0 tokens.
type Stats struct {
	Pending, Processing, Done, DeadLetter int
	OutPending, OutDelivered              int
}

func (s *Store) Stats() (Stats, error) {
	var st Stats
	err := s.withLock(func() error {
		if err := s.reloadLocked(); err != nil {
			return err
		}
		for _, m := range s.inbox {
			switch m.Status {
			case Pending:
				st.Pending++
			case Processing:
				st.Processing++
			case Done:
				st.Done++
			case DeadLetter:
				st.DeadLetter++
			}
		}
		for _, o := range s.outbox {
			if o.Delivered {
				st.OutDelivered++
			} else {
				st.OutPending++
			}
		}
		return nil
	})
	return st, err
}

// Prune rewrites the WAL atomically keeping every unfinished
// message plus the newest keepDone completed inbox messages and
// delivered chunks. Dedup memory for pruned ids is intentionally
// dropped: channels do not re-deliver that far back, and the WAL
// must not grow forever on a humble disk.
func (s *Store) Prune(keepDone int) (removed int, err error) {
	if keepDone < 0 {
		keepDone = 0
	}
	err = s.withLock(func() error {
		if err := s.reloadLocked(); err != nil {
			return err
		}
		var perr error
		removed, perr = s.pruneLocked(keepDone)
		return perr
	})
	return removed, err
}

// pruneLocked reescribe el WAL con el lock ya tomado y los
// mapas en memoria al día.
func (s *Store) pruneLocked(keepDone int) (removed int, err error) {
	if keepDone < 0 {
		keepDone = 0
	}
	{
		var keepIn []*Message
		var doneIn []*Message
		for _, m := range s.sortedInbox() {
			if m.Status == Done {
				doneIn = append(doneIn, m)
			} else {
				keepIn = append(keepIn, m)
			}
		}
		if len(doneIn) > keepDone {
			removed += len(doneIn) - keepDone
			doneIn = doneIn[len(doneIn)-keepDone:]
		}
		keepIn = append(keepIn, doneIn...)
		sort.Slice(keepIn, func(i, j int) bool { return keepIn[i].Seq < keepIn[j].Seq })

		var keepOut []*Outbound
		var doneOut []*Outbound
		for _, o := range s.sortedOutbox() {
			if o.Delivered {
				doneOut = append(doneOut, o)
			} else {
				keepOut = append(keepOut, o)
			}
		}
		if len(doneOut) > keepDone {
			removed += len(doneOut) - keepDone
			doneOut = doneOut[len(doneOut)-keepDone:]
		}
		keepOut = append(keepOut, doneOut...)
		sort.Slice(keepOut, func(i, j int) bool { return keepOut[i].Seq < keepOut[j].Seq })

		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		// Interleave by seq so replay order matches history.
		i, j := 0, 0
		for i < len(keepIn) || j < len(keepOut) {
			if j >= len(keepOut) || (i < len(keepIn) && keepIn[i].Seq < keepOut[j].Seq) {
				if err := enc.Encode(record{V: 1, In: keepIn[i]}); err != nil {
					return removed, err
				}
				i++
			} else {
				if err := enc.Encode(record{V: 1, Out: keepOut[j]}); err != nil {
					return removed, err
				}
				j++
			}
		}
		if err := statefile.WriteAtomic(s.wal, buf.Bytes()); err != nil {
			return removed, err
		}
		// Mapas y sello quedan como el WAL reescrito.
		s.inbox = map[string]*Message{}
		for _, m := range keepIn {
			s.inbox[m.ID] = m
		}
		s.outbox = map[string]*Outbound{}
		for _, o := range keepOut {
			s.outbox[o.ID] = o
		}
		s.walRecords = len(keepIn) + len(keepOut)
		if info, serr := os.Stat(s.wal); serr == nil {
			s.walInfo = info
		}
		return removed, nil
	}
}
