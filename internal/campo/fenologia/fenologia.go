// Package fenologia implementa la capacidad 76: fenología BBCH ligera para
// café y cacao (equivalente cosechado de phenolopy/BBCH, solo stdlib).
//
// Alcance declarado: es una tabla ligera de etapas principales BBCH con
// descripciones de campo y ventanas orientativas floración→cosecha en días
// (café arábica 210-240 días, cacao 150-180 días, rangos de literatura
// general que varían con altitud, variedad y clima). No es un modelo
// fenológico calibrado: la etapa real se confirma en campo y los umbrales
// térmicos por etapa deben calibrarse con registros del lote antes de
// usarlos para decidir labores.
package fenologia

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

// Etapa BBCH ligera.
type Etapa struct {
	Codigo      int // código BBCH de dos dígitos
	Principal   int // etapa principal 0-9
	Nombre      string
	Descripcion string
}

// Tablas por cultivo (subconjunto de campo de las escalas BBCH publicadas
// para café y cacao; se omiten subetapas finas).
var tablas = map[string][]Etapa{
	"cafe": {
		{0, 0, "yema dormida", "yemas en reposo, sin crecimiento visible"},
		{7, 0, "brotación", "inicio de brotación de yemas vegetativas"},
		{11, 1, "primer par de hojas", "primer par de hojas desplegado en el brote"},
		{31, 3, "crecimiento de ramas", "elongación activa de ramas plagiotrópicas"},
		{51, 5, "yemas florales visibles", "botones florales visibles en nudos"},
		{55, 5, "botón floral desarrollado", "botones blancos próximos a antesis"},
		{59, 5, "prefloración", "pétalos visibles, flor aún cerrada"},
		{60, 6, "primeras flores abiertas", "inicio de floración"},
		{61, 6, "inicio de floración", "cerca del 10 % de flores abiertas"},
		{65, 6, "plena floración", "cerca del 50 % de flores abiertas"},
		{69, 6, "fin de floración", "caída de pétalos, cuaje inicial"},
		{71, 7, "cuaje", "frutos cuajados, cabeza de alfiler"},
		{75, 7, "llenado de fruto", "fruto en crecimiento, grano en formación"},
		{79, 7, "fruto tamaño final", "fruto verde de tamaño casi final"},
		{81, 8, "inicio de maduración", "primeros frutos cambiando de color"},
		{85, 8, "maduración avanzada", "mayoría de frutos pintones a rojos"},
		{89, 8, "madurez de cosecha", "frutos maduros listos para recolección"},
		{97, 9, "reposo", "fin de cosecha, planta en reposo relativo"},
	},
	"cacao": {
		{0, 0, "reposo", "sin brotación ni floración activa"},
		{7, 0, "brotación", "inicio de brotación (flush)"},
		{11, 1, "hojas jóvenes", "hojas nuevas rojizas desplegándose"},
		{31, 3, "crecimiento de ramas", "elongación de ramas"},
		{51, 5, "cojines florales activos", "botones florales en cojines del tronco"},
		{59, 5, "prefloración", "botones próximos a apertura"},
		{60, 6, "primeras flores abiertas", "inicio de floración"},
		{65, 6, "plena floración", "floración intensa en cojines"},
		{69, 6, "fin de floración", "caída de flores no polinizadas"},
		{71, 7, "cuaje (cherelle)", "frutitos cuajados, etapa cherelle"},
		{75, 7, "llenado de mazorca", "mazorca en crecimiento"},
		{79, 7, "mazorca tamaño final", "mazorca verde de tamaño final"},
		{81, 8, "inicio de maduración", "cambio de color de la mazorca"},
		{89, 8, "madurez de cosecha", "mazorca madura lista para corte"},
		{97, 9, "reposo", "fin de cosecha principal"},
	},
}

// Ventanas orientativas floración→cosecha en días (literatura general).
var ventanas = map[string][2]int{
	"cafe":  {210, 240},
	"cacao": {150, 180},
}

// Etapas devuelve la tabla del cultivo ordenada por código.
func Etapas(cultivo string) ([]Etapa, error) {
	t, ok := tablas[cultivo]
	if !ok {
		return nil, fmt.Errorf("cultivo sin tabla BBCH ligera: %s (hay cafe, cacao)", cultivo)
	}
	out := append([]Etapa(nil), t...)
	sort.Slice(out, func(i, j int) bool { return out[i].Codigo < out[j].Codigo })
	return out, nil
}

// EtapaPorCodigo busca una etapa exacta.
func EtapaPorCodigo(cultivo string, codigo int) (Etapa, error) {
	etapas, err := Etapas(cultivo)
	if err != nil {
		return Etapa{}, err
	}
	for _, e := range etapas {
		if e.Codigo == codigo {
			return e, nil
		}
	}
	return Etapa{}, fmt.Errorf("código BBCH %d no está en la tabla ligera de %s", codigo, cultivo)
}

// EtapaMasCercana: la etapa de la tabla con código <= al observado más
// próximo (para registros de campo con códigos intermedios).
func EtapaMasCercana(cultivo string, codigo int) (Etapa, error) {
	etapas, err := Etapas(cultivo)
	if err != nil {
		return Etapa{}, err
	}
	var mejor Etapa
	encontrada := false
	for _, e := range etapas {
		if e.Codigo <= codigo {
			mejor, encontrada = e, true
		}
	}
	if !encontrada {
		return etapas[0], nil
	}
	return mejor, nil
}

// SiguienteEtapa en la tabla; ok=false si es la última.
func SiguienteEtapa(cultivo string, codigo int) (Etapa, bool, error) {
	etapas, err := Etapas(cultivo)
	if err != nil {
		return Etapa{}, false, err
	}
	for i, e := range etapas {
		if e.Codigo == codigo && i+1 < len(etapas) {
			return etapas[i+1], true, nil
		}
	}
	return Etapa{}, false, nil
}

// VentanaCosecha estima [inicio, fin] de cosecha desde la fecha de plena
// floración con la ventana orientativa del cultivo.
func VentanaCosecha(cultivo string, floracion time.Time) (inicio, fin time.Time, err error) {
	v, ok := ventanas[cultivo]
	if !ok {
		return time.Time{}, time.Time{}, fmt.Errorf("cultivo sin ventana declarada: %s", cultivo)
	}
	return floracion.AddDate(0, 0, v[0]), floracion.AddDate(0, 0, v[1]), nil
}

// DiasEntreEtapas: días calendario entre dos observaciones fechadas.
func DiasEntreEtapas(desde, hasta time.Time) int {
	return int(hasta.Sub(desde).Hours() / 24)
}

// ProgresoTermico: fracción de una meta de grados-día ya acumulada (0..>1).
func ProgresoTermico(acumulado, meta float64) (float64, error) {
	if meta <= 0 {
		return 0, errors.New("meta térmica positiva")
	}
	return acumulado / meta, nil
}

// Registro es una observación fenológica de campo.
type Registro struct {
	Fecha  time.Time
	Codigo int
	Lote   string
}

// DuracionEtapa estima días entre el primer registro de una etapa y el
// primer registro de la siguiente etapa observada en la serie ordenada.
func DuracionEtapa(registros []Registro, codigo int) (int, bool) {
	if len(registros) == 0 {
		return 0, false
	}
	r := append([]Registro(nil), registros...)
	sort.Slice(r, func(i, j int) bool { return r[i].Fecha.Before(r[j].Fecha) })
	for i, reg := range r {
		if reg.Codigo == codigo {
			for j := i + 1; j < len(r); j++ {
				if r[j].Codigo != codigo {
					return DiasEntreEtapas(reg.Fecha, r[j].Fecha), true
				}
			}
			return 0, false
		}
	}
	return 0, false
}
