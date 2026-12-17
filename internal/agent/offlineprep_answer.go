package agent

// Frente 6 en el chat: «prepárame para offline» y «autoprueba
// offline» terminan en manifiesto verificable (modelo/RAM/
// espacio) + autoprueba en modo avión simulado 5/5 con las
// herramientas locales; la cola offline es idempotente por
// huella («registra offline: …» reintentado no duplica) y el
// sensor de campo responde mediana con rechazo declarado.

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/iglm/chase/internal/localmodel"
	"github.com/iglm/chase/internal/offlineprep"
	"github.com/iglm/chase/internal/tools"
)

var (
	offlineManifestRe  = regexp.MustCompile(`\b(autoprueba offline|manifiesto offline|verifica(r)? (el |mi )?offline|estoy listo para offline|listo para offline)\b`)
	offlineQueueAddRe  = regexp.MustCompile(`(?i)^registra(r)? offline[: ]+(.+)$`)
	offlineQueueDoneRe = regexp.MustCompile(`(?i)^marca entregado offline[: ]+([0-9a-f]{8,64})$`)
	sensorRe           = regexp.MustCompile(`(?i)^sensor(?: de)?\s+([a-záéíóúñ]+)?\s*[: ]\s*([0-9][0-9.,\s%]*)$`)
	sensorNumRe        = regexp.MustCompile(`-?\d+(?:[.,]\d+)?`)
)

// offlineManifestText construye (y guarda) el manifiesto con lo
// medido en este equipo: modelo recomendado por RAM real,
// espacio libre del volumen de modelos y autoprueba simulada
// solo con herramientas locales a 0 tokens.
func (a *Agent) offlineManifestText(modelPath string) string {
	return a.offlineManifest(modelPath, true)
}

// offlineManifestPreview es el mismo manifiesto sin guardarlo:
// la oferta previa a descargar declara tamaño/RAM/espacio
// antes de bajar, sin fingir que ya está listo.
func (a *Agent) offlineManifestPreview(m localmodel.Model) string {
	hw := localModelDetect()
	disk, known := offlineprep.DiskFreeBytes(localModelDir())
	st := offlineprep.RunSelfTest(tools.Try)
	man := offlineprep.BuildManifest(offlineprep.Input{
		Model: m, Hardware: hw,
		ModelPath:     filepath.Join(localModelDir(), m.File),
		DiskFreeBytes: disk, DiskFreeKnown: known, SelfTest: st,
	})
	return man.Render() + "\n" + strings.Join(st.Lines, "\n")
}

func (a *Agent) offlineManifest(modelPath string, save bool) string {
	hw := localModelDetect()
	m, ok := localmodel.Recommend(hw)
	if !ok {
		st := offlineprep.RunSelfTest(tools.Try)
		return "🐶 " + localmodel.Describe(hw, os.Getenv("CHASE_LANG")) +
			fmt.Sprintf("\nAutoprueba modo avión simulado (herramientas locales): %d/%d.\n", st.Passed, st.Total) +
			strings.Join(st.Lines, "\n")
	}
	if modelPath == "" {
		modelPath = os.Getenv("CHASE_LOCAL_MODEL_FILE")
	}
	if modelPath == "" {
		modelPath = filepath.Join(localModelDir(), m.File)
	}
	disk, known := offlineprep.DiskFreeBytes(localModelDir())
	st := offlineprep.RunSelfTest(tools.Try)
	man := offlineprep.BuildManifest(offlineprep.Input{
		Model: m, Hardware: hw, ModelPath: modelPath,
		DiskFreeBytes: disk, DiskFreeKnown: known, SelfTest: st,
	})
	out := man.Render() + "\n" + strings.Join(st.Lines, "\n")
	if save {
		path := filepath.Join(localModelDir(), "offline-manifiesto.json")
		if err := man.Save(path); err == nil {
			out += "\nManifiesto guardado en " + path + " (huella verificable al cargarlo)."
		}
	}
	return out
}

func (a *Agent) offlineQueuePath() string {
	dir := filepath.Dir(a.LedgerPath)
	if dir == "" || dir == "." {
		dir = a.Cerebro
	}
	if dir == "" {
		dir = localModelDir()
	}
	return filepath.Join(dir, "cola-offline.json")
}

// offlinePrepAnswer atiende manifiesto/autoprueba, cola
// idempotente y sensor. Todo local, 0 tokens.
func (a *Agent) offlinePrepAnswer(trim, low string) (Reply, bool) {
	det := func(s string) (Reply, bool) { return Reply{Text: s, Route: "tool"}, true }

	if offlineManifestRe.MatchString(low) {
		return det(a.offlineManifestText(""))
	}
	if m := offlineQueueAddRe.FindStringSubmatch(trim); m != nil {
		q := &offlineprep.Queue{Path: a.offlineQueuePath()}
		e, created, err := q.Enqueue("registro", m[2])
		if err != nil {
			return det("No pude registrar en la cola offline 🐶: " + err.Error())
		}
		if !created {
			return det(fmt.Sprintf("Ya estaba en la cola offline 🐶 (huella %s): no lo duplico. Al reconectar se entrega una sola vez.", e.Fingerprint[:12]))
		}
		pending, _ := q.Pending()
		return det(fmt.Sprintf("Registrado en la cola offline 🐶: «%s» (huella %s, %d pendiente(s)). Si lo reintentas, la huella evita el duplicado.", e.Payload, e.Fingerprint[:12], pending))
	}
	if low == "cola offline" || low == "ver cola offline" {
		q := &offlineprep.Queue{Path: a.offlineQueuePath()}
		entries, err := q.List()
		if err != nil {
			return det("No pude leer la cola offline 🐶: " + err.Error())
		}
		if len(entries) == 0 {
			return det("Cola offline vacía 🐶. Dime «registra offline: …» y queda guardado sin señal, sin duplicados por huella.")
		}
		var b strings.Builder
		b.WriteString("🧾 Cola offline (huella por registro, sin duplicados):\n")
		for _, e := range entries {
			state := "pendiente"
			if e.Done {
				state = "entregado"
			}
			fmt.Fprintf(&b, "• [%s] %s (huella %s)\n", state, e.Payload, e.Fingerprint[:12])
		}
		return det(strings.TrimRight(b.String(), "\n"))
	}
	if m := offlineQueueDoneRe.FindStringSubmatch(low); m != nil {
		q := &offlineprep.Queue{Path: a.offlineQueuePath()}
		entries, err := q.List()
		if err != nil {
			return det("No pude leer la cola offline 🐶: " + err.Error())
		}
		for _, e := range entries {
			if strings.HasPrefix(e.Fingerprint, m[1]) {
				ok, err := q.MarkDone(e.Fingerprint)
				if err != nil || !ok {
					return det("No pude marcarlo entregado 🐶.")
				}
				return det(fmt.Sprintf("Marcado entregado 🐶: «%s» (huella %s). Repetirlo no lo resucita ni lo duplica.", e.Payload, e.Fingerprint[:12]))
			}
		}
		return det("Esa huella no está en la cola offline 🐶. Dime «cola offline» y te muestro las que hay.")
	}
	if m := sensorRe.FindStringSubmatch(trim); m != nil {
		kind := strings.ToLower(strings.TrimSpace(m[1]))
		if kind == "" {
			kind = "humedad"
		}
		w := &offlineprep.SensorWindow{Min: 0, Max: 100}
		nums := sensorNumRe.FindAllString(m[2], -1)
		if len(nums) == 0 {
			return Reply{}, false
		}
		for _, n := range nums {
			v, err := strconv.ParseFloat(strings.Replace(n, ",", ".", 1), 64)
			if err == nil {
				w.Add(v)
			}
		}
		med, ok := w.Median()
		if !ok {
			return det(fmt.Sprintf("Sensor de %s 🐶: ninguna lectura válida (%d rechazada(s) declarada(s): %s). No invento el valor.",
				kind, w.Rejected(), strings.Join(w.Reasons(), "; ")))
		}
		out := fmt.Sprintf("Sensor de %s 🐶: mediana %s%% de %d lectura(s) válida(s)",
			kind, strconv.FormatFloat(med, 'f', -1, 64), w.Accepted())
		if w.Rejected() > 0 {
			out += fmt.Sprintf(", %d rechazada(s) declarada(s): %s", w.Rejected(), strings.Join(w.Reasons(), "; "))
		}
		return det(out + ".")
	}
	return Reply{}, false
}
