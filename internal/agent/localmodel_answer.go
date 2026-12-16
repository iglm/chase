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
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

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

// IsLocalModelInstallCommand reports whether a chat message orders
// Chase to download/switch to the local model (consequential:
// downloads ~0.5-1.1 GB and changes the provider). Channels with
// approved non-owners (Telegram) gate this to the owner.
func IsLocalModelInstallCommand(msg string) bool {
	low := normLow(msg)
	if regexp.MustCompile(`^(descargalo|descargala|instalalo|ponlo|usalo|bajalo)[.! ]*$`).MatchString(low) {
		return true // confirmation of a pending offer
	}
	return localModelIntentRe.MatchString(low) && localModelDoRe.MatchString(low) && !strings.Contains(low, "quiero saber")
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
	dst, err := localmodel.Download(m, dir, nil)
	if err != nil {
		return "", "", nil, err
	}
	bin, err := localmodel.EnsureEngine(dir, nil)
	if err != nil {
		return "", "", nil, err
	}
	eng, err := localmodel.StartEngine(bin, dst)
	if err != nil {
		return "", "", nil, err
	}
	return dst, eng.BaseURL, eng.Stop, nil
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

	// «sí / descárgalo» tras la oferta: ejecuta, no saluda.
	if a.pendingLocalModel && localModelYesRe.MatchString(low) {
		a.pendingLocalModel = false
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
	if _, ok := localmodel.Recommend(h); !ok {
		a.pendingLocalModel = false
		return det("🐶 " + desc)
	}
	a.pendingLocalModel = true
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
		return fmt.Sprintf("No pude dejar el modelo local listo 🐶 (sigues con tu configuración actual, sin cambios): %v", err)
	}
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
	}
	a.Client.Provider = "llamacpp"
	a.Client.BaseURL = baseURL
	a.Client.APIKey = ""
	a.Client.Cheap = m.ID
	a.Client.Strong = ""
	a.wireRouterInfo()
	if persistErr != nil {
		return fmt.Sprintf("Listo y probado 🐶: ya trabajo con %s en este equipo, sin instalar nada tú. Solo no pude guardarlo en %s (%v): al reiniciar volvería tu API.", m.Name, path, persistErr)
	}
	return fmt.Sprintf("Listo y probado 🐶: descargué %s y mi propio motor, y ya trabajo con el modelo local en este equipo. No instalaste nada y no dependes de programas externos; al reiniciar Chase el motor arranca solo. Pregúntame algo y respondo desde aquí, sin internet ni costo por uso.", m.Name)
}
