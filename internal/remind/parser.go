package remind

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// --- accent folding ---------------------------------------------------
// Matching runs on a lower-cased, accent-folded copy ("mañana" ->
// "manana", "miércoles" -> "miercoles") so one pattern serves accented
// and unaccented typing. Folding is rune-for-rune, so a match span in
// the folded text maps back to the same runes of the original, which
// is how the temporal phrase is cut out of the user's own words.

func foldRune(r rune) rune {
	r = unicode.ToLower(r)
	switch r {
	case 'á', 'à', 'ä', 'â', 'ã':
		return 'a'
	case 'é', 'è', 'ë', 'ê':
		return 'e'
	case 'í', 'ì', 'ï', 'î':
		return 'i'
	case 'ó', 'ò', 'ö', 'ô', 'õ':
		return 'o'
	case 'ú', 'ù', 'ü', 'û':
		return 'u'
	case 'ñ':
		return 'n'
	case 'ç':
		return 'c'
	case '’', '‘':
		return '\''
	case '–', '—':
		return '-'
	}
	return r
}

func fold(s string) string {
	return strings.Map(foldRune, s)
}

type span struct{ start, end int } // rune indices into the original text

type parser struct {
	orig       []rune
	folded     string
	byteToRune map[int]int
	consumed   []span
	now        time.Time
	loc        *time.Location
}

func newParser(text string, now time.Time, loc *time.Location) *parser {
	orig := []rune(strings.TrimSpace(text))
	p := &parser{orig: orig, byteToRune: map[int]int{}, now: now, loc: loc}
	var b strings.Builder
	for i, r := range orig {
		p.byteToRune[b.Len()] = i
		b.WriteRune(foldRune(r))
	}
	p.byteToRune[b.Len()] = len(orig)
	p.folded = b.String()
	return p
}

func (p *parser) overlaps(s span) bool {
	for _, c := range p.consumed {
		if s.start < c.end && c.start < s.end {
			return true
		}
	}
	return false
}

// find returns the first match of re that does not overlap an already
// consumed span (clock and bucket phrases are consumed first, so the
// "mañana" inside "por la mañana" is never read as "tomorrow").
// Groups are the folded submatches; the span is in original runes.
func (p *parser) find(re *regexp.Regexp) ([]string, span, bool) {
	return p.findWhere(re, nil)
}

func (p *parser) findWhere(re *regexp.Regexp, accept func(span, []string) bool) ([]string, span, bool) {
	for _, idx := range re.FindAllStringSubmatchIndex(p.folded, -1) {
		s := span{p.byteToRune[idx[0]], p.byteToRune[idx[1]]}
		if p.overlaps(s) {
			continue
		}
		groups := make([]string, len(idx)/2)
		for i := range groups {
			if idx[2*i] >= 0 {
				groups[i] = p.folded[idx[2*i]:idx[2*i+1]]
			}
		}
		if accept != nil && !accept(s, groups) {
			continue
		}
		return groups, s, true
	}
	return nil, span{}, false
}

func (p *parser) consume(s span) { p.consumed = append(p.consumed, s) }

// wordBefore returns the folded word immediately before a span.
func (p *parser) wordBefore(s span) string {
	i := s.start
	for i > 0 && p.orig[i-1] == ' ' {
		i--
	}
	j := i
	for j > 0 && (unicode.IsLetter(p.orig[j-1])) {
		j--
	}
	return fold(string(p.orig[j:i]))
}

func (p *parser) wordAfter(s span) string {
	i := s.end
	for i < len(p.orig) && p.orig[i] == ' ' {
		i++
	}
	j := i
	for j < len(p.orig) && unicode.IsLetter(p.orig[j]) {
		j++
	}
	return fold(string(p.orig[i:j]))
}

// --- number words -----------------------------------------------------

var numWords = map[string]int{
	"cero": 0, "un": 1, "una": 1, "uno": 1, "dos": 2, "tres": 3,
	"cuatro": 4, "cinco": 5, "seis": 6, "siete": 7, "ocho": 8,
	"nueve": 9, "diez": 10, "once": 11, "doce": 12, "trece": 13,
	"catorce": 14, "quince": 15, "dieciseis": 16, "diecisiete": 17,
	"dieciocho": 18, "diecinueve": 19, "veinte": 20, "veintiuno": 21,
	"veintiuna": 21, "veintidos": 22, "veintitres": 23,
	"veinticuatro": 24, "veinticinco": 25, "veintiseis": 26,
	"veintisiete": 27, "veintiocho": 28, "veintinueve": 29,
	"treinta": 30, "cuarenta": 40, "cincuenta": 50, "sesenta": 60,
	"zero": 0, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5,
	"six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10,
	"eleven": 11, "twelve": 12, "thirteen": 13, "fourteen": 14,
	"fifteen": 15, "sixteen": 16, "seventeen": 17, "eighteen": 18,
	"nineteen": 19, "twenty": 20, "thirty": 30, "forty": 40,
	"fifty": 50, "sixty": 60, "a": 1, "an": 1,
}

func altOf(words []string) string {
	sort.Slice(words, func(i, j int) bool {
		if len(words[i]) != len(words[j]) {
			return len(words[i]) > len(words[j])
		}
		return words[i] < words[j]
	})
	return strings.Join(words, "|")
}

func keysOf[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

// numPat matches digits or a number word/phrase: "20", "veinte",
// "treinta y cinco", "twenty-one", "una". "a"/"an" count as 1, which
// is what makes "in an hour" work; patterns anchor it next to a unit
// or clock word so a stray article elsewhere never matches.
var numPat = func() string {
	words := altOf(keysOf(numWords))
	return `(?:\d+|(?:twenty|thirty|forty|fifty|sixty)[- ](?:one|two|three|four|five|six|seven|eight|nine)|(?:` +
		words + `)(?:\s+y\s+(?:` + words + `))?)`
}()

func parseNumber(s string) (int, bool) {
	s = strings.TrimSpace(s)
	if n, err := strconv.Atoi(s); err == nil {
		return n, true
	}
	if strings.Contains(s, " y ") {
		parts := strings.SplitN(s, " y ", 2)
		a, okA := numWords[parts[0]]
		b, okB := numWords[parts[1]]
		if okA && okB && a >= 20 && b < 10 {
			return a + b, true
		}
		return 0, false
	}
	parts := strings.Fields(strings.ReplaceAll(s, "-", " "))
	if len(parts) == 2 {
		a, okA := numWords[parts[0]]
		b, okB := numWords[parts[1]]
		if okA && okB && a >= 20 && b < 10 {
			return a + b, true
		}
		return 0, false
	}
	n, ok := numWords[s]
	return n, ok
}

// --- weekdays and months ----------------------------------------------

var weekdayWords = map[string]time.Weekday{
	"domingo": time.Sunday, "domingos": time.Sunday,
	"lunes": time.Monday, "martes": time.Tuesday,
	"miercoles": time.Wednesday, "jueves": time.Thursday,
	"viernes": time.Friday, "sabado": time.Saturday, "sabados": time.Saturday,
	"sunday": time.Sunday, "sundays": time.Sunday,
	"monday": time.Monday, "mondays": time.Monday,
	"tuesday": time.Tuesday, "tuesdays": time.Tuesday,
	"wednesday": time.Wednesday, "wednesdays": time.Wednesday,
	"thursday": time.Thursday, "thursdays": time.Thursday,
	"friday": time.Friday, "fridays": time.Friday,
	"saturday": time.Saturday, "saturdays": time.Saturday,
	"sun": time.Sunday, "mon": time.Monday, "tue": time.Tuesday,
	"tues": time.Tuesday, "wed": time.Wednesday, "thu": time.Thursday,
	"thur": time.Thursday, "thurs": time.Thursday, "fri": time.Friday,
	"sat": time.Saturday,
}

var weekdayPat = `(?:` + altOf(keysOf(weekdayWords)) + `)`

var monthWords = map[string]time.Month{
	"enero": time.January, "febrero": time.February, "marzo": time.March,
	"abril": time.April, "mayo": time.May, "junio": time.June,
	"julio": time.July, "agosto": time.August, "septiembre": time.September,
	"setiembre": time.September, "octubre": time.October,
	"noviembre": time.November, "diciembre": time.December,
	"january": time.January, "february": time.February, "march": time.March,
	"april": time.April, "may": time.May, "june": time.June,
	"july": time.July, "august": time.August, "september": time.September,
	"october": time.October, "november": time.November, "december": time.December,
	"jan": time.January, "feb": time.February, "mar": time.March,
	"apr": time.April, "jun": time.June, "jul": time.July, "aug": time.August,
	"sep": time.September, "sept": time.September, "oct": time.October,
	"nov": time.November, "dec": time.December,
}

var monthPat = `(?:` + altOf(keysOf(monthWords)) + `)`

// --- clock and day-part buckets ---------------------------------------

type clock struct {
	hour, min int
	meridiem  bool // am/pm or "de la tarde" said explicitly
}

type bucket struct {
	name                    string
	start, winStart, winEnd int // window [winStart, winEnd) in hours
}

var buckets = map[string]bucket{
	"madrugada": {"madrugada", 5, 0, 6},
	"manana":    {"manana", MorningHour, 6, 12},
	"morning":   {"morning", MorningHour, 6, 12},
	"tarde":     {"tarde", AfternoonHour, 12, 19},
	"afternoon": {"afternoon", AfternoonHour, 12, 18},
	"evening":   {"evening", EveningHour, 18, 22},
	"noche":     {"noche", NightHour, 19, 24},
	"night":     {"night", NightHour, 19, 24},
}

// adjustHour applies an explicit am/pm or day-part suffix to a stated
// hour, rejecting contradictions ("7 am de la tarde", "13 pm").
func adjustHour(hour int, ampm, suffix string) (int, bool, error) {
	meridiem := ampm != "" || suffix != ""
	if ampm != "" {
		if hour < 1 || hour > 12 {
			return 0, false, fmt.Errorf("%w: «%d %s» no es una hora válida", ErrInvalid, hour, ampm)
		}
		if (ampm == "am" && (suffix == "tarde" || suffix == "noche" || suffix == "afternoon" || suffix == "evening" || suffix == "night")) ||
			(ampm == "pm" && (suffix == "manana" || suffix == "madrugada" || suffix == "morning")) {
			return 0, false, fmt.Errorf("%w: «%s» contradice «%s»", ErrInvalid, ampm, suffix)
		}
		if ampm == "pm" && hour < 12 {
			hour += 12
		}
		if ampm == "am" && hour == 12 {
			hour = 0
		}
		return hour, true, nil
	}
	switch suffix {
	case "tarde", "afternoon":
		if hour >= 1 && hour < 12 {
			hour += 12
		}
	case "noche", "night", "evening":
		if hour == 12 {
			hour = 0 // las 12 de la noche = medianoche
		} else if hour >= 1 && hour < 12 {
			hour += 12
		}
	case "madrugada":
		if hour == 12 {
			hour = 0
		}
	case "manana", "morning":
		// las 12 de la mañana stays 12 (mediodía-ish); 7 stays 7.
	}
	if hour < 0 || hour > 23 {
		return 0, false, fmt.Errorf("%w: la hora %d no existe (0–23)", ErrInvalid, hour)
	}
	return hour, meridiem, nil
}

var (
	// a las 7 / a la una / a las siete y media / a las 8 menos cuarto
	// de la tarde / a las 7:30 pm
	clockESRe = regexp.MustCompile(`\ba\s+las?\s+(` + numPat + `)(?::(\d{1,2}))?(?:\s+(y\s+media|y\s+cuarto|menos\s+cuarto))?(?:\s+y\s+(` + numPat + `))?(?:\s*(am|pm|a\.m\.|p\.m\.))?(?:\s+(?:de\s+la|por\s+la|en\s+la)\s+(manana|tarde|noche|madrugada))?\b`)
	// at seven thirty / at 7 30 pm
	clockENWordsRe = regexp.MustCompile(`\bat\s+(` + numPat + `)\s+(` + numPat + `)\s*(am|pm|a\.m\.|p\.m\.)?\b`)
	// at 7 / at 7:30pm / at seven in the evening
	clockENRe = regexp.MustCompile(`\bat\s+(` + numPat + `)(?::(\d{1,2}))?(?:\s*(am|pm|a\.m\.|p\.m\.))?(?:\s+in\s+the\s+(morning|afternoon|evening))?\b`)
	// half past seven / quarter to eight
	clockPastRe = regexp.MustCompile(`\b(half|quarter)\s+(past|to)\s+(` + numPat + `)\s*(am|pm)?\b`)
	// bare 19:30 / 7:30 pm
	clockBareRe = regexp.MustCompile(`\b(\d{1,2}):(\d{2})\s*(am|pm|a\.m\.|p\.m\.)?\b`)
	// bare 7pm
	clockAmPmRe = regexp.MustCompile(`\b(\d{1,2})\s*(am|pm)\b`)
	// mediodía / medianoche / noon / midnight
	clockNoonRe = regexp.MustCompile(`(?:\b(?:a|al|at)\s+)?\b(mediodia|medianoche|noon|midnight)\b`)
	bucketRe    = regexp.MustCompile(`\b(?:por|en|de)\s+la\s+(manana|tarde|noche|madrugada)\b|\bin\s+the\s+(morning|afternoon|evening)\b|\bat\s+night\b`)
)

func cleanAmPm(s string) string {
	return strings.ReplaceAll(s, ".", "")
}

// extractClock finds and consumes an explicit clock phrase, if any. A
// recognised but impossible clock ("a las 25", "7:99") is an error,
// never silently dropped.
func (p *parser) extractClock() (clock, bool, error) {
	if g, s, ok := p.find(clockESRe); ok {
		hour, valid := parseNumber(g[1])
		if !valid {
			return clock{}, false, fmt.Errorf("%w: hora «%s» no entendida", ErrInvalid, g[1])
		}
		min := 0
		if g[2] != "" {
			min, _ = strconv.Atoi(g[2])
		}
		hour, meridiem, err := adjustHour(hour, cleanAmPm(g[5]), g[6])
		if err != nil {
			return clock{}, false, err
		}
		switch {
		case g[3] == "y media":
			if g[2] != "" || g[4] != "" {
				return clock{}, false, fmt.Errorf("%w: minutos dichos dos veces", ErrInvalid)
			}
			min = 30
		case g[3] == "y cuarto":
			if g[2] != "" || g[4] != "" {
				return clock{}, false, fmt.Errorf("%w: minutos dichos dos veces", ErrInvalid)
			}
			min = 15
		case g[3] == "menos cuarto":
			if g[2] != "" || g[4] != "" {
				return clock{}, false, fmt.Errorf("%w: minutos dichos dos veces", ErrInvalid)
			}
			hour = (hour + 23) % 24
			min = 45
		case g[4] != "":
			if g[2] != "" {
				return clock{}, false, fmt.Errorf("%w: minutos dichos dos veces", ErrInvalid)
			}
			m, valid := parseNumber(g[4])
			if !valid {
				return clock{}, false, fmt.Errorf("%w: minutos «%s» no entendidos", ErrInvalid, g[4])
			}
			min = m
		}
		if min > 59 {
			return clock{}, false, fmt.Errorf("%w: los minutos %d no existen (0–59)", ErrInvalid, min)
		}
		p.consume(s)
		return clock{hour, min, meridiem}, true, nil
	}
	if g, s, ok := p.find(clockPastRe); ok {
		hour, valid := parseNumber(g[3])
		if !valid {
			return clock{}, false, fmt.Errorf("%w: hora «%s» no entendida", ErrInvalid, g[3])
		}
		hour, meridiem, err := adjustHour(hour, g[4], "")
		if err != nil {
			return clock{}, false, err
		}
		min := 30
		if g[1] == "quarter" && g[2] == "past" {
			min = 15
		} else if g[1] == "quarter" && g[2] == "to" {
			hour = (hour + 23) % 24
			min = 45
		} else if g[2] == "to" {
			return clock{}, false, fmt.Errorf("%w: «half to» no es una hora", ErrInvalid)
		}
		p.consume(s)
		return clock{hour, min, meridiem}, true, nil
	}
	if g, s, ok := p.find(clockENWordsRe); ok {
		hour, okH := parseNumber(g[1])
		min, okM := parseNumber(g[2])
		if okH && okM && min <= 59 {
			hour, meridiem, err := adjustHour(hour, cleanAmPm(g[3]), "")
			if err != nil {
				return clock{}, false, err
			}
			p.consume(s)
			return clock{hour, min, meridiem}, true, nil
		}
		// Not a clock after all ("at seven tomorrow" never reaches
		// here; a non-minute second number falls through to at-H).
	}
	if g, s, ok := p.find(clockENRe); ok {
		hour, valid := parseNumber(g[1])
		if !valid {
			return clock{}, false, fmt.Errorf("%w: hora «%s» no entendida", ErrInvalid, g[1])
		}
		min := 0
		if g[2] != "" {
			min, _ = strconv.Atoi(g[2])
		}
		if min > 59 {
			return clock{}, false, fmt.Errorf("%w: los minutos %d no existen (0–59)", ErrInvalid, min)
		}
		hour, meridiem, err := adjustHour(hour, cleanAmPm(g[3]), g[4])
		if err != nil {
			return clock{}, false, err
		}
		p.consume(s)
		return clock{hour, min, meridiem}, true, nil
	}
	if g, s, ok := p.find(clockBareRe); ok {
		hour, _ := strconv.Atoi(g[1])
		min, _ := strconv.Atoi(g[2])
		if min > 59 {
			return clock{}, false, fmt.Errorf("%w: los minutos %d no existen (0–59)", ErrInvalid, min)
		}
		hour, meridiem, err := adjustHour(hour, cleanAmPm(g[3]), "")
		if err != nil {
			return clock{}, false, err
		}
		p.consume(s)
		return clock{hour, min, meridiem}, true, nil
	}
	if g, s, ok := p.find(clockAmPmRe); ok {
		hour, _ := strconv.Atoi(g[1])
		hour, meridiem, err := adjustHour(hour, g[2], "")
		if err != nil {
			return clock{}, false, err
		}
		p.consume(s)
		return clock{hour, 0, meridiem}, true, nil
	}
	if g, s, ok := p.find(clockNoonRe); ok {
		p.consume(s)
		if g[1] == "mediodia" || g[1] == "noon" {
			return clock{12, 0, true}, true, nil
		}
		return clock{0, 0, true}, true, nil
	}
	return clock{}, false, nil
}

// extractBucket consumes "por la tarde" / "in the morning" / "at night".
func (p *parser) extractBucket() *bucket {
	g, s, ok := p.find(bucketRe)
	if !ok {
		return nil
	}
	p.consume(s)
	name := g[1]
	if name == "" {
		name = g[2]
	}
	if name == "" {
		name = "night"
	}
	b := buckets[name]
	return &b
}

// resolveTime merges clock, bucket and structural hint into an
// hour/minute. A clock without explicit meridiem follows the bucket:
// "esta noche a las 9" is 21:00, "por la tarde a las 5" is 17:00.
func resolveTime(c clock, hasClock bool, b, hint *bucket, defaultHour int) (int, int) {
	if hasClock {
		h := c.hour
		if !c.meridiem {
			ref := b
			if ref == nil {
				ref = hint
			}
			if ref != nil && ref.start >= 12 && h >= 1 && h <= 11 {
				h += 12
			}
		}
		return h, c.min
	}
	if b != nil {
		return b.start, 0
	}
	if hint != nil {
		return hint.start, 0
	}
	return defaultHour, 0
}

// --- durations ---------------------------------------------------------

var unitPat = `(segundos?|seconds?|secs?|minutos?|minutes?|mins?|min|horas?|hours?|hrs?|hr|h|dias?|days?|semanas?|weeks?|mes|meses|months?|m)`

// durationOf converts n+unit; months are reported separately because
// they are calendar months (AddDate), not 30 days.
func durationOf(n int, unit string) (d time.Duration, months int, ok bool) {
	switch {
	case strings.HasPrefix(unit, "seg") || strings.HasPrefix(unit, "sec"):
		return time.Duration(n) * time.Second, 0, true
	case unit == "m" || strings.HasPrefix(unit, "min"):
		return time.Duration(n) * time.Minute, 0, true
	case unit == "h" || strings.HasPrefix(unit, "hora") || strings.HasPrefix(unit, "hour") || strings.HasPrefix(unit, "hr"):
		return time.Duration(n) * time.Hour, 0, true
	case strings.HasPrefix(unit, "dia") || strings.HasPrefix(unit, "day"):
		return time.Duration(n) * 24 * time.Hour, 0, true
	case strings.HasPrefix(unit, "semana") || strings.HasPrefix(unit, "week"):
		return time.Duration(n) * 7 * 24 * time.Hour, 0, true
	case unit == "mes" || unit == "meses" || strings.HasPrefix(unit, "month"):
		return 0, n, true
	}
	return 0, 0, false
}

const maxRelative = 366 * 24 * time.Hour

func checkRelative(n int, d time.Duration, months int) error {
	if n < 1 {
		return fmt.Errorf("%w: el plazo debe ser mayor que cero", ErrInvalid)
	}
	if months > 12 || d > maxRelative {
		return fmt.Errorf("%w: plazo demasiado largo (máx. un año)", ErrInvalid)
	}
	return nil
}

// --- text cleaning ------------------------------------------------------

var verbPrefixes = []string{
	"por favor recuerdame", "recuerdame", "avisame", "recordame",
	"ponme un recordatorio", "pon un recordatorio",
	"crea un recordatorio", "crear un recordatorio",
	"programa un recordatorio", "agenda un recordatorio",
	"please remind me", "remind me", "set a reminder",
	"create a reminder", "make a reminder",
}

var fillerPrefixes = []string{"por favor", "que", "para", "please", "to"}

// cleanText removes consumed spans from the original words and strips
// the reminder verb and fillers, leaving what to remind about.
func (p *parser) cleanText() string {
	removed := make([]bool, len(p.orig))
	for _, s := range p.consumed {
		for i := s.start; i < s.end && i < len(removed); i++ {
			removed[i] = true
		}
	}
	var kept []rune
	for i, r := range p.orig {
		if !removed[i] {
			kept = append(kept, r)
		}
	}
	text := oneLine(string(kept))
	verbStripped := false
	for {
		low := fold(text)
		matched := false
		for _, v := range verbPrefixes {
			if low == v || strings.HasPrefix(low, v+" ") || strings.HasPrefix(low, v+":") || strings.HasPrefix(low, v+",") {
				text = oneLine(string([]rune(text)[len([]rune(v)):]))
				verbStripped, matched = true, true
				break
			}
		}
		if matched {
			continue
		}
		for _, f := range fillerPrefixes {
			if low == f || strings.HasPrefix(low, f+" ") {
				text = oneLine(string([]rune(text)[len([]rune(f)):]))
				matched = true
				break
			}
		}
		if matched {
			continue
		}
		if verbStripped && (strings.HasPrefix(low, "de ") || strings.HasPrefix(low, "for ")) {
			text = oneLine(string([]rune(text)[3:]))
			continue
		}
		break
	}
	for _, suf := range []string{" por favor", " please"} {
		if strings.HasSuffix(fold(text), suf) {
			text = oneLine(string([]rune(text)[:len([]rune(text))-len([]rune(suf))]))
		}
	}
	return strings.Trim(text, " :,-.;")
}

var (
	enMarkers = regexp.MustCompile(`\b(tomorrow|tonight|today|every|weekdays?|business|mondays?|tuesdays?|wednesdays?|thursdays?|fridays?|saturdays?|sundays?|morning|afternoon|evening|remind|minutes?|hours?|days?|weeks?|months?|monthly|daily|noon|midnight|january|february|march|april|june|july|august|september|october|november|december|past|quarter|half|at|in)\b`)
	esMarkers = regexp.MustCompile(`\b(manana|hoy|noche|tarde|todos|todas|cada|lunes|martes|miercoles|jueves|viernes|sabados?|domingos?|recuerdame|avisame|minutos?|horas?|dias?|semanas?|mes|meses|habiles|mediodia|medianoche|diario|diariamente|enero|febrero|marzo|abril|mayo|junio|julio|agosto|septiembre|octubre|noviembre|diciembre|las|en)\b`)
)

func (p *parser) lang() string {
	en := len(enMarkers.FindAllString(p.folded, -1))
	es := len(esMarkers.FindAllString(p.folded, -1))
	switch {
	case en > es:
		return "en"
	case es > en:
		return "es"
	default:
		return ""
	}
}

func (p *parser) finish(kind Kind, when time.Time, weekday time.Weekday, monthDay int, month time.Month, interval time.Duration) Parsed {
	spec, words := specFor(kind, when, weekday, monthDay, month, interval)
	return Parsed{
		When: when, Kind: kind, Text: p.cleanText(), Lang: p.lang(),
		Spec: spec, SpecWords: words,
		Weekday: weekday, MonthDay: monthDay, Month: month, Interval: interval,
	}
}

// --- structural patterns -------------------------------------------------

var (
	relativeCompoundRe = regexp.MustCompile(`\b(?:dentro\s+de|en|in)\s+(` + numPat + `)\s*(?:horas?|hours?)\s+(?:y|and)\s+(` + numPat + `)\s*(?:minutos?|minutes?)\b`)
	relativeSpecialRe  = regexp.MustCompile(`\b(?:dentro\s+de|en|in)\s+(media\s+hora|half\s+an\s+hour|una\s+hora\s+y\s+media|an\s+hour\s+and\s+a\s+half|hora\s+y\s+media|un\s+cuarto\s+de\s+hora|a\s+quarter\s+of\s+an\s+hour|un\s+rato|a\s+bit|un\s+momento)\b`)
	relativeRe         = regexp.MustCompile(`\b(?:dentro\s+de|en|in)\s+(` + numPat + `)\s*` + unitPat + `\b`)
	everyNumRe         = regexp.MustCompile(`\b(?:cada|every)\s+(` + numPat + `)\s*` + unitPat + `\b`)
	everyWordRe        = regexp.MustCompile(`\b(?:cada|every)\s+(hora|hour|semana|week|mes|month|ano|year)\b`)
	monthlyRe          = regexp.MustCompile(
		`\bel\s+(?:dia\s+)?(` + numPat + `)\s+de\s+(?:cada\s+mes|todos\s+los\s+meses)\b` +
			`|\bcada\s+mes\s+el\s+(?:dia\s+)?(` + numPat + `)\b` +
			`|\bmensualmente\s+el\s+(` + numPat + `)\b` +
			`|\bon\s+the\s+(\d{1,2})(?:st|nd|rd|th)?\s+of\s+(?:every|each)\s+month\b` +
			`|\bevery\s+month\s+on\s+the\s+(\d{1,2})(?:st|nd|rd|th)?\b` +
			`|\bmonthly\s+on\s+the\s+(\d{1,2})(?:st|nd|rd|th)?\b`)
	weekdaysRe = regexp.MustCompile(
		`\b(?:todos\s+los\s+|cada\s+|los\s+)?dias\s+(?:habiles|laborables)\b` +
			`|\b(?:todos\s+los\s+|cada\s+)?dia\s+(?:habil|laborable)\b` +
			`|\bde\s+lunes\s+a\s+viernes\b|\blunes\s+a\s+viernes\b|\bentre\s+semana\b` +
			`|\bevery\s+weekday\b|\bon\s+weekdays\b|\bweekdays\b` +
			`|\bevery\s+business\s+day\b|\bbusiness\s+days\b` +
			`|\bmonday\s+(?:to|through|thru)\s+friday\b`)
	weeklyRe = regexp.MustCompile(
		`\b(?:todos\s+los|cada|los)\s+(` + weekdayPat + `)\b` +
			`|\bcada\s+semana\s+el\s+(` + weekdayPat + `)\b` +
			`|\bevery\s+week\s+on\s+(` + weekdayPat + `)\b` +
			`|\bevery\s+(` + weekdayPat + `)\b` +
			`|\bon\s+(mondays|tuesdays|wednesdays|thursdays|fridays|saturdays|sundays)\b` +
			`|\b(mondays|tuesdays|wednesdays|thursdays|fridays|saturdays|sundays)\b`)
	dailyRe = regexp.MustCompile(
		`\btodos\s+los\s+dias\b|\bcada\s+dia\b|\bdiariamente\b|\bdiario\b` +
			`|\btodas\s+las\s+(mananas|tardes|noches)\b|\bcada\s+(manana|tarde|noche)\b` +
			`|\bevery\s+day\b|\bdaily\b|\bevery\s+(morning|afternoon|evening|night)\b`)
	dateISORe     = regexp.MustCompile(`\b(\d{4})-(\d{2})-(\d{2})\b`)
	dateESRe      = regexp.MustCompile(`\b(?:el\s+)?(\d{1,2})\s+de\s+(` + monthPat + `)(?:\s+de\s+(\d{4}))?\b`)
	dateENRe      = regexp.MustCompile(`\b(?:on\s+)?(` + monthPat + `)\s+(\d{1,2})(?:st|nd|rd|th)?(?:,?\s+(\d{4}))?\b`)
	yearlyRe      = regexp.MustCompile(`\bde\s+cada\s+ano\b|\bcada\s+ano\b|\btodos\s+los\s+anos\b|\bevery\s+year\b|\byearly\b|\banualmente\b`)
	weekdayOnceRe = regexp.MustCompile(`\b(?:el\s+proximo|proximo|este|el|next|this|on)\s+(` + weekdayPat + `)\b`)
	weekdayBareRe = regexp.MustCompile(`\b(` + weekdayPat + `)\b`)
)

// relativeDay is one hoy/mañana/tomorrow-style pattern.
type relativeDay struct {
	re           *regexp.Regexp
	days         int
	hint         string // bucket name or ""
	explicit     bool   // day was said outright (hoy/esta noche): no silent roll
	defaultHour  int
	rejectLaPrev bool // bare "mañana" after "la" is the morning noun
}

var relativeDays = []relativeDay{
	{regexp.MustCompile(`\bpasado\s+manana\b`), 2, "", false, DefaultHour, false},
	{regexp.MustCompile(`\bday\s+after\s+tomorrow\b`), 2, "", false, DefaultHour, false},
	{regexp.MustCompile(`\besta\s+(manana|tarde|noche)\b`), 0, "*", true, DefaultHour, false},
	{regexp.MustCompile(`\bthis\s+(morning|afternoon|evening)\b`), 0, "*", true, DefaultHour, false},
	{regexp.MustCompile(`\btonight\b`), 0, "night", true, NightHour, false},
	{regexp.MustCompile(`\bhoy\b`), 0, "", true, 18, false},
	{regexp.MustCompile(`\btoday\b`), 0, "", true, 18, false},
	{regexp.MustCompile(`\btomorrow(?:\s+(morning|afternoon|evening|night))?\b`), 1, "*", false, DefaultHour, false},
	{regexp.MustCompile(`\bmanana\b`), 1, "", false, DefaultHour, true},
}

// Parse resolves one Spanish or English temporal phrase against the
// fixed clock `now`, anchored to loc (nil means now's location).
//
// Returns (parsed, true, nil) on success; (Parsed{}, false, nil) when
// the text carries no temporal phrase at all; and (Parsed{}, true,
// err) when a phrase was recognised but is impossible or already past
// (ErrInvalid / ErrPast). Precedence is deterministic: relative plazo
// ("en 20 minutos") > interval ("cada 2 horas") > monthly > días
// hábiles > weekly > daily > explicit date > named weekday >
// hoy/mañana > bare clock/bucket. The clock/bucket part is read from
// anywhere in the sentence, so "llamar mañana a las 7" and "mañana a
// las 7 llamar" agree. 0 tokens: pure regexp and calendar arithmetic.
func Parse(text string, now time.Time, loc *time.Location) (Parsed, bool, error) {
	if loc == nil {
		loc = now.Location()
	}
	now = now.In(loc)
	if strings.TrimSpace(text) == "" {
		return Parsed{}, false, nil
	}
	p := newParser(text, now, loc)
	clk, hasClock, err := p.extractClock()
	if err != nil {
		return Parsed{}, true, err
	}
	bkt := p.extractBucket()

	// 1. Relative plazo: en 20 minutos / in half an hour / en un mes.
	if g, s, ok := p.find(relativeCompoundRe); ok {
		h, okH := parseNumber(g[1])
		m, okM := parseNumber(g[2])
		if !okH || !okM {
			return Parsed{}, true, fmt.Errorf("%w: plazo no entendido", ErrInvalid)
		}
		d := time.Duration(h)*time.Hour + time.Duration(m)*time.Minute
		if err := checkRelative(h+m, d, 0); err != nil {
			return Parsed{}, true, err
		}
		p.consume(s)
		return p.finish(KindOnce, ceilMinute(now.Add(d)), 0, 0, 0, 0), true, nil
	}
	if g, s, ok := p.find(relativeSpecialRe); ok {
		var d time.Duration
		switch g[1] {
		case "media hora", "half an hour", "un rato", "a bit":
			d = 30 * time.Minute
		case "una hora y media", "an hour and a half", "hora y media":
			d = 90 * time.Minute
		case "un cuarto de hora", "a quarter of an hour", "un momento":
			d = 15 * time.Minute
		}
		p.consume(s)
		return p.finish(KindOnce, ceilMinute(now.Add(d)), 0, 0, 0, 0), true, nil
	}
	if g, s, ok := p.find(relativeRe); ok {
		n, valid := parseNumber(g[1])
		if !valid {
			return Parsed{}, true, fmt.Errorf("%w: plazo «%s» no entendido", ErrInvalid, g[1])
		}
		d, months, valid := durationOf(n, g[2])
		if !valid {
			return Parsed{}, true, fmt.Errorf("%w: unidad «%s» no entendida", ErrInvalid, g[2])
		}
		if err := checkRelative(n, d, months); err != nil {
			return Parsed{}, true, err
		}
		p.consume(s)
		when := now.Add(d)
		if months > 0 {
			when = now.AddDate(0, months, 0)
		}
		return p.finish(KindOnce, ceilMinute(when), 0, 0, 0, 0), true, nil
	}

	// 2. Interval: cada 2 horas / every 30 minutes. Schedule's own
	// 5-minute floor applies, so "cada 2 minutos" is refused here
	// with the same reason instead of failing later at Add.
	if g, s, ok := p.find(everyNumRe); ok {
		n, valid := parseNumber(g[1])
		if !valid {
			return Parsed{}, true, fmt.Errorf("%w: intervalo «%s» no entendido", ErrInvalid, g[1])
		}
		d, months, valid := durationOf(n, g[2])
		if !valid || n < 1 {
			return Parsed{}, true, fmt.Errorf("%w: intervalo debe ser mayor que cero", ErrInvalid)
		}
		p.consume(s)
		if months > 0 {
			if months != 1 {
				return Parsed{}, true, fmt.Errorf("%w: «cada %d meses» no se puede programar; di «el día X de cada mes»", ErrInvalid, months)
			}
			h, m := resolveTime(clk, hasClock, bkt, nil, now.Hour())
			if !hasClock && bkt == nil {
				h, m = now.Hour(), now.Minute()
			}
			when := nextMonthly(now, now.Day(), h, m, loc)
			return p.finish(KindMonthly, when, 0, now.Day(), 0, 0), true, nil
		}
		if d < 5*time.Minute {
			return Parsed{}, true, fmt.Errorf("%w: intervalo mínimo 5m (protección anti-quema de schedule)", ErrInvalid)
		}
		if d > maxRelative {
			return Parsed{}, true, fmt.Errorf("%w: intervalo demasiado largo (máx. un año)", ErrInvalid)
		}
		// Anchor keeps now's seconds so schedule.Next("every:…", now)
		// agrees with When exactly.
		return p.finish(KindInterval, now.Add(d), 0, 0, 0, d), true, nil
	}

	// 3. Monthly: el 15 de cada mes / on the 15th of every month.
	if g, s, ok := p.find(monthlyRe); ok {
		raw := ""
		for _, grp := range g[1:] {
			if grp != "" {
				raw = grp
			}
		}
		day, valid := parseNumber(raw)
		if !valid || day < 1 || day > 31 {
			return Parsed{}, true, fmt.Errorf("%w: el día %s de cada mes no existe (1–31)", ErrInvalid, raw)
		}
		p.consume(s)
		h, m := resolveTime(clk, hasClock, bkt, nil, DefaultHour)
		return p.finish(KindMonthly, nextMonthly(now, day, h, m, loc), 0, day, 0, 0), true, nil
	}

	// 4. Días hábiles / weekdays (Mon–Fri, no holiday calendar).
	// "entre semana" is read the same recurring way.
	if _, s, ok := p.find(weekdaysRe); ok {
		p.consume(s)
		h, m := resolveTime(clk, hasClock, bkt, nil, DefaultHour)
		return p.finish(KindWeekdays, nextWeekdays(now, h, m, loc), 0, 0, 0, 0), true, nil
	}

	// 5. Weekly: todos los lunes / every Monday / on Mondays.
	if g, s, ok := p.find(weeklyRe); ok {
		raw := ""
		for _, grp := range g[1:] {
			if grp != "" {
				raw = grp
			}
		}
		wd := weekdayWords[raw]
		p.consume(s)
		h, m := resolveTime(clk, hasClock, bkt, nil, DefaultHour)
		return p.finish(KindWeekly, nextWeekday(now, wd, h, m, loc), wd, 0, 0, 0), true, nil
	}

	// 6. Daily: todos los días / cada mañana / every evening.
	if g, s, ok := p.find(dailyRe); ok {
		word := g[0]
		// Bare "diario"/"daily" is also a noun (un diario); only
		// read it as a schedule with a clock or bucket attached,
		// like schedule's own "diario 07:00".
		if (word == "diario" || word == "daily") && !hasClock && bkt == nil {
			// fall through to later patterns
		} else {
			p.consume(s)
			var hint *bucket
			for _, grp := range g[1:] {
				if grp != "" {
					name := map[string]string{
						"mananas": "manana", "tardes": "tarde", "noches": "noche",
					}[grp]
					if name == "" {
						name = grp
					}
					b := buckets[name]
					hint = &b
				}
			}
			h, m := resolveTime(clk, hasClock, bkt, hint, DefaultHour)
			return p.finish(KindDaily, nextDaily(now, h, m, loc), 0, 0, 0, 0), true, nil
		}
	}

	// 7. Explicit date: el 20 de diciembre (de 2026) / December 20 /
	// 2026-12-20, optionally yearly ("de cada año").
	if parsed, ok, err := p.parseExplicitDate(clk, hasClock, bkt); ok || err != nil {
		return parsed, ok, err
	}

	// 8. cada hora/semana/mes/año without a number.
	if g, s, ok := p.find(everyWordRe); ok {
		p.consume(s)
		switch g[1] {
		case "hora", "hour":
			return p.finish(KindInterval, now.Add(time.Hour), 0, 0, 0, time.Hour), true, nil
		case "semana", "week":
			d := 7 * 24 * time.Hour
			return p.finish(KindInterval, now.Add(d), 0, 0, 0, d), true, nil
		case "mes", "month":
			h, m := now.Hour(), now.Minute()
			if hasClock || bkt != nil {
				h, m = resolveTime(clk, hasClock, bkt, nil, DefaultHour)
			}
			return p.finish(KindMonthly, nextMonthly(now, now.Day(), h, m, loc), 0, now.Day(), 0, 0), true, nil
		case "ano", "year":
			h, m := now.Hour(), now.Minute()
			if hasClock || bkt != nil {
				h, m = resolveTime(clk, hasClock, bkt, nil, DefaultHour)
			}
			when := nextYearly(now, now.Month(), now.Day(), h, m, loc)
			return p.finish(KindYearly, when, 0, now.Day(), now.Month(), 0), true, nil
		}
	}

	// 9. Named weekday, one shot: el viernes por la tarde / next Friday.
	// "el viernes pasado" / "last Friday" is not a future reminder.
	notPast := func(s span, _ []string) bool {
		return p.wordAfter(s) != "pasado" && p.wordBefore(s) != "last"
	}
	if g, s, ok := p.findWhere(weekdayOnceRe, notPast); ok {
		wd := weekdayWords[g[1]]
		p.consume(s)
		h, m := resolveTime(clk, hasClock, bkt, nil, DefaultHour)
		return p.finish(KindOnce, nextWeekday(now, wd, h, m, loc), wd, 0, 0, 0), true, nil
	}
	if hasClock || bkt != nil {
		if g, s, ok := p.findWhere(weekdayBareRe, notPast); ok {
			wd := weekdayWords[g[1]]
			p.consume(s)
			h, m := resolveTime(clk, hasClock, bkt, nil, DefaultHour)
			return p.finish(KindOnce, nextWeekday(now, wd, h, m, loc), wd, 0, 0, 0), true, nil
		}
	}

	// 10. hoy / esta noche / mañana / pasado mañana / tomorrow…
	for _, rd := range relativeDays {
		accept := func(s span, _ []string) bool {
			if rd.rejectLaPrev {
				switch p.wordBefore(s) {
				case "la", "una", "esta", "cada":
					return false
				}
			}
			return true
		}
		g, s, ok := p.findWhere(rd.re, accept)
		if !ok {
			continue
		}
		p.consume(s)
		var hint *bucket
		hintName := rd.hint
		if hintName == "*" && len(g) > 1 {
			hintName = g[1]
		}
		if hintName != "" && hintName != "*" {
			b := buckets[hintName]
			hint = &b
		}
		when, err := p.relativeDayWhen(rd, clk, hasClock, bkt, hint)
		if err != nil {
			return Parsed{}, true, err
		}
		return p.finish(KindOnce, when, 0, 0, 0, 0), true, nil
	}

	// 11. Bare clock or bucket: next occurrence ("a las 7",
	// "por la tarde", "7pm", "at noon").
	if hasClock {
		h, m := resolveTime(clk, true, bkt, nil, DefaultHour)
		when := at(now, h, m, loc)
		if !when.After(now) {
			when = when.AddDate(0, 0, 1)
		}
		return p.finish(KindOnce, when, 0, 0, 0, 0), true, nil
	}
	if bkt != nil {
		return p.finish(KindOnce, bucketWhen(now, *bkt, loc, false), 0, 0, 0, 0), true, nil
	}

	return Parsed{}, false, nil
}

// bucketWhen resolves a bare day-part: before the bucket, its start
// today; inside its window, in one hour; after it, tomorrow's start —
// or ErrPast when the day was explicit ("esta tarde" said at night).
func bucketWhen(now time.Time, b bucket, loc *time.Location, explicit bool) time.Time {
	start := at(now, b.start, 0, loc)
	if start.After(now) {
		return start
	}
	if now.Hour() >= b.winStart && now.Hour() < b.winEnd {
		later := ceilMinute(now.Add(time.Hour))
		if later.Day() == now.Day() {
			return later
		}
	}
	if explicit {
		return time.Time{}
	}
	return start.AddDate(0, 0, 1)
}

func (p *parser) relativeDayWhen(rd relativeDay, clk clock, hasClock bool, bkt, hint *bucket) (time.Time, error) {
	now, loc := p.now, p.loc
	day := startOfDay(now, loc).AddDate(0, 0, rd.days)
	if hasClock {
		h, m := resolveTime(clk, true, bkt, hint, rd.defaultHour)
		when := at(day, h, m, loc)
		if rd.explicit && !when.After(now) {
			return time.Time{}, fmt.Errorf("%w: %s ya pasó; di otra hora o «mañana»", ErrPast, when.Format("15:04"))
		}
		return when, nil
	}
	if rd.days == 0 {
		// Explicit today with no clock: bucket window, else the
		// default hour, else "in one hour" while today lasts.
		ref := bkt
		if ref == nil {
			ref = hint
		}
		if ref != nil {
			when := bucketWhen(now, *ref, loc, true)
			if when.IsZero() {
				return time.Time{}, fmt.Errorf("%w: ya no es %s; di «mañana» u otra hora", ErrPast, ref.name)
			}
			return when, nil
		}
		when := at(day, rd.defaultHour, 0, loc)
		if when.After(now) {
			return when, nil
		}
		later := ceilMinute(now.Add(time.Hour))
		if later.Day() == now.Day() {
			return later, nil
		}
		return time.Time{}, fmt.Errorf("%w: hoy ya se acabó; di «mañana»", ErrPast)
	}
	h, m := resolveTime(clk, false, bkt, hint, rd.defaultHour)
	return at(day, h, m, loc), nil
}

func (p *parser) parseExplicitDate(clk clock, hasClock bool, bkt *bucket) (Parsed, bool, error) {
	now, loc := p.now, p.loc
	var day, year int
	var month time.Month
	var s span
	var ok bool
	if g, sp, found := p.find(dateISORe); found {
		year, _ = strconv.Atoi(g[1])
		mo, _ := strconv.Atoi(g[2])
		day, _ = strconv.Atoi(g[3])
		month, s, ok = time.Month(mo), sp, true
		if mo < 1 || mo > 12 {
			return Parsed{}, true, fmt.Errorf("%w: el mes %d no existe", ErrInvalid, mo)
		}
	} else if g, sp, found := p.find(dateESRe); found {
		day, _ = strconv.Atoi(g[1])
		month, s, ok = monthWords[g[2]], sp, true
		if g[3] != "" {
			year, _ = strconv.Atoi(g[3])
		}
	} else if g, sp, found := p.find(dateENRe); found {
		month, s, ok = monthWords[g[1]], sp, true
		day, _ = strconv.Atoi(g[2])
		if g[3] != "" {
			year, _ = strconv.Atoi(g[3])
		}
	}
	if !ok {
		return Parsed{}, false, nil
	}
	p.consume(s)
	yearly := false
	if _, ys, found := p.find(yearlyRe); found {
		p.consume(ys)
		yearly = true
	}
	h, m := resolveTime(clk, hasClock, bkt, nil, DefaultHour)
	if yearly {
		if day < 1 || day > 31 {
			return Parsed{}, true, fmt.Errorf("%w: el día %d no existe", ErrInvalid, day)
		}
		// Feb 29 yearly is allowed (leap years); Feb 30 never is.
		if day > daysIn(2028, month) {
			return Parsed{}, true, fmt.Errorf("%w: el %d de %s no existe", ErrInvalid, day, month)
		}
		return p.finish(KindYearly, nextYearly(now, month, day, h, m, loc), 0, day, month, 0), true, nil
	}
	if year != 0 {
		if day < 1 || day > daysIn(year, month) {
			return Parsed{}, true, fmt.Errorf("%w: el %d de %s de %d no existe", ErrInvalid, day, month, year)
		}
		when := time.Date(year, month, day, h, m, 0, 0, loc)
		if !when.After(now) {
			return Parsed{}, true, fmt.Errorf("%w: el %s ya pasó", ErrPast, when.Format("2006-01-02 15:04"))
		}
		return p.finish(KindOnce, when, 0, day, month, 0), true, nil
	}
	// No year: next time that date comes round (Feb 29 waits for a
	// leap year; Feb 30 is invalid outright).
	if day < 1 || day > daysIn(2028, month) {
		return Parsed{}, true, fmt.Errorf("%w: el %d de %s no existe", ErrInvalid, day, month)
	}
	return p.finish(KindOnce, nextYearly(now, month, day, h, m, loc), 0, day, month, 0), true, nil
}
