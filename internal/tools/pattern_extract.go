package tools

import (
	"fmt"
	"net/netip"
	"net/url"
	"regexp"
	"sort"
	"strings"
)

var (
	reEmail   = regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`)
	reURL     = regexp.MustCompile(`https?://[^\s<>"{}|\\^` + "`" + `\[\]]+`)
	reIPCand  = regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}\b`)
	reDateISO = regexp.MustCompile(`\b\d{4}-\d{2}-\d{2}\b|\b\d{2}/\d{2}/\d{4}\b`)
	reMoney   = regexp.MustCompile(`(?:\$|USD|COP|EUR)\s?\d+(?:[.,]\d+)*|\b\d+(?:[.,]\d+)*\s?%`)
)

func CleanTrackingParams(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}
	q := u.Query()
	for k := range q {
		lk := strings.ToLower(k)
		if strings.HasPrefix(lk, "utm_") || lk == "fbclid" || lk == "gclid" || lk == "mc_eid" {
			q.Del(k)
		}
	}
	u.RawQuery = q.Encode()
	return u.String()
}

func ExtractPatterns(text string, stripUTM bool) (emails, urls, ips, dates, values []string) {
	dedupSort := func(items []string) []string {
		seen := make(map[string]bool)
		var out []string
		for _, it := range items {
			it = strings.TrimSpace(it)
			if it != "" && !seen[it] {
				seen[it] = true
				out = append(out, it)
			}
		}
		sort.Strings(out)
		return out
	}

	emails = dedupSort(reEmail.FindAllString(text, -1))

	rawURLs := reURL.FindAllString(text, -1)
	for i, u := range rawURLs {
		u = strings.TrimRight(u, ".,;:!?)")
		if stripUTM {
			u = CleanTrackingParams(u)
		}
		rawURLs[i] = u
	}
	urls = dedupSort(rawURLs)

	var validIPs []string
	for _, cand := range reIPCand.FindAllString(text, -1) {
		if addr, err := netip.ParseAddr(cand); err == nil && addr.Is4() {
			validIPs = append(validIPs, addr.String())
		}
	}
	ips = dedupSort(validIPs)
	dates = dedupSort(reDateISO.FindAllString(text, -1))
	values = dedupSort(reMoney.FindAllString(text, -1))
	return
}

func RunPatternExtract(input string) (string, bool) {
	low := strings.ToLower(strings.TrimSpace(input))
	if !strings.Contains(low, "extrae") && !strings.Contains(low, "extraer") {
		return "", false
	}
	if !strings.Contains(low, "correo") && !strings.Contains(low, "email") &&
		!strings.Contains(low, "enlace") && !strings.Contains(low, "url") &&
		!strings.Contains(low, "ip") && !strings.Contains(low, "fecha") &&
		!strings.Contains(low, "patrones") && !strings.Contains(low, "monto") {
		return "", false
	}
	idx := strings.Index(input, ":")
	if idx == -1 || strings.TrimSpace(input[idx+1:]) == "" {
		return "Pega el texto fuente después de ':' (ejemplo: extrae correos y enlaces limpios: ...).", true
	}
	stripUTM := strings.Contains(low, "limpio") || strings.Contains(low, "sin utm")
	emails, urls, ips, dates, values := ExtractPatterns(input[idx+1:], stripUTM)

	var b strings.Builder
	b.WriteString("Resultado — Extracción estructurada:\n")
	fmt.Fprintf(&b, "• Correos (%d): %s\n", len(emails), joinOrNone(emails))
	fmt.Fprintf(&b, "• URLs (%d): %s\n", len(urls), joinOrNone(urls))
	fmt.Fprintf(&b, "• IPv4 válidas (%d): %s\n", len(ips), joinOrNone(ips))
	fmt.Fprintf(&b, "• Fechas (%d): %s\n", len(dates), joinOrNone(dates))
	fmt.Fprintf(&b, "• Montos/Porcentajes (%d): %s", len(values), joinOrNone(values))
	return b.String(), true
}

func joinOrNone(items []string) string {
	if len(items) == 0 {
		return "ninguno"
	}
	return strings.Join(items, ", ")
}
