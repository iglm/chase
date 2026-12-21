// Package gestion es el núcleo general de gestión de Chase: contabilidad
// de cualquier negocio o finca, notas con enlaces y recordatorios, y
// contactos/clientes/caficultores con lugares, visitas y compromisos.
// Go nativo, solo biblioteca estándar, datos locales por usuario.
package gestion

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

const SchemaVersion = 1

var (
	ErrNotFound  = errors.New("gestion: no encontrado")
	ErrAmbiguous = errors.New("gestion: referencia ambigua")
	ErrInvalid   = errors.New("gestion: dato inválido")
)

type Business struct {
	ID        string    `json:"id"`
	Name      string    `json:"nombre"`
	Kind      string    `json:"tipo"` // finca, tienda, taller, restaurante, servicios...
	Currency  string    `json:"moneda"`
	CreatedAt time.Time `json:"creado"`
}

type Transaction struct {
	ID          string    `json:"id"`
	BusinessID  string    `json:"negocio_id"`
	Date        string    `json:"fecha"` // AAAA-MM-DD
	Type        string    `json:"tipo"`  // ingreso | gasto
	Category    string    `json:"categoria"`
	Description string    `json:"descripcion"`
	AmountCents int64     `json:"monto_centavos"`
	PaidCents   int64     `json:"pagado_centavos"`
	CostCenter  string    `json:"centro_costo,omitempty"` // lote, sucursal, proyecto, línea
	ContactID   string    `json:"contacto_id,omitempty"`
	ContactName string    `json:"contacto,omitempty"`
	DueDate     string    `json:"vencimiento,omitempty"`
	Method      string    `json:"metodo,omitempty"`
	Tags        []string  `json:"etiquetas,omitempty"`
	CreatedAt   time.Time `json:"creado"`
	UpdatedAt   time.Time `json:"actualizado"`
}

func (t Transaction) PendingCents() int64 { return t.AmountCents - t.PaidCents }
func (t Transaction) Status() string {
	switch {
	case t.PaidCents >= t.AmountCents:
		return "pagado"
	case t.PaidCents > 0:
		return "parcial"
	default:
		return "pendiente"
	}
}

type Place struct {
	Name     string  `json:"nombre"`
	Kind     string  `json:"tipo,omitempty"` // finca, lote, sucursal, local...
	AreaHa   float64 `json:"area_ha,omitempty"`
	Location string  `json:"ubicacion,omitempty"`
	Notes    string  `json:"notas,omitempty"`
}

type Visit struct {
	Date    string `json:"fecha"`
	Summary string `json:"resumen"`
	Next    string `json:"siguiente,omitempty"`
}

type Commitment struct {
	ID    string `json:"id"`
	Title string `json:"titulo"`
	Due   string `json:"vencimiento,omitempty"`
	Done  bool   `json:"cumplido"`
}

type HistoryEvent struct {
	At   time.Time `json:"en"`
	Text string    `json:"texto"`
}

type Contact struct {
	ID          string         `json:"id"`
	Name        string         `json:"nombre"`
	Kind        string         `json:"tipo"` // caficultor, cliente, proveedor, empleado, socio...
	Phone       string         `json:"telefono,omitempty"`
	Email       string         `json:"correo,omitempty"`
	Address     string         `json:"direccion,omitempty"`
	Tags        []string       `json:"etiquetas,omitempty"`
	Places      []Place        `json:"lugares,omitempty"` // fincas/lotes/sucursales
	Visits      []Visit        `json:"visitas,omitempty"`
	Commitments []Commitment   `json:"compromisos,omitempty"`
	History     []HistoryEvent `json:"historial,omitempty"`
	CreatedAt   time.Time      `json:"creado"`
	UpdatedAt   time.Time      `json:"actualizado"`
}

type Note struct {
	ID         string     `json:"id"`
	Title      string     `json:"titulo,omitempty"`
	Body       string     `json:"cuerpo"`
	Tags       []string   `json:"etiquetas,omitempty"`
	Links      []string   `json:"enlaces,omitempty"` // ids o referencias nota/contacto/negocio
	Reminder   *time.Time `json:"recordatorio,omitempty"`
	BusinessID string     `json:"negocio_id,omitempty"`
	ContactID  string     `json:"contacto_id,omitempty"`
	Archived   bool       `json:"archivada,omitempty"`
	CreatedAt  time.Time  `json:"creada"`
	UpdatedAt  time.Time  `json:"actualizada"`
}

type db struct {
	Version      int           `json:"schema_version"`
	Businesses   []Business    `json:"negocios"`
	Transactions []Transaction `json:"movimientos"`
	Contacts     []Contact     `json:"contactos"`
	Notes        []Note        `json:"notas"`
	Seq          int64         `json:"seq"`
}

func (d *db) normalize() {
	if d.Businesses == nil {
		d.Businesses = []Business{}
	}
	if d.Transactions == nil {
		d.Transactions = []Transaction{}
	}
	if d.Contacts == nil {
		d.Contacts = []Contact{}
	}
	if d.Notes == nil {
		d.Notes = []Note{}
	}
	if d.Version == 0 {
		d.Version = SchemaVersion
	}
}

// Store guarda un archivo por usuario bajo Root/users/<hash>/gestion.json.
// El id de usuario nunca se usa como ruta cruda: se hashea, así ningún
// canal puede escapar del directorio ni leer datos de otro usuario.
type Store struct {
	Root string
	Now  func() time.Time
	mu   sync.Mutex
}

func New(root string) *Store { return &Store{Root: root} }

func (s *Store) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Store) userDir(user string) (string, error) {
	user = strings.TrimSpace(user)
	if user == "" {
		return "", fmt.Errorf("%w: falta el usuario", ErrInvalid)
	}
	if strings.TrimSpace(s.Root) == "" {
		return "", fmt.Errorf("%w: falta la raíz de datos", ErrInvalid)
	}
	h := sha256.Sum256([]byte(user))
	return filepath.Join(s.Root, "users", hex.EncodeToString(h[:16])), nil
}

func (s *Store) path(user string) (string, error) {
	dir, err := s.userDir(user)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "gestion.json"), nil
}

func (s *Store) load(user string) (*db, string, error) {
	p, err := s.path(user)
	if err != nil {
		return nil, "", err
	}
	b, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		d := &db{}
		d.normalize()
		return d, p, nil
	}
	if err != nil {
		return nil, "", err
	}
	d := &db{}
	if err := json.Unmarshal(b, d); err != nil {
		return nil, "", fmt.Errorf("gestion.json corrupto: %w", err)
	}
	if d.Version > SchemaVersion {
		return nil, "", fmt.Errorf("gestion.json de una versión más nueva (%d > %d); no se degrada", d.Version, SchemaVersion)
	}
	d.normalize()
	return d, p, nil
}

func writeAtomic(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".gestion-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(b); err != nil {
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
	return os.Rename(name, path)
}

func (s *Store) save(path string, d *db) error {
	d.normalize()
	d.Version = SchemaVersion
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(path, append(b, '\n'))
}

func (s *Store) mutate(user string, fn func(*db) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, p, err := s.load(user)
	if err != nil {
		return err
	}
	if err := fn(d); err != nil {
		return err
	}
	return s.save(p, d)
}

func (s *Store) read(user string) (*db, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, _, err := s.load(user)
	return d, err
}

func newID(prefix string, d *db) string {
	d.Seq++
	var buf [5]byte
	if _, err := rand.Read(buf[:]); err == nil {
		return fmt.Sprintf("%s-%s", prefix, hex.EncodeToString(buf[:]))
	}
	return fmt.Sprintf("%s-%d", prefix, d.Seq)
}

var accentFold = strings.NewReplacer(
	"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n",
	"à", "a", "è", "e", "ì", "i", "ò", "o", "ù", "u",
)

func Normalize(s string) string {
	folded := accentFold.Replace(strings.ToLower(strings.TrimSpace(s)))
	var b strings.Builder
	space := false
	for _, r := range folded {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			b.WriteRune(r)
			space = false
		} else if !space && b.Len() > 0 {
			b.WriteByte(' ')
			space = true
		}
	}
	return strings.TrimSpace(b.String())
}

func clean(s string, max int) (string, error) {
	s = strings.Join(strings.Fields(s), " ")
	if len([]rune(s)) > max {
		return "", fmt.Errorf("%w: texto demasiado largo (máx %d)", ErrInvalid, max)
	}
	return s, nil
}

func cleanTags(tags []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range tags {
		t = strings.Trim(strings.Join(strings.Fields(t), " "), "#")
		if t == "" || seen[Normalize(t)] {
			continue
		}
		seen[Normalize(t)] = true
		out = append(out, t)
	}
	return out
}

func validDate(s string) error {
	if s == "" {
		return nil
	}
	if _, err := time.Parse("2006-01-02", s); err != nil {
		return fmt.Errorf("%w: fecha %q (usa AAAA-MM-DD)", ErrInvalid, s)
	}
	return nil
}

// FormatMoney formatea centavos en es-CO: 125000000 -> $1.250.000.
func FormatMoney(cents int64) string {
	neg := cents < 0
	if neg {
		cents = -cents
	}
	whole, frac := cents/100, cents%100
	digits := strconv.FormatInt(whole, 10)
	var parts []string
	for len(digits) > 3 {
		parts = append([]string{digits[len(digits)-3:]}, parts...)
		digits = digits[:len(digits)-3]
	}
	parts = append([]string{digits}, parts...)
	out := "$" + strings.Join(parts, ".")
	if frac != 0 {
		out += fmt.Sprintf(",%02d", frac)
	}
	if neg {
		return "-" + out
	}
	return out
}
