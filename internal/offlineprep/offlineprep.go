// Package offlineprep es el frente 6 del PDF de sugerencias
// (2026-12-17): «prepárame para offline» termina en un
// manifiesto verificable —modelo que cabe en la RAM real,
// espacio libre declarado antes de bajar, huella del propio
// manifiesto— y una autoprueba en modo avión simulado con 5
// tareas típicas resueltas solo con herramientas locales.
// Incluye la cola offline idempotente (huella por elemento:
// reconectar o reintentar no duplica registros) y los sensores
// de campo con mediana de ventana y rechazo declarado de
// lecturas imposibles.
//
// Nada aquí descarga ni toca la red: preparar es verificar y
// declarar; bajar el modelo sigue siendo orden expresa del
// dueño por la ruta de localmodel.
package offlineprep

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/localmodel"
)

// Check es una verificación del manifiesto con su detalle en
// lenguaje llano: lo que falta se dice exactamente, no se
// maquilla.
type Check struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}

// Manifest es el manifiesto offline verificable. Fingerprint es
// el SHA-256 del manifiesto canónico sin la huella: alterarlo
// sin recalcularla lo invalida (Verify).
type Manifest struct {
	Version           int     `json:"version"`
	GeneratedUnix     int64   `json:"generated_unix"`
	ModelID           string  `json:"model_id"`
	ModelName         string  `json:"model_name"`
	ModelFile         string  `json:"model_file"`
	ModelBytes        int64   `json:"model_bytes"`
	ModelPresentBytes int64   `json:"model_present_bytes"`
	RAMGB             float64 `json:"ram_gb"`
	MinRAMGB          float64 `json:"min_ram_gb"`
	PeakRAMMB         int     `json:"peak_ram_mb"`
	DiskFreeBytes     int64   `json:"disk_free_bytes"`
	DiskFreeKnown     bool    `json:"disk_free_known"`
	SpaceNeededBytes  int64   `json:"space_needed_bytes"`
	SelfTestPassed    int     `json:"self_test_passed"`
	SelfTestTotal     int     `json:"self_test_total"`
	Checks            []Check `json:"checks"`
	Fingerprint       string  `json:"fingerprint"`
}

// Input reúne lo medido en el equipo real. DiskFreeKnown=false
// declara espacio sin verificar en vez de inventarlo.
type Input struct {
	Model         localmodel.Model
	Hardware      localmodel.Hardware
	ModelPath     string // archivo del modelo si ya está en disco
	DiskFreeBytes int64
	DiskFreeKnown bool
	SelfTest      SelfTestResult
	Now           time.Time
	HeadroomBytes int64 // margen sobre el tamaño del modelo
}

const defaultHeadroom = 512 << 20 // 512 MiB para motor y trabajo

// BuildManifest calcula chequeos y huella. No descarga nada.
func BuildManifest(in Input) Manifest {
	now := in.Now
	if now.IsZero() {
		now = time.Now()
	}
	headroom := in.HeadroomBytes
	if headroom <= 0 {
		headroom = defaultHeadroom
	}
	m := Manifest{
		Version:          1,
		GeneratedUnix:    now.Unix(),
		ModelID:          in.Model.ID,
		ModelName:        in.Model.Name,
		ModelFile:        in.Model.File,
		ModelBytes:       in.Model.SizeBytes,
		RAMGB:            in.Hardware.RAMGB,
		MinRAMGB:         in.Model.MinRAMGB,
		PeakRAMMB:        in.Model.PeakRAMMB,
		DiskFreeBytes:    in.DiskFreeBytes,
		DiskFreeKnown:    in.DiskFreeKnown,
		SpaceNeededBytes: in.Model.SizeBytes + headroom,
		SelfTestPassed:   in.SelfTest.Passed,
		SelfTestTotal:    in.SelfTest.Total,
	}
	if in.ModelPath != "" {
		if st, err := os.Stat(in.ModelPath); err == nil {
			m.ModelPresentBytes = st.Size()
		}
	}
	// RAM real: el modelo recomendado cabe si la RAM detectada
	// alcanza su mínimo probado (misma tolerancia de Recommend)
	// y su pico medido deja aire al sistema.
	ramOK := in.Hardware.RAMGB > 0 && in.Hardware.RAMGB+0.3 >= in.Model.MinRAMGB
	ramDetail := fmt.Sprintf("RAM detectada %.1f GB; %s pide %.0f GB (pico medido %d MB)",
		in.Hardware.RAMGB, in.Model.Name, in.Model.MinRAMGB, in.Model.PeakRAMMB)
	if in.Hardware.RAMGB <= 0 {
		ramDetail = "RAM no detectada: no afirmo que el modelo quepa"
	}
	m.Checks = append(m.Checks, Check{Name: "modelo-en-ram", OK: ramOK, Detail: ramDetail})

	present := m.ModelPresentBytes >= in.Model.SizeBytes*9/10 && in.Model.SizeBytes > 0
	presentDetail := fmt.Sprintf("modelo en disco: %d de %d MB", m.ModelPresentBytes>>20, in.Model.SizeBytes>>20)
	if !present {
		presentDetail += " (aún no descargado completo)"
	}
	m.Checks = append(m.Checks, Check{Name: "modelo-en-disco", OK: present, Detail: presentDetail})

	diskOK := false
	diskDetail := ""
	switch {
	case !in.DiskFreeKnown:
		diskDetail = fmt.Sprintf("espacio libre sin verificar; se necesitan %d MB (modelo + margen)", m.SpaceNeededBytes>>20)
	case present:
		diskOK = true
		diskDetail = fmt.Sprintf("espacio libre %d MB; el modelo ya está en disco", in.DiskFreeBytes>>20)
	default:
		diskOK = in.DiskFreeBytes >= m.SpaceNeededBytes
		diskDetail = fmt.Sprintf("espacio libre %d MB; se necesitan %d MB (modelo + margen)",
			in.DiskFreeBytes>>20, m.SpaceNeededBytes>>20)
	}
	m.Checks = append(m.Checks, Check{Name: "espacio", OK: diskOK, Detail: diskDetail})

	stOK := in.SelfTest.Total == 5 && in.SelfTest.Passed == 5
	m.Checks = append(m.Checks, Check{Name: "autoprueba-offline", OK: stOK,
		Detail: fmt.Sprintf("modo avión simulado: %d/%d tareas típicas a 0 tokens", in.SelfTest.Passed, in.SelfTest.Total)})

	m.Fingerprint = m.computeFingerprint()
	return m
}

func (m Manifest) computeFingerprint() string {
	c := m
	c.Fingerprint = ""
	b, _ := json.Marshal(c)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// Verify recalcula la huella: un manifiesto alterado a mano no
// verifica.
func (m Manifest) Verify() error {
	if m.Fingerprint == "" || m.Fingerprint != m.computeFingerprint() {
		return fmt.Errorf("huella del manifiesto no verifica: fue alterado o está incompleto")
	}
	if m.Version != 1 || m.ModelID == "" || len(m.Checks) == 0 {
		return fmt.Errorf("manifiesto incompleto: versión/modelo/chequeos")
	}
	return nil
}

// Ready: listo para salir sin señal solo si la huella verifica
// y todos los chequeos pasan. Lo que falta va en Checks.
func (m Manifest) Ready() bool {
	if m.Verify() != nil {
		return false
	}
	for _, c := range m.Checks {
		if !c.OK {
			return false
		}
	}
	return true
}

// Missing lista en llano lo que falta para estar listo.
func (m Manifest) Missing() []string {
	var out []string
	for _, c := range m.Checks {
		if !c.OK {
			out = append(out, c.Name+": "+c.Detail)
		}
	}
	return out
}

// Render es el manifiesto en lenguaje del dueño.
func (m Manifest) Render() string {
	var b strings.Builder
	if m.Ready() {
		b.WriteString("✅ Manifiesto offline verificado: listo para campo sin señal.\n")
	} else {
		b.WriteString("🧾 Manifiesto offline (verificable): aún no listo; abajo va exactamente qué falta.\n")
	}
	fmt.Fprintf(&b, "• Modelo: %s (%d MB, en disco %d MB)\n", m.ModelName, m.ModelBytes>>20, m.ModelPresentBytes>>20)
	fmt.Fprintf(&b, "• RAM: %.1f GB detectados; el modelo pide %.0f GB (pico medido %d MB)\n", m.RAMGB, m.MinRAMGB, m.PeakRAMMB)
	if m.DiskFreeKnown {
		fmt.Fprintf(&b, "• Espacio: %d MB libres; necesarios %d MB (modelo + margen)\n", m.DiskFreeBytes>>20, m.SpaceNeededBytes>>20)
	} else {
		fmt.Fprintf(&b, "• Espacio: sin verificar; necesarios %d MB (modelo + margen)\n", m.SpaceNeededBytes>>20)
	}
	fmt.Fprintf(&b, "• Autoprueba modo avión simulado: %d/%d\n", m.SelfTestPassed, m.SelfTestTotal)
	for _, c := range m.Checks {
		mark := "✅"
		if !c.OK {
			mark = "❌"
		}
		fmt.Fprintf(&b, "  %s %s — %s\n", mark, c.Name, c.Detail)
	}
	fmt.Fprintf(&b, "• Huella del manifiesto: %s", m.Fingerprint)
	return b.String()
}

// Save escribe el manifiesto atómico (tmp + rename, 0600).
func (m Manifest) Save(path string) error {
	if err := m.Verify(); err != nil {
		return err
	}
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(path, append(b, '\n'))
}

// LoadManifest lee y verifica un manifiesto guardado.
func LoadManifest(path string) (Manifest, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Manifest{}, err
	}
	var m Manifest
	if err := json.Unmarshal(b, &m); err != nil {
		return Manifest{}, fmt.Errorf("manifiesto ilegible: %w", err)
	}
	if err := m.Verify(); err != nil {
		return Manifest{}, err
	}
	return m, nil
}

func writeAtomic(path string, b []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// --- Autoprueba en modo avión simulado ---

// SelfTestTask es una tarea típica de campo con su resultado
// conocido. El runner inyectado es la ruta local a 0 tokens
// (tools.Try en producción): sin red y sin modelo, como en
// modo avión.
type SelfTestTask struct {
	Name   string
	Prompt string
	Want   string // subcadena del resultado correcto
}

// DefaultSelfTestTasks: 5 tareas típicas con valores conocidos.
func DefaultSelfTestTasks() []SelfTestTask {
	return []SelfTestTask{
		{Name: "cálculo", Prompt: "cuánto es 2+2", Want: "4"},
		{Name: "conversión café", Prompt: "convierte 10 arrobas a kg", Want: "125"},
		{Name: "porcentaje", Prompt: "15% de 200", Want: "30"},
		{Name: "fechas", Prompt: "días entre 2026-01-01 y 2026-02-01", Want: "31"},
		{Name: "huella", Prompt: "sha256 de hola", Want: "b221d9db"},
	}
}

// SelfTestResult: cuántas pasaron y el detalle por tarea.
type SelfTestResult struct {
	Passed int
	Total  int
	Lines  []string
}

// RunSelfTest corre las 5 tareas solo por la ruta local. Sin
// runner declara 0/5: nunca finge la autoprueba.
func RunSelfTest(runner func(string) (string, bool)) SelfTestResult {
	tasks := DefaultSelfTestTasks()
	res := SelfTestResult{Total: len(tasks)}
	for _, t := range tasks {
		ok := false
		out := ""
		if runner != nil {
			out, ok = runner(t.Prompt)
			ok = ok && strings.Contains(out, t.Want)
		}
		if ok {
			res.Passed++
			res.Lines = append(res.Lines, fmt.Sprintf("✅ %s: «%s»", t.Name, t.Prompt))
		} else {
			res.Lines = append(res.Lines, fmt.Sprintf("❌ %s: «%s» no dio %s (dio: %.80s)", t.Name, t.Prompt, t.Want, out))
		}
	}
	return res
}

// --- Cola offline idempotente ---

// Entry es un registro de la cola offline. Fingerprint es la
// huella del contenido normalizado: reintentar el mismo
// registro (reconectar, doble toque, reintento) devuelve la
// misma entrada sin duplicarla.
type Entry struct {
	Fingerprint string `json:"fingerprint"`
	Kind        string `json:"kind"`
	Payload     string `json:"payload"`
	CreatedUnix int64  `json:"created_unix"`
	Done        bool   `json:"done"`
}

// FingerprintOf normaliza (minúsculas, espacios colapsados) y
// resume kind+payload.
func FingerprintOf(kind, payload string) string {
	norm := strings.Join(strings.Fields(strings.ToLower(strings.TrimSpace(payload))), " ")
	sum := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(kind)) + "\x00" + norm))
	return hex.EncodeToString(sum[:])
}

// Queue es la cola offline en un archivo JSON, segura entre
// goroutines del mismo proceso y atómica en disco.
type Queue struct {
	Path string
	Now  func() time.Time
	mu   sync.Mutex
}

func (q *Queue) now() time.Time {
	if q.Now != nil {
		return q.Now()
	}
	return time.Now()
}

func (q *Queue) load() ([]Entry, error) {
	b, err := os.ReadFile(q.Path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if len(strings.TrimSpace(string(b))) == 0 {
		return nil, nil
	}
	var entries []Entry
	if err := json.Unmarshal(b, &entries); err != nil {
		return nil, fmt.Errorf("cola offline corrupta en %s: %w", q.Path, err)
	}
	return entries, nil
}

func (q *Queue) save(entries []Entry) error {
	b, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(q.Path, append(b, '\n'))
}

// Enqueue agrega el registro o devuelve el existente si su
// huella ya está: created=false en el reintento, un solo
// registro siempre.
func (q *Queue) Enqueue(kind, payload string) (Entry, bool, error) {
	if strings.TrimSpace(kind) == "" || strings.TrimSpace(payload) == "" {
		return Entry{}, false, fmt.Errorf("cola offline: tipo y contenido son obligatorios")
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	entries, err := q.load()
	if err != nil {
		return Entry{}, false, err
	}
	fp := FingerprintOf(kind, payload)
	for _, e := range entries {
		if e.Fingerprint == fp {
			return e, false, nil
		}
	}
	e := Entry{Fingerprint: fp, Kind: kind, Payload: strings.TrimSpace(payload),
		CreatedUnix: q.now().Unix()}
	entries = append(entries, e)
	if err := q.save(entries); err != nil {
		return Entry{}, false, err
	}
	return e, true, nil
}

// List devuelve la cola en orden de registro.
func (q *Queue) List() ([]Entry, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.load()
}

// MarkDone marca entregado por huella; repetirlo es idempotente
// (sigue hecho, sin duplicar ni resucitar el registro).
func (q *Queue) MarkDone(fingerprint string) (bool, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	entries, err := q.load()
	if err != nil {
		return false, err
	}
	for i := range entries {
		if entries[i].Fingerprint == fingerprint {
			if !entries[i].Done {
				entries[i].Done = true
				if err := q.save(entries); err != nil {
					return false, err
				}
			}
			return true, nil
		}
	}
	return false, nil
}

// Pending cuenta registros aún no entregados.
func (q *Queue) Pending() (int, error) {
	entries, err := q.List()
	if err != nil {
		return 0, err
	}
	n := 0
	for _, e := range entries {
		if !e.Done {
			n++
		}
	}
	return n, nil
}

// --- Sensores de campo ---

// SensorWindow acumula lecturas de un sensor con calibración
// (valor = crudo*Scale + Offset; Scale 0 = 1) y rechazo
// declarado de imposibles: NaN/Inf o fuera de [Min, Max]
// cuando Max > Min. La mediana de la ventana resiste el
// atípico que el promedio tragaría.
type SensorWindow struct {
	Min, Max float64
	Offset   float64
	Scale    float64

	values   []float64
	rejected int
	reasons  []string
}

// Add calibra y acepta o rechaza declarando la causa.
func (w *SensorWindow) Add(raw float64) (bool, string) {
	scale := w.Scale
	if scale == 0 {
		scale = 1
	}
	v := raw*scale + w.Offset
	reject := func(reason string) (bool, string) {
		w.rejected++
		w.reasons = append(w.reasons, reason)
		return false, reason
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return reject(fmt.Sprintf("lectura imposible rechazada: %v", raw))
	}
	if w.Max > w.Min && (v < w.Min || v > w.Max) {
		return reject(fmt.Sprintf("lectura %.4g fuera de rango [%.4g, %.4g] rechazada", v, w.Min, w.Max))
	}
	w.values = append(w.values, v)
	return true, ""
}

// Median es la mediana de las lecturas aceptadas. ok=false si
// no hay ninguna aceptada: no se inventa el valor.
func (w *SensorWindow) Median() (float64, bool) {
	if len(w.values) == 0 {
		return 0, false
	}
	sorted := append([]float64(nil), w.values...)
	sort.Float64s(sorted)
	n := len(sorted)
	if n%2 == 1 {
		return sorted[n/2], true
	}
	return (sorted[n/2-1] + sorted[n/2]) / 2, true
}

// Accepted/Rejected/Reasons declaran la ventana completa.
func (w *SensorWindow) Accepted() int { return len(w.values) }
func (w *SensorWindow) Rejected() int { return w.rejected }
func (w *SensorWindow) Reasons() []string {
	return append([]string(nil), w.reasons...)
}

// Hysteresis es el anti-spam de alertas de sensor: enciende al
// cruzar High y solo apaga al bajar de Low, así una lectura
// temblando en el umbral no manda veinte avisos.
type Hysteresis struct {
	High, Low float64
	On        bool
}

// Update devuelve el estado y si cambió con esta lectura.
func (h *Hysteresis) Update(v float64) (bool, bool) {
	switch {
	case !h.On && v >= h.High:
		h.On = true
		return true, true
	case h.On && v <= h.Low:
		h.On = false
		return false, true
	}
	return h.On, false
}
