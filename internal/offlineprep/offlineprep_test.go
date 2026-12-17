package offlineprep

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/iglm/chase/internal/localmodel"
)

func fakeModel() localmodel.Model {
	return localmodel.Model{ID: "qwen2.5-1.5b-instruct", Name: "Qwen2.5 1.5B (el equilibrio)",
		File: "qwen2.5-1.5b-instruct-q4_k_m.gguf", SizeBytes: 1117320736,
		MinRAMGB: 4, PeakRAMMB: 1888, Score: "4/5"}
}

func passSelfTest() SelfTestResult { return SelfTestResult{Passed: 5, Total: 5} }

// Frente 6: manifiesto verificable modelo/RAM/espacio; listo
// solo con todo en verde, y lo que falta se nombra.
func TestManifestVerifiable(t *testing.T) {
	dir := t.TempDir()
	modelPath := filepath.Join(dir, fakeModel().File)
	// Archivo completo simulado (tamaño exacto, contenido no importa).
	f, err := os.Create(modelPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(fakeModel().SizeBytes); err != nil {
		t.Fatal(err)
	}
	f.Close()

	m := BuildManifest(Input{
		Model: fakeModel(), Hardware: localmodel.Hardware{RAMGB: 8, CPUs: 4},
		ModelPath: modelPath, DiskFreeBytes: 20 << 30, DiskFreeKnown: true,
		SelfTest: passSelfTest(), Now: time.Unix(1766000000, 0),
	})
	if err := m.Verify(); err != nil {
		t.Fatal(err)
	}
	if !m.Ready() {
		t.Fatalf("con modelo, RAM, espacio y 5/5 debe estar listo:\n%s", m.Render())
	}
	for _, want := range []string{"Qwen2.5 1.5B", "RAM: 8.0 GB", "Espacio:", "5/5", m.Fingerprint} {
		if !strings.Contains(m.Render(), want) {
			t.Fatalf("manifiesto sin %q:\n%s", want, m.Render())
		}
	}
	// Guardar/cargar verifica; alterar invalida la huella.
	path := filepath.Join(dir, "offline-manifiesto.json")
	if err := m.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadManifest(path)
	if err != nil || loaded.Fingerprint != m.Fingerprint {
		t.Fatalf("cargar manifiesto: %+v %v", loaded, err)
	}
	tampered := m
	tampered.RAMGB = 64
	if tampered.Verify() == nil || tampered.Ready() {
		t.Fatal("manifiesto alterado no debe verificar")
	}

	// Sin modelo en disco y sin espacio: no listo, falta nombrada.
	m2 := BuildManifest(Input{
		Model: fakeModel(), Hardware: localmodel.Hardware{RAMGB: 8},
		DiskFreeBytes: 100 << 20, DiskFreeKnown: true,
		SelfTest: passSelfTest(), Now: time.Unix(1766000000, 0),
	})
	if m2.Ready() || len(m2.Missing()) == 0 {
		t.Fatalf("sin modelo/espacio no está listo:\n%s", m2.Render())
	}
	joined := strings.Join(m2.Missing(), " ")
	if !strings.Contains(joined, "modelo-en-disco") || !strings.Contains(joined, "espacio") {
		t.Fatalf("debe nombrar qué falta: %s", joined)
	}
	// RAM insuficiente o desconocida: tampoco listo.
	m3 := BuildManifest(Input{Model: fakeModel(), Hardware: localmodel.Hardware{RAMGB: 2},
		ModelPath: modelPath, DiskFreeBytes: 20 << 30, DiskFreeKnown: true, SelfTest: passSelfTest()})
	if m3.Ready() {
		t.Fatal("2 GB no alcanza para el 1.5B")
	}
}

// Autoprueba simulada: 5/5 con la ruta local, 0/5 honesto sin
// runner o con respuestas equivocadas.
func TestSelfTestSimulated(t *testing.T) {
	answers := map[string]string{
		"cuánto es 2+2":                      "= 4",
		"convierte 10 arrobas a kg":          "125 kg",
		"15% de 200":                         "30",
		"días entre 2026-01-01 y 2026-02-01": "31 días",
		"sha256 de hola":                     "b221d9dbb083a7f3",
	}
	res := RunSelfTest(func(p string) (string, bool) { a, ok := answers[p]; return a, ok })
	if res.Passed != 5 || res.Total != 5 {
		t.Fatalf("autoprueba debe dar 5/5: %+v", res)
	}
	if res := RunSelfTest(nil); res.Passed != 0 || res.Total != 5 {
		t.Fatalf("sin runner 0/5 honesto: %+v", res)
	}
	res = RunSelfTest(func(p string) (string, bool) { return "no sé", true })
	if res.Passed != 0 {
		t.Fatalf("respuesta equivocada no pasa: %+v", res)
	}
}

// Cola idempotente: «registrar 40 bultos» reintentado 3 veces
// produce un solo registro, también en concurrencia.
func TestQueueIdempotentFingerprint(t *testing.T) {
	q := &Queue{Path: filepath.Join(t.TempDir(), "cola-offline.json")}
	var first Entry
	for i := 0; i < 3; i++ {
		e, created, err := q.Enqueue("registro", "Registrar 40 bultos")
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			first = e
			if !created {
				t.Fatal("primer registro debe crearse")
			}
		} else if created || e.Fingerprint != first.Fingerprint {
			t.Fatalf("reintento %d duplicó: %+v created=%v", i, e, created)
		}
	}
	// Variante de espacios/mayúsculas: misma huella.
	if _, created, _ := q.Enqueue("registro", "  registrar   40   bultos "); created {
		t.Fatal("misma huella normalizada no debe duplicar")
	}
	entries, err := q.List()
	if err != nil || len(entries) != 1 {
		t.Fatalf("un solo registro: %v %v", entries, err)
	}
	// Otro contenido sí es otro registro.
	if _, created, _ := q.Enqueue("registro", "registrar 41 bultos"); !created {
		t.Fatal("contenido distinto debe crear")
	}
	// MarkDone idempotente.
	for i := 0; i < 2; i++ {
		ok, err := q.MarkDone(first.Fingerprint)
		if !ok || err != nil {
			t.Fatalf("MarkDone %d: %v %v", i, ok, err)
		}
	}
	if n, _ := q.Pending(); n != 1 {
		t.Fatalf("pendientes tras entregar uno: %d", n)
	}

	// Concurrencia: 20 goroutines, mismo registro, una entrada.
	q2 := &Queue{Path: filepath.Join(t.TempDir(), "cola.json")}
	var wg sync.WaitGroup
	createdCount := 0
	var mu sync.Mutex
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, created, err := q2.Enqueue("registro", "registrar 40 bultos")
			if err != nil {
				t.Error(err)
			}
			if created {
				mu.Lock()
				createdCount++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	entries, _ = q2.List()
	if len(entries) != 1 || createdCount != 1 {
		t.Fatalf("concurrencia duplicó: entries=%d created=%d", len(entries), createdCount)
	}
}

// Sensores: serie [40, 41, 200, 42] % con rango 0–100 da
// mediana 41 con 1 lectura rechazada declarada (la mediana
// correcta de las aceptadas 40/41/42).
func TestSensorMedianAndRejection(t *testing.T) {
	w := &SensorWindow{Min: 0, Max: 100}
	for _, v := range []float64{40, 41, 200, 42} {
		w.Add(v)
	}
	med, ok := w.Median()
	if !ok || med != 41 {
		t.Fatalf("mediana de aceptadas: %v ok=%v", med, ok)
	}
	if w.Accepted() != 3 || w.Rejected() != 1 || len(w.Reasons()) != 1 ||
		!strings.Contains(w.Reasons()[0], "200") {
		t.Fatalf("rechazo declarado: acc=%d rej=%d reasons=%v", w.Accepted(), w.Rejected(), w.Reasons())
	}
	// Imposibles: NaN/Inf también se rechazan declarados.
	w.Add(math.NaN())
	w.Add(math.Inf(1))
	if w.Rejected() != 3 {
		t.Fatalf("NaN/Inf rechazados: %d", w.Rejected())
	}
	// Calibración por tipo de suelo: escala y offset antes del rango.
	c := &SensorWindow{Min: 0, Max: 100, Scale: 0.5, Offset: 1}
	if ok, _ := c.Add(80); !ok {
		t.Fatal("80 calibrado a 41 debe aceptarse")
	}
	if med, _ := c.Median(); med != 41 {
		t.Fatalf("mediana calibrada: %v", med)
	}
	// Ventana vacía: sin valor inventado.
	empty := &SensorWindow{Min: 0, Max: 100}
	if _, ok := empty.Median(); ok {
		t.Fatal("ventana vacía no inventa mediana")
	}
	// Histéresis anti-spam: temblar en el umbral no re-alerta.
	h := &Hysteresis{High: 80, Low: 75}
	changes := 0
	for _, v := range []float64{79, 81, 80.5, 79, 81, 76, 74, 79} {
		if _, changed := h.Update(v); changed {
			changes++
		}
	}
	if changes != 2 || h.On {
		t.Fatalf("histéresis: changes=%d on=%v", changes, h.On)
	}
}

func TestDiskFreeBytes(t *testing.T) {
	free, ok := DiskFreeBytes(t.TempDir())
	if !ok || free <= 0 {
		t.Fatalf("espacio libre medible en linux: %d ok=%v", free, ok)
	}
	// Ruta aún inexistente: mide el ancestro existente.
	free2, ok := DiskFreeBytes(filepath.Join(t.TempDir(), "no", "existe", "modelos"))
	if !ok || free2 <= 0 {
		t.Fatalf("ancestro existente: %d ok=%v", free2, ok)
	}
}
