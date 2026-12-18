package debloat

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Muestra es una lectura de batería en un instante. Nivel en %, TempC
// en °C, VoltajeMV en milivoltios. Salud es el texto de Android
// ("good", "overheat", "dead", "over_voltage", "cold",
// "unspecified_failure") o su traducción. Hinchada la declara la
// persona que tiene el equipo en la mano: ningún sensor la mide bien.
type Muestra struct {
	En                time.Time `json:"en"`
	Nivel             int       `json:"nivel"`
	Cargando          bool      `json:"cargando"`
	PantallaEncendida bool      `json:"pantalla_encendida"`
	TempC             float64   `json:"temp_c,omitempty"`
	VoltajeMV         int       `json:"voltaje_mv,omitempty"`
	Salud             string    `json:"salud,omitempty"`
	Hinchada          bool      `json:"hinchada,omitempty"`
}

// Severidad de un hallazgo de batería.
type Severidad string

const (
	SevInfo    Severidad = "info"
	SevMedia   Severidad = "media"
	SevAlta    Severidad = "alta"
	SevCritica Severidad = "critica"
)

// Hallazgo es una señal concreta con su explicación llana.
type Hallazgo struct {
	Codigo    string    `json:"codigo"`
	Severidad Severidad `json:"severidad"`
	Detalle   string    `json:"detalle"`
}

// InformeBateria resume el diagnóstico. Critico=true bloquea el
// debloat en la compuerta: con la batería dañada no se experimenta.
type InformeBateria struct {
	Hallazgos              []Hallazgo `json:"hallazgos"`
	DrenajeNochePctHora    float64    `json:"drenaje_noche_pct_hora,omitempty"`
	HorasNoche             float64    `json:"horas_noche,omitempty"`
	DrenajePantallaPctHora float64    `json:"drenaje_pantalla_pct_hora,omitempty"`
	Critico                bool       `json:"critico"`
}

// Umbrales del diagnóstico, en un solo sitio para poder discutirlos.
const (
	umbralNocheAltoPctHora     = 2.0 // reposo sano: ~0,3–1 %/h
	umbralNocheMedioPctHora    = 1.0
	umbralPantallaAltoPctHora  = 20.0 // pantalla sana: ~8–15 %/h
	umbralPantallaMedioPctHora = 15.0
	saltoCaidaPct              = 5 // caída en minutos sin cargar
	saltoSubidaPct             = 3 // subida sin cargar: medidor descalibrado
	ventanaSalto               = 20 * time.Minute
	minimoTramoNoche           = 3 * time.Hour
	tempAltaC                  = 45.0
	tempCriticaC               = 55.0
)

// DiagnosticarBateria analiza una serie de muestras (de la prueba de
// la noche, de un día de uso, o mezcladas) y devuelve hallazgos:
// drenaje nocturno en reposo, saltos bruscos de nivel, drenaje con
// pantalla encendida, temperatura, salud declarada e hinchazón.
func DiagnosticarBateria(muestras []Muestra) *InformeBateria {
	inf := &InformeBateria{}
	if len(muestras) == 0 {
		inf.Hallazgos = append(inf.Hallazgos, Hallazgo{"sin-datos", SevMedia,
			"no hay muestras de batería: corre la prueba de la noche antes de concluir"})
		return inf
	}
	ordenadas := append([]Muestra(nil), muestras...)
	sort.Slice(ordenadas, func(i, j int) bool { return ordenadas[i].En.Before(ordenadas[j].En) })

	agregar := func(codigo string, sev Severidad, formato string, args ...any) {
		inf.Hallazgos = append(inf.Hallazgos, Hallazgo{codigo, sev, fmt.Sprintf(formato, args...)})
		if sev == SevCritica {
			inf.Critico = true
		}
	}

	// Seguridad física primero: hinchazón, salud y temperatura.
	for _, m := range ordenadas {
		if m.Hinchada {
			agregar("bateria-hinchada", SevCritica,
				"batería hinchada declarada: deja de cargarla y de usar el equipo, no lo aprietes ni lo perfores y llévalo a un técnico; el debloat espera")
			break
		}
	}
	for _, m := range ordenadas {
		salud := strings.ToLower(strings.TrimSpace(m.Salud))
		if salud == "" || salud == "good" || salud == "buena" {
			continue
		}
		sev := SevAlta
		if salud == "dead" || salud == "muerta" || salud == "over_voltage" || salud == "sobrevoltaje" {
			sev = SevCritica
		}
		agregar("salud-bateria", sev, "Android reporta salud de batería %q: conviene revisión técnica", m.Salud)
		break
	}
	maxTemp := 0.0
	for _, m := range ordenadas {
		if m.TempC > maxTemp {
			maxTemp = m.TempC
		}
	}
	switch {
	case maxTemp >= tempCriticaC:
		agregar("temperatura-critica", SevCritica,
			"temperatura de batería de %.1f °C: apaga el equipo y déjalo enfriar lejos de material inflamable", maxTemp)
	case maxTemp >= tempAltaC:
		agregar("temperatura-alta", SevAlta,
			"temperatura de batería de %.1f °C: revisa cargador, funda y apps en segundo plano", maxTemp)
	}

	// Saltos bruscos entre lecturas cercanas sin estar cargando:
	// medidor descalibrado o celda dañada.
	for i := 1; i < len(ordenadas); i++ {
		a, b := ordenadas[i-1], ordenadas[i]
		dt := b.En.Sub(a.En)
		if dt <= 0 || dt > ventanaSalto || a.Cargando || b.Cargando {
			continue
		}
		delta := b.Nivel - a.Nivel
		if delta <= -saltoCaidaPct {
			agregar("salto-nivel", SevAlta,
				"el nivel cayó %d%% en %s sin cargar (%d%% → %d%%): medidor descalibrado o celda dañada",
				-delta, dt.Round(time.Minute), a.Nivel, b.Nivel)
		} else if delta >= saltoSubidaPct {
			agregar("salto-nivel", SevAlta,
				"el nivel subió %d%% en %s sin cargar (%d%% → %d%%): el medidor no es fiable",
				delta, dt.Round(time.Minute), a.Nivel, b.Nivel)
		}
	}

	// Drenaje en reposo (prueba de la noche): tramo continuo más largo
	// con pantalla apagada y sin cargar.
	if drenaje, horas, ok := drenajeTramo(ordenadas, func(m Muestra) bool {
		return !m.PantallaEncendida && !m.Cargando
	}, minimoTramoNoche); ok {
		inf.DrenajeNochePctHora = drenaje
		inf.HorasNoche = horas
		switch {
		case drenaje > umbralNocheAltoPctHora:
			agregar("drenaje-noche", SevAlta,
				"en reposo perdió %.1f%%/h durante %.1f h: algo despierta el equipo (app, sincronización o señal débil); el debloat verde puede ayudar",
				drenaje, horas)
		case drenaje > umbralNocheMedioPctHora:
			agregar("drenaje-noche", SevMedia,
				"en reposo perdió %.1f%%/h durante %.1f h: algo por encima de lo sano (0,3–1 %%/h)",
				drenaje, horas)
		default:
			agregar("drenaje-noche", SevInfo,
				"en reposo perdió %.1f%%/h durante %.1f h: dentro de lo sano", drenaje, horas)
		}
	} else {
		agregar("prueba-noche-pendiente", SevInfo,
			"aún no hay un tramo de reposo de al menos %s para medir el drenaje nocturno", minimoTramoNoche)
	}

	// Drenaje con pantalla encendida y sin cargar.
	if drenaje, horas, ok := drenajeTramo(ordenadas, func(m Muestra) bool {
		return m.PantallaEncendida && !m.Cargando
	}, 30*time.Minute); ok {
		inf.DrenajePantallaPctHora = drenaje
		switch {
		case drenaje > umbralPantallaAltoPctHora:
			agregar("drenaje-pantalla", SevAlta,
				"con pantalla encendida perdió %.1f%%/h durante %.1f h: brillo, señal o una app pesada; si persiste, la celda puede estar gastada",
				drenaje, horas)
		case drenaje > umbralPantallaMedioPctHora:
			agregar("drenaje-pantalla", SevMedia,
				"con pantalla encendida perdió %.1f%%/h durante %.1f h: algo alto (lo típico es 8–15 %%/h)",
				drenaje, horas)
		default:
			agregar("drenaje-pantalla", SevInfo,
				"con pantalla encendida perdió %.1f%%/h durante %.1f h: dentro de lo típico", drenaje, horas)
		}
	}

	// Voltaje incoherente con el nivel declarado.
	for _, m := range ordenadas {
		if m.VoltajeMV > 0 && m.VoltajeMV < 3300 && m.Nivel > 20 && !m.Cargando {
			agregar("voltaje-incoherente", SevMedia,
				"voltaje de %d mV con nivel declarado de %d%%: el medidor y la celda no se ponen de acuerdo",
				m.VoltajeMV, m.Nivel)
			break
		}
	}
	return inf
}

// drenajeTramo busca el tramo continuo más largo que cumple el filtro
// y devuelve %/h perdido y horas. No exige muestras intermedias: la
// prueba de la noche son dos lecturas separadas por toda la noche.
// Solo cuenta tramos donde el nivel no subió (si subió, hubo carga o
// salto y el tramo no mide drenaje).
func drenajeTramo(muestras []Muestra, filtro func(Muestra) bool, minimo time.Duration) (float64, float64, bool) {
	mejorDrenaje, mejorHoras, encontrado := 0.0, 0.0, false
	inicio := -1
	cerrar := func(fin int) {
		if inicio < 0 || fin <= inicio {
			return
		}
		a, b := muestras[inicio], muestras[fin]
		horas := b.En.Sub(a.En).Hours()
		if horas < minimo.Hours() || b.Nivel > a.Nivel {
			return
		}
		if !encontrado || horas > mejorHoras {
			mejorHoras = horas
			mejorDrenaje = float64(a.Nivel-b.Nivel) / horas
			encontrado = true
		}
	}
	for i, m := range muestras {
		if !filtro(m) {
			cerrar(i - 1)
			inicio = -1
			continue
		}
		if inicio < 0 {
			inicio = i
		}
	}
	cerrar(len(muestras) - 1)
	return mejorDrenaje, mejorHoras, encontrado
}

// ProtocoloPruebaNoche son los pasos para medir el drenaje en reposo
// sin instrumentos: dos lecturas y una noche.
func ProtocoloPruebaNoche() []string {
	return []string{
		"Carga el equipo hasta el 100% y desconéctalo.",
		"Anota la hora y el nivel exacto; deja el equipo como lo dejas siempre (misma red, sin modo avión salvo que así duerma siempre).",
		"No lo uses durante al menos 6 horas, idealmente toda la noche.",
		"Al despertar, antes de abrir apps, anota hora y nivel.",
		"Pásame las dos lecturas: sano es perder 0,3–1 %/h; más de 2 %/h en reposo es señal de algo despertando el equipo.",
		"Si la tapa o la pantalla están levantadas o el equipo se balancea sobre la mesa, no hagas la prueba: puede ser batería hinchada y toca técnico primero.",
	}
}

// EvaluarNoche diagnostica solo el par inicio/fin de la prueba.
func EvaluarNoche(inicio, fin Muestra) *InformeBateria {
	inicio.PantallaEncendida = false
	inicio.Cargando = false
	fin.PantallaEncendida = false
	fin.Cargando = false
	return DiagnosticarBateria([]Muestra{inicio, fin})
}

// saludPorCodigo traduce el código de salud de dumpsys battery.
var saludPorCodigo = map[int]string{
	1: "unknown", 2: "good", 3: "overheat", 4: "dead",
	5: "over_voltage", 6: "unspecified_failure", 7: "cold",
}

// ParsearDumpsysBattery convierte la salida de `adb shell dumpsys
// battery` en una Muestra. La pantalla y la hinchazón no salen de ahí:
// las aporta quien observa el equipo.
func ParsearDumpsysBattery(salida string, en time.Time, pantallaEncendida, hinchada bool) (Muestra, error) {
	m := Muestra{En: en, PantallaEncendida: pantallaEncendida, Hinchada: hinchada, Nivel: -1}
	for _, linea := range strings.Split(salida, "\n") {
		clave, valor, ok := strings.Cut(strings.TrimSpace(linea), ":")
		if !ok {
			continue
		}
		valor = strings.TrimSpace(valor)
		switch strings.TrimSpace(clave) {
		case "level":
			if n, err := strconv.Atoi(valor); err == nil {
				m.Nivel = n
			}
		case "temperature": // décimas de °C
			if n, err := strconv.Atoi(valor); err == nil {
				m.TempC = float64(n) / 10
			}
		case "voltage": // mV
			if n, err := strconv.Atoi(valor); err == nil {
				m.VoltajeMV = n
			}
		case "status": // 2 = cargando, 5 = llena
			if n, err := strconv.Atoi(valor); err == nil && (n == 2 || n == 5) {
				m.Cargando = true
			}
		case "AC powered", "USB powered", "Wireless powered":
			if valor == "true" {
				m.Cargando = true
			}
		case "health":
			if n, err := strconv.Atoi(valor); err == nil {
				m.Salud = saludPorCodigo[n]
			}
		}
	}
	if m.Nivel < 0 || m.Nivel > 100 {
		return m, fmt.Errorf("debloat: dumpsys battery sin nivel válido (¿salida completa?)")
	}
	return m, nil
}
