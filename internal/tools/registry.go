package tools

// Registro único de herramientas (frente 5, PDF de sugerencias
// 2026-12-17): cada herramienta declara en un solo lugar sus
// slots, precondiciones, equivalencias, costo y riesgo, con su
// corpus dorado positivo y negativo. El registro se construye
// desde Catalog() —la única lista— de modo que ninguna
// herramienta puede existir fuera del registro ni declararse
// dos veces: ValidateRegistry lo exige y el corpus dorado corre
// en CI (registry_test.go), así ningún caso cambia de ruta en
// silencio.
//
// Las herramientas del núcleo traen slots y precondiciones
// explícitos (specOverrides) y solo ellas pueden declararse
// seguras (safe: riesgo bajo e idempotente). El resto hereda
// defaults CONSERVADORES: riesgo medio y NO idempotente hasta
// que alguien declare su ficha — una herramienta sin ficha no
// se presume inocua ni repetible sin efectos. El positivo
// dorado son los ejemplos
// del catálogo, que Try debe reclamar siempre; el negativo es
// una mención conversacional sin slots, que Try no debe
// secuestrar.

import (
	"fmt"
	"strings"
	"sync"
)

// Risk clasifica el daño posible si la herramienta se dispara
// mal. Consecuente = efecto externo o irreversible: esas nunca
// entran al enjambre ni al fallback sin palabra del dueño.
type Risk string

const (
	RiskLow           Risk = "bajo"
	RiskMedium        Risk = "medio"
	RiskHigh          Risk = "alto"
	RiskConsequential Risk = "consecuente"
)

func (r Risk) Valid() bool {
	switch r {
	case RiskLow, RiskMedium, RiskHigh, RiskConsequential:
		return true
	}
	return false
}

// Slot es un dato que la herramienta necesita. Si falta un slot
// requerido se pide solo ese y se conservan los demás; nunca se
// despliega enjambre sobre un pedido incompleto.
type Slot struct {
	Name        string
	Kind        string // numero | texto | fecha | unidad | archivo | lista
	Required    bool
	Description string
}

// Spec es la ficha única de una herramienta en el registro.
type Spec struct {
	Name          string
	Aliases       []string
	Description   string
	Slots         []Slot
	Preconditions []string
	Equivalents   []string // equivalencias de unidades/términos que aplica
	CostTokens    int
	NeedsNetwork  bool
	Risk          Risk
	Idempotent    bool     // repetirla no duplica efectos ni cobros
	Positive      []string // corpus dorado: Try debe reclamarlos
	Negative      []string // corpus dorado: Try no debe secuestrarlos
	// Ficha de efecto externo (Frente B): declara si la
	// herramienta produce un efecto fuera de la máquina y cómo
	// se protege. Sin declarar = lectura/cálculo local, fuera
	// del registro de efectos por declaración expresa.
	EfectoExterno bool
	ClaveNativa   bool // el destino deduplica por clave
	TieneSonda    bool // sonda de solo lectura disponible
	Irreversible  bool // no se puede deshacer
}

// ClasificacionSalida clasifica la ruta de salida de la
// herramienta para el acta de efectos: cubierta por el WAL o
// fuera declarado, y con qué protección.
func (s Spec) ClasificacionSalida() string {
	if !s.EfectoExterno {
		return "fuera: lectura/cálculo local sin efecto externo"
	}
	switch {
	case s.TieneSonda:
		return "cubierta: WAL de efectos + sonda de solo lectura"
	case s.ClaveNativa:
		return "cubierta: WAL de efectos + clave nativa del destino"
	case s.Irreversible:
		return "cubierta: WAL de efectos + confirmación exacta del dueño y cuarentena manual (sin sonda)"
	default:
		return "cubierta: WAL de efectos, incierto a cuarentena sin reintento ciego"
	}
}

// RequiredSlots devuelve los nombres de slots requeridos.
func (s Spec) RequiredSlots() []string {
	var out []string
	for _, sl := range s.Slots {
		if sl.Required {
			out = append(out, sl.Name)
		}
	}
	return out
}

// MissingSlots lista los slots requeridos ausentes en provided
// (claves = nombre de slot). Vacío = pedido completo.
func (s Spec) MissingSlots(provided map[string]string) []string {
	var out []string
	for _, sl := range s.Slots {
		if sl.Required && strings.TrimSpace(provided[sl.Name]) == "" {
			out = append(out, sl.Name)
		}
	}
	return out
}

type specOverride struct {
	slots         []Slot
	preconditions []string
	equivalents   []string
	risk          Risk
	needsNetwork  bool
	notIdempotent bool
	// safe declara explícitamente riesgo bajo + idempotente
	// (cálculo/texto puro local). Sin safe ni risk, manda el
	// default conservador: riesgo medio, no idempotente.
	safe     bool
	negative []string
	// ficha de efecto externo (Frente B)
	efectoExterno bool
	claveNativa   bool
	tieneSonda    bool
	irreversible  bool
}

func req(name, kind, desc string) Slot {
	return Slot{Name: name, Kind: kind, Required: true, Description: desc}
}
func opt(name, kind, desc string) Slot {
	return Slot{Name: name, Kind: kind, Required: false, Description: desc}
}

var specOverrides = map[string]specOverride{
	"calculadora": {
		safe:          true,
		slots:         []Slot{req("expresion", "numero", "expresión aritmética completa")},
		preconditions: []string{"expresión válida sin variables", "divisor distinto de cero"},
		negative:      []string{"cuánto es el café de la finca este año"},
	},
	"conversiones": {
		safe:          true,
		slots:         []Slot{req("cantidad", "numero", "cantidad a convertir"), req("unidad_origen", "unidad", "unidad de la cantidad"), req("unidad_destino", "unidad", "unidad pedida")},
		preconditions: []string{"ambas unidades de la misma magnitud y conocidas"},
		equivalents:   []string{"arroba = 12,5 kg", "carga de café = 125 kg", "fanegada = 6.400 m²", "hectárea = 10.000 m²"},
		negative:      []string{"convierte la finca a café orgánico"},
	},
	"fechas": {
		safe:          true,
		slots:         []Slot{req("fecha", "fecha", "fecha o par de fechas"), opt("dias", "numero", "días a sumar/restar")},
		preconditions: []string{"fecha válida en formato reconocible"},
		negative:      []string{"qué día tan bonito hace en la finca"},
	},
	"porcentaje": {
		safe:          true,
		slots:         []Slot{req("porcentaje", "numero", "tanto por ciento"), req("cantidad", "numero", "base del cálculo")},
		preconditions: []string{"base distinta de cero al pedir qué porcentaje es una parte"},
		negative:      []string{"qué porcentaje de la finca está en café"},
	},
	"interes-simple": {
		safe:          true,
		slots:         []Slot{req("capital", "numero", "capital inicial"), req("tasa_anual", "numero", "tasa anual %"), req("plazo", "numero", "plazo en años o meses")},
		preconditions: []string{"capital, tasa y plazo presentes; sin ellos no se inventa ninguno"},
		negative:      []string{"el interés por el café simple de la vereda"},
	},
	"interes-compuesto": {
		safe:          true,
		slots:         []Slot{req("capital", "numero", "capital inicial"), req("tasa_anual", "numero", "tasa anual %"), req("plazo", "numero", "plazo en años o meses")},
		preconditions: []string{"capital, tasa y plazo presentes; sin ellos no se inventa ninguno"},
		negative:      []string{"qué opinas del interés compuesto de los bancos"},
	},
	"densidad-siembra": {
		safe:          true,
		slots:         []Slot{req("distancia_surcos", "numero", "distancia entre surcos en m"), req("distancia_plantas", "numero", "distancia entre plantas en m")},
		preconditions: []string{"distancias positivas"},
		equivalents:   []string{"tresbolillo = 1,1547 × cuadro"},
		negative:      []string{"la densidad de siembra de la vereda es alta"},
	},
	"dosis-fertilizante": {
		safe:          true,
		slots:         []Slot{req("dosis_kg_ha", "numero", "dosis en kg/ha"), opt("area_ha", "numero", "área en hectáreas"), opt("densidad", "numero", "plantas por hectárea")},
		preconditions: []string{"dosis presente y área o densidad para llevarla a totales/gramos por planta"},
		equivalents:   []string{"bulto = 50 kg salvo que se diga otro peso"},
		negative:      []string{"la dosis de fertilizante de la finca vecina"},
	},
	"regla-de-tres": {
		safe:          true,
		slots:         []Slot{req("a", "numero", "primer término"), req("b", "numero", "equivalente de a"), req("c", "numero", "término a resolver")},
		preconditions: []string{"a distinto de cero", "proporción directa declarada"},
		negative:      []string{"qué opinas de la regla de tres en la escuela"},
	},
	"promedio": {
		safe:          true,
		slots:         []Slot{req("valores", "lista", "lista de números")},
		preconditions: []string{"al menos un valor numérico"},
		negative:      []string{"en promedio la finca produce bien"},
	},
	"texto": {
		safe:          true,
		slots:         []Slot{req("texto", "texto", "texto a transformar/contar")},
		preconditions: []string{"texto presente tras el comando"},
		negative:      []string{"qué opinas de contar palabras en un poema"},
	},
	"hash-sha256": {
		safe:          true,
		slots:         []Slot{req("texto", "texto", "texto a resumir")},
		preconditions: []string{"texto presente; el punto final es contenido"},
		negative:      []string{"el hash de la conversación de ayer"},
	},
	"uuid": {
		slots:         []Slot{opt("cantidad", "numero", "cuántos generar")},
		preconditions: []string{"ninguna: genera con crypto/rand"},
		notIdempotent: true,
		negative:      []string{"el uuid de la finca de mi vecino"},
	},
	"contrasena": {
		slots:         []Slot{opt("longitud", "numero", "largo entre 8 y 128")},
		preconditions: []string{"largo dentro de 8–128", "nunca se registra ni se repite en logs"},
		risk:          RiskMedium,
		notIdempotent: true,
		negative:      []string{"la contraseña del wifi de la finca"},
	},
	"json": {
		safe:          true,
		slots:         []Slot{req("json", "texto", "documento JSON")},
		preconditions: []string{"JSON presente tras el comando"},
		negative:      []string{"el json de la cosecha pasada"},
	},
	"base64": {
		safe:          true,
		slots:         []Slot{req("texto", "texto", "texto a codificar o decodificar"), req("direccion", "texto", "codifica o decodifica")},
		preconditions: []string{"dirección explícita; al decodificar, alfabeto Base64 válido"},
		negative:      []string{"el base64 de la foto de la finca"},
	},
	"url": {
		safe:          true,
		slots:         []Slot{req("texto", "texto", "texto a codificar o decodificar"), req("direccion", "texto", "encode o decode")},
		preconditions: []string{"dirección explícita"},
		negative:      []string{"la url de la página de la finca"},
	},
	"encadenamiento-multi-paso": {
		slots:         []Slot{req("datos", "lista", "todos los datos del problema compuesto")},
		preconditions: []string{"solo reclama si TODOS los datos están presentes; incompleto no se encadena a medias"},
		negative:      []string{"el crédito de la finca y la regresión del clima"},
	},
	"red-diagnostico": {
		slots:         []Slot{req("url", "texto", "URL http/https a verificar")},
		preconditions: []string{"URL pública; bloqueo anti-SSRF a redes privadas", "con red: no corre offline"},
		risk:          RiskMedium,
		needsNetwork:  true,
		negative:      []string{"el diagnóstico de red de la vereda"},
	},
	"inspeccion-archivo": {
		slots:         []Slot{req("ruta", "archivo", "archivo dentro de la carpeta autorizada"), req("carpeta_autorizada", "archivo", "raíz permitida")},
		preconditions: []string{"ruta dentro de la carpeta autorizada; fuera se deniega", "solo lectura"},
		risk:          RiskMedium,
		negative:      []string{"la inspección del archivo de la cosecha"},
	},
	"catalogo-maestro-120": {
		slots:         []Slot{req("nombre", "texto", "nombre explícito de la herramienta"), req("datos", "texto", "datos tras «nombre:»")},
		preconditions: []string{"despacho solo por nombre explícito; sin nombre no secuestra"},
		negative:      []string{"el catálogo maestro de la finca"},
	},
	"chase-negocios": {
		safe:          true,
		slots:         []Slot{req("datos", "lista", "cifras del cálculo de negocio")},
		preconditions: []string{"dato ausente o división por cero = sin_dato declarado, nunca inventado"},
		negative:      []string{"qué opinas del valor ganado en los proyectos"},
	},
	"chase-trading-analitico-paper": {
		slots:         []Slot{req("serie", "lista", "precios o datos que carga el usuario")},
		preconditions: []string{"solo análisis/paper: cero dinero real, cero promesas", "sin scraping ni eventos inventados"},
		risk:          RiskMedium,
		negative:      []string{"qué opinas de la correlación entre lluvia y cosecha"},
	},
	// Estas cuatro reclaman por el solo nombre con un aviso de
	// datos faltantes; su negativo dorado evita el nombre y
	// prueba la mención conversacional del tema.
	"estadistica-serie": {
		negative: []string{"qué opinas de la estadística de la cosecha"},
	},
	"legibilidad-texto": {
		negative: []string{"qué opinas de la legibilidad de mi letra"},
	},
	"extraer-patrones": {
		negative: []string{"qué opinas de extraer patrones del tejido"},
	},
	"estimacion-pert": {
		negative: []string{"qué opinas de la estimación del viaje"},
	},
	"gestion": {
		slots:         []Slot{req("orden", "texto", "verbo explícito con monto o referencia completa: vendí/compré/me deben/debo/cobré/pagué/balance/ficha")},
		preconditions: []string{"solo reclama verbos explícitos; charla sobre plata es conversación", "datos locales por usuario; respaldo con ruta fijada por el adaptador, nunca por el argumento", "sin borrado ni edición de movimientos: un error se corrige con movimiento contrario declarado"},
		risk:          RiskMedium,
		negative:      []string{"qué opinas de la contabilidad de la finca", "la plata del café me tiene pensando", "y eso del balance, ¿cómo lo ves?"},
	},
	"ciencia-datos": {
		safe:          true,
		slots:         []Slot{req("datos", "lista", "grupos o pares fecha=valor completos tras «ciencia-datos:»"), opt("prueba", "texto", "t, anova, chi-cuadrado, regresión, serie, caja o lote")},
		preconditions: []string{"solo reclama el prefijo explícito con datos completos; charla sobre estadística es conversación", "listas y archivos acotados en el cableado; resumen nunca volcado"},
		negative:      []string{"qué opinas de la estadística en la agronomía", "la prueba t de la cosecha pasada me dejó pensando", "y eso de la estacionalidad, ¿cómo lo ves?"},
	},
}

// registryCache se construye una vez (0.38): el registro es dato
// inmutable del programa; reconstruirlo entero para buscar una
// Spec era basura repetida en procesos longevos.
var (
	registryOnce  sync.Once
	registryCache []Spec
	registryIndex map[string]int // fold(nombre|alias) -> posición
)

func buildRegistryOnce() {
	registryCache = buildRegistry()
	registryIndex = make(map[string]int, len(registryCache)*2)
	for i, sp := range registryCache {
		if _, dup := registryIndex[fold(sp.Name)]; !dup {
			registryIndex[fold(sp.Name)] = i
		}
		for _, a := range sp.Aliases {
			if _, dup := registryIndex[fold(a)]; !dup {
				registryIndex[fold(a)] = i
			}
		}
	}
}

// Registry devuelve el registro único: una Spec por herramienta
// del catálogo, en orden de catálogo, construido una vez y
// cacheado; cada llamada devuelve copia con slices propias. Es
// la fuente para slots/precondiciones/costo/riesgo de cualquier
// compuerta (router, enjambre, fallback).
func Registry() []Spec {
	registryOnce.Do(buildRegistryOnce)
	out := make([]Spec, len(registryCache))
	for i, sp := range registryCache {
		sp.Aliases = append([]string(nil), sp.Aliases...)
		sp.Slots = append([]Slot(nil), sp.Slots...)
		sp.Preconditions = append([]string(nil), sp.Preconditions...)
		sp.Equivalents = append([]string(nil), sp.Equivalents...)
		sp.Positive = append([]string(nil), sp.Positive...)
		sp.Negative = append([]string(nil), sp.Negative...)
		out[i] = sp
	}
	return out
}

func buildRegistry() []Spec {
	cat := Catalog()
	out := make([]Spec, 0, len(cat))
	for _, t := range cat {
		s := Spec{
			Name:        t.Name,
			Aliases:     append([]string(nil), t.Aliases...),
			Description: t.Description,
			Slots: []Slot{req("entrada", "texto",
				"entrada completa de la herramienta según su ejemplo")},
			Preconditions: []string{
				"slots completos: si falta un dato se pide solo ese",
				"entrada de chat (≤8000 caracteres); documentos grandes van a su paquete",
			},
			CostTokens:   t.CostTokens,
			NeedsNetwork: t.NeedsNetwork,
			// Defaults conservadores: sin ficha explícita no se
			// presume riesgo bajo ni idempotencia.
			Risk:       RiskMedium,
			Idempotent: false,
			Positive:   append([]string(nil), t.Examples...),
			Negative:   []string{"qué opinas de " + t.Name + " en la finca y del clima de mañana"},
		}
		if ov, ok := specOverrides[t.Name]; ok {
			if ov.safe {
				s.Risk = RiskLow
				s.Idempotent = true
			}
			if len(ov.slots) > 0 {
				s.Slots = ov.slots
			}
			if len(ov.preconditions) > 0 {
				s.Preconditions = ov.preconditions
			}
			if len(ov.equivalents) > 0 {
				s.Equivalents = ov.equivalents
			}
			if ov.risk != "" {
				s.Risk = ov.risk
			}
			if ov.needsNetwork {
				s.NeedsNetwork = true
			}
			if ov.notIdempotent {
				s.Idempotent = false
			}
			if len(ov.negative) > 0 {
				s.Negative = ov.negative
			}
			s.EfectoExterno = ov.efectoExterno
			s.ClaveNativa = ov.claveNativa
			s.TieneSonda = ov.tieneSonda
			s.Irreversible = ov.irreversible
		}
		if _, declared := specOverrides[t.Name]; !declared {
			s.Preconditions = append(s.Preconditions,
				"sin ficha explícita: defaults conservadores (riesgo medio, no idempotente) hasta declarar slots/riesgo propios")
		}
		if !s.NeedsNetwork {
			s.Preconditions = append(s.Preconditions, "sin red: corre offline a 0 tokens")
		}
		out = append(out, s)
	}
	return out
}

// RegistrySpec busca por nombre o alias (sin acentos ni
// mayúsculas). ok=false si no está en el registro único.
func RegistrySpec(name string) (Spec, bool) {
	registryOnce.Do(buildRegistryOnce)
	if i, ok := registryIndex[fold(strings.TrimSpace(name))]; ok {
		sp := registryCache[i]
		sp.Aliases = append([]string(nil), sp.Aliases...)
		sp.Slots = append([]Slot(nil), sp.Slots...)
		sp.Preconditions = append([]string(nil), sp.Preconditions...)
		sp.Equivalents = append([]string(nil), sp.Equivalents...)
		sp.Positive = append([]string(nil), sp.Positive...)
		sp.Negative = append([]string(nil), sp.Negative...)
		return sp, true
	}
	return Spec{}, false
}

// ValidateRegistry exige el contrato del registro único:
// nombres únicos, slots con al menos uno requerido (salvo
// generadores sin entrada, que declaran su slot opcional),
// precondiciones, riesgo válido, costo no negativo y corpus
// dorado positivo y negativo por herramienta.
func ValidateRegistry(specs []Spec) error {
	if len(specs) == 0 {
		return fmt.Errorf("registro vacío")
	}
	seen := map[string]bool{}
	for _, s := range specs {
		if strings.TrimSpace(s.Name) == "" {
			return fmt.Errorf("herramienta sin nombre en el registro")
		}
		if seen[s.Name] {
			return fmt.Errorf("herramienta duplicada en el registro: %s", s.Name)
		}
		seen[s.Name] = true
		if len(s.Slots) == 0 {
			return fmt.Errorf("%s: sin slots declarados", s.Name)
		}
		slotSeen := map[string]bool{}
		for _, sl := range s.Slots {
			if sl.Name == "" || sl.Kind == "" {
				return fmt.Errorf("%s: slot sin nombre o tipo", s.Name)
			}
			if slotSeen[sl.Name] {
				return fmt.Errorf("%s: slot duplicado %s", s.Name, sl.Name)
			}
			slotSeen[sl.Name] = true
		}
		if len(s.Preconditions) == 0 {
			return fmt.Errorf("%s: sin precondiciones", s.Name)
		}
		if !s.Risk.Valid() {
			return fmt.Errorf("%s: riesgo inválido %q", s.Name, s.Risk)
		}
		if s.CostTokens < 0 {
			return fmt.Errorf("%s: costo negativo", s.Name)
		}
		if s.NeedsNetwork && s.Risk == RiskLow {
			return fmt.Errorf("%s: con red no puede declararse riesgo bajo", s.Name)
		}
		if s.Risk == RiskConsequential && s.Idempotent {
			return fmt.Errorf("%s: consecuente no puede declararse idempotente sin más", s.Name)
		}
		if s.Irreversible && !s.EfectoExterno {
			return fmt.Errorf("%s: irreversible sin efecto externo declarado, ficha incoherente", s.Name)
		}
		if s.EfectoExterno && s.Irreversible && !s.TieneSonda && s.Risk != RiskConsequential {
			// Irreversible sin sonda no corre en automático: la
			// ficha debe marcarla consecuente (palabra del dueño).
			return fmt.Errorf("%s: irreversible sin sonda debe declararse consecuente (confirmación exacta y cuarentena manual)", s.Name)
		}
		if s.EfectoExterno && s.Idempotent && !s.ClaveNativa && !s.TieneSonda {
			return fmt.Errorf("%s: efecto externo idempotente sin clave nativa ni sonda es una afirmación sin respaldo", s.Name)
		}
		if len(s.Positive) == 0 || len(s.Negative) == 0 {
			return fmt.Errorf("%s: corpus dorado incompleto (positivo %d, negativo %d)",
				s.Name, len(s.Positive), len(s.Negative))
		}
		for _, eq := range s.Equivalents {
			if strings.TrimSpace(eq) == "" {
				return fmt.Errorf("%s: equivalencia vacía", s.Name)
			}
		}
	}
	return nil
}
