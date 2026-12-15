package agenda

import (
	"strings"
	"time"
)

// RenderICS renders events as an RFC 5545 iCalendar (.ics) string
// any calendar app can import. Timed events are written in UTC
// (DTSTART …Z), so no VTIMEZONE block is needed and the instant is
// exact in every timezone; all-day events use VALUE=DATE with the
// exclusive end date. Cancelado events are rendered with
// STATUS:CANCELLED (so re-importing an updated export cancels them
// in the receiving calendar); events with a zero start are skipped.
// Lines are CRLF-terminated and folded at 75 octets without
// splitting a UTF-8 rune, and text is escaped per RFC 5545. `now`
// is the DTSTAMP clock, supplied by the caller for determinism.
func RenderICS(events []Event, now time.Time) string {
	kept := make([]Event, 0, len(events))
	for _, e := range events {
		if e.Start.IsZero() || !e.End.After(e.Start) {
			continue
		}
		kept = append(kept, e)
	}
	sortEvents(kept)

	var b strings.Builder
	writeLine := func(line string) {
		b.WriteString(foldICSLine(line))
		b.WriteString("\r\n")
	}
	writeLine("BEGIN:VCALENDAR")
	writeLine("VERSION:2.0")
	writeLine("PRODID:-//Chase//Agenda//ES")
	writeLine("CALSCALE:GREGORIAN")
	writeLine("METHOD:PUBLISH")
	stamp := now.UTC().Format("20060102T150405Z")
	for _, e := range kept {
		writeLine("BEGIN:VEVENT")
		writeLine("UID:" + icsUID(e))
		writeLine("DTSTAMP:" + stamp)
		if e.AllDay {
			writeLine("DTSTART;VALUE=DATE:" + e.Start.Format("20060102"))
			writeLine("DTEND;VALUE=DATE:" + e.End.Format("20060102"))
		} else {
			writeLine("DTSTART:" + e.Start.UTC().Format("20060102T150405Z"))
			writeLine("DTEND:" + e.End.UTC().Format("20060102T150405Z"))
		}
		title := strings.Join(strings.Fields(e.Title), " ")
		if title == "" {
			title = "Evento"
		}
		writeLine("SUMMARY:" + escapeICS(title))
		if e.Location != "" {
			writeLine("LOCATION:" + escapeICS(e.Location))
		}
		if desc := icsDescription(e); desc != "" {
			writeLine("DESCRIPTION:" + escapeICS(desc))
		}
		if e.Status == StatusCancelado {
			writeLine("STATUS:CANCELLED")
		} else {
			writeLine("STATUS:CONFIRMED")
		}
		writeLine("END:VEVENT")
	}
	writeLine("END:VCALENDAR")
	return b.String()
}

// ExportICS renders every stored event (activo and cancelado, so a
// re-import propagates cancellations) as an .ics string. Writing it
// to a file or sending it anywhere is the caller's decision; this
// package never touches the network.
func (s *Store) ExportICS() (string, error) {
	events, err := s.List(Filter{Status: StatusTodas})
	if err != nil {
		return "", err
	}
	return RenderICS(events, s.now()), nil
}

func icsUID(e Event) string {
	if e.ID != "" {
		return sanitizeUID(e.ID) + "@chase-agenda"
	}
	return "agenda-" + e.Start.UTC().Format("20060102T150405Z") + "@chase-agenda"
}

func sanitizeUID(id string) string {
	var b strings.Builder
	for _, r := range id {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9',
			r == '-', r == '_', r == '.':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	if b.Len() == 0 {
		return "evento"
	}
	return b.String()
}

// icsDescription folds description and participants into one
// DESCRIPTION. Participants are labels, not attendees: no ATTENDEE
// lines, because importing must never mail anybody.
func icsDescription(e Event) string {
	var parts []string
	if strings.TrimSpace(e.Description) != "" {
		parts = append(parts, strings.TrimSpace(e.Description))
	}
	if len(e.Participants) > 0 {
		parts = append(parts, "Participantes: "+strings.Join(e.Participants, ", "))
	}
	return strings.Join(parts, "\n")
}

// escapeICS escapes a TEXT value per RFC 5545 §3.3.11.
func escapeICS(s string) string {
	r := strings.NewReplacer(
		`\`, `\\`,
		";", `\;`,
		",", `\,`,
		"\r\n", `\n`,
		"\n", `\n`,
		"\r", `\n`,
	)
	return r.Replace(s)
}

// foldICSLine folds a content line at 75 octets (RFC 5545 §3.1):
// continuation lines start with one space, and a multi-byte rune is
// never split across the fold.
func foldICSLine(line string) string {
	if len(line) <= 75 {
		return line
	}
	var out []string
	limit := 75
	for len(line) > limit {
		cut := limit
		for cut > 0 && line[cut]&0xC0 == 0x80 {
			cut--
		}
		out = append(out, line[:cut])
		line = line[cut:]
		limit = 74 // continuation lines spend 1 octet on the space
	}
	out = append(out, line)
	return strings.Join(out, "\r\n ")
}
