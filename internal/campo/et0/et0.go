// Package et0 implementa la capacidad 66: evapotranspiración de referencia
// ET0 Penman-Monteith FAO-56 diaria (equivalente cosechado de pyeto, solo
// biblioteca estándar). Referencia: Allen et al. (1998), FAO Irrigation and
// Drainage Paper 56, capítulo 3 y 4; números de ecuación citados en el código.
//
// Supuestos declarados: flujo de calor del suelo G=0 en paso diario (FAO-56
// §3); albedo 0,23 (pasto de referencia); si falta radiación solar se estima
// desde horas de sol (Ångström, as=0,25, bs=0,50) y si faltan ambas, desde
// amplitud térmica (Hargreaves radiación, kRs=0,16 interior) marcando el
// método usado en el resultado para que nadie confunda estimación con medida.
package et0

import (
	"errors"
	"math"
)

// Entrada diaria para ET0. HRmax/HRmin en %; si TdewValido, manda Tdew.
// RadiacionSolar en MJ/m²/día; si es 0 se intenta HorasSol; si HorasSol<0
// se estima por amplitud térmica.
type Entrada struct {
	LatitudGrados  float64 // positiva al norte
	AltitudM       float64
	DiaJuliano     int // 1..366
	Tmax, Tmin     float64
	HRmax, HRmin   float64 // %; 0,0 = sin dato (se usa Tdew≈Tmin, FAO-56 §3)
	Tdew           float64
	TdewValido     bool
	Viento2m       float64 // m/s a 2 m
	RadiacionSolar float64 // MJ/m²/día; 0 = estimar
	HorasSol       float64 // horas; <0 = sin dato
}

// Resultado con intermedios auditables.
type Resultado struct {
	ET0          float64 // mm/día
	Rn           float64 // radiación neta MJ/m²/día
	Ra           float64 // radiación extraterrestre MJ/m²/día
	Rs           float64 // radiación solar usada MJ/m²/día
	MetodoRs     string  // "medida", "angstrom" o "amplitud_termica"
	Delta        float64 // pendiente curva presión vapor kPa/°C
	Gamma        float64 // constante psicrométrica kPa/°C
	Es, Ea       float64 // presión de vapor saturación / real kPa
	DeficitVapor float64 // kPa
}

// PresionSaturacion es e°(T) en kPa (FAO-56 ec. 11).
func PresionSaturacion(t float64) float64 {
	return 0.6108 * math.Exp(17.27*t/(t+237.3))
}

// DeltaPendiente es Δ en kPa/°C a la temperatura media (FAO-56 ec. 13).
func DeltaPendiente(tmedia float64) float64 {
	return 4098 * PresionSaturacion(tmedia) / math.Pow(tmedia+237.3, 2)
}

// PresionAtmosferica en kPa según altitud (FAO-56 ec. 7).
func PresionAtmosferica(altitudM float64) float64 {
	return 101.3 * math.Pow((293-0.0065*altitudM)/293, 5.26)
}

// GammaPsicrometrica en kPa/°C (FAO-56 ec. 8).
func GammaPsicrometrica(altitudM float64) float64 {
	return 0.000665 * PresionAtmosferica(altitudM)
}

// RadiacionExtraterrestre Ra en MJ/m²/día (FAO-56 ec. 21-25).
func RadiacionExtraterrestre(latitudGrados float64, diaJuliano int) (ra, horasLuz float64) {
	phi := latitudGrados * math.Pi / 180
	dr := 1 + 0.033*math.Cos(2*math.Pi*float64(diaJuliano)/365)
	delta := 0.409 * math.Sin(2*math.Pi*float64(diaJuliano)/365-1.39)
	arg := -math.Tan(phi) * math.Tan(delta)
	if arg < -1 {
		arg = -1
	}
	if arg > 1 {
		arg = 1
	}
	ws := math.Acos(arg)
	ra = 24 * 60 / math.Pi * 0.0820 * dr *
		(ws*math.Sin(phi)*math.Sin(delta) + math.Cos(phi)*math.Cos(delta)*math.Sin(ws))
	horasLuz = 24 / math.Pi * ws
	return ra, horasLuz
}

// VientoA2m convierte viento medido a altura z a 2 m (FAO-56 ec. 47).
func VientoA2m(uz, alturaM float64) (float64, error) {
	if alturaM <= 0 {
		return 0, errors.New("altura de medición positiva")
	}
	return uz * 4.87 / math.Log(67.8*alturaM-5.42), nil
}

// PenmanMonteith calcula ET0 diaria FAO-56 (ec. 6) con intermedios.
func PenmanMonteith(e Entrada) (Resultado, error) {
	if e.DiaJuliano < 1 || e.DiaJuliano > 366 {
		return Resultado{}, errors.New("día juliano fuera de 1..366")
	}
	if e.Tmax < e.Tmin {
		return Resultado{}, errors.New("Tmax menor que Tmin")
	}
	if e.Viento2m < 0 {
		return Resultado{}, errors.New("viento negativo")
	}
	tmedia := (e.Tmax + e.Tmin) / 2
	delta := DeltaPendiente(tmedia)
	gamma := GammaPsicrometrica(e.AltitudM)
	es := (PresionSaturacion(e.Tmax) + PresionSaturacion(e.Tmin)) / 2
	var ea float64
	switch {
	case e.TdewValido:
		ea = PresionSaturacion(e.Tdew)
	case e.HRmax > 0 || e.HRmin > 0:
		// FAO-56 ec. 17.
		ea = (PresionSaturacion(e.Tmin)*e.HRmax/100 +
			PresionSaturacion(e.Tmax)*e.HRmin/100) / 2
	default:
		// Sin humedad: FAO-56 sugiere Tdew ≈ Tmin en clima húmedo.
		ea = PresionSaturacion(e.Tmin)
	}
	ra, nLuz := RadiacionExtraterrestre(e.LatitudGrados, e.DiaJuliano)
	rs, metodo := e.RadiacionSolar, "medida"
	if rs <= 0 {
		if e.HorasSol >= 0 && nLuz > 0 {
			rs = (0.25 + 0.50*e.HorasSol/nLuz) * ra // Ångström ec. 35
			metodo = "angstrom"
		} else {
			rs = 0.16 * math.Sqrt(e.Tmax-e.Tmin) * ra // ec. 50, interior
			metodo = "amplitud_termica"
		}
	}
	rso := (0.75 + 2e-5*e.AltitudM) * ra // cielo despejado ec. 37
	rns := (1 - 0.23) * rs               // onda corta neta ec. 38
	ratio := 1.0
	if rso > 0 {
		ratio = math.Min(rs/rso, 1)
	}
	// Onda larga neta ec. 39 (Stefan-Boltzmann 4,903e-9).
	rnl := 4.903e-9 * (math.Pow(e.Tmax+273.16, 4) + math.Pow(e.Tmin+273.16, 4)) / 2 *
		(0.34 - 0.14*math.Sqrt(ea)) * (1.35*ratio - 0.35)
	rn := rns - rnl
	g := 0.0 // diario
	num := 0.408*delta*(rn-g) + gamma*900/(tmedia+273)*e.Viento2m*(es-ea)
	den := delta + gamma*(1+0.34*e.Viento2m)
	et0 := num / den
	if et0 < 0 {
		et0 = 0
	}
	return Resultado{ET0: et0, Rn: rn, Ra: ra, Rs: rs, MetodoRs: metodo,
		Delta: delta, Gamma: gamma, Es: es, Ea: ea, DeficitVapor: es - ea}, nil
}

// Hargreaves ET0 (FAO-56 ec. 52) cuando solo hay temperaturas y latitud.
func Hargreaves(latitudGrados float64, diaJuliano int, tmax, tmin float64) (float64, error) {
	if diaJuliano < 1 || diaJuliano > 366 || tmax < tmin {
		return 0, errors.New("día juliano 1..366 y Tmax>=Tmin")
	}
	ra, _ := RadiacionExtraterrestre(latitudGrados, diaJuliano)
	raMm := ra * 0.408 // MJ/m²/día a mm/día equivalente
	return 0.0023 * ((tmax+tmin)/2 + 17.8) * math.Sqrt(tmax-tmin) * raMm, nil
}

// ETc aplica coeficiente de cultivo: ETc = Kc·ET0.
func ETc(et0, kc float64) float64 { return et0 * kc }
