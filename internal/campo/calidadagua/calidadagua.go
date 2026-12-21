// Package calidadagua implementa la capacidad 75: calidad de agua de riego
// FAO 29 (CE, RAS, salinidad/sodicidad), solo biblioteca estándar.
// Referencia: Ayers & Westcot (1985), FAO Irrigation and Drainage Paper 29.
//
// Supuestos declarados: iones en meq/L; TDS ≈ 640·CE(dS/m) mg/L es el factor
// medio FAO (varía 550-700 según composición); la matriz de infiltración es
// la tabla FAO 29 CE×RAS; no se calcula RAS ajustado (pHc) porque exige
// alcalinidad y tablas de corrección que deben venir del análisis completo.
package calidadagua

import (
	"errors"
	"math"
)

// Analisis de agua de riego.
type Analisis struct {
	CE         float64 // dS/m
	Na, Ca, Mg float64 // meq/L
	Cl         float64 // meq/L
	B          float64 // mg/L boro
	HCO3       float64 // meq/L
	PH         float64
}

// RAS: relación de adsorción de sodio = Na / √((Ca+Mg)/2), meq/L.
func RAS(na, ca, mg float64) (float64, error) {
	if na < 0 || ca < 0 || mg < 0 {
		return 0, errors.New("iones no negativos")
	}
	if ca+mg == 0 {
		return 0, errors.New("Ca+Mg cero: RAS indefinida")
	}
	return na / math.Sqrt((ca+mg)/2), nil
}

// TDSDesdeCE mg/L con factor FAO medio 640.
func TDSDesdeCE(ce float64) float64 { return ce * 640 }

// CEDesdeTDS inversa con el mismo factor declarado.
func CEDesdeTDS(tds float64) float64 { return tds / 640 }

// GradoRestriccion FAO 29.
type GradoRestriccion string

const (
	SinRestriccion    GradoRestriccion = "ninguna"
	RestriccionLeve   GradoRestriccion = "leve a moderada"
	RestriccionSevera GradoRestriccion = "severa"
)

// RestriccionSalinidad por CE (dS/m): <0,7 ninguna; 0,7-3,0 leve; >3 severa.
func RestriccionSalinidad(ce float64) GradoRestriccion {
	switch {
	case ce < 0.7:
		return SinRestriccion
	case ce <= 3.0:
		return RestriccionLeve
	default:
		return RestriccionSevera
	}
}

// RestriccionInfiltracion: matriz FAO 29 CE×RAS. Devuelve el grado según
// el par (RAS, CE): CE alta protege infiltración, RAS alto la daña.
func RestriccionInfiltracion(ras, ce float64) GradoRestriccion {
	// Umbrales (CE sin restricción, CE severa) por banda de RAS, FAO 29.
	type banda struct{ rasMax, ceSin, ceSevera float64 }
	bandas := []banda{
		{3, 0.7, 0.2}, {6, 1.2, 0.3}, {12, 1.9, 0.5}, {20, 2.9, 1.3}, {40, 5.0, 2.9},
	}
	for _, b := range bandas {
		if ras <= b.rasMax {
			switch {
			case ce > b.ceSin:
				return SinRestriccion
			case ce < b.ceSevera:
				return RestriccionSevera
			default:
				return RestriccionLeve
			}
		}
	}
	return RestriccionSevera
}

// ToxicidadIones FAO 29 para riego por superficie: Na y Cl en meq/L,
// B en mg/L. Devuelve grado por ion.
func ToxicidadIones(a Analisis) map[string]GradoRestriccion {
	grado := func(v, leve, severa float64) GradoRestriccion {
		switch {
		case v < leve:
			return SinRestriccion
		case v <= severa:
			return RestriccionLeve
		default:
			return RestriccionSevera
		}
	}
	return map[string]GradoRestriccion{
		"sodio":   grado(a.Na, 3, 9),
		"cloruro": grado(a.Cl, 4, 10),
		"boro":    grado(a.B, 0.7, 3.0),
	}
}

// ClaseUSSL: C1-C4 por CE y S1-S4 por RAS (diagrama clásico US Salinity Lab).
func ClaseUSSL(ce, ras float64) string {
	c := "C4"
	switch {
	case ce < 0.25:
		c = "C1"
	case ce < 0.75:
		c = "C2"
	case ce < 2.25:
		c = "C3"
	}
	s := "S4"
	switch {
	case ras < 10:
		s = "S1"
	case ras < 18:
		s = "S2"
	case ras < 26:
		s = "S3"
	}
	return c + "-" + s
}

// DurezaMgLCaCO3 desde Ca y Mg en meq/L (50 mg CaCO3 por meq).
func DurezaMgLCaCO3(ca, mg float64) float64 { return (ca + mg) * 50 }

// PorcentajeSodio: %Na = Na/(Ca+Mg+Na+K)·100, meq/L.
func PorcentajeSodio(na, ca, mg, k float64) (float64, error) {
	total := na + ca + mg + k
	if total <= 0 {
		return 0, errors.New("suma de cationes cero")
	}
	return na / total * 100, nil
}

// Informe reúne RAS, restricciones y clase en un solo resultado.
type Informe struct {
	RAS          float64
	TDS          float64
	Salinidad    GradoRestriccion
	Infiltracion GradoRestriccion
	Toxicidad    map[string]GradoRestriccion
	ClaseUSSL    string
	Dureza       float64
}

// Evaluar produce el informe FAO 29 del análisis.
func Evaluar(a Analisis) (Informe, error) {
	ras, err := RAS(a.Na, a.Ca, a.Mg)
	if err != nil {
		return Informe{}, err
	}
	return Informe{
		RAS: ras, TDS: TDSDesdeCE(a.CE),
		Salinidad:    RestriccionSalinidad(a.CE),
		Infiltracion: RestriccionInfiltracion(ras, a.CE),
		Toxicidad:    ToxicidadIones(a),
		ClaseUSSL:    ClaseUSSL(a.CE, ras),
		Dureza:       DurezaMgLCaCO3(a.Ca, a.Mg),
	}, nil
}
