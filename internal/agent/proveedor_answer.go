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
	"context"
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
	Kind    string   `json:"kind"` // "proveedor" | "modelo"
	Options []string `json:"options"`
	Unix    int64    `json:"unix"`
}

func (a *Agent) pendingChoicePath() string {
	dir := filepath.Dir(a.LedgerPath)
	if dir == "" || dir == "." {
		dir = a.Cerebro
	}
	if dir == "" {
		dir = "."
	}
	return filepath.Join(dir, "eleccion-pendiente.json")
}

func (a *Agent) savePendingChoice(kind string, options []string) {
	b, err := json.Marshal(pendingChoice{Kind: kind, Options: options, Unix: time.Now().Unix()})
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
	return p, true
}

func (a *Agent) clearPendingChoice() { _ = os.Remove(a.pendingChoicePath()) }

var (
	providerSwitchRe = regexp.MustCompile(`(?i)^(cambia|cambiar|usa|usar|pon|poner|quiero|necesito)?\s*(de\s+|el\s+|la\s+|otro\s+|otra\s+)?(proveedor|api)\b\s*(a\s+|por\s+)?(.*)$`)
	bareChoiceRe     = regexp.MustCompile(`(?i)^(usa\s+el|pon\s+el|quiero\s+el|el|opci[oó]n|numero|número)?\s*([0-9]{1,2})\s*[.!]?$`)
)

// providerActionButtons: las tres acciones de siempre, para
// tocar en Telegram o decir en cualquier canal.
func providerActionButtons() []ReplyButton {
	return []ReplyButton{
		{Label: "🔀 Cambiar proveedor", Say: "cambia de proveedor"},
		{Label: "🧠 Cambiar modelo", Say: "cambia de modelo"},
		{Label: "✅ Probar conexión", Say: "prueba la api"},
	}
}

// providerListButtons: un botón por proveedor que ya se puede
// usar (clave configurada o local). Los que faltan por clave no
// llevan botón: tocarlos solo daría un error; en el texto sí
// salen con la variable que falta.
func (a *Agent) providerListButtons() []ReplyButton {
	if a.Client == nil {
		a.Client = model.FromEnv()
	}
	var out []ReplyButton
	for _, o := range a.Client.ProviderOptions() {
		if !o.Configured && !o.Preset.Local && !o.Current {
			continue
		}
		name := o.Preset.Name
		if i := strings.Index(name, " ("); i >= 0 {
			name = name[:i]
		}
		label, say := name, "usa el proveedor "+o.Preset.ID
		switch {
		case o.Current:
			label, say = "● "+name+" (activo)", "que proveedor usas"
		case o.Preset.Local:
			label = "🏠 " + name
		}
		out = append(out, ReplyButton{Label: label, Say: say})
		if len(out) >= 14 {
			break
		}
	}
	return append(out, ReplyButton{Label: "🧠 Cambiar modelo", Say: "cambia de modelo"})
}

// proveedorAnswer handles provider/model switching in plain
// words. It runs before modelAnswer so the natural phrases win;
// /model keeps working exactly as before.
func (a *Agent) proveedorAnswer(trim, low string) (Reply, bool) {
	det := func(s string) (Reply, bool) { return Reply{Text: s, Route: "tool"}, true }
	detB := func(s string, b []ReplyButton) (Reply, bool) {
		return Reply{Text: s, Route: "tool", Buttons: b}, true
	}
	plain := strings.Trim(low, "¿?¡!., ")
	// «cambia de proveedor por favor» es la misma orden.
	plain = strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(plain, " por favor"), " porfa"))

	// Respuesta simple a una lista reciente: «2», «el 2».
	if m := bareChoiceRe.FindStringSubmatch(plain); m != nil {
		if p, ok := a.loadPendingChoice(); ok {
			n, _ := strconv.Atoi(m[2])
			if n >= 1 && n <= len(p.Options) {
				a.clearPendingChoice()
				if p.Kind == "proveedor" {
					return detB(a.applyProviderByID(p.Options[n-1]), providerActionButtons())
				}
				provider := ""
				if a.Client != nil {
					provider = model.ProviderName(a.Client.BaseURL)
				}
				return detB(a.applyModel(p.Options[n-1], false, provider), providerActionButtons())
			}
			return det(fmt.Sprintf("Esa opción no está en la lista que te di (1 a %d). Dime el número otra vez o «cambia de proveedor».", len(p.Options)))
		}
		return Reply{}, false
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
				return detB(a.applyProviderByID(id), providerActionButtons())
			}
		}
		return detB(a.providerHelpText(), a.providerListButtons())
	}

	switch plain {
	case "que modelo estas usando", "que modelo usas", "cual modelo usas",
		"que proveedor usas", "que api usas", "que api estas usando",
		"proveedor actual", "api actual", "con que modelo trabajas",
		"cual es tu modelo", "cual es tu proveedor", "que modelo tienes puesto",
		"que proveedor tienes puesto", "modelo y proveedor", "proveedor y modelo":
		return detB(a.providerStatusText(), providerActionButtons())
	case "cambia de modelo", "cambiar de modelo", "quiero cambiar de modelo",
		"usa otro modelo", "otro modelo", "cambia el modelo", "cambiar modelo",
		"cambiame el modelo", "cambiame de modelo", "ponme otro modelo",
		"quiero otro modelo", "muestrame los modelos", "que otros modelos hay",
		"como cambio de modelo", "como te cambio de modelo", "cambia modelo":
		rep, ok := a.modelAnswer("/model", "/model")
		if !ok {
			return det(a.providerStatusText())
		}
		if ids := a.loadModelList(); len(ids) > 0 {
			a.savePendingChoice("modelo", ids)
			rep.Text += "\n\nResponde solo el número (ej.: «2») y lo cambio en vivo, sin reiniciar."
		}
		if len(rep.Buttons) == 0 {
			rep.Buttons = providerActionButtons()
		}
		return rep, true
	case "cambia de proveedor", "cambiar de proveedor", "quiero cambiar de proveedor",
		"usa otro proveedor", "otro proveedor", "cambia la api", "cambiar de api",
		"usa otra api", "otra api", "la api fallo", "la api fallo, cambia",
		"no funciona la api", "la api no funciona", "fallo la api",
		"proveedores", "que proveedores hay", "lista los proveedores",
		"cambia de api", "cambiame de proveedor", "cambiame la api",
		"ponme otro proveedor", "quiero otra api", "quiero otro proveedor",
		"muestrame los proveedores", "que otros proveedores hay",
		"se cayo la api", "la api esta caida", "no responde la api",
		"la api no responde", "esta fallando la api", "como cambio de proveedor",
		"como te cambio de proveedor", "cambia proveedor", "cambia api":
		return detB(a.providerListText(), a.providerListButtons())
	case "prueba la api", "prueba la conexion", "probar conexion",
		"la api funciona", "funciona la api", "prueba el proveedor",
		"prueba tu api", "revisa la api", "revisa la conexion",
		"prueba la conexion de la api":
		return detB(a.testProviderText(), providerActionButtons())
	}

	// «usa el proveedor groq», «cambia a openrouter», «pon groq».
	if m := providerSwitchRe.FindStringSubmatch(plain); m != nil {
		target := strings.TrimSpace(m[5])
		if target != "" {
			if _, ok := model.ProviderByID(target); ok {
				return detB(a.applyProviderByID(target), providerActionButtons())
			}
		}
	}
	if strings.HasPrefix(plain, "cambia a ") || strings.HasPrefix(plain, "pasate a ") ||
		strings.HasPrefix(plain, "pásate a ") {
		target := strings.TrimSpace(plain[strings.LastIndex(plain, " a ")+3:])
		if _, ok := model.ProviderByID(target); ok {
			return detB(a.applyProviderByID(target), providerActionButtons())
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
	fmt.Fprintf(&b, "Proveedor activo: %s\nModelo diario: %s", a.Client.CurrentProviderName(), a.Client.Cheap)
	if a.Client.Strong != "" {
		fmt.Fprintf(&b, "\nModelo fuerte: %s", a.Client.Strong)
	}
	if chain := a.Client.ChainNames(); len(chain) > 1 {
		fmt.Fprintf(&b, "\nSi el principal falla, respondo con el respaldo en este orden: %s. Es automático y temporal: no cambia tu configuración y te aviso en la respuesta cuando pase.", strings.Join(chain[1:], " → "))
	}
	if a.Client.LastUsed != "" {
		fmt.Fprintf(&b, "\nÚltimo que respondió: %s", a.Client.LastUsed)
	}
	b.WriteString("\n\nPara cambiar sin comandos: dime «cambia de modelo» o «cambia de proveedor» y responde el número (en Telegram también puedes tocar los botones). «Prueba la api» verifica la conexión a 0 tokens.")
	return b.String()
}

// providerListText: opciones numeradas con estado real.
func (a *Agent) providerListText() string {
	if a.Client == nil {
		a.Client = model.FromEnv()
	}
	options := a.Client.ProviderOptions()
	ids := make([]string, len(options))
	var b strings.Builder
	b.WriteString("Proveedores que puedes usar 🐶 (responde solo el número y cambio en vivo, sin reiniciar):\n")
	for i, o := range options {
		ids[i] = o.Preset.ID
		state := "falta clave en " + o.KeyEnvName()
		if o.Current {
			state = "← activo ahora"
		} else if o.Preset.Local {
			state = "local, sin clave (debe estar corriendo en tu equipo)"
		} else if o.Configured {
			state = "listo, clave en " + o.KeyEnvName()
		}
		fmt.Fprintf(&b, "%d) %s — %s\n", i+1, o.Preset.Name, state)
	}
	a.savePendingChoice("proveedor", ids)
	b.WriteString("\nEjemplo: responde «1» (o toca el botón del proveedor en Telegram) y quedo en ese proveedor con su modelo por defecto; luego «cambia de modelo» si quieres otro. Las claves nunca se pegan en el chat: viven en tu chase.env.")
	return b.String()
}

// applyProviderByID switches live, persists, and tests.
func (a *Agent) applyProviderByID(id string) string {
	if a.Client == nil {
		a.Client = model.FromEnv()
	}
	preset, ok := model.ProviderByID(id)
	if !ok || preset.ID == "custom" {
		return "No reconozco ese proveedor 🐶. Dime «cambia de proveedor» y responde el número de la lista."
	}
	if reason, applied := a.Client.ApplyProvider(preset); !applied {
		return "No pude cambiar a " + preset.Name + ": " + reason +
			".\nMientras tanto sigues en " + a.Client.CurrentProviderName() +
			" (" + a.Client.Cheap + "). Dime «cambia de proveedor» para ver cuáles ya están listos."
	}
	path := envfile.LoadedPath()
	persist := []struct{ k, v string }{
		{"CHASE_PROVIDER", preset.ID},
		{"CHASE_API_BASE", a.Client.BaseURL},
		{"CHASE_MODEL_CHEAP", a.Client.Cheap},
		{"CHASE_MODEL_STRONG", a.Client.Strong},
	}
	var persistErr error
	for _, kv := range persist {
		_ = os.Setenv(kv.k, kv.v)
		if err := envfile.Set(path, kv.k, kv.v); err != nil && persistErr == nil {
			persistErr = err
		}
	}
	text := fmt.Sprintf("Listo ✅ Ahora trabajo con %s, modelo diario %s", preset.Name, a.Client.Cheap)
	if a.Client.Strong != "" {
		text += ", fuerte " + a.Client.Strong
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
	n, err := a.Client.TestConnection(context.Background())
	if err != nil {
		return fmt.Sprintf("❌ %s (%s) no respondió la prueba: %s\nDime «cambia de proveedor» y responde el número de otro listo; tu mensaje no se pierde, lo local sigue a 0 tokens.",
			a.Client.CurrentProviderName(), a.Client.Cheap, err.Error())
	}
	return fmt.Sprintf("✅ Conexión buena con %s: catálogo vivo con %d modelos, diario %s (prueba a 0 tokens).",
		a.Client.CurrentProviderName(), n, a.Client.Cheap)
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
	if a.Client == nil {
		a.Client = model.FromEnv()
	}
	st := ProviderState{
		Provider: a.Client.CurrentProviderName(), ProviderID: a.Client.Provider,
		ModelDaily: a.Client.Cheap, ModelStrong: a.Client.Strong,
		LastUsed: a.Client.LastUsed, LastFallback: a.Client.LastFallback,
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
	}
	return a.applyModel(id, strong, model.ProviderName(a.Client.BaseURL))
}

// TestProvider probes the active connection from the desktop.
func (a *Agent) TestProvider() string { return a.testProviderText() }

// ListProviderModels returns the live catalog IDs for the
// desktop model selector (0 tokens).
func (a *Agent) ListProviderModels() ([]string, error) {
	if a.Client == nil {
		a.Client = model.FromEnv()
	}
	models, err := a.Client.ListModels(context.Background())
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
