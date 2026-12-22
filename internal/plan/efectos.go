package plan

// Reanudación con registro de efectos (Frente B): el WAL de
// internal/efectos es la fuente de verdad de si un efecto externo
// salió. ResumeConEfectos consulta ese registro paso a paso:
// confirmado = hecho con evidencia, ausente o nunca despachado =
// pendiente seguro, incierto = bloqueado en cuarentena (nunca
// pendiente, nunca reintento ciego).

import (
	"fmt"

	"github.com/iglm/chase/internal/efectos"
)

// ResumeConEfectos reanuda consultando el WAL de efectos para
// cada paso externo que quedó en_curso.
func (s *Store) ResumeConEfectos(ef *efectos.Store) (Plan, *Step, error) {
	if ef == nil {
		return s.resume(nil)
	}
	return s.resume(ef.Get)
}

// DeclararEfectoExterno marca un paso como productor de efecto
// externo registrado en el WAL (antes de despacharlo).
func (s *Store) DeclararEfectoExterno(num int, efectoID string) (Plan, error) {
	var out Plan
	err := s.mutate(func(f *file) error {
		p := activo(f)
		if p == nil {
			return ErrNotFound
		}
		for i := range p.Pasos {
			if p.Pasos[i].Num == num {
				p.Pasos[i].EfectoExterno = true
				p.Pasos[i].EfectoID = efectoID
				p.Actualizado = s.now()
				out = *p
				return nil
			}
		}
		return fmt.Errorf("%w: no hay paso %d", ErrInvalid, num)
	})
	return out, err
}

func (s *Store) resume(consulta func(id string) (efectos.Efecto, bool, error)) (Plan, *Step, error) {
	var out Plan
	err := s.mutate(func(f *file) error {
		p := activo(f)
		if p == nil {
			return ErrNotFound
		}
		for i := range p.Pasos {
			st := &p.Pasos[i]
			if st.Estado != PasoEnCurso {
				continue
			}
			if !st.EfectoExterno {
				p.transition(st, PasoPendiente, "reanudación tras reinicio: paso interrumpido", s.now())
				continue
			}
			// Paso externo interrumpido: solo el WAL dice si salió.
			id := st.EfectoID
			if id == "" {
				id = st.ID
			}
			var e efectos.Efecto
			var existe bool
			if consulta != nil {
				var err error
				e, existe, err = consulta(id)
				if err != nil {
					return err
				}
			}
			switch {
			case existe && (e.Estado == efectos.Confirmed || e.Estado == efectos.Compensated):
				st.Evidencia = Sanitize("Efecto externo confirmado en el registro (" + id + "): " + e.Evidencia)
				p.transition(st, PasoHecho, "reanudación: efecto externo ya confirmado, no se repite", s.now())
			case existe && (e.Estado == efectos.Absent || e.Estado == efectos.Prepared):
				// Consta que no salió (o nunca se despachó):
				// volver a pendiente es seguro, misma clave.
				p.transition(st, PasoPendiente, "reanudación: el registro prueba que el efecto no salió ("+string(e.Estado)+")", s.now())
			case consulta != nil && !existe:
				// Nunca se asentó en el WAL: no pudo despacharse
				// por el punto de estrangulamiento.
				p.transition(st, PasoPendiente, "reanudación: sin asiento en el registro de efectos, nunca se despachó", s.now())
			default:
				// Despachado sin confirmar, incierto o sin forma
				// de consultarlo: cuarentena. Bloquea a sus
				// dependientes; las ramas independientes avanzan.
				estado := "sin consultar"
				if existe {
					estado = string(e.Estado)
				}
				st.BlockKind = FailExternalError
				st.Evidencia = Sanitize(fmt.Sprintf(
					"Efecto externo %s incierto [%s]: no se reintenta a ciegas. Resolver con «chase efectos cuarentena» y la confirmación exacta del dueño.",
					id, estado))
				p.transition(st, PasoBloqueado, "reanudación: efecto externo incierto en cuarentena", s.now())
			}
		}
		if p.Estado == PlanBloqueado {
			// Solo se reactiva si ya no queda ningún paso bloqueado.
			bloqueado := false
			for _, st := range p.Pasos {
				if st.Estado == PasoBloqueado {
					bloqueado = true
				}
			}
			if !bloqueado {
				p.Estado = PlanActivo
			}
		}
		p.Actualizado = s.now()
		out = *p
		return nil
	})
	if err != nil {
		return Plan{}, nil, err
	}
	return out, out.Next(), nil
}
