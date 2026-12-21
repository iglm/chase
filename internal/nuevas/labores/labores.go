// Package labores puntúa ventanas de labor por clima pronosticado y fase
// lunar. No estaba contemplado: la lista trae calendario laboral (#63),
// recurrencias (#64) y fenología (#76), pero no decisión diaria de ventana.
// Caso de uso: elegir qué día de la semana asperjar fungicida contra roya sin
// que la lluvia lave el producto, o fertilizar antes de una lluvia suave.
// La luna se reporta como dato tradicional de planificación, sin afirmar
// efecto agronómico demostrado; pesa poco y solo si el usuario la activa.
package labores

import (
	"fmt"
	"math"
	"sort"
	"time"
)

type Labor string

const (
	Aspersion     Labor = "aspersion"
	Fertilizacion Labor = "fertilizacion"
	Siembra       Labor = "siembra"
	Poda          Labor = "poda"
	Cosecha       Labor = "cosecha"
)

type Dia struct {
	Fecha      time.Time
	LluviaMm   float64
	ProbLluvia float64 // 0-1
	VientoKmh  float64
	TempMaxC   float64
}

type Evaluacion struct {
	Fecha   time.Time
	Puntaje float64 // 0-100
	Apto    bool
	Motivos []string
	Luna    Fase
}

type Fase struct {
	EdadDias    float64
	Iluminacion float64 // 0-1
	Nombre      string
}

// FaseLuna: edad sinódica desde una luna nueva conocida (2000-01-06 18:14 UTC).
func FaseLuna(t time.Time) Fase {
	ref := time.Date(2000, 1, 6, 18, 14, 0, 0, time.UTC)
	dias := t.UTC().Sub(ref).Hours() / 24
	const sinodico = 29.530588853
	edad := math.Mod(dias, sinodico)
	if edad < 0 {
		edad += sinodico
	}
	ilum := (1 - math.Cos(2*math.Pi*edad/sinodico)) / 2
	nombres := []string{"nueva", "creciente", "cuarto creciente", "gibosa creciente", "llena", "gibosa menguante", "cuarto menguante", "menguante"}
	idx := int(math.Floor(math.Mod(edad/sinodico*8+0.5, 8)))
	return Fase{EdadDias: edad, Iluminacion: ilum, Nombre: nombres[idx]}
}

func Evaluar(l Labor, d Dia, usarLuna bool) (Evaluacion, error) {
	if d.ProbLluvia < 0 || d.ProbLluvia > 1 || d.LluviaMm < 0 || d.VientoKmh < 0 {
		return Evaluacion{}, fmt.Errorf("día inválido")
	}
	p := 100.0
	var motivos []string
	pen := func(v float64, m string) {
		if v > 0 {
			p -= v
			motivos = append(motivos, m)
		}
	}
	switch l {
	case Aspersion:
		pen(math.Min(70, d.LluviaMm*14), "lluvia lava el producto")
		pen(d.ProbLluvia*30, "probabilidad de lluvia")
		if d.VientoKmh > 10 {
			pen(math.Min(40, (d.VientoKmh-10)*4), "viento: deriva de aspersión")
		}
		if d.TempMaxC > 30 {
			pen(10, "calor: volatilización/fitotoxicidad")
		}
	case Fertilizacion:
		// Lluvia suave ayuda a incorporar; aguacero lixivia.
		if d.LluviaMm > 25 {
			pen(50, "aguacero: lixiviación/escorrentía")
		} else if d.LluviaMm >= 2 && d.LluviaMm <= 15 {
			p += 0 // ideal, sin penalización
			motivos = append(motivos, "lluvia suave incorpora el fertilizante")
		} else if d.LluviaMm == 0 && d.ProbLluvia < 0.2 {
			pen(20, "sin lluvia prevista: urea se volatiliza en superficie")
		}
	case Siembra:
		if d.LluviaMm > 30 {
			pen(50, "exceso de agua para siembra")
		}
		if d.LluviaMm == 0 && d.ProbLluvia < 0.3 {
			pen(30, "suelo seco sin lluvia prevista")
		}
	case Poda, Cosecha:
		pen(math.Min(60, d.LluviaMm*10), "lluvia dificulta la labor y moja el grano/follaje")
		pen(d.ProbLluvia*20, "probabilidad de lluvia")
	default:
		return Evaluacion{}, fmt.Errorf("labor desconocida: %s", l)
	}
	fase := FaseLuna(d.Fecha)
	if usarLuna && (l == Poda || l == Siembra) {
		// Preferencia tradicional declarada: menguante para poda, creciente siembra.
		if l == Poda && fase.EdadDias > 14.77 {
			p += 5
			motivos = append(motivos, "luna menguante (criterio tradicional)")
		}
		if l == Siembra && fase.EdadDias <= 14.77 {
			p += 5
			motivos = append(motivos, "luna creciente (criterio tradicional)")
		}
	}
	if p < 0 {
		p = 0
	}
	if p > 100 {
		p = 100
	}
	return Evaluacion{Fecha: d.Fecha, Puntaje: p, Apto: p >= 60, Motivos: motivos, Luna: fase}, nil
}

// Planificar ordena los días de mejor a peor ventana.
func Planificar(l Labor, dias []Dia, usarLuna bool) ([]Evaluacion, error) {
	out := make([]Evaluacion, 0, len(dias))
	for _, d := range dias {
		ev, err := Evaluar(l, d, usarLuna)
		if err != nil {
			return nil, err
		}
		out = append(out, ev)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Puntaje > out[j].Puntaje })
	return out, nil
}
