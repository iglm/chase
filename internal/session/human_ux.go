package session

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/iglm/chase/internal/statefile"
)

// BufferedMessage is one fragment of a mobile burst.
type BufferedMessage struct {
	Text      string
	Timestamp time.Time
}

// CoalesceBurst joins fragments sent within window of each other
// ("calcula la tir" / "flujos -100, 120") into one intent. A gap
// larger than the window starts a fresh message, so unrelated turns
// are never glued together.
func CoalesceBurst(msgs []BufferedMessage, window time.Duration) string {
	var parts []string
	for i, m := range msgs {
		t := strings.TrimSpace(m.Text)
		if t == "" {
			continue
		}
		if i > 0 && len(parts) > 0 && m.Timestamp.Sub(msgs[i-1].Timestamp) > window {
			parts = parts[:0]
		}
		parts = append(parts, t)
	}
	return strings.Join(parts, " ")
}

// StateSnapshot is one undoable state. Payloads are local state JSON
// (plan, note, list); secrets must never be snapshotted.
type StateSnapshot struct {
	ID          string    `json:"id"`
	Description string    `json:"description"`
	PayloadJSON []byte    `json:"payload_json"`
	CreatedAt   time.Time `json:"created_at"`
}

// UndoStack is a bounded snapshot pile (default 10), optionally
// persisted atomically at 0600 so "deshacer" survives a restart.
type UndoStack struct {
	MaxItems int             `json:"max_items"`
	Items    []StateSnapshot `json:"items"`
	Path     string          `json:"-"`
}

func NewUndoStack(maxItems int) *UndoStack {
	if maxItems <= 0 {
		maxItems = 10
	}
	return &UndoStack{MaxItems: maxItems}
}

// LoadUndoStack reads a persisted stack; a missing file is empty.
func LoadUndoStack(path string, maxItems int) *UndoStack {
	u := NewUndoStack(maxItems)
	u.Path = path
	if raw, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(raw, u)
		u.Path = path
		if u.MaxItems <= 0 {
			u.MaxItems = 10
		}
	}
	return u
}

func (u *UndoStack) save() error {
	if u.Path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(u.Path), 0o700); err != nil {
		return err
	}
	raw, err := json.Marshal(u)
	if err != nil {
		return err
	}
	return statefile.WriteAtomic(u.Path, raw)
}

// Push records the state before a mutation, trimming to the bound.
func (u *UndoStack) Push(desc string, stateJSON []byte) error {
	cp := append([]byte(nil), stateJSON...)
	u.Items = append(u.Items, StateSnapshot{
		ID:          fmt.Sprintf("snap-%d", time.Now().UnixNano()),
		Description: desc,
		PayloadJSON: cp,
		CreatedAt:   time.Now().UTC(),
	})
	if len(u.Items) > u.MaxItems {
		u.Items = u.Items[len(u.Items)-u.MaxItems:]
	}
	return u.save()
}

// Pop returns the most recent snapshot for restoration.
func (u *UndoStack) Pop() (StateSnapshot, error) {
	if len(u.Items) == 0 {
		return StateSnapshot{}, errors.New("no hay acciones recientes para deshacer")
	}
	last := u.Items[len(u.Items)-1]
	u.Items = u.Items[:len(u.Items)-1]
	return last, u.save()
}

var undoTriggers = []string{
	"deshacer", "deshaz eso", "deshaz el ultimo cambio", "volver atras",
	"vuelve atras", "revierte el ultimo cambio", "revertir",
	"me equivoque vuelve", "no mejor como estaba antes",
}

// IsUndoCommand matches natural undo phrasing, accent-insensitive.
func IsUndoCommand(input string) bool {
	q := strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if strings.ContainsRune("¿?¡!.,;:()\"'«»", r) {
			return ' '
		}
		return r
	}, strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u").
		Replace(strings.ToLower(strings.TrimSpace(input))))), " ")
	for _, tr := range undoTriggers {
		if q == tr || strings.HasPrefix(q, tr+" ") {
			return true
		}
	}
	return false
}
