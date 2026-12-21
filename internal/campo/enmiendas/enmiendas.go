// Package enmiendas implementa la capacidad 70: enmiendas de cal y yeso
// con criterio de magnesio (solo biblioteca estándar).
//
// Supuestos declarados: capa de referencia 20 cm y densidad aparente
// 1,0 g/cm³ cuando no se pasan otros valores (ambos son parámetros); el
// factor 1,5 t CaCO3/ha por meq Al/100 g corresponde a esa capa; la
// elección calcítica vs dolomítica sigue la regla de la casa: con Mg
// suficiente o en exceso, cal calcítica, nunca dolomítica; dolomítica solo
// cuando el Mg está bajo. Los umbrales de Mg son orientativos y el análisis
// de suelo completo (CIC, saturaciones, relación Ca:Mg) manda.
package enmiendas

import (
	"errors"
	"math"
)

// CalPorAluminio: necesidad de cal (t CaCO3/ha) para neutralizar aluminio
// intercambiable. factor 1,65 es el usado en recomendación cafetera
// colombiana para llevar la saturación de Al a niveles tolerables en la
// capa de 20 cm; se pasa explícito para poder usar 1,5 (neutralización
// estequiométrica aproximada) u otro criterio local.
func CalPorAluminio(alMeq100g, factor float64) (float64, error) {
	if alMeq100g < 0 || factor <= 0 {
		return 0, errors.New("Al no negativo y factor positivo")
	}
	return alMeq100g * factor, nil
}

// CalPorSaturacionBases: t CaCO3/ha para subir la saturación de bases de
// vActual a vObjetivo (fracciones 0..1) dada la CIC (meq/100 g).
// Derivación: Δcarga (cmolc/kg) · 0,5 g CaCO3/kg suelo por cmolc/kg ·
// masa de suelo/ha (10⁴·profundidad·DA·1000 kg) / 10⁶ g/t.
func CalPorSaturacionBases(cic, vActual, vObjetivo, profundidadCm, densidadAparente float64) (float64, error) {
	if cic <= 0 || profundidadCm <= 0 || densidadAparente <= 0 {
		return 0, errors.New("CIC, profundidad y densidad positivas")
	}
	if vActual < 0 || vActual > 1 || vObjetivo < 0 || vObjetivo > 1 {
		return 0, errors.New("saturaciones en [0,1]")
	}
	delta := cic * (vObjetivo - vActual)
	if delta <= 0 {
		return 0, nil
	}
	masaKgHa := 10000 * (profundidadCm / 100) * densidadAparente * 1000
	return delta * 0.5 * masaKgHa / 1e6, nil
}

// AjustePRNT: dosis comercial = necesidad CaCO3 / (PRNT/100). PRNT en %.
func AjustePRNT(necesidadTHa, prnt float64) (float64, error) {
	if prnt <= 0 || prnt > 100 {
		return 0, errors.New("PRNT en (0,100]")
	}
	return necesidadTHa / (prnt / 100), nil
}

// TipoCal recomendado.
type TipoCal string

const (
	Calcitica  TipoCal = "calcitica"
	Dolomitica TipoCal = "dolomitica"
)

// EleccionCal decide calcítica vs dolomítica por Mg del suelo (meq/100 g) y
// relación Ca:Mg. Regla: Mg < 0,5 meq/100 g o Ca:Mg > 10 con Mg bajo pide
// dolomítica; Mg >= 1,0 o Ca:Mg < 3 (Mg relativamente alto) exige calcítica.
// Entre ambos, calcítica por defecto y se declara el porqué.
func EleccionCal(caMeq, mgMeq float64) (TipoCal, string, error) {
	if caMeq < 0 || mgMeq < 0 {
		return "", "", errors.New("Ca y Mg no negativos")
	}
	if mgMeq == 0 {
		return Dolomitica, "Mg en cero: se necesita aporte de Mg, cal dolomítica", nil
	}
	relacion := caMeq / mgMeq
	switch {
	case mgMeq < 0.5:
		return Dolomitica, "Mg bajo (<0,5 meq/100 g): cal dolomítica aporta Mg", nil
	case mgMeq >= 1.0:
		return Calcitica, "Mg suficiente o en exceso (>=1,0 meq/100 g): cal calcítica, no dolomítica", nil
	case relacion > 10:
		return Dolomitica, "relación Ca:Mg mayor que 10: cal dolomítica para balancear", nil
	case relacion < 3:
		return Calcitica, "relación Ca:Mg menor que 3 (Mg relativamente alto): cal calcítica", nil
	default:
		return Calcitica, "Mg intermedio y relación Ca:Mg aceptable: calcítica por defecto", nil
	}
}

// AporteCal: kg/ha de Ca y Mg que aporta una dosis de cal con composición
// declarada en % de CaO y MgO (de la ficha del producto).
func AporteCal(dosisTHa, caoPct, mgoPct float64) (caKgHa, mgKgHa float64) {
	// Ca = CaO · 40,08/56,08; Mg = MgO · 24,31/40,30.
	caKgHa = dosisTHa * 1000 * caoPct / 100 * 40.08 / 56.08
	mgKgHa = dosisTHa * 1000 * mgoPct / 100 * 24.31 / 40.30
	return caKgHa, mgKgHa
}

// YesoPorSodio: yeso (t/ha de CaSO4·2H2O puro) para bajar el porcentaje de
// sodio intercambiable (PSI/ESP) de actual a objetivo, dada CIC.
// Derivación análoga a cal con peso equivalente del yeso 86 g/eq frente a
// 50 del CaCO3: factor 0,86 g/kg suelo por cmolc/kg a reemplazar.
func YesoPorSodio(cic, psiActual, psiObjetivo, profundidadCm, densidadAparente, purezaPct float64) (float64, error) {
	if cic <= 0 || profundidadCm <= 0 || densidadAparente <= 0 {
		return 0, errors.New("CIC, profundidad y densidad positivas")
	}
	if purezaPct <= 0 || purezaPct > 100 {
		return 0, errors.New("pureza en (0,100]")
	}
	delta := cic * (psiActual - psiObjetivo) / 100
	if delta <= 0 {
		return 0, nil
	}
	masaKgHa := 10000 * (profundidadCm / 100) * densidadAparente * 1000
	puro := delta * 0.86 * masaKgHa / 1e6
	return puro / (purezaPct / 100), nil
}

// SaturacionAluminio: % de la CIC efectiva ocupado por Al.
func SaturacionAluminio(al, ca, mg, k, na float64) (float64, error) {
	cice := al + ca + mg + k + na
	if cice <= 0 {
		return 0, errors.New("CIC efectiva cero")
	}
	return al / cice * 100, nil
}

// BultosCal: bultos enteros para un área con dosis t/ha y bulto en kg.
func BultosCal(dosisTHa, areaHa, kgBulto float64) (int, error) {
	if dosisTHa < 0 || areaHa < 0 || kgBulto <= 0 {
		return 0, errors.New("dosis/área no negativas y bulto positivo")
	}
	return int(math.Ceil(dosisTHa * 1000 * areaHa / kgBulto)), nil
}
