package gestion

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type ContactInput struct {
	Name, Kind, Phone, Email, Address string
	Tags                              []string
	Places                            []Place
}

func (s *Store) AddContact(user string, in ContactInput) (Contact, bool, error) {
	name, err := clean(in.Name, 200)
	if err != nil || name == "" {
		return Contact{}, false, fmt.Errorf("%w: el contacto necesita nombre", ErrInvalid)
	}
	kind, _ := clean(in.Kind, 60)
	if kind == "" {
		kind = "contacto"
	}
	var out Contact
	created := false
	err = s.mutate(user, func(d *db) error {
		for _, c := range d.Contacts {
			if Normalize(c.Name) == Normalize(name) && Normalize(c.Kind) == Normalize(kind) {
				out = c
				return nil
			}
		}
		now := s.now()
		out = Contact{
			ID: newID("con", d), Name: name, Kind: kind,
			Phone: strings.TrimSpace(in.Phone), Email: strings.TrimSpace(in.Email),
			Address: strings.TrimSpace(in.Address), Tags: cleanTags(in.Tags),
			Places: in.Places, CreatedAt: now, UpdatedAt: now,
			History: []HistoryEvent{{At: now, Text: "ficha creada"}},
		}
		d.Contacts = append(d.Contacts, out)
		created = true
		return nil
	})
	return out, created, err
}

func findContact(d *db, ref string) (Contact, error) {
	want := Normalize(ref)
	var partial []Contact
	for _, c := range d.Contacts {
		if c.ID == ref || Normalize(c.Name) == want {
			return c, nil
		}
		if want != "" && strings.Contains(Normalize(c.Name), want) {
			partial = append(partial, c)
		}
	}
	if len(partial) == 1 {
		return partial[0], nil
	}
	if len(partial) > 1 {
		var names []string
		for _, c := range partial {
			names = append(names, c.Name)
		}
		return Contact{}, fmt.Errorf("%w: %q coincide con %s", ErrAmbiguous, ref, strings.Join(names, ", "))
	}
	return Contact{}, fmt.Errorf("%w: contacto %q", ErrNotFound, ref)
}

func (s *Store) Contact(user, ref string) (Contact, error) {
	d, err := s.read(user)
	if err != nil {
		return Contact{}, err
	}
	return findContact(d, ref)
}

// Contacts lista por tipo (caficultor, cliente...) o búsqueda libre.
func (s *Store) Contacts(user, kind, query string) ([]Contact, error) {
	d, err := s.read(user)
	if err != nil {
		return nil, err
	}
	var out []Contact
	for _, c := range d.Contacts {
		if kind != "" && Normalize(c.Kind) != Normalize(kind) {
			continue
		}
		if query != "" {
			hay := Normalize(c.Name + " " + c.Kind + " " + c.Address + " " + strings.Join(c.Tags, " "))
			for _, p := range c.Places {
				hay += " " + Normalize(p.Name+" "+p.Location)
			}
			if !strings.Contains(hay, Normalize(query)) {
				continue
			}
		}
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return Normalize(out[i].Name) < Normalize(out[j].Name) })
	return out, nil
}

func (s *Store) mutateContact(user, ref string, fn func(*Contact) error) (Contact, error) {
	var out Contact
	err := s.mutate(user, func(d *db) error {
		c, err := findContact(d, ref)
		if err != nil {
			return err
		}
		for i := range d.Contacts {
			if d.Contacts[i].ID == c.ID {
				if err := fn(&d.Contacts[i]); err != nil {
					return err
				}
				d.Contacts[i].UpdatedAt = s.now()
				out = d.Contacts[i]
				return nil
			}
		}
		return ErrNotFound
	})
	return out, err
}

func (s *Store) AddPlace(user, ref string, p Place) (Contact, error) {
	p.Name, _ = clean(p.Name, 200)
	if p.Name == "" {
		return Contact{}, fmt.Errorf("%w: el lugar necesita nombre", ErrInvalid)
	}
	if p.Kind == "" {
		p.Kind = "lugar"
	}
	return s.mutateContact(user, ref, func(c *Contact) error {
		for _, old := range c.Places {
			if Normalize(old.Name) == Normalize(p.Name) {
				return nil
			}
		}
		c.Places = append(c.Places, p)
		c.History = append(c.History, HistoryEvent{At: s.now(), Text: "lugar agregado: " + p.Name})
		return nil
	})
}

func (s *Store) AddVisit(user, ref string, v Visit) (Contact, error) {
	if v.Date == "" {
		v.Date = s.now().Format("2006-01-02")
	}
	if err := validDate(v.Date); err != nil {
		return Contact{}, err
	}
	v.Summary, _ = clean(v.Summary, 1000)
	if v.Summary == "" {
		return Contact{}, fmt.Errorf("%w: la visita necesita resumen", ErrInvalid)
	}
	return s.mutateContact(user, ref, func(c *Contact) error {
		c.Visits = append(c.Visits, v)
		c.History = append(c.History, HistoryEvent{At: s.now(), Text: "visita " + v.Date + ": " + v.Summary})
		return nil
	})
}

func (s *Store) AddCommitment(user, ref, title, due string) (Contact, error) {
	title, _ = clean(title, 500)
	if title == "" {
		return Contact{}, fmt.Errorf("%w: el compromiso necesita título", ErrInvalid)
	}
	if err := validDate(due); err != nil {
		return Contact{}, err
	}
	return s.mutateContact(user, ref, func(c *Contact) error {
		c.Commitments = append(c.Commitments, Commitment{
			ID: fmt.Sprintf("comp-%d", s.now().UnixNano()), Title: title, Due: due,
		})
		c.History = append(c.History, HistoryEvent{At: s.now(), Text: "compromiso: " + title})
		return nil
	})
}

func (s *Store) CompleteCommitment(user, ref, fragment string) (Contact, error) {
	want := Normalize(fragment)
	return s.mutateContact(user, ref, func(c *Contact) error {
		for i := range c.Commitments {
			if !c.Commitments[i].Done && (want == "" || strings.Contains(Normalize(c.Commitments[i].Title), want)) {
				c.Commitments[i].Done = true
				c.History = append(c.History, HistoryEvent{At: s.now(), Text: "compromiso cumplido: " + c.Commitments[i].Title})
				return nil
			}
		}
		return fmt.Errorf("%w: compromiso pendiente %q", ErrNotFound, fragment)
	})
}

// OpenCommitments devuelve compromisos pendientes de todos los contactos,
// vencidos primero: la agenda de seguimiento del distrito o del negocio.
type OpenCommitment struct {
	Contact    Contact
	Commitment Commitment
}

func (s *Store) OpenCommitments(user string) ([]OpenCommitment, error) {
	d, err := s.read(user)
	if err != nil {
		return nil, err
	}
	var out []OpenCommitment
	for _, c := range d.Contacts {
		for _, k := range c.Commitments {
			if !k.Done {
				out = append(out, OpenCommitment{c, k})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i].Commitment.Due, out[j].Commitment.Due
		if (a == "") != (b == "") {
			return b == ""
		}
		return a < b
	})
	return out, nil
}

// ---------------------------------------------------------------------
// Notas de gestión: captura, búsqueda, etiquetas, enlaces, recordatorios.
// Complementa la bóveda de notas de Chase con notas ligadas a negocio o
// contacto; no la reemplaza.
// ---------------------------------------------------------------------

type NoteInput struct {
	Title, Body string
	Tags, Links []string
	Reminder    *time.Time
	Business    string
	Contact     string
}

func (s *Store) AddNote(user string, in NoteInput) (Note, error) {
	body := strings.TrimSpace(in.Body)
	if body == "" {
		body = strings.TrimSpace(in.Title)
	}
	if body == "" {
		return Note{}, fmt.Errorf("%w: la nota no puede estar vacía", ErrInvalid)
	}
	if len([]rune(body)) > 20000 {
		return Note{}, fmt.Errorf("%w: nota demasiado larga", ErrInvalid)
	}
	title, _ := clean(in.Title, 200)
	var out Note
	err := s.mutate(user, func(d *db) error {
		now := s.now()
		out = Note{
			ID: newID("nota", d), Title: title, Body: body,
			Tags: cleanTags(in.Tags), Links: cleanTags(in.Links),
			Reminder: in.Reminder, CreatedAt: now, UpdatedAt: now,
		}
		if strings.TrimSpace(in.Business) != "" {
			if b, err := findBusiness(d, in.Business); err == nil {
				out.BusinessID = b.ID
				out.Links = cleanTags(append(out.Links, b.ID))
			}
		}
		if strings.TrimSpace(in.Contact) != "" {
			if c, err := findContact(d, in.Contact); err == nil {
				out.ContactID = c.ID
				out.Links = cleanTags(append(out.Links, c.ID))
			}
		}
		d.Notes = append(d.Notes, out)
		return nil
	})
	return out, err
}

// SearchNotes busca sin acentos en título, cuerpo, etiquetas y enlaces.
func (s *Store) SearchNotes(user, query string, limit int) ([]Note, error) {
	d, err := s.read(user)
	if err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	terms := strings.Fields(Normalize(query))
	type scored struct {
		n     Note
		score int
	}
	var hits []scored
	for _, n := range d.Notes {
		if n.Archived {
			continue
		}
		hay := Normalize(n.Title + " " + n.Body + " " + strings.Join(n.Tags, " ") + " " + strings.Join(n.Links, " "))
		score := 0
		for _, t := range terms {
			if strings.Contains(hay, t) {
				score++
			}
		}
		if len(terms) == 0 || score == len(terms) {
			hits = append(hits, scored{n, score})
		}
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].score != hits[j].score {
			return hits[i].score > hits[j].score
		}
		return hits[i].n.UpdatedAt.After(hits[j].n.UpdatedAt)
	})
	out := []Note{}
	for _, h := range hits {
		out = append(out, h.n)
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

// DueReminders devuelve notas con recordatorio vencido o próximo.
func (s *Store) DueReminders(user string, until time.Time) ([]Note, error) {
	d, err := s.read(user)
	if err != nil {
		return nil, err
	}
	var out []Note
	for _, n := range d.Notes {
		if !n.Archived && n.Reminder != nil && !n.Reminder.After(until) {
			out = append(out, n)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Reminder.Before(*out[j].Reminder) })
	return out, nil
}

func (s *Store) ArchiveNote(user, ref string) (Note, error) {
	var out Note
	err := s.mutate(user, func(d *db) error {
		want := Normalize(ref)
		for i := range d.Notes {
			if d.Notes[i].ID == ref || want != "" && strings.Contains(Normalize(d.Notes[i].Title+" "+d.Notes[i].Body), want) {
				d.Notes[i].Archived = true
				d.Notes[i].UpdatedAt = s.now()
				out = d.Notes[i]
				return nil
			}
		}
		return fmt.Errorf("%w: nota %q", ErrNotFound, ref)
	})
	return out, err
}
