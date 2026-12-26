package agent

import (
	"regexp"
	"strings"
)

type attachSecretRule struct {
	name    string
	pattern *regexp.Regexp
	check   func(match []string) bool
}

var attachSecretRules = []attachSecretRule{
	{
		name:    "clave privada PEM",
		pattern: regexp.MustCompile(`(?i)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----`),
	},
	{
		name:    "token con prefijo sk-",
		pattern: regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{16,}`),
	},
	{
		name:    "token de GitHub (ghp_)",
		pattern: regexp.MustCompile(`\bghp_[A-Za-z0-9]{12,}`),
	},
	{
		name:    "clave de acceso AWS (AKIA)",
		pattern: regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`),
	},
	{
		name:    "api_key hardcodeada",
		pattern: regexp.MustCompile(`(?i)\bapi[_-]?key["']?\s*[:=]\s*["']?([^\s"'` + "`" + `,;)}]+)["']?`),
		check: func(match []string) bool {
			if len(match) < 2 {
				return false
			}
			val := strings.TrimSpace(match[1])
			return !isAttachPlaceholderSecret(val)
		},
	},
}

func isAttachPlaceholderSecret(val string) bool {
	if len(val) < 8 {
		return true
	}
	low := strings.ToLower(val)
	if strings.HasPrefix(low, "$") ||
		strings.HasPrefix(low, "<") ||
		strings.HasPrefix(low, "env:") ||
		strings.HasPrefix(low, "your") ||
		strings.HasPrefix(low, "example") ||
		strings.HasPrefix(low, "placeholder") ||
		strings.HasPrefix(low, "changeme") ||
		strings.HasPrefix(low, "replace") ||
		strings.HasPrefix(low, "tu_") ||
		strings.HasPrefix(low, "mi_") ||
		strings.HasPrefix(low, "os.getenv") ||
		strings.HasPrefix(low, "process.env") {
		return true
	}
	if strings.Trim(low, "x*._-") == "" {
		return true
	}
	return false
}

// CheckAttachableText inspecciona el texto antes de generar un archivo adjunto
// para detectar posibles fugas accidentales de secretos.
func CheckAttachableText(content string) (ok bool, reason string) {
	if strings.TrimSpace(content) == "" {
		return true, ""
	}
	for _, rule := range attachSecretRules {
		if rule.check == nil {
			if rule.pattern.MatchString(content) {
				return false, "posible secreto detectado: " + rule.name
			}
			continue
		}
		for _, m := range rule.pattern.FindAllStringSubmatch(content, -1) {
			if rule.check(m) {
				return false, "posible secreto detectado: " + rule.name
			}
		}
	}
	return true, ""
}
