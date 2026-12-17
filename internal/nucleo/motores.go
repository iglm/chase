package nucleo

// Ideas 2/4/6/28: núcleos intercambiables. Ningún motor ni hardware se
// inventa: sin adaptador registrado y verificado, error declarado.

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

// --- Idea 2: STT intercambiable ---
type Transcriptor interface {
	Nombre() string
	Transcribir(ctx context.Context, audio []byte, idioma string) (string, error)
}
type InfoMotor struct {
	Nombre     string
	Idiomas    []string
	Offline    bool
	RAMMinMB   int
	SHA256     string // huella del modelo/binario verificada al registrar
	Verificado bool   // verificado en equipo real; false = no se elige solo
}
type RegistroSTT struct {
	motores map[string]Transcriptor
	info    map[string]InfoMotor
}

func NuevoRegistroSTT() *RegistroSTT {
	return &RegistroSTT{map[string]Transcriptor{}, map[string]InfoMotor{}}
}
func (r *RegistroSTT) Registrar(m Transcriptor, info InfoMotor) error {
	if m == nil || info.Nombre == "" || len(info.SHA256) != 64 {
		return errors.New("motor sin nombre o sin sha256 del modelo")
	}
	r.motores[info.Nombre] = m
	r.info[info.Nombre] = info
	return nil
}

// Elegir prefiere offline verificado que quepa en RAM; si no hay, lo dice.
func (r *RegistroSTT) Elegir(idioma string, ramMB int, soloOffline bool) (Transcriptor, InfoMotor, error) {
	var candidatos []InfoMotor
	for _, in := range r.info {
		if !in.Verificado || in.RAMMinMB > ramMB || (soloOffline && !in.Offline) {
			continue
		}
		ok := len(in.Idiomas) == 0
		for _, l := range in.Idiomas {
			if l == idioma {
				ok = true
			}
		}
		if ok {
			candidatos = append(candidatos, in)
		}
	}
	if len(candidatos) == 0 {
		return nil, InfoMotor{}, errors.New("sin motor STT verificado para idioma/RAM pedidos (no se inventa motor)")
	}
	sort.Slice(candidatos, func(i, j int) bool {
		if candidatos[i].Offline != candidatos[j].Offline {
			return candidatos[i].Offline
		}
		return candidatos[i].RAMMinMB < candidatos[j].RAMMinMB
	})
	c := candidatos[0]
	return r.motores[c.Nombre], c, nil
}

// --- Idea 4: TTS intercambiable ---
type Sintetizador interface {
	Nombre() string
	Sintetizar(ctx context.Context, texto, voz string) ([]byte, error)
}
type RegistroTTS struct {
	motores map[string]Sintetizador
	info    map[string]InfoMotor
}

func NuevoRegistroTTS() *RegistroTTS {
	return &RegistroTTS{map[string]Sintetizador{}, map[string]InfoMotor{}}
}
func (r *RegistroTTS) Registrar(m Sintetizador, info InfoMotor) error {
	if m == nil || info.Nombre == "" || len(info.SHA256) != 64 {
		return errors.New("motor TTS sin nombre o sin sha256")
	}
	r.motores[info.Nombre] = m
	r.info[info.Nombre] = info
	return nil
}
func (r *RegistroTTS) Elegir(idioma string, ramMB int) (Sintetizador, InfoMotor, error) {
	stt := &RegistroSTT{info: r.info} // misma regla de elección
	_, info, err := stt.Elegir(idioma, ramMB, false)
	if err != nil {
		return nil, InfoMotor{}, errors.New("sin motor TTS verificado (no se inventa motor)")
	}
	return r.motores[info.Nombre], info, nil
}

// TrocearTTS parte por frases sin cortar palabras; maxRunes por trozo.
func TrocearTTS(texto string, maxRunes int) []string {
	if maxRunes <= 0 {
		maxRunes = 240
	}
	var trozos []string
	actual := ""
	for _, frase := range strings.FieldsFunc(texto, func(r rune) bool { return r == '\n' }) {
		for _, parte := range strings.SplitAfter(frase, ". ") {
			if len([]rune(actual))+len([]rune(parte)) > maxRunes && actual != "" {
				trozos = append(trozos, strings.TrimSpace(actual))
				actual = ""
			}
			actual += parte
		}
	}
	if strings.TrimSpace(actual) != "" {
		trozos = append(trozos, strings.TrimSpace(actual))
	}
	return trozos
}

// --- Idea 6: banco etiquetado de sonidos (formato, no clasificador) ---
type MuestraSonido struct {
	ID         string    `json:"id"`
	Etiqueta   string    `json:"etiqueta"` // p.ej. lluvia, motor, ave
	Fuente     string    `json:"fuente"`   // procedencia obligatoria
	Consentido bool      `json:"consentido"`
	SHA256     string    `json:"sha256"`
	Features   []float64 `json:"features"`
}
type BancoSonidos struct {
	Muestras []MuestraSonido `json:"muestras"`
}

// ValidarBanco: procedencia, consentimiento, sin duplicados, mínimo por clase.
func ValidarBanco(b BancoSonidos, minPorClase int) []string {
	var errs []string
	porClase := map[string]int{}
	vistos := map[string]bool{}
	dim := -1
	for _, m := range b.Muestras {
		if m.Etiqueta == "" || m.Fuente == "" || !m.Consentido || len(m.SHA256) != 64 {
			errs = append(errs, "muestra incompleta o sin consentimiento: "+m.ID)
		}
		if vistos[m.SHA256] {
			errs = append(errs, "duplicada por sha256: "+m.ID)
		}
		vistos[m.SHA256] = true
		if dim == -1 {
			dim = len(m.Features)
		} else if len(m.Features) != dim {
			errs = append(errs, "dimensión de features distinta: "+m.ID)
		}
		porClase[m.Etiqueta]++
	}
	for clase, n := range porClase {
		if n < minPorClase {
			errs = append(errs, fmt.Sprintf("clase %s con %d < %d muestras", clase, n, minPorClase))
		}
	}
	sort.Strings(errs)
	return errs
}

// PartirBanco: train/test estratificado y determinista (orden por ID).
func PartirBanco(b BancoSonidos, fraccionTest float64) (train, test BancoSonidos) {
	porClase := map[string][]MuestraSonido{}
	for _, m := range b.Muestras {
		porClase[m.Etiqueta] = append(porClase[m.Etiqueta], m)
	}
	for _, lista := range porClase {
		sort.Slice(lista, func(i, j int) bool { return lista[i].ID < lista[j].ID })
		nTest := int(math.Round(float64(len(lista)) * fraccionTest))
		test.Muestras = append(test.Muestras, lista[:nTest]...)
		train.Muestras = append(train.Muestras, lista[nTest:]...)
	}
	return train, test
}

// Metricas de un clasificador externo: exactitud y confusión, sin inventarlo.
func Metricas(reales, predichas []string) (exactitud float64, confusion map[string]map[string]int, err error) {
	if len(reales) == 0 || len(reales) != len(predichas) {
		return 0, nil, errors.New("listas vacías o de distinto tamaño")
	}
	confusion = map[string]map[string]int{}
	aciertos := 0
	for i := range reales {
		if confusion[reales[i]] == nil {
			confusion[reales[i]] = map[string]int{}
		}
		confusion[reales[i]][predichas[i]]++
		if reales[i] == predichas[i] {
			aciertos++
		}
	}
	return float64(aciertos) / float64(len(reales)), confusion, nil
}

// --- Idea 28: importación de dron + conteo por interfaz ---
type PuntoVuelo struct {
	Tiempo  time.Time `json:"tiempo"`
	Lat     float64   `json:"lat"`
	Lon     float64   `json:"lon"`
	AltM    float64   `json:"alt_m"`
	Foto    string    `json:"foto,omitempty"`
}
type Vuelo struct {
	Fuente string       `json:"fuente"` // archivo/dron declarado por quien importa
	Puntos []PuntoVuelo `json:"puntos"`
}

// ImportarVueloCSV: columnas tiempo(RFC3339),lat,lon,alt_m[,foto].
func ImportarVueloCSV(fuente, contenido string) (Vuelo, error) {
	r := csv.NewReader(strings.NewReader(contenido))
	filas, err := r.ReadAll()
	if err != nil || len(filas) < 2 {
		return Vuelo{}, errors.New("CSV de vuelo vacío o ilegible")
	}
	v := Vuelo{Fuente: fuente}
	for i, f := range filas[1:] {
		if len(f) < 4 {
			return Vuelo{}, fmt.Errorf("fila %d incompleta", i+2)
		}
		t, e1 := time.Parse(time.RFC3339, strings.TrimSpace(f[0]))
		lat, e2 := strconv.ParseFloat(strings.TrimSpace(f[1]), 64)
		lon, e3 := strconv.ParseFloat(strings.TrimSpace(f[2]), 64)
		alt, e4 := strconv.ParseFloat(strings.TrimSpace(f[3]), 64)
		if e1 != nil || e2 != nil || e3 != nil || e4 != nil ||
			lat < -90 || lat > 90 || lon < -180 || lon > 180 {
			return Vuelo{}, fmt.Errorf("fila %d inválida", i+2)
		}
		p := PuntoVuelo{Tiempo: t, Lat: lat, Lon: lon, AltM: alt}
		if len(f) > 4 {
			p.Foto = strings.TrimSpace(f[4])
		}
		v.Puntos = append(v.Puntos, p)
	}
	return v, nil
}

func ImportarVueloJSON(fuente string, raw []byte) (Vuelo, error) {
	var v Vuelo
	if err := json.Unmarshal(raw, &v); err != nil {
		return Vuelo{}, err
	}
	if len(v.Puntos) == 0 {
		return Vuelo{}, errors.New("vuelo sin puntos")
	}
	v.Fuente = fuente
	return v, nil
}

// Deteccion: la aporta un detector externo o conteo manual; nunca se inventa.
type Deteccion struct {
	Clase string  `json:"clase"`
	Lat   float64 `json:"lat"`
	Lon   float64 `json:"lon"`
	Foto  string  `json:"foto"`
}
type Contador interface {
	Contar(v Vuelo) ([]Deteccion, error)
}

// ContadorManual: conteo humano declarado, útil sin visión automática.
type ContadorManual struct{ Detecciones []Deteccion }

func (c ContadorManual) Contar(v Vuelo) ([]Deteccion, error) {
	if len(v.Puntos) == 0 {
		return nil, errors.New("sin vuelo importado")
	}
	return c.Detecciones, nil
}

// ResumenConteo deduplica detecciones cercanas (misma planta en 2 fotos).
func ResumenConteo(dets []Deteccion, radioM float64) map[string]int {
	var aceptadas []Deteccion
	for _, d := range dets {
		dup := false
		for _, a := range aceptadas {
			if a.Clase == d.Clase && distanciaM(a.Lat, a.Lon, d.Lat, d.Lon) <= radioM {
				dup = true
			}
		}
		if !dup {
			aceptadas = append(aceptadas, d)
		}
	}
	out := map[string]int{}
	for _, a := range aceptadas {
		out[a.Clase]++
	}
	return out
}

func distanciaM(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371000.0
	p1, p2 := lat1*math.Pi/180, lat2*math.Pi/180
	dp, dl := (lat2-lat1)*math.Pi/180, (lon2-lon1)*math.Pi/180
	a := math.Sin(dp/2)*math.Sin(dp/2) + math.Cos(p1)*math.Cos(p2)*math.Sin(dl/2)*math.Sin(dl/2)
	return 2 * R * math.Asin(math.Sqrt(a))
}
