package desktopbackend

import (
	"errors"
	"sync"
	"time"
)

// Caducidad de una conversación temporal (D46).
type Caducidad string

const (
	AlCerrar   Caducidad = "al-cerrar"
	AlDia      Caducidad = "al-dia"
	EnFecha    Caducidad = "en-fecha"
	Permanente Caducidad = "permanente"
)

// SesionIncognito es el backend de incógnito (D46): vive solo en memoria,
// nunca se escribe a disco ni al almacén de sesiones/memoria permanente.
// La garantía es del backend, no del cliente: GuardarSesion y
// GuardarMemoriaPermanente devuelven error siempre.
type SesionIncognito struct {
	mu        sync.Mutex
	turnos    []string
	caducidad Caducidad
	vence     time.Time
	cerrada   bool
	Ahora     func() time.Time
}

func NuevaSesionIncognito(c Caducidad, vence time.Time) *SesionIncognito {
	if c == AlDia && vence.IsZero() {
		vence = time.Now().Add(24 * time.Hour)
	}
	return &SesionIncognito{caducidad: c, vence: vence, Ahora: time.Now}
}

var ErrIncognitoNoGuarda = errors.New("incógnito: el backend no guarda sesión ni memoria permanente")

// GuardarSesion siempre falla en incógnito (AnswerInSession no se usa).
func (s *SesionIncognito) GuardarSesion() error { return ErrIncognitoNoGuarda }

// GuardarMemoriaPermanente siempre falla en incógnito.
func (s *SesionIncognito) GuardarMemoriaPermanente(clave, valor string) error {
	return ErrIncognitoNoGuarda
}

// AgregarTurno guarda el turno solo en memoria volátil.
func (s *SesionIncognito) AgregarTurno(texto string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cerrada || s.expiradaLocked() {
		return errors.New("sesión incógnito cerrada o expirada")
	}
	s.turnos = append(s.turnos, texto)
	return nil
}

func (s *SesionIncognito) expiradaLocked() bool {
	if s.caducidad == AlCerrar {
		return s.cerrada
	}
	return !s.vence.IsZero() && s.Ahora().After(s.vence)
}

// Expirada dice si la sesión caducó; al expirar se borran los turnos.
func (s *SesionIncognito) Expirada() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.expiradaLocked() {
		s.turnos = nil
		return true
	}
	return false
}

// Turnos devuelve los turnos vivos; tras cerrar/expirar, ninguno (el dato no
// reaparece ni se sugiere en otra sesión, prueba D46).
func (s *SesionIncognito) Turnos() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cerrada || s.expiradaLocked() {
		s.turnos = nil
		return nil
	}
	return append([]string(nil), s.turnos...)
}

// Cerrar borra todo lo volátil.
func (s *SesionIncognito) Cerrar() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cerrada = true
	s.turnos = nil
}

// DecidirPersistencia es la compuerta del backend: en incógnito o con
// caducidad, nada va al almacén permanente.
func DecidirPersistencia(c Caducidad) (guardarSesion, guardarMemoria bool) {
	if c == Permanente {
		return true, true
	}
	return false, false
}
