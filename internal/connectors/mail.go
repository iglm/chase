package connectors

// Correo IMAP solo lectura, cliente mínimo con biblioteca
// estándar: LOGIN, EXAMINE (buzón en solo lectura), SEARCH y
// FETCH BODY.PEEK de cabeceras. No existe enviar, borrar, mover
// ni marcar leído en este archivo: es imposible por construcción.

import (
	"bufio"
	"context"
	"crypto/tls"
	"fmt"
	"mime"
	"net"
	"strconv"
	"strings"
	"time"
)

// MailConfig es la cuenta de correo del dueño (chase.env).
type MailConfig struct {
	Host    string
	Port    int
	User    string
	Pass    string // clave de aplicación; nunca se imprime
	Mailbox string
	TLS     bool
	// Dial inyectable para pruebas; nil = red real.
	Dial func(ctx context.Context, addr string) (net.Conn, error)
}

// mailPresets: servidor IMAP conocido por dominio, para que el
// dueño no teclee URLs complicadas (misma fricción que OpenRouter).
var mailPresets = map[string]string{
	"gmail.com":      "imap.gmail.com",
	"googlemail.com": "imap.gmail.com",
	"outlook.com":    "outlook.office365.com",
	"hotmail.com":    "outlook.office365.com",
	"live.com":       "outlook.office365.com",
	"yahoo.com":      "imap.mail.yahoo.com",
	"yahoo.es":       "imap.mail.yahoo.com",
	"icloud.com":     "imap.mail.me.com",
	"me.com":         "imap.mail.me.com",
	"zoho.com":       "imap.zoho.com",
}

// MailFromEnv lee CHASE_MAIL_*; el servidor se deduce del dominio
// del correo si es un proveedor conocido.
func MailFromEnv() MailConfig {
	c := MailConfig{
		Host:    mcEnv("CHASE_MAIL_HOST"),
		User:    mcEnv("CHASE_MAIL_USER"),
		Pass:    mcEnv("CHASE_MAIL_PASSWORD"),
		Mailbox: mcEnv("CHASE_MAILBOX"),
		TLS:     true,
	}
	if c.Mailbox == "" {
		c.Mailbox = "INBOX"
	}
	if c.Host == "" {
		if i := strings.LastIndex(c.User, "@"); i >= 0 {
			c.Host = mailPresets[strings.ToLower(c.User[i+1:])]
		}
	}
	c.Port = 993
	if p := mcEnv("CHASE_MAIL_PORT"); p != "" {
		if n, err := strconv.Atoi(p); err == nil && n > 0 {
			c.Port = n
		}
	}
	if strings.EqualFold(mcEnv("CHASE_MAIL_TLS"), "off") && localOrTailnet(c.Host) {
		// Solo puente local (p. ej. Proton Mail Bridge en 127.0.0.1).
		c.TLS = false
	}
	return c
}

func (c MailConfig) Configured() bool {
	return c.Host != "" && c.User != "" && c.Pass != ""
}

func (c MailConfig) estado() string {
	switch {
	case c.Configured():
		return fmt.Sprintf("conectado a %s como %s, buzón %s (solo lectura)", c.Host, c.User, c.Mailbox)
	case c.User != "" && c.Host == "":
		return "falta CHASE_MAIL_HOST (tu dominio no es un proveedor conocido) y la clave de aplicación"
	case c.User != "":
		return "falta CHASE_MAIL_PASSWORD (clave de aplicación) en chase.env"
	default:
		return "sin conectar: CHASE_MAIL_USER + clave de aplicación en chase.env"
	}
}

// Message es la cabecera de un correo: de quién, asunto y fecha.
type Message struct {
	From    string
	Subject string
	Date    string
}

func FormatMessages(msgs []Message) string {
	var b strings.Builder
	for i, m := range msgs {
		fmt.Fprintf(&b, "%d. %s — %s", i+1, m.From, m.Subject)
		if m.Date != "" {
			fmt.Fprintf(&b, " (%s)", m.Date)
		}
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

func imapQuote(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

// Recent trae las cabeceras de los últimos n correos (sin leer si
// unseenOnly), del más nuevo al más viejo. 0 tokens.
func (c MailConfig) Recent(ctx context.Context, n int, unseenOnly bool) ([]Message, error) {
	if !c.Configured() {
		return nil, fmt.Errorf("correo sin conectar: %s", c.estado())
	}
	if n <= 0 || n > 50 {
		n = 10
	}
	addr := net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
	var conn net.Conn
	var err error
	switch {
	case c.Dial != nil:
		conn, err = c.Dial(ctx, addr)
	case c.TLS:
		d := &tls.Dialer{Config: &tls.Config{ServerName: c.Host, MinVersion: tls.VersionTLS12}}
		conn, err = d.DialContext(ctx, "tcp", addr)
	case localOrTailnet(c.Host):
		var d net.Dialer
		conn, err = d.DialContext(ctx, "tcp", addr)
	default:
		return nil, fmt.Errorf("IMAP sin TLS solo se permite en localhost/Tailscale, no hacia %s", c.Host)
	}
	if err != nil {
		return nil, fmt.Errorf("no pude conectar a %s: %w", addr, err)
	}
	defer conn.Close()
	deadline := time.Now().Add(mailCloudTimeout)
	if dl, ok := ctx.Deadline(); ok && dl.Before(deadline) {
		deadline = dl
	}
	_ = conn.SetDeadline(deadline)

	r := bufio.NewReader(conn)
	tag := 0
	// readUntil lee líneas (con literales {n} de IMAP) hasta la
	// respuesta etiquetada del comando; devuelve todo el texto.
	readUntil := func(want string) (string, error) {
		var b strings.Builder
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return b.String(), err
			}
			b.WriteString(line)
			if i := strings.LastIndex(strings.TrimRight(line, "\r\n"), "{"); i >= 0 && strings.HasSuffix(strings.TrimRight(line, "\r\n"), "}") {
				if size, err := strconv.Atoi(strings.TrimRight(line, "\r\n")[i+1 : len(strings.TrimRight(line, "\r\n"))-1]); err == nil && size >= 0 && size < 1<<20 {
					buf := make([]byte, size)
					if _, err := readFull(r, buf); err != nil {
						return b.String(), err
					}
					b.Write(buf)
					continue
				}
			}
			if strings.HasPrefix(line, want+" ") {
				if strings.HasPrefix(line, want+" OK") {
					return b.String(), nil
				}
				return b.String(), fmt.Errorf("IMAP: %s", strings.TrimSpace(strings.TrimPrefix(line, want+" ")))
			}
		}
	}
	cmd := func(format string, args ...any) (string, error) {
		tag++
		t := fmt.Sprintf("a%d", tag)
		if _, err := fmt.Fprintf(conn, "%s %s\r\n", t, fmt.Sprintf(format, args...)); err != nil {
			return "", err
		}
		return readUntil(t)
	}

	if _, err := r.ReadString('\n'); err != nil { // saludo del servidor
		return nil, fmt.Errorf("IMAP sin saludo: %w", err)
	}
	if _, err := cmd("LOGIN %s %s", imapQuote(c.User), imapQuote(c.Pass)); err != nil {
		return nil, fmt.Errorf("IMAP rechazó el acceso (¿clave de aplicación?): %w", err)
	}
	defer func() { _, _ = cmd("LOGOUT") }()
	if _, err := cmd("EXAMINE %s", imapQuote(c.Mailbox)); err != nil {
		return nil, err
	}
	criterio := "ALL"
	if unseenOnly {
		criterio = "UNSEEN"
	}
	out, err := cmd("SEARCH %s", criterio)
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "* SEARCH") {
			ids = strings.Fields(strings.TrimPrefix(line, "* SEARCH"))
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	if len(ids) > n {
		ids = ids[len(ids)-n:]
	}
	var msgs []Message
	// Del más nuevo al más viejo, una cabecera por correo.
	for i := len(ids) - 1; i >= 0; i-- {
		raw, err := cmd("FETCH %s (BODY.PEEK[HEADER.FIELDS (FROM SUBJECT DATE)])", ids[i])
		if err != nil {
			return msgs, err
		}
		msgs = append(msgs, parseHeader(raw))
	}
	return msgs, nil
}

func readFull(r *bufio.Reader, buf []byte) (int, error) {
	total := 0
	for total < len(buf) {
		n, err := r.Read(buf[total:])
		total += n
		if err != nil {
			return total, err
		}
	}
	return total, nil
}

func parseHeader(raw string) Message {
	var m Message
	dec := &mime.WordDecoder{}
	decode := func(s string) string {
		if v, err := dec.DecodeHeader(s); err == nil {
			return v
		}
		return s
	}
	// Desdobla cabeceras continuadas (líneas que empiezan con espacio).
	raw = strings.ReplaceAll(raw, "\r\n ", " ")
	raw = strings.ReplaceAll(raw, "\r\n\t", " ")
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimRight(line, "\r")
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(k)) {
		case "from":
			m.From = decode(strings.TrimSpace(v))
		case "subject":
			m.Subject = decode(strings.TrimSpace(v))
		case "date":
			m.Date = strings.TrimSpace(v)
		}
	}
	if m.Subject == "" {
		m.Subject = "(sin asunto)"
	}
	if m.From == "" {
		m.From = "(remitente desconocido)"
	}
	return m
}
