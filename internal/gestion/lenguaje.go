package gestion

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ParseAmount entiende montos en palabras ordinarias es-CO:
// "250 mil", "2 millones", "1.250.000", "$80.000", "80,50".
// Devuelve centavos.
func ParseAmount(s string) (int64, bool) {
	n := strings.ToLower(s)
	folded := Normalize(s)
	mult := int64(1)
	switch {
	case strings.Contains(folded, "millones") || strings.Contains(folded, "millon"):
		mult = 1_000_000
	case regexp.MustCompile(`\bmil\b`).MatchString(folded):
		mult = 1_000
	}
	// Primer número del texto, con separadores de miles es-CO.
	re := regexp.MustCompile(`\d[\d.]*\d(?:,\d{1,2})?|\d(?:,\d{1,2})?`)
	m := re.FindString(n)
	if m == "" {
		return 0, false
	}
	frac := int64(0)
	if i := strings.Index(m, ","); i >= 0 {
		f := m[i+1:]
		m = m[:i]
		if len(f) == 1 {
			f += "0"
		}
		frac, _ = strconv.ParseInt(f, 10, 64)
	}
	whole, err := strconv.ParseInt(strings.ReplaceAll(m, ".", ""), 10, 64)
	if err != nil {
		return 0, false
	}
	return whole*mult*100 + frac*mult, true
}

var (
	reISODate  = regexp.MustCompile(`\b(20\d{2})-(\d{2})-(\d{2})\b`)
	reTags     = regexp.MustCompile(`#([\p{L}\p{N}_-]+)`)
	reLote     = regexp.MustCompile(`(?i)\blote\s+([\p{L}\p{N}-]+)`)
	reTelefono = regexp.MustCompile(`\b3\d{2}[\s-]?\d{3}[\s-]?\d{4}\b`)
)

func extractDate(s string) string {
	if m := reISODate.FindString(s); m != "" {
		return m
	}
	return ""
}

func extractTags(s string) []string {
	var out []string
	for _, m := range reTags.FindAllStringSubmatch(s, -1) {
		out = append(out, m[1])
	}
	return out
}

func afterColon(s string) string {
	if i := strings.Index(s, ":"); i >= 0 {
		return strings.TrimSpace(s[i+1:])
	}
	return ""
}

// stripPrefixFold quita un prefijo comparando sin acentos, sin romper
// índices de bytes cuando el texto trae tildes.
func stripPrefixFold(s, prefix string) (string, bool) {
	want := Normalize(prefix)
	runes := []rune(s)
	for i := 1; i <= len(runes); i++ {
		if Normalize(string(runes[:i])) == want {
			return strings.TrimSpace(string(runes[i:])), true
		}
	}
	return s, false
}

// Handle procesa una orden explícita de gestión en palabras ordinarias.
// handled=false significa "esto no es gestión, sigue la conversación":
// solo reclama verbos claros, nunca secuestra charla abierta.
func (s *Store) Handle(user, text string) (string, bool, error) {
	raw := strings.TrimSpace(text)
	n := Normalize(raw)
	if raw == "" {
		return "", false, nil
	}
	amount, hasAmount := ParseAmount(raw)
	due := extractDate(raw)
	tags := extractTags(raw)
	lote := ""
	if m := reLote.FindStringSubmatch(raw); m != nil {
		lote = "lote " + m[1]
	}

	switch {
	// --- Negocios ---------------------------------------------------
	case creaNegocioPrefix(n) != "":
		name := raw
		for _, p := range []string{creaNegocioPrefix(n)} {
			if strings.HasPrefix(n, p) {
				name, _ = stripPrefixFold(raw, p)
				break
			}
		}
		kind := "negocio"
		for _, k := range tiposNegocio {
			if strings.Contains(n, " "+k+" ") || strings.HasPrefix(n, "crea la "+k+" ") || strings.HasPrefix(n, "crea el "+k+" ") {
				kind = k
				break
			}
		}
		if parts := regexp.MustCompile(`(?i)\s+tipo\s+`).Split(name, 2); len(parts) == 2 {
			name = strings.TrimSpace(parts[0])
			kind = strings.TrimSpace(parts[1])
		}
		b, created, err := s.AddBusiness(user, name, kind, "COP")
		if err != nil {
			return "", true, err
		}
		if created {
			return fmt.Sprintf("Listo: creé %s (%s). Ya puedes registrar ingresos y gastos hablándome normal.", b.Name, b.Kind), true, nil
		}
		return fmt.Sprintf("%s ya existía; no lo dupliqué.", b.Name), true, nil

	case n == "mis negocios" || n == "que negocios tengo":
		bs, err := s.Businesses(user)
		if err != nil {
			return "", true, err
		}
		if len(bs) == 0 {
			return "Todavía no tienes negocios creados. Di por ejemplo: «crea la finca El Venado».", true, nil
		}
		var lines []string
		for _, b := range bs {
			lines = append(lines, "• "+b.Name+" ("+b.Kind+")")
		}
		return "Tus negocios:\n" + strings.Join(lines, "\n"), true, nil

	// --- Cuentas por cobrar / pagar ---------------------------------
	case strings.HasPrefix(n, "me deben ") && hasAmount:
		desc := strings.TrimSpace(raw[strings.Index(n, "me deben ")+9:])
		zero := int64(0)
		t, err := s.AddTransaction(user, TransactionInput{
			Type: "ingreso", Category: "cuenta por cobrar", Description: desc,
			AmountCents: amount, PaidCents: &zero, DueDate: due, CostCenter: lote, Tags: tags,
		})
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("Anotado: te deben %s (%s). Queda en cuentas por cobrar.", FormatMoney(t.AmountCents), t.Description), true, nil

	case strings.HasPrefix(n, "debo ") && hasAmount:
		desc := strings.TrimSpace(raw[5:])
		zero := int64(0)
		t, err := s.AddTransaction(user, TransactionInput{
			Type: "gasto", Category: "cuenta por pagar", Description: desc,
			AmountCents: amount, PaidCents: &zero, DueDate: due, CostCenter: lote, Tags: tags,
		})
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("Anotado: debes %s (%s). Queda en cuentas por pagar.", FormatMoney(t.AmountCents), t.Description), true, nil

	case (strings.HasPrefix(n, "pague ") || strings.HasPrefix(n, "abone ")) && hasAmount:
		t, applied, err := s.ApplyPayment(user, "gasto", paymentRef(raw), amount)
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("Pago aplicado: %s a «%s». Pendiente: %s.", FormatMoney(applied), t.Description, FormatMoney(t.PendingCents())), true, nil

	case (strings.HasPrefix(n, "cobre ") || strings.HasPrefix(n, "me pagaron ")) && hasAmount:
		t, applied, err := s.ApplyPayment(user, "ingreso", paymentRef(raw), amount)
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("Cobro aplicado: %s de «%s». Pendiente: %s.", FormatMoney(applied), t.Description, FormatMoney(t.PendingCents())), true, nil

	case strings.Contains(n, "cuentas por cobrar") || strings.Contains(n, "quien me debe"):
		return s.pendingText(user, "ingreso")
	case strings.Contains(n, "cuentas por pagar") || strings.Contains(n, "que debo"):
		return s.pendingText(user, "gasto")

	// --- Ingresos y gastos ------------------------------------------
	case hasAmount && (strings.HasPrefix(n, "registra un gasto") || strings.HasPrefix(n, "gaste ") ||
		strings.HasPrefix(n, "compre ") || strings.HasPrefix(n, "pago de ")):
		t, err := s.AddTransaction(user, TransactionInput{
			Type: "gasto", Category: guessCategory(n), Description: raw,
			AmountCents: amount, CostCenter: lote, Tags: tags,
		})
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("Gasto registrado: %s en %s%s.", FormatMoney(t.AmountCents), t.Category, loteSuffix(lote)), true, nil

	case hasAmount && (strings.HasPrefix(n, "registra un ingreso") || strings.HasPrefix(n, "vendi ") ||
		strings.HasPrefix(n, "ingreso de ") || strings.HasPrefix(n, "recibi ")):
		t, err := s.AddTransaction(user, TransactionInput{
			Type: "ingreso", Category: guessCategory(n), Description: raw,
			AmountCents: amount, CostCenter: lote, Tags: tags,
		})
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("Ingreso registrado: %s en %s%s.", FormatMoney(t.AmountCents), t.Category, loteSuffix(lote)), true, nil

	// --- Reportes ----------------------------------------------------
	case strings.HasPrefix(n, "balance") || strings.HasPrefix(n, "reporte") ||
		strings.Contains(n, "como va el negocio") || strings.Contains(n, "como va la finca") ||
		strings.Contains(n, "flujo de caja"):
		from, to := periodRange(n, s.now())
		sum, err := s.Summary(user, "", from, to)
		if err != nil {
			return "", true, err
		}
		return summaryText(sum), true, nil

	// --- Notas y recordatorios ---------------------------------------
	case strings.HasPrefix(n, "anota ") || strings.HasPrefix(n, "nota:") || strings.HasPrefix(n, "guardame esta nota"):
		body := afterColon(raw)
		if body == "" {
			body, _ = stripPrefixFold(raw, "anota ")
		}
		note, err := s.AddNote(user, NoteInput{Body: body, Tags: tags})
		if err != nil {
			return "", true, err
		}
		return "Nota guardada: " + preview(note.Body), true, nil

	case strings.HasPrefix(n, "recuerdame "):
		body, _ := stripPrefixFold(raw, "recuerdame ")
		rem := reminderTime(n, s.now())
		note, err := s.AddNote(user, NoteInput{Body: body, Tags: tags, Reminder: &rem})
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("Te lo recuerdo el %s: %s", rem.Format("2006-01-02 15:04"), preview(note.Body)), true, nil

	case strings.HasPrefix(n, "busca notas de ") || strings.HasPrefix(n, "que notas tengo de "):
		q := raw
		for _, p := range []string{"busca notas de ", "qué notas tengo de ", "que notas tengo de "} {
			if strings.HasPrefix(n, Normalize(p)) {
				q, _ = stripPrefixFold(raw, p)
				break
			}
		}
		notes, err := s.SearchNotes(user, q, 10)
		if err != nil {
			return "", true, err
		}
		if len(notes) == 0 {
			return "No encontré notas de «" + q + "».", true, nil
		}
		var lines []string
		for _, note := range notes {
			lines = append(lines, "• "+preview(note.Body))
		}
		return "Notas encontradas:\n" + strings.Join(lines, "\n"), true, nil

	// --- Contactos / caficultores ------------------------------------
	case strings.HasPrefix(n, "agrega caficultor ") || strings.HasPrefix(n, "agrega cliente ") ||
		strings.HasPrefix(n, "agrega proveedor ") || strings.HasPrefix(n, "nuevo caficultor ") ||
		strings.HasPrefix(n, "nuevo cliente "):
		kind := "contacto"
		for _, k := range []string{"caficultor", "cliente", "proveedor"} {
			if strings.Contains(n, k) {
				kind = k
			}
		}
		rest := raw
		for _, p := range []string{"agrega caficultor ", "agrega cliente ", "agrega proveedor ", "nuevo caficultor ", "nuevo cliente "} {
			if strings.HasPrefix(n, p) {
				rest, _ = stripPrefixFold(raw, p)
				break
			}
		}
		name, address := rest, ""
		if i := strings.Index(rest, ","); i >= 0 {
			name = strings.TrimSpace(rest[:i])
			address = strings.TrimSpace(rest[i+1:])
		}
		phone := reTelefono.FindString(raw)
		c, created, err := s.AddContact(user, ContactInput{Name: name, Kind: kind, Phone: phone, Address: address, Tags: tags})
		if err != nil {
			return "", true, err
		}
		if created {
			return fmt.Sprintf("Ficha creada: %s (%s). Puedes agregarle finca, visitas y compromisos.", c.Name, c.Kind), true, nil
		}
		return c.Name + " ya tenía ficha; no la dupliqué.", true, nil

	case n == "mis caficultores" || n == "mis clientes" || n == "mis contactos":
		kind := ""
		if strings.Contains(n, "caficultor") {
			kind = "caficultor"
		} else if strings.Contains(n, "cliente") {
			kind = "cliente"
		}
		cs, err := s.Contacts(user, kind, "")
		if err != nil {
			return "", true, err
		}
		if len(cs) == 0 {
			return "Todavía no tienes fichas de ese tipo.", true, nil
		}
		var lines []string
		for _, c := range cs {
			lines = append(lines, "• "+c.Name+" ("+c.Kind+")")
		}
		return strings.Join(lines, "\n"), true, nil

	case strings.HasPrefix(n, "ficha de "):
		c, err := s.Contact(user, strings.TrimSpace(raw[len("ficha de "):]))
		if err != nil {
			return "", true, err
		}
		return contactText(c), true, nil

	case strings.HasPrefix(n, "registra visita a ") || strings.HasPrefix(n, "visite a "):
		rest := afterColon(raw)
		head := raw
		if i := strings.Index(raw, ":"); i >= 0 {
			head = raw[:i]
		}
		name := head
		for _, p := range []string{"registra visita a ", "visité a ", "visite a "} {
			if strings.HasPrefix(n, Normalize(p)) {
				name, _ = stripPrefixFold(head, p)
				break
			}
		}
		if rest == "" {
			rest = "visita registrada"
		}
		c, err := s.AddVisit(user, name, Visit{Summary: rest})
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("Visita registrada en la ficha de %s.", c.Name), true, nil

	case strings.HasPrefix(n, "compromiso con "):
		head := raw
		body := afterColon(raw)
		if i := strings.Index(raw, ":"); i >= 0 {
			head = raw[:i]
		}
		name, _ := stripPrefixFold(head, "compromiso con ")
		if body == "" {
			return "Di el compromiso después de dos puntos, por ejemplo: «compromiso con Héctor: entregar el análisis el 2026-01-10».", true, nil
		}
		c, err := s.AddCommitment(user, name, body, due)
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("Compromiso anotado con %s: %s", c.Name, body), true, nil

	case strings.Contains(n, "compromisos pendientes") || n == "mis compromisos":
		open, err := s.OpenCommitments(user)
		if err != nil {
			return "", true, err
		}
		if len(open) == 0 {
			return "No tienes compromisos pendientes.", true, nil
		}
		var lines []string
		for _, o := range open {
			line := "• " + o.Contact.Name + ": " + o.Commitment.Title
			if o.Commitment.Due != "" {
				line += " (vence " + o.Commitment.Due + ")"
			}
			lines = append(lines, line)
		}
		return "Compromisos pendientes:\n" + strings.Join(lines, "\n"), true, nil
	}
	return "", false, nil
}

func paymentRef(raw string) string {
	// "pagué 100 mil del proveedor de fertilizante" -> "proveedor de fertilizante"
	n := Normalize(raw)
	for _, marker := range []string{" de la ", " del ", " de ", " a "} {
		if i := strings.LastIndex(n, marker); i >= 0 {
			ref := strings.TrimSpace(n[i+len(marker):])
			if ref != "" && len(strings.Fields(ref)) <= 6 {
				return ref
			}
		}
	}
	return ""
}

func loteSuffix(lote string) string {
	if lote == "" {
		return ""
	}
	return " (" + lote + ")"
}

func guessCategory(n string) string {
	cats := []struct{ key, cat string }{
		{"fertilizante", "insumos"}, {"insumo", "insumos"}, {"semilla", "insumos"},
		{"jornal", "mano de obra"}, {"trabajador", "mano de obra"}, {"nomina", "mano de obra"},
		{"cafe", "ventas de café"}, {"cosecha", "ventas"}, {"venta", "ventas"},
		{"transporte", "transporte"}, {"flete", "transporte"},
		{"arriendo", "arriendo"}, {"alquiler", "arriendo"},
		{"luz", "servicios"}, {"agua", "servicios"}, {"internet", "servicios"},
		{"pan", "ventas"}, {"producto", "ventas"},
	}
	for _, c := range cats {
		if strings.Contains(n, c.key) {
			return c.cat
		}
	}
	return "general"
}

func periodRange(n string, now time.Time) (string, string) {
	switch {
	case strings.Contains(n, "este mes"):
		return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02"), now.Format("2006-01-02")
	case strings.Contains(n, "mes pasado"):
		first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).AddDate(0, -1, 0)
		last := first.AddDate(0, 1, -1)
		return first.Format("2006-01-02"), last.Format("2006-01-02")
	case strings.Contains(n, "este ano"):
		return time.Date(now.Year(), 1, 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02"), now.Format("2006-01-02")
	case strings.Contains(n, "hoy"):
		return now.Format("2006-01-02"), now.Format("2006-01-02")
	default:
		months := map[string]time.Month{
			"enero": 1, "febrero": 2, "marzo": 3, "abril": 4, "mayo": 5, "junio": 6,
			"julio": 7, "agosto": 8, "septiembre": 9, "octubre": 10, "noviembre": 11, "diciembre": 12,
		}
		for name, m := range months {
			if strings.Contains(n, name) {
				first := time.Date(now.Year(), m, 1, 0, 0, 0, 0, now.Location())
				return first.Format("2006-01-02"), first.AddDate(0, 1, -1).Format("2006-01-02")
			}
		}
	}
	return "", ""
}

func reminderTime(n string, now time.Time) time.Time {
	base := time.Date(now.Year(), now.Month(), now.Day(), 8, 0, 0, 0, now.Location())
	switch {
	case strings.Contains(n, "pasado manana"):
		return base.AddDate(0, 0, 2)
	case strings.Contains(n, "manana"):
		return base.AddDate(0, 0, 1)
	default:
		if d := extractDate(n); d != "" {
			if t, err := time.ParseInLocation("2006-01-02", d, now.Location()); err == nil {
				return time.Date(t.Year(), t.Month(), t.Day(), 8, 0, 0, 0, now.Location())
			}
		}
		return now.Add(24 * time.Hour)
	}
}

func preview(s string) string {
	r := []rune(strings.Join(strings.Fields(s), " "))
	if len(r) > 90 {
		return string(r[:90]) + "…"
	}
	return string(r)
}

func (s *Store) pendingText(user, typ string) (string, bool, error) {
	pend, err := s.Pending(user, typ)
	if err != nil {
		return "", true, err
	}
	que := "por cobrar"
	if typ == "gasto" {
		que = "por pagar"
	}
	if len(pend) == 0 {
		return "No tienes cuentas " + que + ".", true, nil
	}
	var total int64
	var lines []string
	for _, t := range pend {
		total += t.PendingCents()
		line := fmt.Sprintf("• %s — %s", FormatMoney(t.PendingCents()), t.Description)
		if t.DueDate != "" {
			line += " (vence " + t.DueDate + ")"
		}
		lines = append(lines, line)
	}
	return fmt.Sprintf("Cuentas %s: %s en %d cuenta(s).\n%s", que, FormatMoney(total), len(pend), strings.Join(lines, "\n")), true, nil
}

func summaryText(sum Summary) string {
	var b strings.Builder
	period := "todo el periodo"
	if sum.From != "" {
		period = sum.From + " a " + sum.To
	}
	fmt.Fprintf(&b, "Balance de %s (%s, %d movimientos):\n", sum.Business.Name, period, sum.Count)
	fmt.Fprintf(&b, "Ingresos %s · Gastos %s · Neto %s\n", FormatMoney(sum.IncomeCents), FormatMoney(sum.ExpenseCents), FormatMoney(sum.NetCents))
	fmt.Fprintf(&b, "Caja: entró %s, salió %s, neto de caja %s\n", FormatMoney(sum.CashInCents), FormatMoney(sum.CashOutCents), FormatMoney(sum.CashNetCents))
	fmt.Fprintf(&b, "Por cobrar %s · Por pagar %s", FormatMoney(sum.Receivable), FormatMoney(sum.Payable))
	if len(sum.ByCostCenter) > 0 {
		keys := make([]string, 0, len(sum.ByCostCenter))
		for k := range sum.ByCostCenter {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		b.WriteString("\nPor lote/centro:")
		for _, k := range keys {
			fmt.Fprintf(&b, "\n• %s: %s", k, FormatMoney(sum.ByCostCenter[k]))
		}
	}
	return b.String()
}

func contactText(c Contact) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Ficha de %s (%s)", c.Name, c.Kind)
	if c.Phone != "" {
		b.WriteString("\nTeléfono: " + c.Phone)
	}
	if c.Address != "" {
		b.WriteString("\nDirección/vereda: " + c.Address)
	}
	for _, p := range c.Places {
		fmt.Fprintf(&b, "\n• %s: %s", p.Kind, p.Name)
		if p.AreaHa > 0 {
			fmt.Fprintf(&b, " (%.2f ha)", p.AreaHa)
		}
		if p.Location != "" {
			b.WriteString(" — " + p.Location)
		}
	}
	if len(c.Visits) > 0 {
		last := c.Visits[len(c.Visits)-1]
		fmt.Fprintf(&b, "\nÚltima visita %s: %s", last.Date, last.Summary)
	}
	open := 0
	for _, k := range c.Commitments {
		if !k.Done {
			open++
		}
	}
	fmt.Fprintf(&b, "\nVisitas: %d · Compromisos pendientes: %d", len(c.Visits), open)
	return b.String()
}

// tiposNegocio: clases de negocio que «crea la/el …» reclama;
// cualquier otro «crea la…» sigue siendo conversación.
var tiposNegocio = []string{"finca", "panaderia", "tienda", "restaurante", "taller", "negocio", "empresa", "cafeteria", "almacen", "granja", "cultivo", "hotel", "farmacia", "papeleria", "ferreteria", "peluqueria", "gimnasio", "clinica", "oficina"}

func creaNegocioPrefix(n string) string {
	for _, p := range []string{"nuevo negocio ", "registra el negocio "} {
		if strings.HasPrefix(n, p) {
			return p
		}
	}
	for _, k := range tiposNegocio {
		for _, art := range []string{"crea la ", "crea el ", "crea una ", "crea un "} {
			if strings.HasPrefix(n, art+k+" ") {
				return art + k + " "
			}
		}
	}
	return ""
}
