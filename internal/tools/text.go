package tools

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"net/url"
	"strings"
	"unicode"
)

// Text utilities and encodings. Payloads are sliced out of the
// original (unfolded) message so case, accents and spacing survive
// exactly; only the keyword matching uses folded text.

// tryText handles "cuenta palabras: …", "mayúsculas: …",
// "minúsculas: …", "título: …", "invierte: …" (EN: word count,
// uppercase, lowercase, title case, reverse).
func tryText(orig, folded string) (string, bool) {
	type action struct {
		keywords []string
		// needsSep: case/reverse keywords are ordinary Spanish words
		// ("invierte en café", "título del libro"), so they only
		// claim the message with an explicit ":" or "de" separator.
		needsSep bool
		run      func(string) string
	}
	actions := []action{
		{[]string{"cuenta las palabras de", "cuenta las palabras", "cuenta palabras de", "cuenta palabras", "contar palabras", "cuantas palabras tiene el texto", "cuantas palabras tiene", "word count", "count words"}, false,
			func(s string) string {
				words := len(strings.Fields(s))
				chars := len([]rune(s))
				noSpaces := len([]rune(strings.ReplaceAll(s, " ", "")))
				return fmt.Sprintf("El texto tiene %s palabras, %s caracteres (%s sin espacios).",
					formatNumber(float64(words)), formatNumber(float64(chars)),
					formatNumber(float64(noSpaces)))
			}},
		{[]string{"cuenta caracteres", "cuantos caracteres tiene", "count characters"}, false,
			func(s string) string {
				return fmt.Sprintf("El texto tiene %s caracteres (%s sin espacios) y %s palabras.",
					formatNumber(float64(len([]rune(s)))),
					formatNumber(float64(len([]rune(strings.ReplaceAll(s, " ", ""))))),
					formatNumber(float64(len(strings.Fields(s)))))
			}},
		{[]string{"mayusculas", "uppercase", "en mayuscula"}, true,
			func(s string) string { return strings.ToUpper(s) }},
		{[]string{"minusculas", "lowercase", "en minuscula"}, true,
			func(s string) string { return strings.ToLower(s) }},
		{[]string{"titulo", "title case", "capitaliza", "capitalize"}, true,
			func(s string) string { return titleCase(s) }},
		{[]string{"invierte el texto", "invierte", "reverse"}, true,
			func(s string) string {
				r := []rune(s)
				for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
					r[i], r[j] = r[j], r[i]
				}
				return string(r)
			}},
	}
	for _, a := range actions {
		for _, kw := range a.keywords {
			if !strings.HasPrefix(folded, kw) {
				continue
			}
			payload, ok := payloadAfter(orig, folded, kw)
			if !ok {
				continue
			}
			if a.needsSep && kw != "invierte el texto" {
				rest := strings.TrimSpace(folded[len(kw):])
				if !strings.HasPrefix(rest, ":") && !strings.HasPrefix(rest, "de ") &&
					!strings.HasPrefix(rest, "este texto") {
					continue
				}
			}
			// "mayúsculas" alone is conversation; require a payload
			// separator (":", "de", "este texto") or actual text
			// after the keyword that is not a question about it.
			payload = strings.TrimPrefix(payload, "de ")
			payload = strings.TrimPrefix(payload, "este texto ")
			payload = strings.TrimSpace(strings.TrimPrefix(payload, ":"))
			if payload == "" {
				return "", false
			}
			return a.run(payload), true
		}
	}
	return "", false
}

// titleCase uppercases the first letter of each word, lowercasing
// the rest ("hOLA mUNDO" → "Hola Mundo").
func titleCase(s string) string {
	words := strings.Fields(s)
	for i, w := range words {
		r := []rune(strings.ToLower(w))
		for j, c := range r {
			if unicode.IsLetter(c) {
				r[j] = unicode.ToUpper(c)
				break
			}
		}
		words[i] = string(r)
	}
	return strings.Join(words, " ")
}

// tryHash: "sha256 de …" / "hash sha256: …" → hex digest.
func tryHash(orig, folded string) (string, bool) {
	for _, kw := range []string{"sha256 de ", "sha256: ", "sha256 ", "hash de ", "hash: "} {
		if strings.HasPrefix(folded, kw) {
			payload, ok := payloadAfter(orig, folded, strings.TrimSpace(kw))
			if !ok || payload == "" {
				return "", false
			}
			payload = strings.TrimPrefix(payload, "de ")
			if payload == "" {
				return "", false
			}
			sum := sha256.Sum256([]byte(payload))
			return "SHA-256: " + hex.EncodeToString(sum[:]), true
		}
	}
	return "", false
}

// tryUUID: "genera un uuid", "uuid", "dame un guid", …
func tryUUID(orig, folded string) (string, bool) {
	switch folded {
	case "uuid", "guid", "genera un uuid", "generame un uuid", "dame un uuid",
		"nuevo uuid", "generate a uuid", "generate uuid", "new uuid",
		"identificador unico", "genera un identificador unico":
		return "UUID: " + newUUID(), true
	}
	return "", false
}

// newUUID returns a random RFC 4122 version-4 UUID from crypto/rand.
func newUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		// crypto/rand failing means the OS entropy source is broken;
		// there is no safe fallback for an identifier.
		panic("tools: crypto/rand: " + err.Error())
	}
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant RFC 4122
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// tryPassword: "genera una contraseña [de N caracteres]",
// "password de 20", "clave segura". Length defaults to 16 and is
// clamped to [8, 128] with a note when clamped.
func tryPassword(orig, folded string) (string, bool) {
	keywords := []string{
		"genera una contrasena", "generame una contrasena", "dame una contrasena",
		"nueva contrasena", "contrasena segura", "clave segura",
		"generate a password", "generate password", "new password",
		"genera una clave", "dame una clave",
	}
	matched := false
	for _, kw := range keywords {
		if strings.HasPrefix(folded, kw) {
			matched = true
			break
		}
	}
	if !matched {
		return "", false
	}
	length := 16
	note := ""
	if nums := numbersIn(folded); len(nums) > 0 {
		length = int(nums[0])
		if length < 8 {
			length, note = 8, " (mínimo 8 caracteres por seguridad)"
		}
		if length > 128 {
			length, note = 128, " (máximo 128 caracteres)"
		}
	}
	return fmt.Sprintf("Contraseña de %d caracteres%s: %s",
		length, note, generatePassword(length)), true
}

// generatePassword builds a password from crypto/rand with at least
// one lowercase, uppercase, digit and symbol, shuffled. Ambiguous
// characters (l, 1, O, 0) are excluded so it can be read aloud or
// copied from a screen without errors.
func generatePassword(length int) string {
	const (
		lower   = "abcdefghjkmnpqrstuvwxyz"
		upper   = "ABCDEFGHJKMNPQRSTUVWXYZ"
		digits  = "23456789"
		symbols = "!@#$%^&*()-_=+"
	)
	all := lower + upper + digits + symbols
	pick := func(set string) byte {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(set))))
		if err != nil {
			panic("tools: crypto/rand: " + err.Error())
		}
		return set[n.Int64()]
	}
	out := make([]byte, 0, length)
	out = append(out, pick(lower), pick(upper), pick(digits), pick(symbols))
	for len(out) < length {
		out = append(out, pick(all))
	}
	// Fisher-Yates with crypto/rand so the guaranteed classes are
	// not predictably at the front.
	for i := len(out) - 1; i > 0; i-- {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			panic("tools: crypto/rand: " + err.Error())
		}
		j := int(n.Int64())
		out[i], out[j] = out[j], out[i]
	}
	return string(out)
}

// tryJSON: "json válido: {…}", "formatea json: {…}",
// "minifica json: {…}" (EN: validate/format/minify json).
func tryJSON(orig, folded string) (string, bool) {
	type mode struct {
		keywords []string
		run      func([]byte) (string, bool)
	}
	modes := []mode{
		{[]string{"json valido", "valida json", "validar json", "validate json", "is valid json"},
			func(raw []byte) (string, bool) {
				if json.Valid(raw) {
					return "Sí, es un JSON válido.", true
				}
				var v any
				err := json.Unmarshal(raw, &v)
				return fmt.Sprintf("No es un JSON válido: %v", err), true
			}},
		{[]string{"json formatea", "json formatear", "formatea json", "formatear json", "format json", "json formateado", "pretty json"},
			func(raw []byte) (string, bool) {
				var buf bytes.Buffer
				if err := json.Indent(&buf, raw, "", "  "); err != nil {
					return fmt.Sprintf("No es un JSON válido: %v", err), true
				}
				// Anidamiento profundo amplifica cuadráticamente:
				// salida acotada y truncamiento declarado, nunca
				// decenas de millones de runas en un chat.
				out := buf.String()
				if r := []rune(out); len(r) > 60000 {
					return string(r[:59000]) + "\n… (salida truncada a 59.000 caracteres; el JSON es válido pero demasiado anidado para mostrarlo entero)", true
				}
				return out, true
			}},
		{[]string{"minifica json", "minificar json", "minify json", "json minificado", "compacta json"},
			func(raw []byte) (string, bool) {
				var buf bytes.Buffer
				if err := json.Compact(&buf, raw); err != nil {
					return fmt.Sprintf("No es un JSON válido: %v", err), true
				}
				return buf.String(), true
			}},
	}
	for _, m := range modes {
		for _, kw := range m.keywords {
			if !strings.HasPrefix(folded, kw) {
				continue
			}
			payload, ok := payloadAfter(orig, folded, kw)
			if !ok || payload == "" {
				return "", false
			}
			// orig keeps a final "." for hash/text payloads; after
			// a JSON value it can only be sentence punctuation
			// (a "." inside a JSON string is never the last byte
			// of a well-formed payload), so trim it here.
			payload = strings.TrimRight(payload, ". ")
			if payload == "" {
				return "", false
			}
			return m.run([]byte(payload))
		}
	}
	return "", false
}

// tryBase64: "base64 codifica …", "codifica en base64 …",
// "decodifica base64 …", "base64 decode …".
func tryBase64(orig, folded string) (string, bool) {
	encode := []string{
		"base64 codifica", "base64 de", "codifica en base64", "codifica base64",
		"base64 encode", "encode base64", "a base64",
	}
	decode := []string{
		"base64 decodifica", "decodifica base64", "decodifica en base64",
		"base64 decode", "decode base64", "desde base64",
	}
	for _, kw := range encode {
		if strings.HasPrefix(folded, kw) {
			payload, ok := payloadAfter(orig, folded, kw)
			if !ok || payload == "" {
				return "", false
			}
			return "Base64: " + base64.StdEncoding.EncodeToString([]byte(payload)), true
		}
	}
	for _, kw := range decode {
		if strings.HasPrefix(folded, kw) {
			payload, ok := payloadAfter(orig, folded, kw)
			if !ok || payload == "" {
				return "", false
			}
			// "." is not in the Base64 alphabet: a final one is
			// sentence punctuation kept for payload tools, not
			// part of the token. (Encoding keeps it: it is text.)
			payload = strings.TrimRight(payload, ". ")
			raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(payload))
			if err != nil {
				// Tolerate missing padding and the URL-safe alphabet.
				raw, err = base64.RawURLEncoding.DecodeString(strings.TrimSpace(payload))
			}
			if err != nil {
				return "Eso no es Base64 válido.", true
			}
			return "Texto: " + string(raw), true
		}
	}
	return "", false
}

// tryURL: "url encode …", "codifica url …", "url decode …".
// Encoding is query-style (space → '+'), the form people paste into
// links; decoding accepts both '+' and %20.
func tryURL(orig, folded string) (string, bool) {
	encode := []string{"url encode", "codifica url", "codifica en url", "encode url", "urlencode"}
	decode := []string{"url decode", "decodifica url", "decodifica en url", "decode url", "urldecode"}
	for _, kw := range encode {
		if strings.HasPrefix(folded, kw) {
			payload, ok := payloadAfter(orig, folded, kw)
			if !ok || payload == "" {
				return "", false
			}
			return "URL: " + url.QueryEscape(payload), true
		}
	}
	for _, kw := range decode {
		if strings.HasPrefix(folded, kw) {
			payload, ok := payloadAfter(orig, folded, kw)
			if !ok || payload == "" {
				return "", false
			}
			decoded, err := url.QueryUnescape(strings.TrimSpace(payload))
			if err != nil {
				return "Eso no es una URL codificada válida.", true
			}
			return "Texto: " + decoded, true
		}
	}
	return "", false
}
