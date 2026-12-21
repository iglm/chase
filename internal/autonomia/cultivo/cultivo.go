// Package cultivo simula escenarios de cultivo con un modelo propio
// diario y transparente: tiempo térmico, índice de área foliar logístico,
// balance hídrico de un balde de suelo, biomasa por eficiencia de uso de
// radiación e índice de cosecha, con incertidumbre Monte Carlo sembrada.
//
// Declaración honesta: esto NO es DSSAT ni APSIM, no trae calibración de
// ningún cultivar y no debe usarse para recomendar dosis sin calibración
// local. Los parámetros los da quien llama con su procedencia; si no se
// declara calibrado, el resultado lleva la advertencia estampada.
// Es la instancia agrícola del patrón general de simulación de
// escenarios con incertidumbre de Chase (todo dominio útil); el patrón
// —parámetros con procedencia, Monte Carlo, advertencia sin calibración—
// es el mismo para inventario, energía o producción.
// Sirve para comparar escenarios relativos (riego/sombra/nitrógeno/clima)
// bajo los mismos supuestos, con bandas de incertidumbre.
// Solo biblioteca estándar.
package cultivo

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
	"sort"
)

// Parametros del modelo. Todos los valores son del usuario: el paquete no
// esconde constantes de cultivar.
type Parametros struct {
	// Fenología (grados-día)
	TempBase     float64 // °C
	TempOptima   float64 // °C, techo del tiempo térmico diario
	GDDFloracion float64 // GDD acumulados a floración
	GDDMadurez   float64 // GDD acumulados a madurez
	// Dosel y biomasa
	LAIMax        float64 // índice de área foliar máximo
	CoefExtincion float64 // k de Beer-Lambert
	RUE           float64 // g biomasa / MJ radiación interceptada
	IndiceCosecha float64 // fracción de biomasa a grano/fruto (0..1)
	// Suelo (balde único)
	CapacidadCampoMM float64 // agua útil máxima del perfil, mm
	FraccionEstres   float64 // fracción de capacidad bajo la cual hay estrés (0..1)
	// Procedencia obligatoria
	Procedencia string // de dónde salen los parámetros
	Calibrado   bool   // true solo si se calibró contra datos locales
}

// DiaClima diario. Radiacion MJ/m2/día; ET0 mm/día.
type DiaClima struct {
	Tmin, Tmax float64
	LluviaMM   float64
	Radiacion  float64
	ET0        float64
}

// Escenario de manejo a comparar.
type Escenario struct {
	Nombre          string
	RiegoMM         []float64 // riego por día (nil = sin riego); se repite el último si falta
	FactorNitrogeno float64   // 0..1, 1 = sin limitación (declarado por el usuario)
	FactorSombra    float64   // 0..1, fracción de radiación que llega (1 = pleno sol)
	AguaInicialMM   float64
}

// Resultado de una corrida determinista.
type Resultado struct {
	RendimientoKgHa   float64
	BiomasaKgHa       float64
	DiasCiclo         int
	Florecio          bool
	DiaFloracion      int // -1 si no floreció
	DiasEstresHidrico int
	EstresFloracion   float64 // estrés medio 0..1 en ventana de floración
	AguaFinalMM       float64
	LluviaTotalMM     float64
	RiegoTotalMM      float64
	Advertencias      []string
}

func validarParametros(p Parametros) error {
	if p.Procedencia == "" {
		return errors.New("cultivo: procedencia de parámetros obligatoria (sin ella no hay simulación)")
	}
	if p.TempOptima <= p.TempBase {
		return errors.New("cultivo: TempOptima debe superar TempBase")
	}
	if p.GDDFloracion <= 0 || p.GDDMadurez <= p.GDDFloracion {
		return errors.New("cultivo: se requiere 0 < GDDFloracion < GDDMadurez")
	}
	if p.LAIMax <= 0 || p.LAIMax > 12 || p.CoefExtincion <= 0 || p.CoefExtincion > 2 {
		return errors.New("cultivo: LAIMax o CoefExtincion fuera de rango plausible")
	}
	if p.RUE <= 0 || p.RUE > 5 {
		return errors.New("cultivo: RUE fuera de (0,5] g/MJ")
	}
	if p.IndiceCosecha <= 0 || p.IndiceCosecha > 0.8 {
		return errors.New("cultivo: IndiceCosecha fuera de (0,0.8]")
	}
	if p.CapacidadCampoMM <= 0 || p.CapacidadCampoMM > 600 {
		return errors.New("cultivo: CapacidadCampoMM fuera de (0,600]")
	}
	if p.FraccionEstres <= 0 || p.FraccionEstres >= 1 {
		return errors.New("cultivo: FraccionEstres fuera de (0,1)")
	}
	return nil
}

func validarEscenario(e Escenario) error {
	if e.FactorNitrogeno < 0 || e.FactorNitrogeno > 1 {
		return errors.New("cultivo: FactorNitrogeno fuera de [0,1]")
	}
	if e.FactorSombra <= 0 || e.FactorSombra > 1 {
		return errors.New("cultivo: FactorSombra fuera de (0,1]")
	}
	if e.AguaInicialMM < 0 {
		return errors.New("cultivo: AguaInicialMM negativa")
	}
	return nil
}

// Simular corre el modelo diario hasta madurez o fin del clima dado.
func Simular(p Parametros, clima []DiaClima, e Escenario) (Resultado, error) {
	if err := validarParametros(p); err != nil {
		return Resultado{}, err
	}
	if err := validarEscenario(e); err != nil {
		return Resultado{}, err
	}
	if len(clima) == 0 || len(clima) > 730 {
		return Resultado{}, fmt.Errorf("cultivo: clima de %d días fuera de [1,730]", len(clima))
	}
	res := Resultado{DiaFloracion: -1}
	if !p.Calibrado {
		res.Advertencias = append(res.Advertencias,
			"parámetros NO calibrados localmente: comparar escenarios relativos, no recomendar dosis ni prometer rendimiento")
	}
	agua := math.Min(e.AguaInicialMM, p.CapacidadCampoMM)
	gdd := 0.0
	biomasa := 0.0 // g/m2
	estresVentana := []float64{}
	for dia, c := range clima {
		if c.Tmax < c.Tmin || c.LluviaMM < 0 || c.Radiacion < 0 || c.ET0 < 0 {
			return Resultado{}, fmt.Errorf("cultivo: clima inválido el día %d", dia)
		}
		// tiempo térmico con techo en TempOptima
		tMedia := (c.Tmin + c.Tmax) / 2
		gddDia := math.Max(0, math.Min(tMedia, p.TempOptima)-p.TempBase)
		gdd += gddDia
		if !res.Florecio && gdd >= p.GDDFloracion {
			res.Florecio = true
			res.DiaFloracion = dia
		}
		// LAI logístico en tiempo térmico, senescencia tras 85% a madurez
		frac := gdd / p.GDDMadurez
		lai := p.LAIMax / (1 + math.Exp(-8*(frac-0.35)))
		if frac > 0.85 {
			lai *= math.Max(0.2, 1-(frac-0.85)*3)
		}
		// balance hídrico
		riego := 0.0
		if len(e.RiegoMM) > 0 {
			if dia < len(e.RiegoMM) {
				riego = e.RiegoMM[dia]
			} else {
				riego = e.RiegoMM[len(e.RiegoMM)-1]
			}
		}
		if riego < 0 {
			return Resultado{}, fmt.Errorf("cultivo: riego negativo el día %d", dia)
		}
		res.LluviaTotalMM += c.LluviaMM
		res.RiegoTotalMM += riego
		agua += c.LluviaMM + riego
		if agua > p.CapacidadCampoMM {
			agua = p.CapacidadCampoMM // drenaje/escorrentía, declarado
		}
		// estrés hídrico 0..1
		umbral := p.FraccionEstres * p.CapacidadCampoMM
		estres := 0.0
		if agua < umbral {
			estres = 1 - agua/umbral
			res.DiasEstresHidrico++
		}
		if res.Florecio && dia >= res.DiaFloracion && dia < res.DiaFloracion+21 {
			estresVentana = append(estresVentana, estres)
		}
		// evapotranspiración real
		kc := 0.4 + 0.6*math.Min(1, lai/3)
		etc := c.ET0 * kc * (1 - 0.7*estres)
		agua = math.Max(0, agua-etc)
		// biomasa: RUE * PAR interceptada * factores
		par := 0.5 * c.Radiacion * e.FactorSombra
		interceptada := par * (1 - math.Exp(-p.CoefExtincion*lai))
		biomasa += p.RUE * interceptada * (1 - estres) * e.FactorNitrogeno
		res.DiasCiclo = dia + 1
		if gdd >= p.GDDMadurez {
			break
		}
	}
	if len(estresVentana) > 0 {
		s := 0.0
		for _, v := range estresVentana {
			s += v
		}
		res.EstresFloracion = s / float64(len(estresVentana))
	}
	res.BiomasaKgHa = biomasa * 10 // g/m2 -> kg/ha
	// índice de cosecha penalizado por estrés en floración (declarado)
	ic := p.IndiceCosecha * (1 - 0.5*res.EstresFloracion)
	res.RendimientoKgHa = res.BiomasaKgHa * ic
	res.AguaFinalMM = agua
	if !res.Florecio {
		res.Advertencias = append(res.Advertencias, "el cultivo no alcanzó floración con el clima dado")
		res.RendimientoKgHa = 0
	}
	return res, nil
}

// Incertidumbre para Monte Carlo: coeficientes de variación relativos.
type Incertidumbre struct {
	CVParametros float64 // variación relativa de RUE, LAIMax, IC, capacidad
	CVLluvia     float64
	CVRadiacion  float64
	DesvTemp     float64 // °C
	Repeticiones int     // 10..5000
	Semilla      int64
}

// ResultadoMC con percentiles del rendimiento.
type ResultadoMC struct {
	Escenario     string
	P10, P50, P90 float64
	Media         float64
	Repeticiones  int
	Advertencias  []string
}

// MonteCarlo propaga incertidumbre de parámetros y clima con semilla
// reproducible. No crea calibración: si los parámetros no están
// calibrados, las bandas describen incertidumbre del supuesto, no del lote.
func MonteCarlo(p Parametros, clima []DiaClima, e Escenario, inc Incertidumbre) (ResultadoMC, error) {
	if inc.Repeticiones < 10 || inc.Repeticiones > 5000 {
		return ResultadoMC{}, fmt.Errorf("cultivo: repeticiones %d fuera de [10,5000]", inc.Repeticiones)
	}
	for _, cv := range []float64{inc.CVParametros, inc.CVLluvia, inc.CVRadiacion} {
		if cv < 0 || cv > 1 {
			return ResultadoMC{}, errors.New("cultivo: CV fuera de [0,1]")
		}
	}
	rng := rand.New(rand.NewSource(inc.Semilla))
	rendimientos := make([]float64, 0, inc.Repeticiones)
	var advertencias []string
	for r := 0; r < inc.Repeticiones; r++ {
		factor := func(cv float64) float64 {
			return math.Max(0.05, 1+rng.NormFloat64()*cv)
		}
		pp := p
		pp.RUE *= factor(inc.CVParametros)
		pp.LAIMax *= factor(inc.CVParametros)
		pp.IndiceCosecha = math.Min(0.8, pp.IndiceCosecha*factor(inc.CVParametros))
		pp.CapacidadCampoMM *= factor(inc.CVParametros)
		climaR := make([]DiaClima, len(clima))
		for i, c := range clima {
			dt := rng.NormFloat64() * inc.DesvTemp
			climaR[i] = DiaClima{
				Tmin: c.Tmin + dt, Tmax: c.Tmax + dt,
				LluviaMM:  c.LluviaMM * factor(inc.CVLluvia),
				Radiacion: c.Radiacion * factor(inc.CVRadiacion),
				ET0:       c.ET0,
			}
		}
		res, err := Simular(pp, climaR, e)
		if err != nil {
			return ResultadoMC{}, err
		}
		if r == 0 {
			advertencias = res.Advertencias
		}
		rendimientos = append(rendimientos, res.RendimientoKgHa)
	}
	sort.Float64s(rendimientos)
	percentil := func(q float64) float64 {
		idx := q * float64(len(rendimientos)-1)
		lo := int(math.Floor(idx))
		hi := int(math.Ceil(idx))
		if lo == hi {
			return rendimientos[lo]
		}
		return rendimientos[lo] + (rendimientos[hi]-rendimientos[lo])*(idx-float64(lo))
	}
	media := 0.0
	for _, v := range rendimientos {
		media += v
	}
	media /= float64(len(rendimientos))
	return ResultadoMC{
		Escenario: e.Nombre, P10: percentil(0.10), P50: percentil(0.50),
		P90: percentil(0.90), Media: media, Repeticiones: inc.Repeticiones,
		Advertencias: advertencias,
	}, nil
}

// CompararEscenarios corre Monte Carlo para varios escenarios con la misma
// semilla (números aleatorios comunes: la comparación es más justa).
func CompararEscenarios(p Parametros, clima []DiaClima, escenarios []Escenario, inc Incertidumbre) ([]ResultadoMC, error) {
	if len(escenarios) == 0 || len(escenarios) > 20 {
		return nil, fmt.Errorf("cultivo: %d escenarios fuera de [1,20]", len(escenarios))
	}
	salida := make([]ResultadoMC, 0, len(escenarios))
	for _, e := range escenarios {
		r, err := MonteCarlo(p, clima, e, inc)
		if err != nil {
			return nil, err
		}
		salida = append(salida, r)
	}
	return salida, nil
}
