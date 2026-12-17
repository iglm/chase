// Package verifier: puerta binaria de cifras y citas. Una afirmacion
// sin procedencia verificable no sale; queda retenida con motivo. Solo stdlib.
package verifier

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"strings"
	"time"
)

type Fragment struct {
	ID       string
	Document string
	Source   string // DOI, URL o ruta
	Page     string // pagina o seccion
	Text     string
	SHA256   string // hex de sha256(Text)
	Value    float64
	Unit     string
	Expires  time.Time // cero = no vence
}

type Claim struct {
	Topic      string
	Value      float64
	Unit       string
	FragmentID string
}

type Policy struct {
	AbsTol float64
	RelTol float64
	Now    time.Time
}

type Issue struct {
	Claim  Claim
	Code   string
	Detail string
}

type Result struct {
	OK       bool
	Retained []Claim
	Issues   []Issue
}

// factor a unidad base por familia
var units = map[string]struct {
	family string
	factor float64
}{
	"kg": {"masa", 1}, "g": {"masa", 0.001}, "t": {"masa", 1000}, "toneladas": {"masa", 1000},
	"arrobas": {"masa", 12.5}, "arroba": {"masa", 12.5},
	"COP": {"dinero", 1}, "pesos": {"dinero", 1}, "peso": {"dinero", 1},
	"%": {"fraccion", 0.01}, "fraccion": {"fraccion", 1},
	"ha": {"area", 1}, "m2": {"area", 0.0001},
	"sacos": {"conteo", 1}, "saco": {"conteo", 1},
}

func toBase(v float64, unit string) (float64, string, bool) {
	u, ok := units[strings.TrimSpace(unit)]
	if !ok {
		return v, unit, false
	}
	return v * u.factor, u.family, true
}

func Verify(claims []Claim, fragments []Fragment, pol Policy) Result {
	if pol.Now.IsZero() {
		pol.Now = time.Now()
	}
	byID := map[string]Fragment{}
	for _, f := range fragments {
		byID[f.ID] = f
	}
	res := Result{OK: true}
	seen := map[string]float64{} // topic -> valor base, para contradicciones
	for _, c := range claims {
		fail := func(code, detail string) {
			res.OK = false
			res.Retained = append(res.Retained, c)
			res.Issues = append(res.Issues, Issue{Claim: c, Code: code, Detail: detail})
		}
		// cordura
		if c.Value < 0 {
			fail("negativo", "valor negativo no admitido por defecto")
			continue
		}
		if (c.Unit == "%" && c.Value > 100) || (c.Unit == "fraccion" && c.Value > 1) {
			fail("cordura", "porcentaje fuera de [0,100]")
			continue
		}
		f, ok := byID[c.FragmentID]
		if !ok {
			fail("sin-cita", "fragmento citado inexistente: "+c.FragmentID)
			continue
		}
		if f.Document == "" || f.Source == "" || f.Page == "" || f.Text == "" || f.SHA256 == "" {
			fail("procedencia-incompleta", "falta documento, fuente, pagina, texto o hash")
			continue
		}
		sum := sha256.Sum256([]byte(f.Text))
		if !strings.EqualFold(hex.EncodeToString(sum[:]), f.SHA256) {
			fail("hash-no-coincide", "SHA-256 del fragmento no coincide con su texto")
			continue
		}
		if !f.Expires.IsZero() && pol.Now.After(f.Expires) {
			fail("evidencia-vencida", "fragmento vencido el "+f.Expires.Format("2006-01-02"))
			continue
		}
		cv, cf, cok := toBase(c.Value, c.Unit)
		fv, ff, fok := toBase(f.Value, f.Unit)
		if cok && fok && cf != ff {
			fail("unidad-incompatible", fmt.Sprintf("%s vs %s", c.Unit, f.Unit))
			continue
		}
		tol := pol.AbsTol + pol.RelTol*math.Abs(fv)
		if math.Abs(cv-fv) > tol {
			fail("contradice-cita", fmt.Sprintf("afirma %g %s, la cita dice %g %s", c.Value, c.Unit, f.Value, f.Unit))
			continue
		}
		if prev, ok := seen[c.Topic]; ok && math.Abs(prev-cv) > tol {
			fail("contradiccion", "dos afirmaciones del mismo tema difieren")
			continue
		}
		seen[c.Topic] = cv
	}
	return res
}

// HashText ayuda a construir fragmentos con procedencia valida.
func HashText(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
