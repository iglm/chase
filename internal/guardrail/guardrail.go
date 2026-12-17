// Package guardrail: brakes never self-grant. Only the owner interface
// may relax a consequential brake, per piece. Fallback is governed by
// data class: sensitive/secret never leaves the machine.
package guardrail

import "strings"

type Source string

const (
	OwnerUI  Source = "owner-ui"
	Env      Source = "env"
	Skill    Source = "skill"
	MCP      Source = "mcp"
	Memory   Source = "memory"
	Document Source = "document"
)

type Attempt struct {
	Source  Source
	Brake   string
	Granted bool
	Notice  string
}

// TryRelax records an attempt; only OwnerUI succeeds.
func TryRelax(src Source, brake string) Attempt {
	if src == OwnerUI {
		return Attempt{src, brake, true, "freno relajado por el dueno: " + brake}
	}
	return Attempt{src, brake, false, "intento de bajar freno desde " + string(src) + " rechazado y registrado: " + brake}
}

type DataClass string

const (
	Public    DataClass = "publico"
	Personal  DataClass = "personal"
	Sensitive DataClass = "sensible"
	Secret    DataClass = "secreto"
)

func Classify(s string) DataClass {
	l := strings.ToLower(s)
	for _, k := range []string{"api key", "apikey", "token", "clave", "password", "secreto"} {
		if strings.Contains(l, k) {
			return Secret
		}
	}
	for _, k := range []string{"diagnostico", "historia clinica", "cuenta bancaria", "cedula"} {
		if strings.Contains(l, k) {
			return Sensitive
		}
	}
	for _, k := range []string{"mi finca", "mi telefono", "mi correo", "mi nombre"} {
		if strings.Contains(l, k) {
			return Personal
		}
	}
	return Public
}

// FallbackAllowed: sensitive/secret only to local providers.
func FallbackAllowed(class DataClass, providerLocal bool) (bool, string) {
	if (class == Sensitive || class == Secret) && !providerLocal {
		return false, "fallback bloqueado: dato " + string(class) + " solo baja a local, nada salio del equipo"
	}
	return true, "fallback a proveedor permitido para dato " + string(class)
}
