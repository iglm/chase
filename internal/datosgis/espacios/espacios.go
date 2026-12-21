// Package espacios: espacios multiusuario familia/equipo con permisos.
// Delegar sin mezclar memorias: cada espacio tiene miembros con rol
// (propietario/editor/lector), recursos con dueño y auditoría de accesos.
// Nadie accede a un espacio ajeno sin membresía; el lector no escribe.
package espacios

import (
	"errors"
	"fmt"
	"time"
)

type Rol int

const (
	Lector Rol = iota
	Editor
	Propietario
)

func (r Rol) String() string { return []string{"lector", "editor", "propietario"}[r] }

type Acceso struct {
	Usuario, Recurso, Accion string
	Permitido                bool
	Fecha                    time.Time
}

type Espacio struct {
	Nombre    string
	Miembros  map[string]Rol
	Recursos  map[string]string // recurso -> contenido (referencia)
	Auditoria []Acceso
}

type Sistema struct{ Espacios map[string]*Espacio }

func Nuevo() *Sistema { return &Sistema{Espacios: map[string]*Espacio{}} }

func (s *Sistema) Crear(nombre, propietario string) (*Espacio, error) {
	if _, existe := s.Espacios[nombre]; existe {
		return nil, fmt.Errorf("espacio %s ya existe", nombre)
	}
	e := &Espacio{Nombre: nombre, Miembros: map[string]Rol{propietario: Propietario}, Recursos: map[string]string{}}
	s.Espacios[nombre] = e
	return e, nil
}

func (e *Espacio) Invitar(por, usuario string, rol Rol) error {
	if e.Miembros[por] != Propietario {
		return errors.New("solo el propietario invita")
	}
	e.Miembros[usuario] = rol
	return nil
}

func (e *Espacio) Revocar(por, usuario string) error {
	if e.Miembros[por] != Propietario {
		return errors.New("solo el propietario revoca")
	}
	if e.Miembros[usuario] == Propietario {
		return errors.New("no se revoca al propietario")
	}
	delete(e.Miembros, usuario)
	return nil
}

var ErrSinPermiso = errors.New("sin permiso en este espacio")

func (e *Espacio) registrar(usuario, recurso, accion string, ok bool, ahora time.Time) {
	e.Auditoria = append(e.Auditoria, Acceso{usuario, recurso, accion, ok, ahora})
}

// Escribir exige editor o propietario; queda auditado pase o no.
func (e *Espacio) Escribir(usuario, recurso, contenido string, ahora time.Time) error {
	rol, miembro := e.Miembros[usuario]
	ok := miembro && rol >= Editor
	e.registrar(usuario, recurso, "escribir", ok, ahora)
	if !ok {
		return fmt.Errorf("%w: %s no puede escribir en %s", ErrSinPermiso, usuario, e.Nombre)
	}
	e.Recursos[recurso] = contenido
	return nil
}

func (e *Espacio) Leer(usuario, recurso string, ahora time.Time) (string, error) {
	_, miembro := e.Miembros[usuario]
	e.registrar(usuario, recurso, "leer", miembro, ahora)
	if !miembro {
		return "", fmt.Errorf("%w: %s no es miembro de %s", ErrSinPermiso, usuario, e.Nombre)
	}
	v, existe := e.Recursos[recurso]
	if !existe {
		return "", fmt.Errorf("recurso %s no existe en %s", recurso, e.Nombre)
	}
	return v, nil
}

// AccesosDenegados para revisión del propietario.
func (e *Espacio) AccesosDenegados() []Acceso {
	var out []Acceso
	for _, a := range e.Auditoria {
		if !a.Permitido {
			out = append(out, a)
		}
	}
	return out
}
