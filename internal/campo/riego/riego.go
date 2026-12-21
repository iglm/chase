// Package riego implementa la capacidad 72: riego e hidráulica básica
// (lámina, tiempo, uniformidad, pérdidas; solo biblioteca estándar).
//
// Supuestos declarados: Hazen-Williams con C de tubería plástica nueva
// ≈150 si no se pasa otro; uniformidad de Christiansen sobre láminas
// colectadas; potencia de bomba sin pérdidas de motor/transmisión salvo la
// eficiencia total que se pase. No sustituye diseño hidráulico completo
// (golpe de ariete, curvas de bomba, emisores compensados).
package riego

import (
	"errors"
	"math"
)

// VolumenM3: lámina mm sobre área ha (1 mm·ha = 10 m³).
func VolumenM3(laminaMm, areaHa float64) float64 { return laminaMm * areaHa * 10 }

// TiempoRiegoAspersionHoras: lámina bruta / tasa de aplicación del aspersor.
func TiempoRiegoAspersionHoras(laminaBrutaMm, tasaAplicacionMmH float64) (float64, error) {
	if laminaBrutaMm < 0 || tasaAplicacionMmH <= 0 {
		return 0, errors.New("lámina no negativa y tasa positiva")
	}
	return laminaBrutaMm / tasaAplicacionMmH, nil
}

// TasaAplicacionAspersor mm/h: caudal L/h sobre el marco del aspersor m²
// (1 L/m² = 1 mm).
func TasaAplicacionAspersor(caudalLH, marcoM2 float64) (float64, error) {
	if caudalLH < 0 || marcoM2 <= 0 {
		return 0, errors.New("caudal no negativo y marco positivo")
	}
	return caudalLH / marcoM2, nil
}

// Goteo describe un sistema de goteo por planta.
type Goteo struct {
	EmisoresPorPlanta int
	CaudalEmisorLH    float64
	PlantasHa         float64
}

// CaudalPorPlantaLH del sistema de goteo.
func (g Goteo) CaudalPorPlantaLH() float64 {
	return float64(g.EmisoresPorPlanta) * g.CaudalEmisorLH
}

// TiempoGoteoHoras para aplicar una lámina neta (mm) con eficiencia dada:
// volumen por planta = lámina·(10000/plantasHa) litros / eficiencia.
func (g Goteo) TiempoGoteoHoras(laminaNetaMm, eficiencia float64) (float64, error) {
	if g.PlantasHa <= 0 || g.CaudalPorPlantaLH() <= 0 {
		return 0, errors.New("plantas/ha y caudal por planta positivos")
	}
	if eficiencia <= 0 || eficiencia > 1 {
		return 0, errors.New("eficiencia en (0,1]")
	}
	litrosPlanta := laminaNetaMm * (10000 / g.PlantasHa) / eficiencia
	return litrosPlanta / g.CaudalPorPlantaLH(), nil
}

// CaudalSistemaM3H para regar areaHa con lámina bruta en horasTurno.
func CaudalSistemaM3H(laminaBrutaMm, areaHa, horasTurno float64) (float64, error) {
	if horasTurno <= 0 {
		return 0, errors.New("horas de turno positivas")
	}
	return VolumenM3(laminaBrutaMm, areaHa) / horasTurno, nil
}

// UniformidadChristiansen CU % = 100·(1 - Σ|xi-media|/(n·media)).
func UniformidadChristiansen(laminas []float64) (float64, error) {
	if len(laminas) == 0 {
		return 0, errors.New("sin láminas colectadas")
	}
	s := 0.0
	for _, x := range laminas {
		s += x
	}
	media := s / float64(len(laminas))
	if media == 0 {
		return 0, errors.New("media cero")
	}
	desv := 0.0
	for _, x := range laminas {
		desv += math.Abs(x - media)
	}
	return 100 * (1 - desv/(float64(len(laminas))*media)), nil
}

// UniformidadDistribucion DU %: media del cuarto más bajo / media total.
func UniformidadDistribucion(laminas []float64) (float64, error) {
	if len(laminas) < 4 {
		return 0, errors.New("se necesitan al menos 4 colectores")
	}
	ord := append([]float64(nil), laminas...)
	for i := 0; i < len(ord); i++ {
		for j := i + 1; j < len(ord); j++ {
			if ord[j] < ord[i] {
				ord[i], ord[j] = ord[j], ord[i]
			}
		}
	}
	s := 0.0
	for _, x := range ord {
		s += x
	}
	media := s / float64(len(ord))
	if media == 0 {
		return 0, errors.New("media cero")
	}
	cuarto := len(ord) / 4
	sq := 0.0
	for i := 0; i < cuarto; i++ {
		sq += ord[i]
	}
	return (sq / float64(cuarto)) / media * 100, nil
}

// PerdidaHazenWilliams en metros de columna de agua:
// hf = 10,67·L·Q^1,852 / (C^1,852 · d^4,87), Q en m³/s, d en m, L en m.
func PerdidaHazenWilliams(longitudM, caudalM3s, diametroM, c float64) (float64, error) {
	if longitudM < 0 || caudalM3s < 0 || diametroM <= 0 || c <= 0 {
		return 0, errors.New("longitud/caudal no negativos, diámetro y C positivos")
	}
	return 10.67 * longitudM * math.Pow(caudalM3s, 1.852) /
		(math.Pow(c, 1.852) * math.Pow(diametroM, 4.87)), nil
}

// VelocidadTuberia m/s: Q/A.
func VelocidadTuberia(caudalM3s, diametroM float64) (float64, error) {
	if diametroM <= 0 {
		return 0, errors.New("diámetro positivo")
	}
	return caudalM3s / (math.Pi * diametroM * diametroM / 4), nil
}

// PotenciaBombaKW: ρ·g·Q·H/eficiencia (ρ=1000 kg/m³, g=9,81).
func PotenciaBombaKW(caudalM3s, alturaM, eficiencia float64) (float64, error) {
	if caudalM3s < 0 || alturaM < 0 || eficiencia <= 0 || eficiencia > 1 {
		return 0, errors.New("caudal/altura no negativos y eficiencia en (0,1]")
	}
	return 1000 * 9.81 * caudalM3s * alturaM / eficiencia / 1000, nil
}

// Sectores: número de turnos para cubrir el área con el caudal disponible,
// dado caudal requerido por ha en el turno.
func Sectores(areaTotalHa, areaPorTurnoHa float64) (int, error) {
	if areaTotalHa < 0 || areaPorTurnoHa <= 0 {
		return 0, errors.New("área no negativa y área por turno positiva")
	}
	return int(math.Ceil(areaTotalHa / areaPorTurnoHa)), nil
}

// FrecuenciaRiegoDias: lámina neta aprovechable / ETc diaria.
func FrecuenciaRiegoDias(laminaNetaMm, etcMmDia float64) (float64, error) {
	if laminaNetaMm < 0 || etcMmDia <= 0 {
		return 0, errors.New("lámina no negativa y ETc positiva")
	}
	return laminaNetaMm / etcMmDia, nil
}
