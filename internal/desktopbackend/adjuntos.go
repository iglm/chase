package desktopbackend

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
	"sync"
)

// EstadoSubida de un adjunto grande (D26).
type EstadoSubida string

const (
	Subiendo EstadoSubida = "subiendo"
	Pausada  EstadoSubida = "pausada"
	Completa EstadoSubida = "completa"
)

// Subida es un adjunto grande recibido por trozos con pausa y reanudación.
// El estado vive en disco (meta JSON + archivo .part), así reanudar tras
// cerrar la app no empieza de cero. Nunca se carga entero en memoria.
type Subida struct {
	ID        string       `json:"id"`
	Nombre    string       `json:"nombre"`
	Total     int64        `json:"total"`
	SHA256    string       `json:"sha256_esperado,omitempty"`
	Estado    EstadoSubida `json:"estado"`
	Recibidos []int64      `json:"recibidos"` // offsets de trozos recibidos
	TamTrozo  int64        `json:"tam_trozo"`
	dir       string
	mu        sync.Mutex
}

// Adjuntos gestiona subidas en un directorio.
type Adjuntos struct {
	Dir string
}

func (a *Adjuntos) ruta(id, ext string) string { return filepath.Join(a.Dir, id+ext) }

// Iniciar crea (o reabre, para reanudar) una subida.
func (a *Adjuntos) Iniciar(id, nombre string, total, tamTrozo int64, shaEsperado string) (*Subida, error) {
	if total < 0 || tamTrozo <= 0 {
		return nil, errors.New("total/trozo inválidos")
	}
	if err := os.MkdirAll(a.Dir, 0o755); err != nil {
		return nil, err
	}
	if s, err := a.Abrir(id); err == nil {
		return s, nil // reanudación: ya existía
	}
	s := &Subida{ID: id, Nombre: nombre, Total: total, TamTrozo: tamTrozo, SHA256: shaEsperado, Estado: Subiendo, dir: a.Dir}
	f, err := os.OpenFile(a.ruta(id, ".part"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	if err := f.Truncate(total); err != nil { // preasignar: memoria estable
		f.Close()
		return nil, err
	}
	f.Close()
	return s, s.guardarMeta()
}

// Abrir reabre una subida existente desde disco (reanudación tras reinicio).
func (a *Adjuntos) Abrir(id string) (*Subida, error) {
	b, err := os.ReadFile(a.ruta(id, ".json"))
	if err != nil {
		return nil, err
	}
	var s Subida
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, err
	}
	s.dir = a.Dir
	return &s, nil
}

func (s *Subida) guardarMeta() error {
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	tmp := filepath.Join(s.dir, s.ID+".json.tmp")
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(s.dir, s.ID+".json"))
}

// EscribirTrozo escribe un trozo en su offset; idempotente (reenviar el
// mismo trozo no duplica progreso). Rechaza si está pausada o completa.
func (s *Subida) EscribirTrozo(offset int64, datos []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Estado != Subiendo {
		return fmt.Errorf("subida %s, no acepta trozos", s.Estado)
	}
	if offset < 0 || offset+int64(len(datos)) > s.Total {
		return fmt.Errorf("trozo fuera de rango: %d+%d de %d", offset, len(datos), s.Total)
	}
	f, err := os.OpenFile(filepath.Join(s.dir, s.ID+".part"), os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.WriteAt(datos, offset); err != nil {
		return err
	}
	for _, o := range s.Recibidos {
		if o == offset {
			return s.guardarMeta()
		}
	}
	s.Recibidos = append(s.Recibidos, offset)
	sort.Slice(s.Recibidos, func(i, j int) bool { return s.Recibidos[i] < s.Recibidos[j] })
	return s.guardarMeta()
}

// Pausar detiene la recepción conservando lo recibido.
func (s *Subida) Pausar() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Estado == Completa {
		return errors.New("ya completa")
	}
	s.Estado = Pausada
	return s.guardarMeta()
}

// Reanudar vuelve a aceptar trozos desde donde quedó.
func (s *Subida) Reanudar() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Estado == Completa {
		return errors.New("ya completa")
	}
	s.Estado = Subiendo
	return s.guardarMeta()
}

// BytesRecibidos suma los trozos recibidos (el último puede ser corto).
func (s *Subida) BytesRecibidos() int64 {
	var n int64
	for _, o := range s.Recibidos {
		tam := s.TamTrozo
		if o+tam > s.Total {
			tam = s.Total - o
		}
		n += tam
	}
	return n
}

// Progreso es la fracción 0..1 para la barra de la UI.
func (s *Subida) Progreso() float64 {
	if s.Total == 0 {
		return 1
	}
	return float64(s.BytesRecibidos()) / float64(s.Total)
}

// Faltantes lista los offsets que faltan (para reanudar pidiendo solo esos).
func (s *Subida) Faltantes() []int64 {
	tiene := map[int64]bool{}
	for _, o := range s.Recibidos {
		tiene[o] = true
	}
	var faltan []int64
	for o := int64(0); o < s.Total; o += s.TamTrozo {
		if !tiene[o] {
			faltan = append(faltan, o)
		}
	}
	return faltan
}

// Completar verifica que no falte nada y el SHA-256 si se declaró; renombra
// .part al nombre final. Si el hash no coincide, no completa.
func (s *Subida) Completar() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if faltan := s.Faltantes(); len(faltan) > 0 {
		return "", fmt.Errorf("faltan %d trozos", len(faltan))
	}
	part := filepath.Join(s.dir, s.ID+".part")
	if s.SHA256 != "" {
		f, err := os.Open(part)
		if err != nil {
			return "", err
		}
		h := sha256.New()
		_, err = io.Copy(h, f) // streaming: memoria estable con cientos de MB
		f.Close()
		if err != nil {
			return "", err
		}
		if hex.EncodeToString(h.Sum(nil)) != s.SHA256 {
			return "", errors.New("sha256 no coincide; subida no completada")
		}
	}
	destino := filepath.Join(s.dir, filepath.Base(s.Nombre))
	if err := os.Rename(part, destino); err != nil {
		return "", err
	}
	s.Estado = Completa
	return destino, s.guardarMeta()
}

// AnalizarPorPartes recorre un archivo grande en trozos llamando fn por cada
// parte (análisis por partes D26 sin cargarlo entero).
func AnalizarPorPartes(r io.Reader, tamTrozo int, fn func(parte []byte) error) (int64, error) {
	buf := make([]byte, tamTrozo)
	var total int64
	for {
		n, err := r.Read(buf)
		if n > 0 {
			total += int64(n)
			if err := fn(buf[:n]); err != nil {
				return total, err
			}
		}
		if errors.Is(err, io.EOF) {
			return total, nil
		}
		if err != nil {
			return total, err
		}
	}
}
