package gestion

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// AddBusiness crea un negocio/finca. Nombre duplicado (sin acentos) no se
// duplica: devuelve el existente con created=false.
func (s *Store) AddBusiness(user, name, kind, currency string) (Business, bool, error) {
	name, err := clean(name, 200)
	if err != nil || name == "" {
		return Business{}, false, fmt.Errorf("%w: el negocio necesita nombre", ErrInvalid)
	}
	kind, _ = clean(kind, 60)
	if kind == "" {
		kind = "negocio"
	}
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if currency == "" {
		currency = "COP"
	}
	var out Business
	created := false
	err = s.mutate(user, func(d *db) error {
		for _, b := range d.Businesses {
			if Normalize(b.Name) == Normalize(name) {
				out = b
				return nil
			}
		}
		out = Business{ID: newID("neg", d), Name: name, Kind: kind, Currency: currency, CreatedAt: s.now()}
		d.Businesses = append(d.Businesses, out)
		created = true
		return nil
	})
	return out, created, err
}

func (s *Store) Businesses(user string) ([]Business, error) {
	d, err := s.read(user)
	if err != nil {
		return nil, err
	}
	return append([]Business(nil), d.Businesses...), nil
}

func findBusiness(d *db, ref string) (Business, error) {
	if strings.TrimSpace(ref) == "" {
		if len(d.Businesses) == 1 {
			return d.Businesses[0], nil
		}
		if len(d.Businesses) == 0 {
			return Business{}, fmt.Errorf("%w: todavía no hay negocio; crea uno primero", ErrNotFound)
		}
		var names []string
		for _, b := range d.Businesses {
			names = append(names, b.Name)
		}
		return Business{}, fmt.Errorf("%w: di de qué negocio: %s", ErrAmbiguous, strings.Join(names, ", "))
	}
	want := Normalize(ref)
	var partial []Business
	for _, b := range d.Businesses {
		if b.ID == ref || Normalize(b.Name) == want {
			return b, nil
		}
		if strings.Contains(Normalize(b.Name), want) {
			partial = append(partial, b)
		}
	}
	if len(partial) == 1 {
		return partial[0], nil
	}
	if len(partial) > 1 {
		return Business{}, fmt.Errorf("%w: %q coincide con varios negocios", ErrAmbiguous, ref)
	}
	return Business{}, fmt.Errorf("%w: negocio %q", ErrNotFound, ref)
}

type TransactionInput struct {
	Business    string // nombre o id; vacío = único negocio
	Date        string // AAAA-MM-DD; vacío = hoy
	Type        string // ingreso | gasto
	Category    string
	Description string
	AmountCents int64
	PaidCents   *int64 // nil = pagado completo; 0 = por cobrar/pagar
	CostCenter  string
	Contact     string // nombre o id, opcional
	DueDate     string
	Method      string
	Tags        []string
}

func (s *Store) AddTransaction(user string, in TransactionInput) (Transaction, error) {
	typ := Normalize(in.Type)
	if typ != "ingreso" && typ != "gasto" {
		return Transaction{}, fmt.Errorf("%w: tipo %q (ingreso o gasto)", ErrInvalid, in.Type)
	}
	if in.AmountCents <= 0 {
		return Transaction{}, fmt.Errorf("%w: el monto debe ser mayor que cero", ErrInvalid)
	}
	date := strings.TrimSpace(in.Date)
	if date == "" {
		date = s.now().Format("2006-01-02")
	}
	if err := validDate(date); err != nil {
		return Transaction{}, err
	}
	if err := validDate(in.DueDate); err != nil {
		return Transaction{}, err
	}
	paid := in.AmountCents
	if in.PaidCents != nil {
		paid = *in.PaidCents
	}
	if paid < 0 || paid > in.AmountCents {
		return Transaction{}, fmt.Errorf("%w: lo pagado no puede superar el monto", ErrInvalid)
	}
	category, _ := clean(in.Category, 80)
	if category == "" {
		category = "general"
	}
	desc, _ := clean(in.Description, 500)
	center, _ := clean(in.CostCenter, 120)
	method, _ := clean(in.Method, 60)
	var out Transaction
	err := s.mutate(user, func(d *db) error {
		b, err := findBusiness(d, in.Business)
		if err != nil {
			return err
		}
		out = Transaction{
			ID: newID("mov", d), BusinessID: b.ID, Date: date, Type: typ,
			Category: category, Description: desc, AmountCents: in.AmountCents,
			PaidCents: paid, CostCenter: center, DueDate: in.DueDate,
			Method: method, Tags: cleanTags(in.Tags),
			CreatedAt: s.now(), UpdatedAt: s.now(),
		}
		if strings.TrimSpace(in.Contact) != "" {
			if c, err := findContact(d, in.Contact); err == nil {
				out.ContactID, out.ContactName = c.ID, c.Name
			} else {
				out.ContactName, _ = clean(in.Contact, 200)
			}
		}
		d.Transactions = append(d.Transactions, out)
		return nil
	})
	return out, err
}

// ApplyPayment abona a la cuenta pendiente más antigua que coincida
// (tipo ingreso = cobro, gasto = pago; ref filtra descripción/contacto/
// categoría). Devuelve el movimiento actualizado y lo abonado.
func (s *Store) ApplyPayment(user, typ, ref string, cents int64) (Transaction, int64, error) {
	typ = Normalize(typ)
	if typ != "ingreso" && typ != "gasto" {
		return Transaction{}, 0, fmt.Errorf("%w: tipo %q", ErrInvalid, typ)
	}
	if cents <= 0 {
		return Transaction{}, 0, fmt.Errorf("%w: el abono debe ser mayor que cero", ErrInvalid)
	}
	var out Transaction
	var applied int64
	err := s.mutate(user, func(d *db) error {
		want := Normalize(ref)
		idx := -1
		for i, t := range d.Transactions {
			if t.Type != typ || t.PendingCents() <= 0 {
				continue
			}
			hay := Normalize(t.Description + " " + t.ContactName + " " + t.Category + " " + t.CostCenter)
			if want != "" && !strings.Contains(hay, want) {
				continue
			}
			if idx < 0 || t.Date < d.Transactions[idx].Date {
				idx = i
			}
		}
		if idx < 0 {
			que := "por cobrar"
			if typ == "gasto" {
				que = "por pagar"
			}
			return fmt.Errorf("%w: ninguna cuenta %s coincide con %q", ErrNotFound, que, ref)
		}
		t := &d.Transactions[idx]
		applied = cents
		if applied > t.PendingCents() {
			applied = t.PendingCents()
		}
		t.PaidCents += applied
		t.UpdatedAt = s.now()
		out = *t
		return nil
	})
	return out, applied, err
}

type Summary struct {
	Business     Business
	From, To     string
	IncomeCents  int64 // devengado
	ExpenseCents int64
	NetCents     int64
	CashInCents  int64 // efectivamente cobrado
	CashOutCents int64 // efectivamente pagado
	CashNetCents int64
	Receivable   int64 // por cobrar (todo lo pendiente, no solo el periodo)
	Payable      int64
	ByCategory   map[string]int64 // neto por categoría en el periodo
	ByCostCenter map[string]int64 // neto por lote/centro en el periodo
	MonthlyNet   map[string]int64 // AAAA-MM -> neto devengado
	Count        int
}

// Summary resume un negocio en un periodo [from,to] inclusive (vacío = todo).
func (s *Store) Summary(user, business, from, to string) (Summary, error) {
	if err := validDate(from); err != nil {
		return Summary{}, err
	}
	if err := validDate(to); err != nil {
		return Summary{}, err
	}
	d, err := s.read(user)
	if err != nil {
		return Summary{}, err
	}
	b, err := findBusiness(d, business)
	if err != nil {
		return Summary{}, err
	}
	sum := Summary{Business: b, From: from, To: to,
		ByCategory: map[string]int64{}, ByCostCenter: map[string]int64{}, MonthlyNet: map[string]int64{}}
	for _, t := range d.Transactions {
		if t.BusinessID != b.ID {
			continue
		}
		if t.PendingCents() > 0 {
			if t.Type == "ingreso" {
				sum.Receivable += t.PendingCents()
			} else {
				sum.Payable += t.PendingCents()
			}
		}
		if from != "" && t.Date < from || to != "" && t.Date > to {
			continue
		}
		sum.Count++
		signed := t.AmountCents
		if t.Type == "ingreso" {
			sum.IncomeCents += t.AmountCents
			sum.CashInCents += t.PaidCents
		} else {
			sum.ExpenseCents += t.AmountCents
			sum.CashOutCents += t.PaidCents
			signed = -signed
		}
		sum.ByCategory[t.Category] += signed
		center := t.CostCenter
		if center == "" {
			center = "(sin lote/centro)"
		}
		sum.ByCostCenter[center] += signed
		if len(t.Date) >= 7 {
			sum.MonthlyNet[t.Date[:7]] += signed
		}
	}
	sum.NetCents = sum.IncomeCents - sum.ExpenseCents
	sum.CashNetCents = sum.CashInCents - sum.CashOutCents
	return sum, nil
}

// Pending lista cuentas por cobrar (ingreso) o por pagar (gasto),
// vencidas primero.
func (s *Store) Pending(user, typ string) ([]Transaction, error) {
	typ = Normalize(typ)
	d, err := s.read(user)
	if err != nil {
		return nil, err
	}
	var out []Transaction
	for _, t := range d.Transactions {
		if t.Type == typ && t.PendingCents() > 0 {
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i].DueDate, out[j].DueDate
		if (a == "") != (b == "") {
			return b == ""
		}
		if a != b {
			return a < b
		}
		return out[i].Date < out[j].Date
	})
	return out, nil
}

func (s *Store) Transactions(user, business, from, to string) ([]Transaction, error) {
	d, err := s.read(user)
	if err != nil {
		return nil, err
	}
	var bid string
	if strings.TrimSpace(business) != "" || len(d.Businesses) > 0 {
		b, err := findBusiness(d, business)
		if err != nil {
			return nil, err
		}
		bid = b.ID
	}
	var out []Transaction
	for _, t := range d.Transactions {
		if bid != "" && t.BusinessID != bid {
			continue
		}
		if from != "" && t.Date < from || to != "" && t.Date > to {
			continue
		}
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date < out[j].Date })
	return out, nil
}

// ExportCSV exporta movimientos con montos en pesos con dos decimales.
func (s *Store) ExportCSV(user, business string) (string, error) {
	txs, err := s.Transactions(user, business, "", "")
	if err != nil {
		return "", err
	}
	d, err := s.read(user)
	if err != nil {
		return "", err
	}
	names := map[string]string{}
	for _, b := range d.Businesses {
		names[b.ID] = b.Name
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"fecha", "negocio", "tipo", "categoria", "descripcion", "monto", "pagado", "pendiente", "estado", "lote_centro", "contacto", "vencimiento", "metodo", "etiquetas"})
	money := func(c int64) string { return strconv.FormatFloat(float64(c)/100, 'f', 2, 64) }
	for _, t := range txs {
		_ = w.Write([]string{t.Date, names[t.BusinessID], t.Type, t.Category, t.Description,
			money(t.AmountCents), money(t.PaidCents), money(t.PendingCents()), t.Status(),
			t.CostCenter, t.ContactName, t.DueDate, t.Method, strings.Join(t.Tags, ";")})
	}
	w.Flush()
	return buf.String(), w.Error()
}

func (s *Store) ExportJSON(user string) (string, error) {
	d, err := s.read(user)
	if err != nil {
		return "", err
	}
	b, err := json.MarshalIndent(d, "", "  ")
	return string(b), err
}

var _ = time.Now
