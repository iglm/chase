package seguridad

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

// Run ejecuta el subcomando `chase seguridad` (alias `security`).
// Es una superficie de solo lectura y validación local, a 0 tokens:
// nunca ejecuta la acción del plan, solo dice si el plan aprobado la
// permite, y verifica cadenas de auditoría sin tocarlas.
//
// Uso:
//
//	chase seguridad plan <plan.json> <accion> [ruta]
//	chase seguridad auditoria <auditoria.json>
//
// plan.json: {"objetivo":"...","alcance_rutas":["/carpeta"],
// "acciones_permitidas":["leer"],"aprobado_por":"operador",
// "vence":"2026-12-24T00:00:00Z"}
// auditoria.json: {"entradas":[{...}, ...]} tal como la escribe
// AuditoriaCadena.Anotar; cualquier entrada alterada rompe la cadena.
func Run(args []string) (string, error) {
	if len(args) == 0 {
		return ayuda(), nil
	}
	switch strings.ToLower(args[0]) {
	case "plan":
		if len(args) < 3 {
			return "", fmt.Errorf("uso: chase seguridad plan <plan.json> <accion> [ruta]")
		}
		datos, err := os.ReadFile(args[1])
		if err != nil {
			return "", err
		}
		var plan Plan
		if err := json.Unmarshal(datos, &plan); err != nil {
			return "", fmt.Errorf("plan.json inválido: %w", err)
		}
		ruta := ""
		if len(args) > 3 {
			ruta = args[3]
		}
		if err := plan.Validar(args[2], ruta, time.Now()); err != nil {
			return "", fmt.Errorf("acción no permitida: %w", err)
		}
		return fmt.Sprintf("Plan aprobado por %s: la acción %q está dentro del alcance (objetivo: %s, vence %s).",
			plan.AprobadoPor, args[2], plan.Objetivo, plan.Vence.Format(time.RFC3339)), nil
	case "auditoria", "auditoría", "audit":
		if len(args) < 2 {
			return "", fmt.Errorf("uso: chase seguridad auditoria <auditoria.json>")
		}
		datos, err := os.ReadFile(args[1])
		if err != nil {
			return "", err
		}
		var aud AuditoriaCadena
		if err := json.Unmarshal(datos, &aud); err != nil {
			return "", fmt.Errorf("auditoria.json inválida: %w", err)
		}
		if err := aud.Verificar(); err != nil {
			return "", fmt.Errorf("auditoría alterada: %w", err)
		}
		return fmt.Sprintf("Auditoría íntegra: %d entradas, cadena de hashes sin alteraciones.", len(aud.Entradas)), nil
	case "ayuda", "help", "-h", "--help":
		return ayuda(), nil
	default:
		return "", fmt.Errorf("subcomando desconocido %q\n%s", args[0], ayuda())
	}
}

func ayuda() string {
	return strings.TrimSpace(`
Chase seguridad — plan aprobado con alcance y auditoría encadenada
(patrones defensivos cosechados de Decepticon, Apache-2.0, invertidos
a defensa; sin ninguna capacidad ofensiva). Solo lectura, 0 tokens.

  chase seguridad plan <plan.json> <accion> [ruta]
      Dice si el plan aprobado por el operador permite esa acción en
      esa ruta. Rechaza plan sin aprobación, plan vencido, acción no
      aprobada y rutas fuera de la lista blanca (incluidos escapes
      con ../ y enlaces simbólicos que salen del alcance).

  chase seguridad auditoria <auditoria.json>
      Verifica la cadena de hashes de la auditoría: alterar una
      entrada rompe la cadena y se detecta aquí.
`)
}
