// Package balancehidrico implementa la capacidad 67: balance hídrico de
// suelo FAO-56 simplificado (equivalente cosechado de pyfao56, solo stdlib).
//
// Modelo declarado: un solo depósito (zona radicular) con agotamiento Dr,
// TAW = (CC-PMP)·Zr, RAW = p·TAW, coeficiente de estrés Ks lineal entre RAW
// y TAW (FAO-56 ec. 84), precipitación efectiva como fracción declarada de
// la lluvia y percolación profunda del exceso sobre capacidad de campo. No
// modela ascenso capilar, escorrentía por intensidad ni doble Kc (Kcb+Ke):
// para eso hace falta el modelo completo y datos locales.
package balancehidrico

import (
	"errors"
	"sort"
)

// Suelo describe el depósito radicular.
type Suelo struct {
	CapacidadCampo   float64 // fracción volumétrica θCC
	PuntoMarchitez   float64 // fracción volumétrica θPMP
	ProfundidadRaizM float64
	FraccionP        float64 // fracción de TAW sin estrés (0..1), p de FAO-56
}

// TAW: agua total disponible en mm.
func (s Suelo) TAW() (float64, error) {
	if s.CapacidadCampo <= s.PuntoMarchitez || s.ProfundidadRaizM <= 0 {
		return 0, errors.New("CC debe superar PMP y raíz positiva")
	}
	return (s.CapacidadCampo - s.PuntoMarchitez) * s.ProfundidadRaizM * 1000, nil
}

// RAW: agua fácilmente disponible en mm (umbral de riego sin estrés).
func (s Suelo) RAW() (float64, error) {
	taw, err := s.TAW()
	if err != nil {
		return 0, err
	}
	if s.FraccionP <= 0 || s.FraccionP > 1 {
		return 0, errors.New("fracción p en (0,1]")
	}
	return s.FraccionP * taw, nil
}

// Ks: coeficiente de estrés hídrico según agotamiento Dr (FAO-56 ec. 84).
func (s Suelo) Ks(dr float64) (float64, error) {
	taw, err := s.TAW()
	if err != nil {
		return 0, err
	}
	raw, err := s.RAW()
	if err != nil {
		return 0, err
	}
	if dr <= raw {
		return 1, nil
	}
	if dr >= taw {
		return 0, nil
	}
	return (taw - dr) / ((1 - s.FraccionP) * taw), nil
}

// DiaEntrada: forzantes de un día.
type DiaEntrada struct {
	ET0              float64 // mm/día
	Kc               float64
	Lluvia           float64 // mm
	Riego            float64 // mm netos aplicados
	FraccionEfectiva float64 // 0..1 de la lluvia que infiltra; 0 => se usa 0,8 declarado
}

// DiaSalida: estado al cierre del día.
type DiaSalida struct {
	Dr            float64 // agotamiento mm (0 = capacidad de campo)
	ETc           float64 // mm reales (con Ks)
	Ks            float64
	Percolacion   float64 // mm que drenan bajo la raíz
	NecesitaRiego bool    // Dr >= RAW
	LaminaParaCC  float64 // mm netos para volver a capacidad de campo
}

// Simular corre el balance desde un agotamiento inicial dr0.
func Simular(s Suelo, dr0 float64, dias []DiaEntrada) ([]DiaSalida, error) {
	taw, err := s.TAW()
	if err != nil {
		return nil, err
	}
	raw, err := s.RAW()
	if err != nil {
		return nil, err
	}
	if dr0 < 0 || dr0 > taw {
		return nil, errors.New("agotamiento inicial fuera de [0, TAW]")
	}
	dr := dr0
	out := make([]DiaSalida, 0, len(dias))
	for _, d := range dias {
		if d.ET0 < 0 || d.Kc < 0 || d.Lluvia < 0 || d.Riego < 0 {
			return nil, errors.New("forzantes negativas")
		}
		ks, _ := s.Ks(dr)
		etc := ks * d.Kc * d.ET0
		frac := d.FraccionEfectiva
		if frac == 0 {
			frac = 0.8
		}
		if frac < 0 || frac > 1 {
			return nil, errors.New("fracción efectiva en [0,1]")
		}
		dr = dr + etc - frac*d.Lluvia - d.Riego
		percolacion := 0.0
		if dr < 0 {
			percolacion = -dr
			dr = 0
		}
		if dr > taw {
			dr = taw
		}
		out = append(out, DiaSalida{Dr: dr, ETc: etc, Ks: ks,
			Percolacion: percolacion, NecesitaRiego: dr >= raw, LaminaParaCC: dr})
	}
	return out, nil
}

// DiasHastaRiego estima días hasta Dr=RAW con ETc diaria constante y sin
// lluvia; 0 si ya toca regar.
func DiasHastaRiego(s Suelo, dr, etcDiaria float64) (float64, error) {
	raw, err := s.RAW()
	if err != nil {
		return 0, err
	}
	if dr >= raw {
		return 0, nil
	}
	if etcDiaria <= 0 {
		return 0, errors.New("ETc diaria positiva")
	}
	return (raw - dr) / etcDiaria, nil
}

// LaminaBruta pasa lámina neta a bruta según eficiencia de aplicación (0..1).
func LaminaBruta(neta, eficiencia float64) (float64, error) {
	if eficiencia <= 0 || eficiencia > 1 {
		return 0, errors.New("eficiencia en (0,1]")
	}
	return neta / eficiencia, nil
}

// PuntoKc es un punto de la curva Kc por días desde siembra/brotación.
type PuntoKc struct {
	Dia int
	Kc  float64
}

// KcEn interpola linealmente la curva Kc (estilo FAO-56 por etapas).
func KcEn(curva []PuntoKc, dia int) (float64, error) {
	if len(curva) == 0 {
		return 0, errors.New("curva Kc vacía")
	}
	c := append([]PuntoKc(nil), curva...)
	sort.Slice(c, func(i, j int) bool { return c[i].Dia < c[j].Dia })
	if dia <= c[0].Dia {
		return c[0].Kc, nil
	}
	if dia >= c[len(c)-1].Dia {
		return c[len(c)-1].Kc, nil
	}
	for i := 1; i < len(c); i++ {
		if dia <= c[i].Dia {
			f := float64(dia-c[i-1].Dia) / float64(c[i].Dia-c[i-1].Dia)
			return c[i-1].Kc + f*(c[i].Kc-c[i-1].Kc), nil
		}
	}
	return c[len(c)-1].Kc, nil
}
