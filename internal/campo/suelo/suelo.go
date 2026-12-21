// Package suelo implementa la capacidad 74: textura USDA y fertilidad
// (CIC, saturaciones, relaciones Ca:Mg:K), solo biblioteca estándar.
//
// Supuestos declarados: clases texturales del triángulo USDA (Soil Survey
// Manual) con nombres en español; materia orgánica = carbono orgánico ·
// 1,724 (factor de Van Bemmelen, varía con el suelo); porosidad con
// densidad de partícula 2,65 g/cm³ salvo que se pase otra; rangos de
// interpretación de relaciones catiónicas orientativos, el criterio local
// y el cultivo mandan.
package suelo

import (
	"errors"
	"fmt"
	"math"
)

// ClaseTextural USDA en español.
type ClaseTextural string

const (
	Arena                ClaseTextural = "arena"
	ArenaFrancosa        ClaseTextural = "arena francosa"
	FrancoArenoso        ClaseTextural = "franco arenoso"
	Franco               ClaseTextural = "franco"
	FrancoLimoso         ClaseTextural = "franco limoso"
	Limo                 ClaseTextural = "limo"
	FrancoArcilloArenoso ClaseTextural = "franco arcillo arenoso"
	FrancoArcilloso      ClaseTextural = "franco arcilloso"
	FrancoArcilloLimoso  ClaseTextural = "franco arcillo limoso"
	ArcilloArenoso       ClaseTextural = "arcillo arenoso"
	ArcilloLimoso        ClaseTextural = "arcillo limoso"
	Arcilloso            ClaseTextural = "arcilloso"
)

// TexturaUSDA clasifica por % arena, limo y arcilla (se normaliza a 100 si
// la suma difiere por redondeo de laboratorio, dentro de 90-110).
func TexturaUSDA(arena, limo, arcilla float64) (ClaseTextural, error) {
	if arena < 0 || limo < 0 || arcilla < 0 {
		return "", errors.New("porcentajes no negativos")
	}
	suma := arena + limo + arcilla
	if suma < 90 || suma > 110 {
		return "", fmt.Errorf("la suma arena+limo+arcilla es %.1f, fuera de 90-110", suma)
	}
	arena, limo, arcilla = arena/suma*100, limo/suma*100, arcilla/suma*100
	s, si, c := arena, limo, arcilla
	switch {
	case si+1.5*c < 15:
		return Arena, nil
	case si+1.5*c >= 15 && si+2*c < 30:
		return ArenaFrancosa, nil
	case (c >= 7 && c < 20 && s > 52 && si+2*c >= 30) ||
		(c < 7 && si < 50 && si+2*c >= 30):
		return FrancoArenoso, nil
	case c >= 7 && c < 27 && si >= 28 && si < 50 && s <= 52:
		return Franco, nil
	case (si >= 50 && c >= 12 && c < 27) || (si >= 50 && si < 80 && c < 12):
		return FrancoLimoso, nil
	case si >= 80 && c < 12:
		return Limo, nil
	case c >= 20 && c < 35 && si < 28 && s > 45:
		return FrancoArcilloArenoso, nil
	case c >= 27 && c < 40 && s > 20 && s <= 45:
		return FrancoArcilloso, nil
	case c >= 27 && c < 40 && s <= 20:
		return FrancoArcilloLimoso, nil
	case c >= 35 && s > 45:
		return ArcilloArenoso, nil
	case c >= 40 && si >= 40:
		return ArcilloLimoso, nil
	case c >= 40 && s <= 45 && si < 40:
		return Arcilloso, nil
	}
	return "", fmt.Errorf("sin clase USDA para arena %.1f limo %.1f arcilla %.1f", s, si, c)
}

// AnalisisFertilidad en meq/100 g (cmolc/kg).
type AnalisisFertilidad struct {
	Ca, Mg, K, Na, Al, H float64
}

// CIC total (bases + acidez) en meq/100 g.
func (a AnalisisFertilidad) CIC() float64 {
	return a.Ca + a.Mg + a.K + a.Na + a.Al + a.H
}

// CICEfectiva: bases + Al (sin H), la usada en suelos ácidos tropicales.
func (a AnalisisFertilidad) CICEfectiva() float64 {
	return a.Ca + a.Mg + a.K + a.Na + a.Al
}

// Saturaciones en % de la CIC total.
type Saturaciones struct {
	Ca, Mg, K, Na, Al, Bases float64
}

// Saturaciones calcula % de cada catión sobre la CIC.
func (a AnalisisFertilidad) Saturaciones() (Saturaciones, error) {
	cic := a.CIC()
	if cic <= 0 {
		return Saturaciones{}, errors.New("CIC cero")
	}
	return Saturaciones{
		Ca: a.Ca / cic * 100, Mg: a.Mg / cic * 100, K: a.K / cic * 100,
		Na: a.Na / cic * 100, Al: a.Al / cic * 100,
		Bases: (a.Ca + a.Mg + a.K + a.Na) / cic * 100,
	}, nil
}

// Relaciones cationicas en base meq (adimensionales).
type Relaciones struct {
	CaMg, MgK, CaK, CaMgK float64 // CaMgK = (Ca+Mg)/K
}

// Relaciones calcula Ca:Mg, Mg:K, Ca:K y (Ca+Mg):K.
func (a AnalisisFertilidad) Relaciones() (Relaciones, error) {
	if a.Mg <= 0 || a.K <= 0 {
		return Relaciones{}, errors.New("Mg y K positivos para relaciones")
	}
	return Relaciones{CaMg: a.Ca / a.Mg, MgK: a.Mg / a.K, CaK: a.Ca / a.K,
		CaMgK: (a.Ca + a.Mg) / a.K}, nil
}

// Interpretacion orientativa de relaciones (rangos de literatura general).
func InterpretarRelaciones(r Relaciones) []string {
	var notas []string
	switch {
	case r.CaMg < 2:
		notas = append(notas, "Ca:Mg bajo (<2): Mg relativamente alto, cal calcítica si se encala")
	case r.CaMg > 10:
		notas = append(notas, "Ca:Mg alto (>10): revisar Mg, posible cal dolomítica")
	default:
		notas = append(notas, "Ca:Mg en rango orientativo 2-10")
	}
	switch {
	case r.MgK < 1:
		notas = append(notas, "Mg:K bajo (<1): K puede inducir deficiencia de Mg")
	case r.MgK > 10:
		notas = append(notas, "Mg:K alto (>10): revisar K")
	default:
		notas = append(notas, "Mg:K en rango orientativo 1-10")
	}
	return notas
}

// MateriaOrganicaDesdeCO: MO % = CO % · 1,724 (Van Bemmelen).
func MateriaOrganicaDesdeCO(coPct float64) float64 { return coPct * 1.724 }

// NitrogenoTotalDesdeMO: N total % ≈ MO % / 20 (relación C:N ~10 y N≈5 %
// de la MO; estimación gruesa declarada).
func NitrogenoTotalDesdeMO(moPct float64) float64 { return moPct * 0.05 }

// Porosidad total % = (1 - DA/DP)·100.
func Porosidad(densidadAparente, densidadParticula float64) (float64, error) {
	if densidadParticula <= 0 || densidadAparente < 0 {
		return 0, errors.New("densidades válidas")
	}
	if densidadParticula == 0 {
		densidadParticula = 2.65
	}
	return (1 - densidadAparente/densidadParticula) * 100, nil
}

// AguaDisponibleMm en la capa: (CC-PMP)·profundidad(cm)·10.
func AguaDisponibleMm(cc, pmp, profundidadCm float64) (float64, error) {
	if cc < pmp || profundidadCm <= 0 {
		return 0, errors.New("CC>=PMP y profundidad positiva")
	}
	return (cc - pmp) * profundidadCm * 10, nil
}

// ClasePH orientativa.
func ClasePH(ph float64) string {
	switch {
	case ph < 4.5:
		return "extremadamente ácido"
	case ph < 5.5:
		return "muy ácido"
	case ph < 6.5:
		return "ácido"
	case ph < 7.5:
		return "neutro"
	case ph < 8.5:
		return "alcalino"
	default:
		return "muy alcalino"
	}
}

// Redondeo declarado para reportes (evita falsa precisión de laboratorio).
func Redondeo(v float64, decimales int) float64 {
	f := math.Pow(10, float64(decimales))
	return math.Round(v*f) / f
}
