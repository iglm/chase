package mailbox

// Reading local .eml/.mbox files: parse only, never send, never
// connect anywhere. The caller names a file that already exists on
// this machine; this file opens it read-only, caps its size, and
// returns headers/subject/sender/date plus a plain-text body the
// owner can search. Attachments are inventoried (name, type, size)
// but never extracted to disk or executed.

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"net/textproto"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// MaxFileBytes caps one .eml/.mbox read (25 MiB). A bigger
	// export should be split by the owner, not swallowed whole.
	MaxFileBytes    = 25 << 20
	maxMessages     = 5000
	maxBodyRunesMsg = 200000
)

// Attachment is inventory only: what was attached, never its bytes.
type Attachment struct {
	Name        string `json:"nombre,omitempty"`
	ContentType string `json:"tipo,omitempty"`
	Size        int64  `json:"tamano_bytes"`
}

// Message is one parsed local mail. Date is zero when the Date
// header is missing or unparsable (DateRaw keeps the original text
// so nothing is silently invented). Headers holds every header,
// RFC 2047-decoded, keyed by canonical name.
type Message struct {
	ID          string              `json:"id"` // "<fuente>#<indice>", local reference only
	Source      string              `json:"fuente"`
	Index       int                 `json:"indice"` // 1-based inside the file
	From        string              `json:"remitente,omitempty"`
	FromAddress string              `json:"remitente_correo,omitempty"`
	To          []string            `json:"para,omitempty"`
	Cc          []string            `json:"cc,omitempty"`
	Subject     string              `json:"asunto,omitempty"`
	Date        time.Time           `json:"fecha,omitempty"`
	DateRaw     string              `json:"fecha_original,omitempty"`
	MessageID   string              `json:"message_id,omitempty"`
	Headers     map[string][]string `json:"encabezados,omitempty"`
	Body        string              `json:"cuerpo,omitempty"`
	Truncated   bool                `json:"cuerpo_truncado,omitempty"`
	Attachments []Attachment        `json:"adjuntos,omitempty"`
}

// ReadFile parses a local .eml (one message) or .mbox (many),
// dispatched by extension. Any other extension, a directory, or a
// file over MaxFileBytes is refused. The file is opened read-only
// and never modified.
func ReadFile(path string) ([]Message, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".eml":
		msg, err := ReadEML(path)
		if err != nil {
			return nil, err
		}
		return []Message{msg}, nil
	case ".mbox":
		return ReadMBox(path)
	default:
		return nil, fmt.Errorf("%w: solo leo archivos locales .eml o .mbox, no %q", ErrInvalid, filepath.Base(path))
	}
}

// ReadEML parses one local .eml file.
func ReadEML(path string) (Message, error) {
	if !strings.EqualFold(filepath.Ext(path), ".eml") {
		return Message{}, fmt.Errorf("%w: %q no es un .eml", ErrInvalid, filepath.Base(path))
	}
	raw, err := readLocalFile(path)
	if err != nil {
		return Message{}, err
	}
	return parseMessage(path, 1, raw)
}

// ReadMBox parses a local .mbox file into its messages, in file
// order. "From " separator lines split messages; ">From " escapes
// in bodies are unescaped per mbox convention.
func ReadMBox(path string) ([]Message, error) {
	if !strings.EqualFold(filepath.Ext(path), ".mbox") {
		return nil, fmt.Errorf("%w: %q no es un .mbox", ErrInvalid, filepath.Base(path))
	}
	raw, err := readLocalFile(path)
	if err != nil {
		return nil, err
	}
	chunks := splitMBox(raw)
	if len(chunks) > maxMessages {
		return nil, fmt.Errorf("%w: el .mbox trae %d mensajes (máx %d); divídelo antes de leerlo", ErrInvalid, len(chunks), maxMessages)
	}
	out := make([]Message, 0, len(chunks))
	for i, chunk := range chunks {
		msg, err := parseMessage(path, i+1, chunk)
		if err != nil {
			return nil, fmt.Errorf("mensaje %d del .mbox: %w", i+1, err)
		}
		out = append(out, msg)
	}
	return out, nil
}

// SearchFile reads a local .eml/.mbox and returns only the messages
// matching query (see SearchMessages). Empty query returns all.
func SearchFile(path, query string) ([]Message, error) {
	msgs, err := ReadFile(path)
	if err != nil {
		return nil, err
	}
	return SearchMessages(msgs, query), nil
}

// SearchMessages filters parsed messages: every query term must
// appear (accent/case-insensitive) in subject, sender, recipients
// or body. "cotización café" finds the mail that mentions both.
func SearchMessages(msgs []Message, query string) []Message {
	terms := strings.Fields(normalize(query))
	if len(terms) == 0 {
		out := make([]Message, len(msgs))
		copy(out, msgs)
		return out
	}
	out := []Message{}
	for _, m := range msgs {
		hay := normalize(m.Subject + " " + m.From + " " + m.FromAddress + " " +
			strings.Join(m.To, " ") + " " + strings.Join(m.Cc, " ") + " " + m.Body)
		ok := true
		for _, term := range terms {
			if !strings.Contains(hay, term) {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, m)
		}
	}
	return out
}

func readLocalFile(path string) ([]byte, error) {
	if strings.TrimSpace(path) == "" {
		return nil, fmt.Errorf("%w: falta la ruta del archivo local", ErrInvalid)
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: %q no es un archivo regular", ErrInvalid, path)
	}
	if info.Size() > MaxFileBytes {
		return nil, fmt.Errorf("%w: %q pesa %d bytes (máx %d); divídelo antes de leerlo", ErrInvalid, filepath.Base(path), info.Size(), MaxFileBytes)
	}
	return os.ReadFile(path)
}

// isMBoxSeparator recognizes an mbox "From " line: "From
// sender@dominio Mon Dec 15 ..." (Gmail/Apple/Thunderbird style) or
// "From - ...". A body line like "From the finca we..." does not
// qualify, so prose is never split by accident.
func isMBoxSeparator(line string) bool {
	if !strings.HasPrefix(line, "From ") {
		return false
	}
	fields := strings.Fields(line)
	if len(fields) < 3 {
		return false
	}
	return strings.Contains(fields[1], "@") || fields[1] == "-"
}

func splitMBox(raw []byte) [][]byte {
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	lines := strings.Split(text, "\n")
	var chunks [][]byte
	var cur []string
	inBody := false
	flush := func() {
		// Skip blank preamble before the first separator.
		joined := strings.TrimSpace(strings.Join(cur, "\n"))
		if joined != "" {
			chunks = append(chunks, []byte(strings.Join(cur, "\n")))
		}
		cur = nil
		inBody = false
	}
	for _, line := range lines {
		if isMBoxSeparator(line) && (len(cur) == 0 || inBody || strings.TrimSpace(strings.Join(cur, "\n")) == "") {
			flush()
			continue
		}
		if line == "" {
			inBody = true
		}
		if inBody && strings.HasPrefix(line, ">") {
			// mboxo unescape: ">From " / ">>From " lose one ">".
			rest := strings.TrimLeft(line, ">")
			if strings.HasPrefix(rest, "From ") {
				line = line[1:]
			}
		}
		cur = append(cur, line)
	}
	flush()
	return chunks
}

// charsetReader teaches mime.WordDecoder the charsets Spanish mail
// actually arrives in. Unknown charsets fail, and the caller keeps
// the raw header instead of guessing.
func charsetReader(charset string, input io.Reader) (io.Reader, error) {
	switch strings.ToLower(charset) {
	case "utf-8", "us-ascii", "ascii":
		return input, nil
	case "iso-8859-1", "latin1", "iso8859-1", "iso88591":
		b, err := io.ReadAll(input)
		if err != nil {
			return nil, err
		}
		return strings.NewReader(latin1ToUTF8(b)), nil
	case "windows-1252", "cp1252":
		b, err := io.ReadAll(input)
		if err != nil {
			return nil, err
		}
		return strings.NewReader(windows1252ToUTF8(b)), nil
	default:
		return nil, fmt.Errorf("charset no soportado: %s", charset)
	}
}

func latin1ToUTF8(b []byte) string {
	runes := make([]rune, len(b))
	for i, c := range b {
		runes[i] = rune(c)
	}
	return string(runes)
}

var windows1252High = map[byte]rune{
	0x80: '€', 0x82: '‚', 0x83: 'ƒ', 0x84: '„', 0x85: '…',
	0x86: '†', 0x87: '‡', 0x88: 'ˆ', 0x89: '‰', 0x8A: 'Š',
	0x8B: '‹', 0x8C: 'Œ', 0x8E: 'Ž', 0x91: '‘', 0x92: '’',
	0x93: '“', 0x94: '”', 0x95: '•', 0x96: '–', 0x97: '—',
	0x98: '˜', 0x99: '™', 0x9A: 'š', 0x9B: '›', 0x9C: 'œ',
	0x9E: 'ž', 0x9F: 'Ÿ',
}

func windows1252ToUTF8(b []byte) string {
	var sb strings.Builder
	for _, c := range b {
		if r, ok := windows1252High[c]; ok {
			sb.WriteRune(r)
		} else {
			sb.WriteRune(rune(c))
		}
	}
	return sb.String()
}

func decodeHeader(s string) string {
	dec := &mime.WordDecoder{CharsetReader: charsetReader}
	out, err := dec.DecodeHeader(s)
	if err != nil {
		return strings.Join(strings.Fields(s), " ")
	}
	return strings.Join(strings.Fields(out), " ")
}

func parseAddresses(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parser := &mail.AddressParser{WordDecoder: &mime.WordDecoder{CharsetReader: charsetReader}}
	addrs, err := parser.ParseList(raw)
	if err != nil || len(addrs) == 0 {
		// Keep the decoded raw text rather than dropping a sender
		// we could not parse.
		return []string{decodeHeader(raw)}
	}
	out := make([]string, 0, len(addrs))
	for _, a := range addrs {
		if a.Name == "" {
			out = append(out, a.Address)
		} else {
			out = append(out, a.Name+" <"+a.Address+">")
		}
	}
	return out
}

var dateLayouts = []string{
	time.RFC1123Z, time.RFC1123, "Mon, 2 Jan 2006 15:04:05 -0700",
	"2 Jan 2006 15:04:05 -0700", time.RFC822Z, time.RFC822,
	"2006-01-02 15:04:05 -0700", "2006-01-02T15:04:05Z07:00",
}

func parseDate(raw string) time.Time {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}
	}
	if t, err := mail.ParseDate(raw); err == nil {
		return t
	}
	// Drop a trailing "(COT)"-style zone comment and retry.
	if i := strings.LastIndex(raw, " ("); i > 0 && strings.HasSuffix(raw, ")") {
		raw = strings.TrimSpace(raw[:i])
		if t, err := mail.ParseDate(raw); err == nil {
			return t
		}
	}
	for _, layout := range dateLayouts {
		if t, err := time.Parse(layout, raw); err == nil {
			return t
		}
	}
	return time.Time{}
}

func parseMessage(source string, index int, raw []byte) (Message, error) {
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		return Message{}, fmt.Errorf("%w: no pude leer los encabezados: %v", ErrInvalid, err)
	}
	h := msg.Header
	out := Message{
		ID:      fmt.Sprintf("%s#%d", source, index),
		Source:  source,
		Index:   index,
		Subject: decodeHeader(h.Get("Subject")),
		DateRaw: strings.TrimSpace(h.Get("Date")),
	}
	out.Date = parseDate(out.DateRaw)
	out.MessageID = strings.Trim(strings.TrimSpace(h.Get("Message-Id")), "<>")
	if from := parseAddresses(h.Get("From")); len(from) > 0 {
		out.From = from[0]
		parser := &mail.AddressParser{WordDecoder: &mime.WordDecoder{CharsetReader: charsetReader}}
		if addr, err := parser.Parse(h.Get("From")); err == nil {
			out.FromAddress = addr.Address
		}
	}
	out.To = parseAddresses(h.Get("To"))
	out.Cc = parseAddresses(h.Get("Cc"))
	out.Headers = map[string][]string{}
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		for _, v := range h[k] {
			out.Headers[textproto.CanonicalMIMEHeaderKey(k)] = append(
				out.Headers[textproto.CanonicalMIMEHeaderKey(k)], decodeHeader(v))
		}
	}
	body := &bodyCollector{}
	collectBody(textproto.MIMEHeader(h), msg.Body, body)
	text := body.plain
	if strings.TrimSpace(text) == "" {
		text = body.htmlText
	}
	text = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n"))
	if runes := []rune(text); len(runes) > maxBodyRunesMsg {
		text = string(runes[:maxBodyRunesMsg])
		out.Truncated = true
	}
	out.Body = text
	out.Attachments = body.attachments
	return out, nil
}

type bodyCollector struct {
	plain       string
	htmlText    string
	attachments []Attachment
}

// collectBody walks a MIME tree: text/plain becomes the body,
// text/html is a stripped-tags fallback, everything else (or
// anything marked attachment) is inventoried by name/type/size.
func collectBody(header textproto.MIMEHeader, r io.Reader, out *bodyCollector) {
	mediaType, params, err := mime.ParseMediaType(header.Get("Content-Type"))
	if err != nil || mediaType == "" {
		mediaType = "text/plain"
	}
	disposition, dispParams, _ := mime.ParseMediaType(header.Get("Content-Disposition"))
	if strings.HasPrefix(mediaType, "multipart/") && params["boundary"] != "" {
		mr := multipart.NewReader(r, params["boundary"])
		for {
			part, err := mr.NextPart()
			if err != nil {
				return
			}
			collectBody(part.Header, part, out)
		}
	}
	decoded := decodeTransfer(header.Get("Content-Transfer-Encoding"), r)
	if disposition == "attachment" || (mediaType != "text/plain" && mediaType != "text/html") {
		size, _ := io.Copy(io.Discard, io.LimitReader(decoded, MaxFileBytes))
		name := dispParams["filename"]
		if name == "" {
			name = params["name"]
		}
		out.attachments = append(out.attachments, Attachment{
			Name: decodeHeader(name), ContentType: mediaType, Size: size,
		})
		return
	}
	raw, _ := io.ReadAll(io.LimitReader(decoded, MaxFileBytes))
	text := decodeCharset(params["charset"], raw)
	if mediaType == "text/html" {
		if out.htmlText == "" {
			out.htmlText = stripHTML(text)
		}
		return
	}
	if out.plain != "" && strings.TrimSpace(text) != "" {
		out.plain += "\n"
	}
	out.plain += text
}

func decodeTransfer(encoding string, r io.Reader) io.Reader {
	switch strings.ToLower(strings.TrimSpace(encoding)) {
	case "base64":
		return base64.NewDecoder(base64.StdEncoding, r)
	case "quoted-printable":
		return quotedprintable.NewReader(r)
	default: // 7bit, 8bit, binary, absent
		return r
	}
}

func decodeCharset(charset string, raw []byte) string {
	switch strings.ToLower(strings.TrimSpace(charset)) {
	case "", "utf-8", "us-ascii", "ascii":
		if utf8.Valid(raw) {
			return string(raw)
		}
		// Undeclared 8-bit Spanish mail is almost always latin-1.
		return latin1ToUTF8(raw)
	case "iso-8859-1", "latin1", "iso8859-1", "iso88591":
		return latin1ToUTF8(raw)
	case "windows-1252", "cp1252":
		return windows1252ToUTF8(raw)
	default:
		if utf8.Valid(raw) {
			return string(raw)
		}
		return latin1ToUTF8(raw)
	}
}

// stripHTML is a deliberately small tag stripper for the HTML-only
// fallback body: enough to read and search the text, not a browser.
func stripHTML(s string) string {
	var b strings.Builder
	inTag := false
	for _, r := range s {
		switch {
		case r == '<':
			inTag = true
			b.WriteByte(' ')
		case r == '>':
			inTag = false
		case !inTag:
			b.WriteRune(r)
		}
	}
	text := b.String()
	replacer := strings.NewReplacer(
		"&nbsp;", " ", "&amp;", "&", "&lt;", "<", "&gt;", ">",
		"&quot;", `"`, "&#39;", "'", "&aacute;", "á", "&eacute;", "é",
		"&iacute;", "í", "&oacute;", "ó", "&uacute;", "ú", "&ntilde;", "ñ",
	)
	lines := strings.Split(replacer.Replace(text), "\n")
	for i, line := range lines {
		lines[i] = strings.Join(strings.Fields(line), " ")
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}
