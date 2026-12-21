// Package gobernados modela correo, calendario y contactos bajo permisos:
// leer no es enviar, preparar un borrador no es publicarlo. Nada sale sin
// permiso de envío Y aprobación explícita registrada; este paquete no
// habla con ningún servidor, es el modelo de gobierno que el conector
// real debe obedecer.
package gobernados

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

type Permiso string

const (
	LeerCorreo     Permiso = "correo.leer"
	BorradorCorreo Permiso = "correo.borrador"
	EnviarCorreo   Permiso = "correo.enviar"
	LeerCalendario Permiso = "calendario.leer"
	CrearEvento    Permiso = "calendario.crear"
	LeerContactos  Permiso = "contactos.leer"
)

type Politica struct {
	Actor    string
	Permisos map[Permiso]bool
}

func (p Politica) Puede(perm Permiso) bool { return p.Permisos[perm] }

func (p Politica) Exigir(perm Permiso) error {
	if !p.Puede(perm) {
		return fmt.Errorf("gobernados: %s no tiene permiso %s", p.Actor, perm)
	}
	return nil
}

// Auditoria registra cada acción gobernada (quién, qué, cuándo, resultado).
type Registro struct {
	Cuando    time.Time
	Actor     string
	Accion    string
	Detalle   string
	Permitido bool
}

type Auditoria struct{ Registros []Registro }

func (a *Auditoria) Anotar(r Registro) { a.Registros = append(a.Registros, r) }

// ---------- Correo ----------

type Correo struct {
	ID        string
	De        string
	Para      []string
	Asunto    string
	Cuerpo    string
	Fecha     time.Time
	Leido     bool
	Etiquetas []string
}

// Triaje clasifica por reglas dadas (remitente/asunto contiene -> etiqueta).
// No borra ni archiva: solo etiqueta para que el dueño decida.
type ReglaTriaje struct {
	Contiene string // en remitente o asunto, sin distinguir mayúsculas
	Etiqueta string
}

func Triaje(correos []Correo, reglas []ReglaTriaje) []Correo {
	out := make([]Correo, len(correos))
	copy(out, correos)
	for i := range out {
		hay := strings.ToLower(out[i].De + " " + out[i].Asunto)
		for _, r := range reglas {
			if strings.Contains(hay, strings.ToLower(r.Contiene)) {
				out[i].Etiquetas = append(out[i].Etiquetas, r.Etiqueta)
			}
		}
	}
	return out
}

type Borrador struct {
	ID          string
	Para        []string
	Asunto      string
	Cuerpo      string
	CreadoPor   string
	Creado      time.Time
	AprobadoPor string // vacío = nadie lo aprobó; no puede enviarse
	Enviado     bool
}

type Buzon struct {
	Borradores []*Borrador
	Auditoria  *Auditoria
}

func (b *Buzon) CrearBorrador(p Politica, id string, para []string, asunto, cuerpo string, ahora time.Time) (*Borrador, error) {
	if err := p.Exigir(BorradorCorreo); err != nil {
		b.anotar(p.Actor, "borrador.crear", id, false, ahora)
		return nil, err
	}
	if id == "" || len(para) == 0 || asunto == "" {
		return nil, errors.New("gobernados: borrador exige id, destinatario y asunto")
	}
	d := &Borrador{ID: id, Para: para, Asunto: asunto, Cuerpo: cuerpo, CreadoPor: p.Actor, Creado: ahora}
	b.Borradores = append(b.Borradores, d)
	b.anotar(p.Actor, "borrador.crear", id, true, ahora)
	return d, nil
}

// Aprobar registra la aprobación de una persona; el creador no se aprueba
// a sí mismo salvo que la política lo declare con el permiso de envío y
// sea el dueño (actor == aprobadoPor se rechaza siempre: separación).
func (b *Buzon) Aprobar(d *Borrador, aprobadoPor string, ahora time.Time) error {
	if aprobadoPor == "" {
		return errors.New("gobernados: aprobación exige quién aprueba")
	}
	if aprobadoPor == d.CreadoPor {
		b.anotar(aprobadoPor, "borrador.aprobar", d.ID, false, ahora)
		return errors.New("gobernados: quien creó el borrador no lo aprueba a sí mismo")
	}
	d.AprobadoPor = aprobadoPor
	b.anotar(aprobadoPor, "borrador.aprobar", d.ID, true, ahora)
	return nil
}

// Enviar exige permiso correo.enviar Y aprobación previa. No envía de
// verdad: marca y devuelve el borrador listo para que el conector real lo
// despache; si falta algo, error y queda en borrador.
func (b *Buzon) Enviar(p Politica, d *Borrador, ahora time.Time) error {
	if err := p.Exigir(EnviarCorreo); err != nil {
		b.anotar(p.Actor, "correo.enviar", d.ID, false, ahora)
		return err
	}
	if d.AprobadoPor == "" {
		b.anotar(p.Actor, "correo.enviar", d.ID, false, ahora)
		return errors.New("gobernados: borrador sin aprobación, no se envía")
	}
	if d.Enviado {
		return errors.New("gobernados: ya enviado, no se reenvía")
	}
	d.Enviado = true
	b.anotar(p.Actor, "correo.enviar", d.ID+" aprobado por "+d.AprobadoPor, true, ahora)
	return nil
}

func (b *Buzon) anotar(actor, accion, detalle string, ok bool, cuando time.Time) {
	if b.Auditoria != nil {
		b.Auditoria.Anotar(Registro{cuando, actor, accion, detalle, ok})
	}
}

// ---------- Calendario ----------

type Evento struct {
	ID     string
	Titulo string
	Inicio time.Time
	Fin    time.Time
	Lugar  string
}

func (e Evento) Validar() error {
	if e.ID == "" || e.Titulo == "" || e.Inicio.IsZero() || !e.Fin.After(e.Inicio) {
		return errors.New("gobernados: evento exige id, título y fin > inicio")
	}
	return nil
}

// Vencimientos: eventos que empiezan en [ahora, ahora+ventana], ordenados.
func Vencimientos(eventos []Evento, ahora time.Time, ventana time.Duration) []Evento {
	var out []Evento
	for _, e := range eventos {
		if !e.Inicio.Before(ahora) && !e.Inicio.After(ahora.Add(ventana)) {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Inicio.Before(out[j].Inicio) })
	return out
}

// Conflictos: pares de eventos que se solapan en el tiempo.
func Conflictos(eventos []Evento) [][2]string {
	var out [][2]string
	for i := 0; i < len(eventos); i++ {
		for j := i + 1; j < len(eventos); j++ {
			a, b := eventos[i], eventos[j]
			if a.Inicio.Before(b.Fin) && b.Inicio.Before(a.Fin) {
				out = append(out, [2]string{a.ID, b.ID})
			}
		}
	}
	return out
}

// ---------- Contactos ----------

type Contacto struct {
	Nombre   string
	Correo   string
	Telefono string
	Vereda   string
	Notas    string
}

// BuscarContactos por subcadena en nombre/vereda/correo, con permiso.
func BuscarContactos(p Politica, contactos []Contacto, consulta string) ([]Contacto, error) {
	if err := p.Exigir(LeerContactos); err != nil {
		return nil, err
	}
	q := strings.ToLower(strings.TrimSpace(consulta))
	var out []Contacto
	for _, c := range contactos {
		if q == "" || strings.Contains(strings.ToLower(c.Nombre+" "+c.Vereda+" "+c.Correo), q) {
			out = append(out, c)
		}
	}
	return out, nil
}
