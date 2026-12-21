package campohibrido

import (
	"fmt"
	"sort"
	"strings"
)

// DiffAudit compara dos documentos línea a línea y declara
// contradicciones: líneas que solo están en uno y cifras que
// cambian para la misma clave «clave: número». Determinista,
// 0 tokens, sin inventar: solo lo que difiere en el texto.
func DiffAudit(a, b string) string {
	lineas := func(s string) map[string]bool {
		m := map[string]bool{}
		for _, l := range strings.Split(s, "\n") {
			l = strings.TrimSpace(l)
			if l != "" {
				m[l] = true
			}
		}
		return m
	}
	la, lb := lineas(a), lineas(b)
	var soloA, soloB, contra []string
	for l := range la {
		if !lb[l] {
			soloA = append(soloA, l)
		}
	}
	for l := range lb {
		if !la[l] {
			soloB = append(soloB, l)
		}
	}
	claves := func(m map[string]bool) map[string]string {
		out := map[string]string{}
		for l := range m {
			if k, v, ok := strings.Cut(l, ":"); ok {
				out[strings.TrimSpace(strings.ToLower(k))] = strings.TrimSpace(v)
			}
		}
		return out
	}
	ca, cb := claves(la), claves(lb)
	for k, va := range ca {
		if vb, ok := cb[k]; ok && va != vb {
			contra = append(contra, fmt.Sprintf("%s: «%s» vs «%s»", k, va, vb))
		}
	}
	sort.Strings(soloA)
	sort.Strings(soloB)
	sort.Strings(contra)
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Diff-audit 🐶: %d línea(s) solo en A, %d solo en B, %d contradicción(es) de clave.\n", len(soloA), len(soloB), len(contra)))
	for _, c := range contra {
		sb.WriteString("⚠️ " + c + "\n")
	}
	for _, l := range soloA {
		sb.WriteString("- " + l + "\n")
	}
	for _, l := range soloB {
		sb.WriteString("+ " + l + "\n")
	}
	return strings.TrimRight(sb.String(), "\n")
}
