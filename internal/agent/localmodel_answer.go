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
func esOrdenFormalModeloLocal(msg string) bool {
	if IsLocalModelInstallCommand(msg) {
		return true
	}
	low := strings.Trim(normLow(msg), "¿?¡!., ")
	return regexp.MustCompile(`^(como va la descarga|estado de la descarga|ya descargo|ya descargaste|cuanto falta)$`).MatchString(low)
}

// Injectable for tests: no test downloads a model.
var (
	localModelDetect  = localmodel.Detect
	localModelInstall = installLocalModel
)

// installLocalModel is the terminal flow, shared: download the
// recommended model and Chase's own engine, start the engine and
// prove it answers before claiming anything.
func installLocalModel(m localmodel.Model) (modelPath, baseURL string, stop func(), err error) {
	dir := localModelDir()
	writeDownloadState(dir, "descargando modelo "+m.Name, 0, m.SizeBytes, "")
	dst, err := localmodel.Download(m, dir, func(done, total int64) {
		writeDownloadState(dir, "descargando modelo "+m.Name, done, total, "")
	})
	if err != nil {
		writeDownloadState(dir, "error", 0, m.SizeBytes, err.Error())
		return "", "", nil, err
	}
	writeDownloadState(dir, "descargando motor propio", 0, 0, "")
	bin, err := localmodel.EnsureEngine(dir, func(done, total int64) {
		writeDownloadState(dir, "descargando motor propio", done, total, "")
	})
	if err != nil {
		writeDownloadState(dir, "error", 0, 0, err.Error())
		return "", "", nil, err
	}
	writeDownloadState(dir, "probando el modelo local", m.SizeBytes, m.SizeBytes, "")
	eng, err := localmodel.StartEngine(bin, dst)
	if err != nil {
		writeDownloadState(dir, "error", 0, 0, err.Error())
		return "", "", nil, err
	}
	writeDownloadState(dir, "listo y probado", m.SizeBytes, m.SizeBytes, "")
	return dst, eng.BaseURL, eng.Stop, nil
}

// Estado de descarga en archivo: «cómo va la descarga» lo lee
// desde cualquier canal/clon, y el acuse de la filita no es la
// única señal durante una descarga de ~1 GB.
type downloadState struct {
	Stage string `json:"stage"`
	Done  int64  `json:"done"`
	Total int64  `json:"total"`
	Error string `json:"error,omitempty"`
	Unix  int64  `json:"unix"`
}

func downloadStatePath(dir string) string {
	return filepath.Join(dir, "descarga-estado.json")
}

func writeDownloadState(dir, stage string, done, total int64, errText string) {
	_ = os.MkdirAll(dir, 0o755)
	b, err := json.Marshal(downloadState{Stage: stage, Done: done, Total: total,
		Error: errText, Unix: time.Now().Unix()})
	if err == nil {
		_ = os.WriteFile(downloadStatePath(dir), b, 0o600)
	}
}

func readDownloadState(dir string) (downloadState, bool) {
	b, err := os.ReadFile(downloadStatePath(dir))
	if err != nil {
		return downloadState{}, false
	}
	var st downloadState
	if json.Unmarshal(b, &st) != nil {
		return downloadState{}, false
	}
	return st, true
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

	// Progreso consultable desde cualquier canal.
	if regexp.MustCompile(`^(como va la descarga|como va|estado de la descarga|ya descargo|ya descargaste|cuanto falta)[?.! ]*$`).MatchString(low) {
		if st, ok := readDownloadState(localModelDir()); ok {
			if st.Error != "" {
				return det("La descarga del modelo local falló 🐶: " + st.Error +
					"\nDime «descárgalo» otra vez y reintento desde donde quedó; sigues con tu configuración actual.")
			}
			if st.Total > 0 {
				return det(fmt.Sprintf("Descarga del modelo local: %s, %d%% (%d de %d MB) 🐶. Te aviso al terminar y quedar probado.",
					st.Stage, st.Done*100/st.Total, st.Done>>20, st.Total>>20))
			}
			return det("Descarga del modelo local: " + st.Stage + " 🐶. Te aviso al terminar y quedar probado.")
		}
		return det("No hay descarga de modelo local en curso 🐶. Dime «descárgalo» y descargo el recomendado para tu RAM con mi motor propio.")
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
	h := localModelDetect()
	m, ok := localmodel.Recommend(h)
	if !ok {
		return "🐶 " + localmodel.Describe(h, os.Getenv("CHASE_LANG"))
	}
	dst, baseURL, stop, err := localModelInstall(m)
	if err != nil {
		a.pendingLocalModel = true
		a.saveLocalModelOffer(m.ID)
		return fmt.Sprintf("No pude dejar el modelo local listo 🐶 (sigues con tu configuración actual, sin cambios). Causa: %v\nDestino: %s. Dime «descárgalo» otra vez y reintento; lo ya descargado se reutiliza.", err, localModelDir())
	}
	a.clearLocalModelOffer()
	// Persistir igual que terminal: al reiniciar, el motor propio
	// arranca solo (MaybeStartFromEnv). CHASE_API_BASE queda vacío
	// para no apuntar a un puerto muerto de esta sesión.
	path := envfile.LoadedPath()
	persistErr := error(nil)
	for _, line := range append(m.EnvLines(dst), "CHASE_API_BASE=") {
		k, v, _ := strings.Cut(line, "=")
		_ = os.Setenv(k, v)
		if err := envfile.Set(path, k, v); err != nil && persistErr == nil {
			persistErr = err
		}
	}
	// Cambio en vivo, sin reiniciar: el siguiente mensaje ya va al
	// modelo local. La clave API guardada no se borra ni se manda
	// al motor local; queda para volver cuando quieras.
	if a.localEngineStop != nil {
		a.localEngineStop()
	}
	a.localEngineStop = stop
	if a.Client == nil {
		a.Client = model.FromEnv()
		a.refrescarEleccionModeloForzada()
	}
	a.Client.ApplyLocalEngine("llamacpp", baseURL, m.ID) // dueño único: un solo movimiento con llave
	a.wireRouterInfo()
	if persistErr != nil {
		return fmt.Sprintf("Listo y probado 🐶: ya trabajo con %s en este equipo, sin instalar nada tú. Solo no pude guardarlo en %s (%v): al reiniciar volvería tu API.", m.Name, path, persistErr)
	}
	return fmt.Sprintf("Listo y probado 🐶: descargué %s y mi propio motor, y ya trabajo con el modelo local en este equipo. No instalaste nada y no dependes de programas externos; al reiniciar Chase el motor arranca solo. Pregúntame algo y respondo desde aquí, sin internet ni costo por uso.", m.Name)
}

// doInstallOfflineReserve downloads model+engine as reserve only:
// provider, daily model and API key are NOT touched (M-315).
func (a *Agent) doInstallOfflineReserve() string {
	h := localModelDetect()
	m, ok := localmodel.Recommend(h)
	if !ok {
		return "🐶 " + localmodel.Describe(h, os.Getenv("CHASE_LANG"))
	}
	dst, baseURL, stop, err := localModelInstall(m)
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
	return fmt.Sprintf("Listo y probado 🐶: %s quedó como reserva offline. Con internet uso tu API de siempre; en campo sin señal sigo respondiendo con el modelo local, sin instalar nada tú y sin costo por uso.\n%s", m.Name, a.offlineManifestText(dst))
}
