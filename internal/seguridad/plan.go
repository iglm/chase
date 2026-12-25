// Paquete seguridad: patrones defensivos cosechados de Decepticon
// (Apache-2.0, BitterSecurity/Decepticon) adaptados a Chase.
// Solo defensa: plan aprobado con alcance, sandbox por lista blanca
// y auditoría con cadena de hashes. Sin capacidades ofensivas.
package seguridad

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

// Plan es el equivalente defensivo del RoE/OPPLAN: ninguna acción
// sensible corre sin un plan aprobado por el operador con alcance,
// acciones permitidas y vencimiento explícitos.
type Plan struct {
	Objetivo           string    `json:"objetivo"`
	AlcanceRutas       []string  `json:"alcance_rutas"` // carpetas permitidas
	AccionesPermitidas []string  `json:"acciones_permitidas"`
	AprobadoPor        string    `json:"aprobado_por"`
	Vence              time.Time `json:"vence"`
}

func (p Plan) Validar(accion, ruta string, ahora time.Time) error {
	if p.AprobadoPor == "" {
		return errors.New("plan sin aprobación del operador")
	}
	if ahora.After(p.Vence) {
		return errors.New("plan vencido")
	}
	permitida := false
	for _, a := range p.AccionesPermitidas {
		if a == accion {
			permitida = true
		}
	}
	if !permitida {
		return fmt.Errorf("acción %q fuera del plan aprobado", accion)
	}
	if ruta != "" && !RutaEnAlcance(ruta, p.AlcanceRutas) {
		return fmt.Errorf("ruta %q fuera del alcance aprobado", ruta)
	}
	return nil
}

// RutaEnAlcance: sandbox por lista blanca de carpetas. Normaliza a
// ruta absoluta, limpia escapes tipo ../ y resuelve enlaces
// simbólicos cuando la ruta existe, para que un enlace dentro de la
// carpeta permitida no abra la puerta a una carpeta prohibida.
func RutaEnAlcance(ruta string, alcance []string) bool {
	limpia := rutaAbsoluta(ruta)
	for _, base := range alcance {
		baseLimpia := rutaAbsoluta(base)
		if limpia == baseLimpia || strings.HasPrefix(limpia, baseLimpia+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

func rutaAbsoluta(ruta string) string {
	abs, err := filepath.Abs(ruta)
	if err != nil {
		abs = filepath.Clean(ruta)
	}
	// Resuelve enlaces del prefijo existente más largo: la ruta
	// final puede no existir todavía (archivo por crear) y aun así
	// un enlace intermedio no debe sacar del alcance.
	resto := ""
	actual := abs
	for {
		if real, err := filepath.EvalSymlinks(actual); err == nil {
			if resto == "" {
				return real
			}
			return filepath.Join(real, resto)
		}
		padre := filepath.Dir(actual)
		if padre == actual {
			return abs
		}
		resto = filepath.Join(filepath.Base(actual), resto)
		actual = padre
	}
}

// RegistroCadena es una entrada de auditoría encadenada por hash:
// alterar una entrada rompe la cadena y se detecta al verificar.
type RegistroCadena struct {
	Cuando   time.Time `json:"cuando"`
	Accion   string    `json:"accion"`
	Detalle  string    `json:"detalle"`
	Anterior string    `json:"anterior"`
	Hash     string    `json:"hash"`
}

type AuditoriaCadena struct {
	Entradas []RegistroCadena `json:"entradas"`
}

func hashRegistroCadena(cuando time.Time, accion, detalle, anterior string) string {
	ts := cuando.UTC().Format(time.RFC3339Nano)
	var b strings.Builder
	for _, field := range []string{ts, accion, detalle, anterior} {
		fmt.Fprintf(&b, "%d:%s;", len(field), field)
	}
	suma := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(suma[:])
}

func (a *AuditoriaCadena) Anotar(accion, detalle string, cuando time.Time) RegistroCadena {
	anterior := "GENESIS"
	if n := len(a.Entradas); n > 0 {
		anterior = a.Entradas[n-1].Hash
	}
	r := RegistroCadena{Cuando: cuando, Accion: accion, Detalle: detalle, Anterior: anterior, Hash: hashRegistroCadena(cuando, accion, detalle, anterior)}
	a.Entradas = append(a.Entradas, r)
	return r
}

func (a AuditoriaCadena) Verificar() error {
	anterior := "GENESIS"
	for i, r := range a.Entradas {
		if r.Anterior != anterior {
			return fmt.Errorf("cadena rota en entrada %d", i)
		}
		if hashRegistroCadena(r.Cuando, r.Accion, r.Detalle, r.Anterior) != r.Hash {
			return fmt.Errorf("entrada %d alterada", i)
		}
		anterior = r.Hash
	}
	return nil
}
