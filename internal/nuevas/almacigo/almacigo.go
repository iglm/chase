// Package almacigo planifica el almácigo de café/cacao: bolsas con reserva,
// sustrato por componentes, semilla según germinación y ventana de trasplante.
// No estaba contemplado (población #73 es plantas/ha en sitio, no la
// producción de colinos). Caso de uso: renovar 1 ha a 5.000 plantas exige
// saber cuántas bolsas, cuánto sustrato y cuánta semilla comprar en enero
// para trasplantar en la ventana de lluvias.
package almacigo

import (
	"fmt"
	"math"
	"time"
)

type Plan struct {
	PlantasObjetivo   int
	Bolsas            int // con reserva por pérdidas
	SustratoTotalM3   float64
	TierraM3          float64
	ArenaM3           float64
	MateriaOrganicaM3 float64
	Semillas          int
	SemillaKg         float64
}

// Planificar: reservaPct de bolsas extra; volumenBolsaL litros por bolsa;
// mezcla tierra/arena/MO en fracciones que suman 1; germinacion 0-1;
// semillasPorKg de la especie/variedad (declarado por el técnico).
func Planificar(plantas int, reservaPct, volumenBolsaL, fracTierra, fracArena, fracMO, germinacion, semillasPorKg float64) (Plan, error) {
	if plantas <= 0 || reservaPct < 0 || volumenBolsaL <= 0 {
		return Plan{}, fmt.Errorf("plantas/bolsa inválidas")
	}
	if math.Abs(fracTierra+fracArena+fracMO-1) > 1e-9 {
		return Plan{}, fmt.Errorf("la mezcla debe sumar 1")
	}
	if germinacion <= 0 || germinacion > 1 || semillasPorKg <= 0 {
		return Plan{}, fmt.Errorf("germinación/semillas por kg inválidas")
	}
	bolsas := int(math.Ceil(float64(plantas) * (1 + reservaPct/100)))
	totalM3 := float64(bolsas) * volumenBolsaL / 1000
	semillas := int(math.Ceil(float64(bolsas) / germinacion))
	return Plan{
		PlantasObjetivo: plantas, Bolsas: bolsas,
		SustratoTotalM3: totalM3, TierraM3: totalM3 * fracTierra,
		ArenaM3: totalM3 * fracArena, MateriaOrganicaM3: totalM3 * fracMO,
		Semillas: semillas, SemillaKg: float64(semillas) / semillasPorKg,
	}, nil
}

// VentanaTrasplante: siembra + días de germinador y almácigo (rangos
// declarados por especie; café típ. chapola ~60 d + bolsa 150-180 d).
func VentanaTrasplante(siembra time.Time, diasMin, diasMax int) (desde, hasta time.Time, err error) {
	if diasMin <= 0 || diasMax < diasMin {
		return desde, hasta, fmt.Errorf("rango de días inválido")
	}
	return siembra.AddDate(0, 0, diasMin), siembra.AddDate(0, 0, diasMax), nil
}

// SiembraPara: fecha de siembra para trasplantar en la fecha objetivo.
func SiembraPara(trasplante time.Time, diasAlmacigo int) (time.Time, error) {
	if diasAlmacigo <= 0 {
		return trasplante, fmt.Errorf("días de almácigo > 0")
	}
	return trasplante.AddDate(0, 0, -diasAlmacigo), nil
}

// SeleccionChapola: fracción aprovechable al clasificar chapolas; cuántas
// sembrar para lograr las bolsas útiles si además se descarta al seleccionar.
func BolsasUtiles(semillasSembradas int, germinacion, fraccionSeleccion float64) (int, error) {
	if semillasSembradas < 0 || germinacion < 0 || germinacion > 1 || fraccionSeleccion < 0 || fraccionSeleccion > 1 {
		return 0, fmt.Errorf("parámetros inválidos")
	}
	return int(math.Floor(float64(semillasSembradas) * germinacion * fraccionSeleccion)), nil
}
