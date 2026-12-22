package agent

// Fase A/B local tools in natural language (0 tokens, explicit
// prefixes only so conversation is never hijacked):
//   herramientas locales
//   duplicados en <carpeta> · audita docs en <carpeta>
//   revisa tabla <archivo.csv> · libro mayor <archivo.csv>
//   compara tablas <a.csv> <b.csv>
//   foto gps <archivo.jpg> · vigila url <https://...>
//   doctor completo <carpeta>
// Everything runs locally; nothing is sent to a model.

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/iglm/chase/internal/localtools"
	"github.com/iglm/chase/internal/tools"
)

func localToolsArg(msg, prefix string) string {
	rest := strings.TrimSpace(msg[len(prefix):])
	return strings.Trim(rest, "\"' ")
}

// resolveLocalPath passes every Fase A/B path through the same
// hands.Resolve fence as the local hands (C3): inside the owner's
// roots, symlinks resolved, sensitive paths refused. Before this,
// "revisa tabla ~/.ssh/…" read outside the authorised folders.
func (a *Agent) resolveLocalPath(p string) (string, error) {
	h := a.hands()
	if h == nil {
		return "", fmt.Errorf("manos locales apagadas en este equipo (CHASE_LOCAL_HANDS=off)")
	}
	return h.Resolve(p)
}

// validateWatchURL is the anti-SSRF fence for "vigila url" (C3):
// http/https only, no credentials, and every resolved IP must be
// public unless the owner opted into private targets with
// CHASE_WEB_ALLOW_PRIVATE=1 (same switch as internal/web).
func validateWatchURL(ctx context.Context, raw string) error {
	u, err := url.Parse(tools.TrimURLPunctuation(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("solo vigilo URLs http/https completas")
	}
	if u.User != nil {
		return fmt.Errorf("URL con credenciales: no la vigilo")
	}
	if os.Getenv("CHASE_WEB_ALLOW_PRIVATE") == "1" {
		return nil
	}
	host := u.Hostname()
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil || len(ips) == 0 {
		return fmt.Errorf("no pude resolver %s", host)
	}
	for _, ip := range ips {
		if ip.IP.IsLoopback() || ip.IP.IsPrivate() ||
			ip.IP.IsLinkLocalUnicast() || ip.IP.IsLinkLocalMulticast() ||
			ip.IP.IsUnspecified() || ip.IP.IsMulticast() {
			return fmt.Errorf("%s apunta a la red interna (%s): no la vigilo sin CHASE_WEB_ALLOW_PRIVATE=1", host, ip.IP)
		}
	}
	return nil
}

func (a *Agent) localToolsAnswer(msg string) (Reply, bool) {
	trimmed := strings.TrimSpace(msg)
	low := normLow(trimmed)
	reply := func(text string) (Reply, bool) {
		return Reply{Text: text, Route: "localtools"}, true
	}
	switch {
	case low == "herramientas locales" || low == "fase a b" || low == "herramientas fase b":
		return reply("Herramientas locales a 0 tokens (Fase A/B):\n" +
			"• duplicados en <carpeta> — repetidos exactos por huella SHA-256\n" +
			"• revisa tabla <archivo.csv> — duplicados, fechas y decimales mezclados\n" +
			"• compara tablas <a.csv> <b.csv> — qué filas entraron, salieron o cambiaron\n" +
			"• libro mayor <archivo.csv> — ingresos, gastos y balance por mes\n" +
			"• audita docs en <carpeta> — enlaces rotos y DOI mal formados\n" +
			"• foto gps <archivo.jpg> — fecha y coordenadas del encabezado EXIF\n" +
			"• vigila url <https://...> — estado y vencimiento del certificado\n" +
			"• doctor completo <carpeta> — salud local sin escribir nada\n" +
			"• busca estos términos: broca, roya en mi memoria — muchos términos en una pasada (Aho-Corasick)\n" +
			"• ruta más corta de casa a lote con tramos: casa-cruce 5, cruce-lote 2 — Dijkstra\n" +
			"• corrige el tecleo: herramietnas — Levenshtein, y el tecleo cercano se ejecuta\n" +
			"Guía completa: docs/fase-a-b-blindaje-herramientas.md")
	case strings.HasPrefix(low, "duplicados en "):
		dir, rerr := a.resolveLocalPath(localToolsArg(trimmed, trimmed[:len("duplicados en ")]))
		if rerr != nil {
			return reply("No escaneo ahí: " + rerr.Error())
		}
		groups, err := localtools.FileDedup(dir)
		if err != nil {
			return reply("No pude escanear duplicados: " + err.Error())
		}
		if len(groups) == 0 {
			return reply("Sin archivos duplicados exactos en " + dir + " (0 tokens).")
		}
		var b strings.Builder
		fmt.Fprintf(&b, "%d grupos duplicados en %s (0 tokens):\n", len(groups), dir)
		for i, g := range groups {
			if i >= 20 {
				fmt.Fprintf(&b, "… y %d grupos más\n", len(groups)-20)
				break
			}
			fmt.Fprintf(&b, "• %d bytes × %d: %s\n", g.Size, len(g.Paths), strings.Join(g.Paths, ", "))
		}
		return reply(strings.TrimSpace(b.String()))
	case strings.HasPrefix(low, "audita docs en "):
		dir, rerr := a.resolveLocalPath(localToolsArg(trimmed, trimmed[:len("audita docs en ")]))
		if rerr != nil {
			return reply("No audito ahí: " + rerr.Error())
		}
		issues, err := localtools.DocAudit(dir)
		if err != nil {
			return reply("No pude auditar documentos: " + err.Error())
		}
		if len(issues) == 0 {
			return reply("Documentos limpios en " + dir + ": sin enlaces rotos ni DOI mal formados (0 tokens).")
		}
		var b strings.Builder
		fmt.Fprintf(&b, "%d hallazgos en %s (0 tokens):\n", len(issues), dir)
		for i, issue := range issues {
			if i >= 20 {
				fmt.Fprintf(&b, "… y %d más\n", len(issues)-20)
				break
			}
			fmt.Fprintf(&b, "• %s:%d %s → %s\n", issue.File, issue.Line, issue.Kind, issue.Target)
		}
		return reply(strings.TrimSpace(b.String()))
	case strings.HasPrefix(low, "revisa tabla "):
		path, rerr := a.resolveLocalPath(localToolsArg(trimmed, trimmed[:len("revisa tabla ")]))
		if rerr != nil {
			return reply("No leo ahí: " + rerr.Error())
		}
		rows, err := localtools.ReadTable(path)
		if err != nil {
			return reply("No pude leer la tabla: " + err.Error())
		}
		issues := localtools.DataLint(rows)
		if len(issues) == 0 {
			return reply(fmt.Sprintf("Tabla %s: %d filas, sin duplicados ni formatos mezclados (0 tokens).", filepath.Base(path), len(rows)))
		}
		var b strings.Builder
		fmt.Fprintf(&b, "Tabla %s: %d filas, %d hallazgos (0 tokens):\n", filepath.Base(path), len(rows), len(issues))
		for i, issue := range issues {
			if i >= 20 {
				fmt.Fprintf(&b, "… y %d más\n", len(issues)-20)
				break
			}
			fmt.Fprintf(&b, "• fila %d %s: %s\n", issue.Row, issue.Kind, issue.Detail)
		}
		return reply(strings.TrimSpace(b.String()))
	case strings.HasPrefix(low, "compara tablas "):
		parts := strings.Fields(localToolsArg(trimmed, trimmed[:len("compara tablas ")]))
		if len(parts) != 2 {
			return reply("Uso: compara tablas <a.csv> <b.csv> (clave = primera columna).")
		}
		p0, rerr := a.resolveLocalPath(parts[0])
		if rerr != nil {
			return reply("No leo ahí: " + rerr.Error())
		}
		p1, rerr := a.resolveLocalPath(parts[1])
		if rerr != nil {
			return reply("No leo ahí: " + rerr.Error())
		}
		oldRows, err := localtools.ReadTable(p0)
		if err != nil {
			return reply("No pude leer la primera tabla: " + err.Error())
		}
		newRows, err := localtools.ReadTable(p1)
		if err != nil {
			return reply("No pude leer la segunda tabla: " + err.Error())
		}
		diff, err := localtools.SheetDiff(oldRows, newRows, 0)
		if err != nil {
			return reply("Comparación ambigua, no adivino: " + err.Error())
		}
		return reply(fmt.Sprintf("Comparación a 0 tokens: %d filas entraron, %d salieron, %d cambiaron.",
			len(diff.Added), len(diff.Removed), len(diff.Changed)))
	case strings.HasPrefix(low, "libro mayor "):
		path, rerr := a.resolveLocalPath(localToolsArg(trimmed, trimmed[:len("libro mayor ")]))
		if rerr != nil {
			return reply("No leo ahí: " + rerr.Error())
		}
		rows, err := localtools.ReadTable(path)
		if err != nil {
			return reply("No pude leer el libro mayor: " + err.Error())
		}
		months, err := localtools.LedgerSummary(rows)
		if err != nil {
			return reply("Libro mayor ilegible, no salto filas: " + err.Error())
		}
		var b strings.Builder
		b.WriteString("Libro mayor local (0 tokens):\n")
		for _, m := range months {
			fmt.Fprintf(&b, "• %s: ingresos %.2f, gastos %.2f, balance %.2f (%d movimientos)\n",
				m.Month, m.Income, m.Expenses, m.Balance, m.Count)
		}
		return reply(strings.TrimSpace(b.String()))
	case strings.HasPrefix(low, "foto gps "):
		path, rerr := a.resolveLocalPath(localToolsArg(trimmed, trimmed[:len("foto gps ")]))
		if rerr != nil {
			return reply("No leo ahí: " + rerr.Error())
		}
		meta, err := localtools.PhotoGeoJPEG(path)
		if err != nil {
			return reply("No pude leer la foto: " + err.Error())
		}
		if !meta.HasGPS && meta.DateTimeOriginal == "" {
			return reply("La foto no declara fecha ni GPS en su encabezado EXIF (0 tokens).")
		}
		text := "Foto (0 tokens):"
		if meta.DateTimeOriginal != "" {
			text += " fecha " + meta.DateTimeOriginal
		}
		if meta.HasGPS {
			text += fmt.Sprintf(", coordenadas %.6f, %.6f", meta.Latitude, meta.Longitude)
		}
		return reply(text)
	case strings.HasPrefix(low, "vigila url "):
		url := localToolsArg(trimmed, trimmed[:len("vigila url ")])
		if verr := validateWatchURL(a.ctxTurno(), url); verr != nil {
			return reply("Vigía de red: " + verr.Error() + " (0 tokens).")
		}
		check := localtools.NetWatchCheck(url, 10*time.Second)
		if check.Err != "" {
			return reply("Vigía de red: " + url + " no respondió: " + check.Err)
		}
		text := fmt.Sprintf("Vigía de red: %s respondió %d en %d ms (0 tokens).", url, check.StatusCode, check.LatencyMS)
		if check.TLSExpiresIn >= 0 {
			text += fmt.Sprintf(" Certificado TLS vence en %d días.", check.TLSExpiresIn)
		}
		return reply(text)
	case strings.HasPrefix(low, "doctor completo "):
		dir, rerr := a.resolveLocalPath(localToolsArg(trimmed, trimmed[:len("doctor completo ")]))
		if rerr != nil {
			return reply("No reviso ahí: " + rerr.Error())
		}
		checks := localtools.DoctorReport(dir, filepath.Join(dir, "strategies"), "")
		var b strings.Builder
		b.WriteString("Doctor completo (0 tokens, no escribe nada):\n")
		for _, c := range checks {
			mark := "✓"
			if !c.OK {
				mark = "✗"
			}
			fmt.Fprintf(&b, "%s %s: %s\n", mark, c.Name, c.Detail)
		}
		return reply(strings.TrimSpace(b.String()))
	}
	return Reply{}, false
}
