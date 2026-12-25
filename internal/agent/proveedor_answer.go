package agent

// Cambio fácil y visible de API/proveedor y de modelo en
// lenguaje natural (M-328, corrección de Lucas 2026-12-16: la
// API falló muchísimo y no había manera de cambiarla). Sin
// comandos que aprender, igual en terminal, Telegram y desktop:
//
//	qué modelo estás usando / qué proveedor usas
//	cambia de modelo / usa otro modelo     -> lista numerada
//	cambia de proveedor / usa otro proveedor
//	la API falló, cambia / no funciona la API
//	usa el proveedor groq / cambia a openrouter
//	2   (respuesta simple tras una lista, vale 10 minutos)
//
// Claves nunca en el chat ni en logs: solo el nombre de la
// variable donde vive cada clave. El cambio aplica en vivo,
// sin reiniciar, y queda guardado en chase.env. Si el
// proveedor elegido no tiene clave configurada, Chase lo dice
// claro y ofrece los que sí están listos: nunca devuelve la
// tarea ni pide pegar la clave aquí.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/envfile"
	"github.com/iglm/chase/internal/model"
)

type pendingChoice struct {
	Kind    string   `json:"kind"` // "proveedor" | "modelo" | "aux:<clase>"
	Options []string `json:"options"`
	Unix    int64    `json:"unix"`
	Session string   `json:"session,omitempty"` // sesión que pidió la lista
}

func (a *Agent) pendingChoicePath() string {
	dir := filepath.Dir(a.LedgerPath)
	if dir == "" || dir == "." {
		dir = a.Cerebro
	}
	if dir == "" {
		return filepath.Join(os.TempDir(), "chase-eleccion-pendiente.json")
	}
	return filepath.Join(dir, "eleccion-pendiente.json")
}

// currentChoiceSession: identidad de la sesión del turno. La
// sesión puede no existir aún en el primer turno (Get devuelve
// nil), pero confirmID ya trae el ID del chat.
func (a *Agent) currentChoiceSession() string {
	if a.confirmID.sesion != "" {
		return a.confirmID.sesion
	}
	if a.currentSession != nil {
		return a.currentSession.ID
	}
	return ""
}

func (a *Agent) savePendingChoice(kind string, options []string) {
	sess := a.currentChoiceSession()
	b, err := json.Marshal(pendingChoice{Kind: kind, Options: options, Unix: time.Now().Unix(), Session: sess})
	if err == nil {
		_ = os.WriteFile(a.pendingChoicePath(), b, 0o600)
	}
}

func (a *Agent) loadPendingChoice() (pendingChoice, bool) {
	b, err := os.ReadFile(a.pendingChoicePath())
	if err != nil {
		return pendingChoice{}, false
	}
	var p pendingChoice
	if json.Unmarshal(b, &p) != nil || len(p.Options) == 0 {
		return pendingChoice{}, false
	}
	if time.Since(time.Unix(p.Unix, 0)) > 10*time.Minute {
		return pendingChoice{}, false
	}
	// La elección es de la sesión que pidió la lista: un número
	// pelado en otro chat no la reclama. Sin sesión en alguno de
	// los dos lados (CLI/tests) se acepta, como antes.
	if p.Session != "" {
		if cur := a.currentChoiceSession(); cur != "" && cur != p.Session {
			return pendingChoice{}, false
		}
	}
	return p, true
}

func (a *Agent) clearPendingChoice() { _ = os.Remove(a.pendingChoicePath()) }

var (
	providerSwitchRe = regexp.MustCompile(`(?i)^(cambia|cambiar|usa|usar|pon|poner|quiero|necesito)?\s*(de\s+|el\s+|la\s+|otro\s+|otra\s+)?(proveedor|api)\b\s*(a\s+|por\s+)?(.*)$`)
	bareChoiceRe     = regexp.MustCompile(`(?i)^(usa\s+el|pon\s+el|quiero\s+el|el|opci[oó]n|numero|número)?\s*([0-9]{1,3})\s*[.!]?$`)
	bareStrongRe     = regexp.MustCompile(`(?i)^(fuerte|strong)\s+(.+)$`)
)

// esSeleccionPendiente: el mensaje es una selección pelada de la
// lista recién mostrada (número, «fuerte N» o ID exacto de la
// lista). Sin elección pendiente vigente no reclama nada: un
// número suelto en conversación sigue siendo conversación.
func (a *Agent) esSeleccionPendiente(msg string) bool {
	plain := strings.Trim(normLow(msg), "¿?¡!., ")
	p, ok := a.loadPendingChoice()
	if !ok {
		return false
	}
	if bareChoiceRe.MatchString(plain) {
		return true
	}
	sel := plain
	if m := bareStrongRe.FindStringSubmatch(plain); m != nil {
		sel = strings.TrimSpace(m[2])
		if bareChoiceRe.MatchString(sel) {
			return true
		}
	}
	for _, id := range p.Options {
		if strings.EqualFold(sel, id) {
			return true
		}
	}
	return false
}

// pendingChoiceAnswer aplica la selección pelada de la lista
// pendiente: número = diario (o proveedor/auxiliar según la
// lista), «fuerte N» o «fuerte <id>» = modelo fuerte, ID exacto
// pelado = ese modelo. Aplica en vivo y guarda, sin reiniciar.
func (a *Agent) pendingChoiceAnswer(trim, plain string) (Reply, bool) {
	det := func(s string) (Reply, bool) { return Reply{Text: s, Route: "tool"}, true }
	p, ok := a.loadPendingChoice()
	if !ok {
		return Reply{}, false
	}
	strong := false
	sel := plain
	rawSel := strings.Trim(trim, "¿?¡!., ")
	if m := bareStrongRe.FindStringSubmatch(plain); m != nil {
		strong = true
		sel = strings.TrimSpace(m[2])
		if i := strings.Index(rawSel, " "); i >= 0 {
			rawSel = strings.TrimSpace(rawSel[i+1:])
		}
	}
	id := ""
	if m := bareChoiceRe.FindStringSubmatch(sel); m != nil {
		n, _ := strconv.Atoi(m[2])
		if n < 1 || n > len(p.Options) {
			return det(fmt.Sprintf("Esa opción no está en la lista que te di (1 a %d) 🐶. Dime el número otra vez, «fuerte <número>» o el ID exacto.", len(p.Options)))
		}
		id = p.Options[n-1]
	} else {
		for _, opt := range p.Options {
			if strings.EqualFold(rawSel, opt) {
				id = opt
				break
			}
		}
		if id == "" {
			return Reply{}, false
		}
	}
	a.clearPendingChoice()
	if p.Kind == "proveedor" && !strong {
		return det(a.applyProviderByID(id))
	}
	provider := ""
	if a.Client != nil {
		provider = model.ProviderName(a.Client.Snapshot().BaseURL)
	}
	if strings.HasPrefix(p.Kind, "aux:") && !strong {
		if class, ok := model.ParseAuxClass(strings.TrimPrefix(p.Kind, "aux:")); ok {
			return det(a.applyAux(class, id, provider))
		}
	}
	return det(a.applyModel(id, strong, provider))
}

// esComandoProveedor: /provider y /proveedor exactos y frases
// formales de cambio. /api NO es esto: es el bloque de conexión
// del dueño (apicli_answer.go), restaurado 2026-12-21.
func esComandoProveedor(msg string) bool {
	plain := strings.Trim(normLow(msg), "¿?¡!., ")
	switch plain {
	case "/provider", "/proveedor", "cambia de proveedor", "cambiar de proveedor",
		"quiero cambiar de proveedor", "usa otro proveedor", "otro proveedor",
		"cambia la api", "cambiar de api", "cambia de api", "usa otra api",
		"otra api", "proveedores", "que proveedores hay", "qué proveedores hay",
		"lista los proveedores", "cambia de modelo", "cambiar de modelo",
		"quiero cambiar de modelo", "usa otro modelo", "otro modelo",
		"prueba la api", "que modelo estas usando", "qué modelo estás usando",
		"que proveedor usas", "qué proveedor usas", "que api usas", "qué api usas":
		return true
	}
	return strings.HasPrefix(plain, "/provider@") || strings.HasPrefix(plain, "/proveedor@")
}

// proveedorAnswer handles provider/model switching in plain
// words. It runs before modelAnswer so the natural phrases win;
// /model keeps working exactly as before.
func (a *Agent) proveedorAnswer(trim, low string) (Reply, bool) {
	det := func(s string) (Reply, bool) { return Reply{Text: s, Route: "tool"}, true }
	plain := strings.Trim(low, "¿?¡!., ")
	// /provider y /proveedor exactos: lista numerada de
	// proveedores con opción local recomendada y auxiliares.
	// /api jamás entra aquí: es el bloque de conexión.
	if plain == "/provider" || plain == "/proveedor" ||
		strings.HasPrefix(plain, "/provider@") || strings.HasPrefix(plain, "/proveedor@") {
		return det(a.providerListText())
	}

	// Respuesta simple a una lista reciente: «42», «el 42»,
	// «fuerte 42» o el ID exacto pelado (Lucas, 2026-12-20:
	// /model listó 44 modelos y respondió solo «42»).
	if rep, ok := a.pendingChoiceAnswer(trim, plain); ok {
		return rep, true
	}

	// Intención con typos y forma «cómo»: «como te cambio de
	// roveesor.de api?» (Lucas, 2026-12-17) acciona igual que la
	// frase exacta: destino nombrado cambia en vivo; sin destino
	// explica y ofrece la lista numerada con comandos exactos.
	if target, ok := providerIntentFuzzy(trim); ok {
		if target != "" {
			id := target
			if id == "local" {
				id = "llamacpp"
			}
			if _, known := model.ProviderByID(id); known {
				return det(a.applyProviderByID(id))
			}
		}
		return det(a.providerHelpText())
	}

	switch plain {
	case "que modelo estas usando", "qué modelo estás usando", "que modelo usas",
		"cual modelo usas", "cuál modelo usas", "que proveedor usas",
		"qué proveedor usas", "que api usas", "qué api usas",
		"proveedor actual", "api actual", "con que modelo trabajas",
		"con qué modelo trabajas":
		return det(a.providerStatusText())
	case "cambia de modelo", "cambiar de modelo", "quiero cambiar de modelo",
		"usa otro modelo", "otro modelo", "cambia el modelo", "cambiar modelo":
		rep, ok := a.modelAnswer("/model", "/model")
		if !ok {
			return det(a.providerStatusText())
		}
		// modelAnswer ya guardó la elección pendiente y el pie
		// de la lista dice que vale responder solo el número.
		return rep, true
	case "cambia de proveedor", "cambiar de proveedor", "quiero cambiar de proveedor",
		"usa otro proveedor", "otro proveedor", "cambia la api", "cambiar de api",
		"usa otra api", "otra api", "la api fallo", "la api falló",
		"la api fallo, cambia", "la api falló, cambia", "no funciona la api",
		"la api no funciona", "fallo la api", "falló la api",
		"proveedores", "que proveedores hay", "qué proveedores hay",
		"lista los proveedores", "cambia de api":
		return det(a.providerListText())
	case "prueba la api", "prueba la conexión", "prueba la conexion",
		"probar conexion", "probar conexión", "la api funciona",
		"funciona la api":
		return det(a.testProviderText())
	}

	// «usa el proveedor groq», «cambia a openrouter», «pon groq».
	if m := providerSwitchRe.FindStringSubmatch(plain); m != nil {
		target := strings.TrimSpace(m[5])
		if target != "" {
			if _, ok := model.ProviderByID(target); ok {
				return det(a.applyProviderByID(target))
			}
		}
	}
	if strings.HasPrefix(plain, "cambia a ") || strings.HasPrefix(plain, "pasate a ") ||
		strings.HasPrefix(plain, "pásate a ") {
		target := strings.TrimSpace(plain[strings.LastIndex(plain, " a ")+3:])
		if _, ok := model.ProviderByID(target); ok {
			return det(a.applyProviderByID(target))
		}
	}
	return Reply{}, false
}

// providerStatusText: qué proveedor/modelo está activo, claro.
func (a *Agent) providerStatusText() string {
	if a.Client == nil || !a.Client.Available() {
		return "Ahora mismo no tengo API activa 🐶. Dime «cambia de proveedor» y te muestro opciones numeradas con cuáles ya tienen clave configurada; lo local sigue a 0 tokens mientras tanto."
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Proveedor activo: %s\nModelo diario: %s", a.Client.CurrentProviderName(), a.Client.Snapshot().Cheap)
	if a.Client.Snapshot().Strong != "" {
		fmt.Fprintf(&b, "\nModelo fuerte: %s", a.Client.Snapshot().Strong)
	}
	if chain := a.Client.ChainNames(); len(chain) > 1 {
		fmt.Fprintf(&b, "\nRespaldo automático si falla: %s", strings.Join(chain[1:], " → "))
	}
	if used := a.Client.LastSnapshot().Used; used != "" {
		fmt.Fprintf(&b, "\nÚltimo que respondió: %s", used)
	}
	b.WriteString("\n\nPara cambiar sin comandos: dime «cambia de modelo» o «cambia de proveedor» y responde el número. «Prueba la api» verifica la conexión a 0 tokens.")
	return b.String()
}

// providerListText: opciones numeradas con estado real.
func (a *Agent) providerListText() string {
	if a.Client == nil {
		a.Client = model.FromEnv()
		a.refrescarEleccionModeloForzada()
	}
	options := a.Client.ProviderOptions()
	ids := []string{"local-recomendado", "auxiliares-locales"}
	var b strings.Builder
	b.WriteString("Elige proveedor 🐶 Responde solo el número y sigo yo: si ya tiene clave, cambio en vivo sin reiniciar; si falta, te guío para ponerla segura sin pegarla en el chat.\n")
	b.WriteString("1) ⭐ Modelo local recomendado por Chase para este equipo — sin API, sin clave, 0 tokens (te digo cuál según tu RAM y lo descargo yo si me dices «descárgalo»)\n")
	b.WriteString("2) 🧩 Modelos auxiliares locales — qué clases corren en tu equipo y cuáles en tu API\n")
	for i, o := range options {
		ids = append(ids, o.Preset.ID)
		state := "falta clave en " + o.KeyEnvName()
		if o.Current {
			state = "← activo ahora"
		} else if o.Preset.Local {
			state = "local, sin clave (debe estar corriendo en tu equipo)"
		} else if o.Configured {
			state = "listo, clave en " + o.KeyEnvName()
		}
		fmt.Fprintf(&b, "%d) %s — %s\n", i+3, o.Preset.Name, state)
	}
	a.savePendingChoice("proveedor", ids)
	b.WriteString("\nEjemplo: responde «3» y quedo en OpenRouter con su modelo por defecto; luego «cambia de modelo» si quieres otro. Las claves nunca se pegan en el chat: viven en tu chase.env y se ponen con «chase setup» en tu equipo.")
	return b.String()
}

// applyProviderByID switches live, persists, and tests.
func (a *Agent) applyProviderByID(id string) string {
	if id == "local-recomendado" {
		if rep, ok := a.localModelAnswer("modelo local", "modelo local"); ok {
			return rep.Text
		}
		return "Dime «modelo local» y te recomiendo el adecuado para tu RAM 🐶."
	}
	if id == "auxiliares-locales" {
		return a.auxLocalList()
	}
	if a.Client == nil {
		a.Client = model.FromEnv()
		a.refrescarEleccionModeloForzada()
	}
	preset, ok := model.ProviderByID(id)
	if !ok || preset.ID == "custom" {
		return "No reconozco ese proveedor 🐶. Dime «cambia de proveedor» y responde el número de la lista."
	}
	if reason, applied := a.Client.ApplyProvider(preset); !applied {
		// Guía segura (Lucas, 2026-12-19): primero proveedor,
		// luego la clave por ruta segura, nunca en el chat.
		return "Elegiste " + preset.Name + " 🐶. Falta su clave API (" + reason + ").\n" +
			"No la pegues aquí en el chat. Ponla así, en tu equipo: corre «chase setup», elige " + preset.Name + " y pégala ahí donde no se ve; queda guardada en tu chase.env como " + preset.KeyEnv + ".\n" +
			"Modelo que usaré por defecto: " + preset.DefaultCheap + " (luego «cambia de modelo» si quieres otro).\n" +
			"Cuando la pongas, dime /provider, responde el número de " + preset.Name + " y cambio en vivo sin reiniciar. Mientras tanto sigues en " + a.Client.CurrentProviderName() + " (" + a.Client.Snapshot().Cheap + ")."
	}
	path := envfile.LoadedPath()
	persist := []struct{ k, v string }{
		{"CHASE_PROVIDER", preset.ID},
		{"CHASE_API_BASE", a.Client.Snapshot().BaseURL},
		{"CHASE_MODEL_CHEAP", a.Client.Snapshot().Cheap},
		{"CHASE_MODEL_STRONG", a.Client.Snapshot().Strong},
	}
	var persistErr error
	for _, kv := range persist {
		_ = os.Setenv(kv.k, kv.v)
		if err := envfile.Set(path, kv.k, kv.v); err != nil && persistErr == nil {
			persistErr = err
		}
	}
	// La elección compartida pasa a nombrar los modelos del
	// proveedor nuevo: en canales que sigan en el proveedor
	// viejo se ignora declarada, nunca se aplica a ciegas.
	_, _ = a.guardarEleccionModelo(func(e *eleccionModelo) {
		e.Diario = a.Client.Snapshot().Cheap
		e.Fuerte = a.Client.Snapshot().Strong
		e.Auxiliares = nil
	})
	text := fmt.Sprintf("Listo ✅ Ahora trabajo con %s, modelo diario %s", preset.Name, a.Client.Snapshot().Cheap)
	if a.Client.Snapshot().Strong != "" {
		text += ", fuerte " + a.Client.Snapshot().Strong
	}
	text += ", activo desde ya sin reiniciar"
	if persistErr != nil {
		text += " (ojo: no pude guardarlo en " + path + ": " + persistErr.Error() + "; al reiniciar volvería el anterior)"
	} else {
		text += " y guardado en " + path
	}
	text += ".\n" + a.testProviderText()
	text += "\nSi este también falla, caigo automáticamente al respaldo configurado y te aviso; o dime «cambia de proveedor» otra vez."
	return text
}

// testProviderText probes the active catalog at 0 tokens.
func (a *Agent) testProviderText() string {
	if a.Client == nil || !a.Client.Available() {
		return "No hay proveedor activo para probar 🐶. Dime «cambia de proveedor» y elige uno listo."
	}
	n, err := a.Client.TestConnection(a.ctxTurno())
	if err != nil {
		return fmt.Sprintf("❌ %s (%s) no respondió la prueba: %s\nDime «cambia de proveedor» y responde el número de otro listo; tu mensaje no se pierde, lo local sigue a 0 tokens.",
			a.Client.CurrentProviderName(), a.Client.Snapshot().Cheap, err.Error())
	}
	return fmt.Sprintf("✅ Conexión buena con %s: catálogo vivo con %d modelos, diario %s (prueba a 0 tokens).",
		a.Client.CurrentProviderName(), n, a.Client.Snapshot().Cheap)
}

// --- Superficie para el desktop (selector visible) ---

// ProviderState is the desktop selector state: active
// provider/model plus every option with its readiness. No keys.
type ProviderState struct {
	Provider     string           `json:"provider"`
	ProviderID   string           `json:"provider_id"`
	ModelDaily   string           `json:"model_daily"`
	ModelStrong  string           `json:"model_strong"`
	LastUsed     string           `json:"last_used,omitempty"`
	LastFallback string           `json:"last_fallback,omitempty"`
	Chain        []string         `json:"chain,omitempty"`
	Options      []ProviderOption `json:"options"`
}

// ProviderOption is one desktop selector row.
type ProviderOption struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Current      bool   `json:"current"`
	Configured   bool   `json:"configured"`
	Local        bool   `json:"local"`
	KeyEnv       string `json:"key_env"`
	DefaultModel string `json:"default_model"`
}

// ProviderState returns the selector state for the desktop.
func (a *Agent) ProviderState() ProviderState {
	a.refrescarEleccionModelo()
	if a.Client == nil {
		a.Client = model.FromEnv()
		a.refrescarEleccionModeloForzada()
	}
	last := a.Client.LastSnapshot()
	st := ProviderState{
		Provider: a.Client.CurrentProviderName(), ProviderID: a.Client.Snapshot().Provider,
		ModelDaily: a.Client.Snapshot().Cheap, ModelStrong: a.Client.Snapshot().Strong,
		LastUsed: last.Used, LastFallback: last.Fallback,
		Chain: a.Client.ChainNames(),
	}
	for _, o := range a.Client.ProviderOptions() {
		st.Options = append(st.Options, ProviderOption{
			ID: o.Preset.ID, Name: o.Preset.Name, Current: o.Current,
			Configured: o.Configured, Local: o.Preset.Local,
			KeyEnv: o.KeyEnvName(), DefaultModel: o.Preset.DefaultCheap,
		})
	}
	return st
}

// SwitchProvider applies a provider by ID from the desktop and
// returns the same clear message as natural language.
func (a *Agent) SwitchProvider(id string) string { return a.applyProviderByID(id) }

// SwitchModel applies a daily/strong model from the desktop.
func (a *Agent) SwitchModel(id string, strong bool) string {
	if a.Client == nil {
		a.Client = model.FromEnv()
		a.refrescarEleccionModeloForzada()
	}
	return a.applyModel(id, strong, model.ProviderName(a.Client.Snapshot().BaseURL))
}

// TestProvider probes the active connection from the desktop.
func (a *Agent) TestProvider() string { return a.testProviderText() }

// ListProviderModels returns the live catalog IDs for the
// desktop model selector (0 tokens).
func (a *Agent) ListProviderModels() ([]string, error) {
	if a.Client == nil {
		a.Client = model.FromEnv()
		a.refrescarEleccionModeloForzada()
	}
	models, err := a.Client.ListModels(a.ctxTurno())
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(models))
	for i, m := range models {
		ids[i] = m.ID
	}
	a.saveModelList(ids)
	return ids, nil
}
