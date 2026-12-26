package agent

// Modelo local sin fricción en TODOS los canales (Lucas
// 2026-12-16): desde Telegram Chase respondió con instrucciones
// de instalar Ollama a mano, como si el chat fuera menos que la
// terminal. No: pedir el modelo local en el chat hace lo mismo
// que `chase modelo-local` en terminal. Chase mira la RAM del
// equipo donde corre, recomienda el modelo probado, y si el
// dueño ordena descargarlo, Chase descarga el modelo Y su motor
// propio, lo prueba, cambia en vivo y lo deja persistido. Nunca
// manda al usuario a instalar un runtime externo: eso es
// exactamente la fricción que Chase existe para quitar.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/envfile"
	"github.com/iglm/chase/internal/localmodel"
	"github.com/iglm/chase/internal/model"
)

var (
	localModelIntentRe = regexp.MustCompile(`\b(modelo local|local model|modelo offline|modelo sin api|modelo sin internet)\b|/(modelo-local|local-model)\b|\bevalua(r)? (el|mi) equipo\b|\bque modelo (me )?(sirve|conviene)\b`)
	localModelAskRe    = regexp.MustCompile(`\b(cual|que modelo|recomiend|sirve|adecuado|conviene|como hago|como uso|como puedo|evalua|revisa|cuanta ram|quiero saber)\b`)
	localModelDoRe     = regexp.MustCompile(`\b(descarga|descargalo|descargala|instala|instalalo|pon|ponlo|usa|usalo|usar|quiero|pasate|cambia|activa|activalo|dejalo|hazlo|bajalo|baja)\b`)
	localModelYesRe    = regexp.MustCompile(`^(si|dale|hazlo|descargalo|descargala|instalalo|ponlo|usalo|1|ok|va|listo)[.! ]*$`)
)

var offlineReserveRe = regexp.MustCompile(`\b(preparame para offline|preparame para el campo|modo campo|quiero trabajar sin internet|modelo de reserva|reserva offline|descarga el modelo de reserva)\b`)

// IsLocalModelInstallCommand reports whether a chat message orders
// Chase to download/switch to the local model (consequential:
// downloads ~0.5-1.1 GB and changes the provider). Channels with
// approved non-owners (Telegram) gate this to the owner.
func IsLocalModelInstallCommand(msg string) bool {
	low := normLow(msg)
	if regexp.MustCompile(`^(descargalo|descargala|instalalo|ponlo|usalo|bajalo)[.! ]*$`).MatchString(low) {
		return true // confirmation of a pending offer
	}
	if offlineReserveRe.MatchString(low) {
		return true
	}
	return localModelIntentRe.MatchString(low) && localModelDoRe.MatchString(low) && !strings.Contains(low, "quiero saber")
}

// esOrdenFormalModeloLocal reconoce solo sintaxis cerrada del
// dueño: la orden de instalación ya definida para la puerta de
// Telegram, o la consulta exacta de progreso. No clasifica
// lenguaje natural ni convierte un «sí» suelto en descarga; eso
// sigue yendo primero al modelo.
// progresoDescargaRe acepta las variantes reales con que el dueño
// pregunta por la descarga, incluida la errata «como vam» del
// fallo en vivo 2026-12-26 (M-626/M-627): si la consulta no
// coincide, cae al modelo y este inventa una oferta repetida en
// vez de dar el estado real.
var progresoDescargaRe = regexp.MustCompile(`^(como va|como vam|como van|como va la descarga|como vam la descarga|estado de la descarga|estado descarga|ya descargo|ya descargaste|ya termino|ya termino la descarga|cuanto falta|cuanto falta para la descarga|descarga auxiliares|descarga los auxiliares|descarga los auxiliares locales)$`)

func normalizarConsulta(msg string) string {
	return strings.Join(strings.Fields(strings.Trim(normLow(msg), "¿?¡!., ")), " ")
}

func esConsultaProgresoDescarga(msg string) bool {
	return progresoDescargaRe.MatchString(normalizarConsulta(msg))
}

func esOrdenFormalModeloLocal(msg string) bool {
	if IsLocalModelInstallCommand(msg) {
		return true
	}
	return esConsultaProgresoDescarga(msg)
}

// Injectable for tests: no test downloads a model.
var (
	localModelDetect  = localmodel.Detect
	localModelInstall = installLocalModel
	localAuxDownload  = localmodel.DownloadLocalAuxPack
)

// installLocalModel is the terminal flow, shared: download the
// recommended model, Chase's own engine AND the local auxiliary
// pack (embeddings, transcription, speech, rerank — Lucas
// 2026-12-26, M-627: before, only the main model downloaded and
// every auxiliary slot pointed at it), start the engine and prove
// it answers before claiming anything. An auxiliary failure does
// not kill a proven main model: it returns in auxNote, declared.
func installLocalModel(m localmodel.Model) (modelPath, baseURL, auxNote string, stop func(), err error) {
	dir := localModelDir()
	started := time.Now()
	var mu sync.Mutex
	var lastWrite time.Time
	write := func(stage string, done, total int64, errText string, force bool) {
		mu.Lock()
		defer mu.Unlock()
		now := time.Now()
		if !force && now.Sub(lastWrite) < time.Second && done < total {
			return // máximo una escritura por segundo (M-626)
		}
		lastWrite = now
		writeDownloadStateAt(dir, stage, m.Name, done, total, errText, started, now)
	}
	write("descargando modelo "+m.Name, 0, m.SizeBytes, "", true)
	dst, err := localmodel.Download(m, dir, func(done, total int64) {
		write("descargando modelo "+m.Name, done, total, "", false)
	})
	if err != nil {
		write("error", 0, m.SizeBytes, err.Error(), true)
		return "", "", "", nil, err
	}
	write("descargando motor propio", 0, 0, "", true)
	bin, err := localmodel.EnsureEngine(dir, func(done, total int64) {
		write("descargando motor propio", done, total, "", false)
	})
	if err != nil {
		write("error", 0, 0, err.Error(), true)
		return "", "", "", nil, err
	}
	// Paquete auxiliar local propio (~360 MB): embeddings,
	// transcripción, voz y rerank con sus modelos pequeños, no
	// el principal disfrazado de auxiliar.
	auxItems, auxErr := localAuxDownload(dir, func(done, total int64) {
		write("descargando auxiliares locales (embeddings, transcripción, voz, rerank)", done, total, "", false)
	})
	auxNote = textoAuxPack(auxItems)
	if auxErr != nil {
		auxNote += " Ojo: " + auxErr.Error() + "; dime «descarga los auxiliares locales» y reintento lo que falte."
	}
	write("probando el modelo local", m.SizeBytes, m.SizeBytes, "", true)
	eng, err := localmodel.StartEngine(bin, dst)
	if err != nil {
		write("error", 0, 0, err.Error(), true)
		return "", "", auxNote, nil, err
	}
	// Embeddings auxiliar en su propio motor, si bajó bien.
	if _, err := localmodel.MaybeStartAuxEmbeddings(); err != nil {
		auxNote += " El motor de embeddings auxiliar no arrancó (" + err.Error() + "); la memoria local sigue con BM25."
	}
	write("listo y probado", m.SizeBytes, m.SizeBytes, "", true)
	return dst, eng.BaseURL, auxNote, eng.Stop, nil
}

// textoAuxPack resume el paquete auxiliar medido en disco.
func textoAuxPack(items []localmodel.AuxPackItem) string {
	if len(items) == 0 {
		return "Auxiliares locales: sin paquete catalogado para este equipo."
	}
	var parts []string
	for _, it := range items {
		estado := "descargado"
		if !it.Present {
			estado = "pendiente"
		}
		parts = append(parts, fmt.Sprintf("%s=%s (%s, %d MB)", it.Class, it.ModelID, estado, it.Bytes>>20))
	}
	return "Auxiliares locales propios: " + strings.Join(parts, " · ") + "."
}

// Estado de descarga en archivo: «cómo va la descarga» lo lee
// desde cualquier canal/clon, y el acuse de la filita no es la
// única señal durante una descarga de ~1 GB.
type downloadState struct {
	Stage       string `json:"stage"`
	Model       string `json:"model,omitempty"`
	Done        int64  `json:"done"`
	Total       int64  `json:"total"`
	Error       string `json:"error,omitempty"`
	Unix        int64  `json:"unix"` // compatibilidad: última actualización
	StartedUnix int64  `json:"started_unix,omitempty"`
	UpdatedUnix int64  `json:"updated_unix,omitempty"`
}

func downloadStatePath(dir string) string {
	return filepath.Join(dir, "descarga-estado.json")
}

func writeDownloadState(dir, stage string, done, total int64, errText string) {
	now := time.Now()
	writeDownloadStateAt(dir, stage, "", done, total, errText, now, now)
}

// writeDownloadStateAt escribe atómico (temporal + renombre): una
// lectura concurrente nunca encuentra el JSON a medias (M-626;
// antes cada trozo de 1 MiB truncaba y reescribía el archivo).
func writeDownloadStateAt(dir, stage, model string, done, total int64, errText string, started, updated time.Time) {
	_ = os.MkdirAll(dir, 0o755)
	b, err := json.Marshal(downloadState{
		Stage: stage, Model: model, Done: done, Total: total, Error: errText,
		Unix: updated.Unix(), StartedUnix: started.Unix(), UpdatedUnix: updated.Unix(),
	})
	if err != nil {
		return
	}
	tmp := downloadStatePath(dir) + ".tmp"
	if os.WriteFile(tmp, b, 0o600) == nil {
		_ = os.Rename(tmp, downloadStatePath(dir))
	}
}

func readDownloadState(dir string) (downloadState, bool) {
	b, err := os.ReadFile(downloadStatePath(dir))
	if err == nil {
		var st downloadState
		if json.Unmarshal(b, &st) == nil {
			if st.UpdatedUnix == 0 {
				st.UpdatedUnix = st.Unix
			}
			return st, true
		}
	}
	// Respaldo honesto: si el JSON falta o está roto, los bytes
	// reales en disco mandan. Solo un .part reciente cuenta como
	// descarga viva; uno viejo no se disfraza de progreso.
	parts, _ := filepath.Glob(filepath.Join(dir, "*.part"))
	var best os.FileInfo
	for _, pth := range parts {
		if fi, err := os.Stat(pth); err == nil && (best == nil || fi.ModTime().After(best.ModTime())) {
			best = fi
		}
	}
	if best != nil && time.Since(best.ModTime()) <= 15*time.Minute {
		return downloadState{
			Stage: "descargando modelo (estado recuperado del archivo parcial)",
			Done:  best.Size(), UpdatedUnix: best.ModTime().Unix(), Unix: best.ModTime().Unix(),
		}, true
	}
	return downloadState{}, false
}

// textoProgresoDescarga: porcentaje, MB, velocidad, estimación y
// frescura declarada. Un estado viejo no se presenta como presente.
func textoProgresoDescarga() string {
	st, ok := readDownloadState(localModelDir())
	if !ok {
		return "No hay descarga de modelo local en curso 🐶. Dime «descárgalo» y descargo el recomendado para tu RAM con mi motor propio y los auxiliares locales."
	}
	now := time.Now()
	updated := time.Unix(st.UpdatedUnix, 0)
	edad := now.Sub(updated)
	if st.Error != "" {
		return "La descarga del modelo local falló 🐶: " + st.Error +
			"\nDime «descárgalo» otra vez y reintento desde donde quedó; lo ya descargado se reutiliza y sigues con tu configuración actual."
	}
	nombre := st.Model
	if nombre == "" {
		nombre = "modelo local"
	}
	var sb strings.Builder
	if st.Total > 0 {
		fmt.Fprintf(&sb, "Descarga de %s: %s, %d%% (%.0f de %.0f MB) 🐶.",
			nombre, st.Stage, st.Done*100/st.Total,
			float64(st.Done)/(1<<20), float64(st.Total)/(1<<20))
	} else if st.Done > 0 {
		fmt.Fprintf(&sb, "Descarga de %s: %s, %.0f MB bajados 🐶.",
			nombre, st.Stage, float64(st.Done)/(1<<20))
	} else {
		fmt.Fprintf(&sb, "Descarga de %s: %s 🐶.", nombre, st.Stage)
	}
	if st.StartedUnix > 0 && st.Done > 0 && st.Total > st.Done {
		elapsed := now.Sub(time.Unix(st.StartedUnix, 0))
		if elapsed > 5*time.Second {
			speed := float64(st.Done) / elapsed.Seconds()
			if speed > 0 {
				eta := time.Duration(float64(st.Total-st.Done)/speed) * time.Second
				fmt.Fprintf(&sb, " Va a %.1f MB/s; faltan unos %s.", speed/(1<<20), eta.Round(time.Minute))
			}
		}
	}
	switch {
	case st.Stage == "listo y probado":
		fmt.Fprintf(&sb, " Quedó listo y probado hace %s.", edad.Round(time.Second))
	case edad > 120*time.Second:
		fmt.Fprintf(&sb, " Ojo: el estado no se actualiza hace %s, así que no afirmo que siga bajando; puede estar estancada o el proceso murió. Dime «descárgalo» y reanudo desde donde quedó.", edad.Round(time.Second))
	default:
		fmt.Fprintf(&sb, " Estado actualizado hace %s; te aviso al terminar y quedar probado.", edad.Round(time.Second))
	}
	return sb.String()
}

// Oferta pendiente persistida (causa raíz M-328, fallo en vivo
// 2026-12-16): antes vivía solo en memoria del Agent, así que
// un reinicio del servicio, otro chat/clon del desktop o una
// recomendación de otra superficie dejaban «descárgalo» sin
// ruta determinista y no descargaba nada. Ahora la oferta se
// guarda en archivo junto al ledger y sobrevive a todo eso.
type localModelOffer struct {
	ModelID string `json:"model_id"`
	Unix    int64  `json:"unix"`
}

func (a *Agent) localModelOfferPath() string {
	dir := filepath.Dir(a.LedgerPath)
	if dir == "" || dir == "." {
		dir = a.Cerebro
	}
	if dir == "" {
		dir = "."
	}
	return filepath.Join(dir, "modelo-local-pendiente.json")
}

func (a *Agent) saveLocalModelOffer(modelID string) {
	b, err := json.Marshal(localModelOffer{ModelID: modelID, Unix: time.Now().Unix()})
	if err == nil {
		_ = os.WriteFile(a.localModelOfferPath(), b, 0o600)
	}
}

func (a *Agent) hasLocalModelOffer() bool {
	if a.pendingLocalModel {
		return true
	}
	b, err := os.ReadFile(a.localModelOfferPath())
	if err != nil {
		return false
	}
	var o localModelOffer
	if json.Unmarshal(b, &o) != nil {
		return false
	}
	return time.Since(time.Unix(o.Unix, 0)) <= 7*24*time.Hour
}

func (a *Agent) clearLocalModelOffer() {
	a.pendingLocalModel = false
	_ = os.Remove(a.localModelOfferPath())
}

func localModelDir() string {
	if dir := os.Getenv("CHASE_LOCAL_MODEL_DIR"); dir != "" {
		return dir
	}
	if pd := envfile.PortableConfigPath(); pd != "" {
		return filepath.Join(filepath.Dir(filepath.Dir(pd)), "modelos")
	}
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, ".chase", "modelos")
	}
	return "modelos"
}

func (a *Agent) localModelAnswer(trim, low string) (Reply, bool) {
	det := func(s string) (Reply, bool) { return Reply{Text: s, Route: "tool"}, true }

	// Fuentes de modelo y capa agéntica (M-386): escoger fuente
	// o automático y ejecutar planes de modelos sin tool-calling.
	if rep, ok := a.fuenteModeloAnswer(trim, low); ok {
		return rep, true
	}

	// Frente 6: manifiesto/autoprueba offline, cola idempotente
	// y sensor con mediana/rechazo, todo local a 0 tokens.
	if rep, ok := a.offlinePrepAnswer(trim, low); ok {
		return rep, true
	}
	if rep, ok := a.offlineSyncAnswer(trim, low); ok {
		return rep, true
	}

	// M-315 reserva offline: oferta con sí/no; el no se recuerda.
	if a.pendingOffline {
		if localModelYesRe.MatchString(low) {
			a.pendingOffline = false
			return det(a.doInstallOfflineReserve())
		}
		if regexp.MustCompile(`^(no|no gracias|ahora no|despues|después)[.! ]*$`).MatchString(low) {
			a.pendingOffline = false
			_ = os.Setenv("CHASE_OFFLINE_OFFER", "declined")
			_ = envfile.Set(envfile.LoadedPath(), "CHASE_OFFLINE_OFFER", "declined")
			return det("Entendido 🐶, no insisto. Sigues con tu API tal cual; si un día quieres la reserva para campo sin señal, dime «prepárame para offline».")
		}
	}
	if offlineReserveRe.MatchString(low) {
		if os.Getenv("CHASE_OFFLINE_BASE_URL") != "" {
			return det("Ya estás preparado para offline 🐶: con internet uso tu API y sin señal caigo a tu modelo local de reserva, sin gastar tokens.\n" + a.offlineManifestText(""))
		}
		h := localModelDetect()
		m, ok := localmodel.Recommend(h)
		if !ok {
			return det("🐶 " + localmodel.Describe(h, os.Getenv("CHASE_LANG")) + "\nSin RAM suficiente no te ofrezco una reserva que no cabe; tus herramientas locales sí trabajan sin internet.")
		}
		a.pendingOffline = true
		return det(fmt.Sprintf("Te preparo para campo sin señal 🐶: descargo %s y mi propio motor una sola vez y quedan como reserva. Con internet sigo usando tu API tal cual, sin cambiar proveedor ni clave; sin internet respondo con el modelo local, sin costo por uso.\n%s\n¿Lo descargo ahora? Si dices que no, no insisto.", m.Name, a.offlineManifestPreview(m)))
	}

	// Descarga solo del paquete auxiliar local (M-627): para
	// quien ya tiene el modelo principal y le faltan los
	// auxiliares propios, sin reinstalar nada más.
	if regexp.MustCompile(`^(descarga auxiliares|descarga los auxiliares|descarga los auxiliares locales)$`).MatchString(normalizarConsulta(low)) {
		items, err := localAuxDownload(localModelDir(), nil)
		if err != nil {
			return det(textoAuxPack(items) + " Ojo: " + err.Error())
		}
		if _, err := localmodel.MaybeStartAuxEmbeddings(); err != nil {
			return det(textoAuxPack(items) + " El motor de embeddings auxiliar no arrancó (" + err.Error() + ").")
		}
		return det("Listo 🐶. " + textoAuxPack(items) + " Embeddings corre en su propio motor; transcripción, voz y rerank quedan descargados para sus motores locales.")
	}
	// Progreso consultable desde cualquier canal, tolerante a
	// variantes reales («como vam» incluido, M-626).
	if esConsultaProgresoDescarga(low) {
		return det(textoProgresoDescarga())
	}
	// «sí / descárgalo» tras la oferta: ejecuta, no saluda. La
	// oferta vale en memoria o persistida (reinicio/otro clon).
	if a.hasLocalModelOffer() && localModelYesRe.MatchString(low) {
		a.clearLocalModelOffer()
		return det(a.doInstallLocalModel())
	}
	// «descárgalo» a secas, sin recomendación previa en este
	// hilo: es una orden clara del dueño (Telegram ya la limita
	// al dueño); se recomienda por RAM y se descarga, nunca se
	// devuelve la tarea ni se pierde en conversación.
	if regexp.MustCompile(`^(descargalo|descargala|instalalo|bajalo)[.! ]*$`).MatchString(low) {
		a.clearLocalModelOffer()
		return det(a.doInstallLocalModel())
	}
	if !localModelIntentRe.MatchString(low) {
		return Reply{}, false
	}
	// Orden directa («usa modelo local», «descarga el modelo
	// local»): se hace ya, igual que en terminal con --si.
	if localModelDoRe.MatchString(low) && !strings.Contains(low, "quiero saber") &&
		!localModelAskRe.MatchString(strings.ReplaceAll(low, "quiero", "")) {
		a.pendingLocalModel = false
		return det(a.doInstallLocalModel())
	}
	// Pregunta («¿cuál modelo local me sirve?»): recomienda según
	// la RAM real de ESTE equipo y ofrece hacerlo él mismo.
	h := localModelDetect()
	desc := localmodel.Describe(h, os.Getenv("CHASE_LANG"))
	m, ok := localmodel.Recommend(h)
	if !ok {
		a.clearLocalModelOffer()
		return det("🐶 " + desc)
	}
	a.pendingLocalModel = true
	a.saveLocalModelOffer(m.ID)
	return det("🐶 " + desc + "\n\nNo tienes que instalar nada: yo descargo el modelo y mi propio motor, lo pruebo y quedo trabajando con él aquí mismo, igual que en terminal. Dime «descárgalo» y lo hago ya; si prefieres seguir con tu API, no toco nada.")
}

func (a *Agent) doInstallLocalModel() string {
	// Guardia contra segunda instalación concurrente (M-626):
	// un segundo «descárgalo» responde con el progreso real, no
	// arranca otro trabajo que pise el estado.
	if st, ok := readDownloadState(localModelDir()); ok && st.Error == "" &&
		st.Stage != "listo y probado" && time.Since(time.Unix(st.UpdatedUnix, 0)) < 120*time.Second {
		return "Ya hay una descarga en curso, no arranco otra 🐶.\n" + textoProgresoDescarga()
	}
	h := localModelDetect()
	m, ok := localmodel.Recommend(h)
	if !ok {
		return "🐶 " + localmodel.Describe(h, os.Getenv("CHASE_LANG"))
	}
	// Híbrido local+API (M-627): capturar la API paga actual
	// ANTES de instalar; al terminar queda como modelo fuerte y
	// primer respaldo, no borrada. Lo diario corre local a 0
	// costo; lo difícil puede pedir el fuerte; si el local
	// falla, la cadena cae a la API y queda medido.
	var apiBase, apiKey, apiModel, apiStrong string
	if a.Client != nil {
		snap := a.Client.Snapshot()
		if snap.BaseURL != "" && !strings.Contains(snap.BaseURL, "127.0.0.1") && !strings.Contains(snap.BaseURL, "localhost") {
			apiBase, apiModel, apiStrong = snap.BaseURL, snap.Cheap, snap.Strong
			apiKey = os.Getenv("CHASE_API_KEY")
		}
	}
	dst, baseURL, auxNote, stop, err := localModelInstall(m)
	if err != nil {
		a.pendingLocalModel = true
		a.saveLocalModelOffer(m.ID)
		return fmt.Sprintf("No pude dejar el modelo local listo 🐶 (sigues con tu configuración actual, sin cambios). Causa: %v\nDestino: %s. Dime «descárgalo» otra vez y reintento; lo ya descargado se reutiliza.", err, localModelDir())
	}
	a.clearLocalModelOffer()
	// Persistir igual que terminal: al reiniciar, el motor propio
	// arranca solo (MaybeStartFromEnv). CHASE_API_BASE queda vacío
	// para no apuntar a un puerto muerto de esta sesión; la API
	// paga del híbrido se persiste aparte y su clave NO se borra.
	path := envfile.LoadedPath()
	persistErr := error(nil)
	lines := append(m.EnvLines(dst), "CHASE_API_BASE=")
	hybrid := apiBase != "" && apiKey != "" && apiModel != ""
	if hybrid {
		strong := apiStrong
		if strong == "" {
			strong = apiModel
		}
		lines = append(lines,
			"CHASE_HYBRID=local-api",
			"CHASE_HYBRID_API_BASE="+apiBase,
			"CHASE_HYBRID_API_MODEL="+apiModel,
			"CHASE_HYBRID_STRONG="+strong)
	}
	for _, line := range lines {
		k, v, _ := strings.Cut(line, "=")
		_ = os.Setenv(k, v)
		if err := envfile.Set(path, k, v); err != nil && persistErr == nil {
			persistErr = err
		}
	}
	if a.localEngineStop != nil {
		a.localEngineStop()
	}
	a.localEngineStop = stop
	if a.Client == nil {
		a.Client = model.FromEnv()
		a.refrescarEleccionModeloForzada()
	}
	if hybrid {
		a.Client.ApplyHybridLocalEngine("llamacpp", baseURL, m.ID, apiBase, apiKey, apiModel, apiStrong)
	} else {
		a.Client.ApplyLocalEngine("llamacpp", baseURL, m.ID)
	}
	a.wireRouterInfo()
	modo := "ya trabajo con el modelo local en este equipo"
	if hybrid {
		modo = fmt.Sprintf("quedé en modo híbrido: lo diario corre con %s local a 0 costo y tu API paga (%s) queda como modelo fuerte y primer respaldo si el local falla", m.Name, apiModel)
	}
	if persistErr != nil {
		return fmt.Sprintf("Listo y probado 🐶: %s, sin instalar nada tú. %s Solo no pude guardarlo en %s (%v): al reiniciar volvería tu configuración anterior.", modo, auxNote, path, persistErr)
	}
	return fmt.Sprintf("Listo y probado 🐶: descargué %s, mi propio motor y el paquete auxiliar local, y %s. No instalaste nada y no dependes de programas externos; al reiniciar Chase los motores arrancan solos. %s Pregúntame algo y respondo desde aquí.", m.Name, modo, auxNote)
}

// doInstallOfflineReserve downloads model+engine as reserve only:
// provider, daily model and API key are NOT touched (M-315).
func (a *Agent) doInstallOfflineReserve() string {
	h := localModelDetect()
	m, ok := localmodel.Recommend(h)
	if !ok {
		return "🐶 " + localmodel.Describe(h, os.Getenv("CHASE_LANG"))
	}
	dst, baseURL, auxNote, stop, err := localModelInstall(m)
	if err != nil {
		return fmt.Sprintf("No pude dejar la reserva offline lista 🐶 (tu API sigue igual, sin cambios). Causa: %v\nDime «descárgalo» y reintento como modelo local.", err)
	}
	if a.localEngineStop != nil {
		a.localEngineStop()
	}
	a.localEngineStop = stop
	_ = os.Setenv("CHASE_OFFLINE_BASE_URL", baseURL)
	lines := []string{
		"CHASE_LOCAL_MODEL_FILE=" + dst,
		"CHASE_OFFLINE_MODEL_ID=" + m.ID,
		"CHASE_OFFLINE_FALLBACK=on",
		"CHASE_OFFLINE_OFFER=accepted",
	}
	path := envfile.LoadedPath()
	for _, line := range lines {
		k, v, _ := strings.Cut(line, "=")
		_ = os.Setenv(k, v)
		_ = envfile.Set(path, k, v)
	}
	a.Client.AddOfflineFallback(baseURL, m.ID) // nil-safe, con llave y sin duplicar
	return fmt.Sprintf("Listo y probado 🐶: %s quedó como reserva offline. Con internet uso tu API de siempre; en campo sin señal sigo respondiendo con el modelo local, sin instalar nada tú y sin costo por uso.\n%s", m.Name, auxNote+"\n"+a.offlineManifestText(dst))
}
