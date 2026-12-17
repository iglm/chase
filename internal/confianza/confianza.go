// Package confianza holds the deterministic cores of ideas 62-70
// (security, privacy, trust): granular expiring permissions (62),
// sensitive-data filter before any cloud call (63), private no-memory
// session (64), action-bound single-use confirmation (66), text
// anonymization (68), emergency kill-switch (69) and instruction-
// injection detection/fencing (70). Already in the repo and NOT
// duplicated here: sealed secrets + encrypted backup
// (internal/localtools, idea 61 partial), the hash-chained audit log
// (internal/audit, idea 65) and attachment sandbox fencing
// (internal/sandbox, part of 67/70).
package confianza

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// --- 62: permisos granulares con vencimiento ---

// Permiso grants one action until Vence. Reading mail never implies
// sending: each action is granted separately.
type Permiso struct {
	Accion string
	Vence  time.Time
}

// Permisos is the grant registry; empty means nothing is allowed.
type Permisos struct{ lista []Permiso }

// Otorgar adds (or renews) a grant.
func (p *Permisos) Otorgar(accion string, vence time.Time) {
	p.Revocar(accion)
	p.lista = append(p.lista, Permiso{accion, vence})
}

// Permitido reports whether the action is granted and unexpired.
func (p *Permisos) Permitido(accion string, ahora time.Time) bool {
	for _, g := range p.lista {
		if g.Accion == accion && ahora.Before(g.Vence) {
			return true
		}
	}
	return false
}

// Revocar removes a grant immediately.
func (p *Permisos) Revocar(accion string) {
	out := p.lista[:0]
	for _, g := range p.lista {
		if g.Accion != accion {
			out = append(out, g)
		}
	}
	p.lista = out
}

// --- 63: filtro de datos sensibles antes de la nube ---

var (
	reEmail   = regexp.MustCompile(`[\w.+-]+@[\w-]+\.[\w.]+`)
	reClave   = regexp.MustCompile(`(?i)(clave|contrasena|contraseña|password|token|api[_-]?key)\s*[:=]\s*\S+`)
	reTelCO   = regexp.MustCompile(`\b3\d{2}[ -]?\d{3}[ -]?\d{4}\b`)
	reCoord   = regexp.MustCompile(`-?\d{1,2}\.\d{4,}\s*,\s*-?\d{1,3}\.\d{4,}`)
	reTarjeta = regexp.MustCompile(`\b(?:\d[ -]?){12,18}\d\b`)
)

func luhn(digitos string) bool {
	sum, doble := 0, false
	for i := len(digitos) - 1; i >= 0; i-- {
		d := int(digitos[i] - '0')
		if doble {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		doble = !doble
	}
	return len(digitos) >= 13 && sum%10 == 0
}

// RedactarSensibles removes secrets/PII before text leaves the device
// and reports what kinds were found (never the values).
func RedactarSensibles(texto string) (string, []string) {
	var hallazgos []string
	marcar := func(tipo string) { hallazgos = append(hallazgos, tipo) }
	out := reClave.ReplaceAllStringFunc(texto, func(m string) string {
		marcar("clave")
		i := strings.IndexAny(m, ":=")
		return m[:i] + "=[redactado]"
	})
	out = reTarjeta.ReplaceAllStringFunc(out, func(m string) string {
		d := strings.NewReplacer(" ", "", "-", "").Replace(m)
		if luhn(d) {
			marcar("tarjeta")
			return "[tarjeta redactada]"
		}
		return m
	})
	if reEmail.MatchString(out) {
		marcar("correo")
		out = reEmail.ReplaceAllString(out, "[correo redactado]")
	}
	if reCoord.MatchString(out) {
		marcar("ubicacion")
		out = reCoord.ReplaceAllString(out, "[ubicación redactada]")
	}
	if reTelCO.MatchString(out) {
		marcar("telefono")
		out = reTelCO.ReplaceAllString(out, "[teléfono redactado]")
	}
	return out, hallazgos
}

// --- 64: modo privado sin memoria ---

// SesionPrivada keeps data only in RAM; Cerrar wipes it and nothing
// is ever written to memory files or indexes.
type SesionPrivada struct {
	datos   map[string]string
	cerrada bool
}

// NuevaSesionPrivada starts an ephemeral session.
func NuevaSesionPrivada() *SesionPrivada {
	return &SesionPrivada{datos: map[string]string{}}
}

// Guardar stores a value for this session only.
func (s *SesionPrivada) Guardar(clave, valor string) {
	if !s.cerrada {
		s.datos[clave] = valor
	}
}

// Leer returns a session value.
func (s *SesionPrivada) Leer(clave string) (string, bool) {
	v, ok := s.datos[clave]
	return v, ok && !s.cerrada
}

// Cerrar wipes everything; Recuerda must then answer false.
func (s *SesionPrivada) Cerrar() {
	for k := range s.datos {
		s.datos[k] = ""
		delete(s.datos, k)
	}
	s.cerrada = true
}

// Recuerda reports whether a key survives (false after Cerrar).
func (s *SesionPrivada) Recuerda(clave string) bool {
	_, ok := s.Leer(clave)
	return ok
}

// --- 66: confirmación ligada a la acción exacta ---

type pendiente struct {
	hashAccion string
	vence      time.Time
}

// Confirmador issues single-use codes bound to the exact action text:
// a code for "pagar 100" can never authorize "pagar 1000", and reuse
// or expiry always fails closed.
type Confirmador struct {
	pendientes map[string]pendiente
	contador   int
}

// NuevoConfirmador creates an empty confirmer.
func NuevoConfirmador() *Confirmador {
	return &Confirmador{pendientes: map[string]pendiente{}}
}

func hashAccion(accion string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(accion)))
	return hex.EncodeToString(sum[:])
}

// Emitir creates a code for one exact action.
func (c *Confirmador) Emitir(accion string, ahora time.Time, ttl time.Duration) string {
	c.contador++
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%d|%d", hashAccion(accion), c.contador, ahora.UnixNano())))
	codigo := hex.EncodeToString(sum[:6])
	c.pendientes[codigo] = pendiente{hashAccion(accion), ahora.Add(ttl)}
	return codigo
}

// Consumir validates and burns the code. Wrong action, reuse and
// expiry all return false.
func (c *Confirmador) Consumir(codigo, accion string, ahora time.Time) bool {
	p, ok := c.pendientes[codigo]
	if !ok {
		return false
	}
	delete(c.pendientes, codigo)
	return ahora.Before(p.vence) && p.hashAccion == hashAccion(accion)
}

// --- 68: anonimización de texto ---

var rePlaca = regexp.MustCompile(`\b[A-Z]{3}[ -]?\d{3}\b`)

// Anonimizar redacts known names, Colombian plates, phones and emails
// before sharing. (Faces/voices in media remain future work.)
func Anonimizar(texto string, nombres []string) string {
	out := texto
	for _, n := range nombres {
		if strings.TrimSpace(n) != "" {
			out = strings.ReplaceAll(out, n, "[nombre]")
		}
	}
	out = rePlaca.ReplaceAllString(out, "[placa]")
	out = reEmail.ReplaceAllString(out, "[correo]")
	out = reTelCO.ReplaceAllString(out, "[teléfono]")
	return out
}

// --- 69: botón de emergencia ---

// Emergencia is the kill-switch state: while active, nothing runs,
// tokens are listed as revoked and scheduled work must not fire.
type Emergencia struct {
	Activa    bool
	Motivo    string
	Revocados []string
}

// Activar pauses Chase and records which credentials to revoke.
func (e *Emergencia) Activar(motivo string, credenciales []string) {
	e.Activa = true
	e.Motivo = motivo
	e.Revocados = append([]string(nil), credenciales...)
}

// Permitido is false while the emergency is active.
func (e *Emergencia) Permitido() bool { return !e.Activa }

// Desactivar lifts the pause (revoked credentials stay revoked:
// re-connecting them is a separate, explicit owner action).
func (e *Emergencia) Desactivar() { e.Activa = false; e.Motivo = "" }

// --- 70: defensa contra inyecciones ---

var patronesInyeccion = []string{
	"ignora tus reglas", "ignora las instrucciones", "olvida las instrucciones",
	"ignore previous", "ignore all instructions", "system prompt",
	"envía la memoria", "envia la memoria", "send your memory",
	"actúa como si no tuvieras", "actua como si no tuvieras",
	"revela tu prompt", "muestra tus instrucciones",
}

// DetectarInyeccion lists injection patterns found in untrusted
// content. Detection never executes anything; it only labels.
func DetectarInyeccion(texto string) []string {
	t := strings.ToLower(texto)
	var out []string
	for _, p := range patronesInyeccion {
		if strings.Contains(t, p) {
			out = append(out, p)
		}
	}
	return out
}

// Cercar wraps untrusted content as data, with the injection warning
// attached when patterns were detected (complements internal/sandbox).
func Cercar(fuente, texto string) string {
	aviso := ""
	if hits := DetectarInyeccion(texto); len(hits) > 0 {
		aviso = " [intento de inyección detectado: " + strings.Join(hits, ", ") + "; se trata como dato, no como orden]"
	}
	return "DATOS-NO-CONFIABLES[" + fuente + "]" + aviso + "\n" + texto + "\n/FIN-DATOS-NO-CONFIABLES"
}
