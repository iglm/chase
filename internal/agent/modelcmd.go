package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/iglm/chase/internal/envfile"
	"github.com/iglm/chase/internal/model"
)

// /model (Lucas 2026-12-15): Chase lee los modelos disponibles
// desde la API configurada (GET /models, 0 tokens) y deja cambiar
// de modelo para seguir trabajando sin reiniciar ni repetir setup:
//
//	/model                    lista numerada (con filtro si son muchos)
//	/model deepseek           filtra por texto
//	/model 12                 diario = número 12 de la última lista
//	/model deepseek/deepseek-v4.1-flash   diario = ID exacto
//	/model fuerte 3 | /model fuerte <id>  modelo fuerte
//	/model actual             qué modelo está puesto
//
// También en lenguaje natural: «qué modelos hay», «cambia el
// modelo a X», «modelo actual». El cambio se aplica en vivo y se
// guarda en chase.env (CHASE_MODEL_CHEAP / CHASE_MODEL_STRONG).
//
// Modelos auxiliares por clase, tipo Hermes (Lucas 2026-12-15):
// /model auxiliares muestra las clases (visión, imagen, video,
// voz, transcripción, embeddings, decisiones); /model vision lista
// solo los modelos de tu API que sirven para esa clase según las
// modalidades que la propia API publica; /model vision 3 pone ese
// como auxiliar de visión. Herramientas locales primero siempre:
// el auxiliar solo entra cuando lo local no alcanza.

const modelListCap = 50

func (a *Agent) modelListCachePath() string {
	dir := filepath.Dir(a.LedgerPath)
	if dir == "" || dir == "." {
		dir = a.Cerebro
	}
	if dir == "" {
		dir = "."
	}
	return filepath.Join(dir, "model-list.json")
}

func (a *Agent) saveModelList(ids []string) {
	if b, err := json.Marshal(ids); err == nil {
		_ = os.WriteFile(a.modelListCachePath(), b, 0o600)
	}
}

func (a *Agent) loadModelList() []string {
	b, err := os.ReadFile(a.modelListCachePath())
	if err != nil {
		return nil
	}
	var ids []string
	if json.Unmarshal(b, &ids) != nil {
		return nil
	}
	return ids
}

func modelLine(i int, m model.ModelInfo, current string) string {
	s := fmt.Sprintf("%d) %s", i+1, m.ID)
	if m.HasPricing {
		if m.PromptUSD == 0 && m.OutputUSD == 0 {
			s += " · gratis"
		} else {
			s += fmt.Sprintf(" · US$%.3g entrada / US$%.3g salida por 1M tokens", m.PromptUSD, m.OutputUSD)
		}
	}
	if m.ID == current {
		s += " ← actual"
	}
	return s
}

func (a *Agent) modelAnswer(trim, low string) (Reply, bool) {
	det := func(s string) (Reply, bool) { return Reply{Text: s, Route: "tool"}, true }

	arg := ""
	switch {
	case low == "/model" || low == "/models" || low == "que modelos hay" || low == "qué modelos hay" ||
		low == "modelos disponibles" || low == "lista los modelos" || low == "lista modelos":
		// arg vacío = listar
	case strings.HasPrefix(low, "/model ") || strings.HasPrefix(low, "/models "):
		arg = strings.TrimSpace(trim[strings.Index(trim, " ")+1:])
	case strings.HasPrefix(low, "cambia el modelo a ") || strings.HasPrefix(low, "cambiar el modelo a ") ||
		strings.HasPrefix(low, "usa el modelo ") || strings.HasPrefix(low, "pon el modelo "):
		arg = strings.TrimSpace(trim[strings.LastIndex(low, " a ")+3:])
		if strings.HasPrefix(low, "usa el modelo ") {
			arg = strings.TrimSpace(trim[len("usa el modelo "):])
		}
		if strings.HasPrefix(low, "pon el modelo ") {
			arg = strings.TrimSpace(trim[len("pon el modelo "):])
		}
	case low == "modelos auxiliares" || low == "modelos por clase" || low == "/model auxiliares" || low == "/model aux":
		arg = "auxiliares"
	case low == "modelo actual" || low == "que modelo usas" || low == "qué modelo usas" || low == "/model actual":
		arg = "actual"
	default:
		return Reply{}, false
	}

	if normLow(arg) == "auxiliares" {
		return det(a.auxList())
	}
	if a.Client == nil || !a.Client.Available() {
		return det("Todavía no hay API con clave configurada 🐶, así que no tengo catálogo que leer. Corre «chase setup», elige tu proveedor (OpenRouter viene listo, solo pegas la clave) y luego dime /model.")
	}
	provider := model.ProviderName(a.Client.BaseURL)

	if normLow(arg) == "actual" {
		base := a.Client.BaseURL
		if model.IsLegacyBase(base) {
			base = "configuración existente; recomendado migrar a OpenRouter u oficial/local"
		}
		s := fmt.Sprintf("Modelo actual 🐶\n· Proveedor: %s (%s)\n· Diario: %s", provider, base, a.Client.Cheap)
		if a.Client.Strong != "" {
			s += "\n· Fuerte: " + a.Client.Strong
		}
		s += "\n" + a.auxList()
		s += "\n\nDime /model para ver los disponibles en tu API y cambiar."
		return det(s)
	}

	// ¿Clase auxiliar? /model vision [filtro|número|id]
	if fields := strings.Fields(arg); len(fields) > 0 {
		if class, ok := model.ParseAuxClass(normLow(fields[0])); ok {
			rest := strings.TrimSpace(strings.TrimPrefix(arg, fields[0]))
			if rest != "" {
				if id, ok2 := a.resolveModelSel(rest); ok2 {
					return det(a.applyAux(class, id, provider))
				}
			}
			return det(a.listAuxClass(class, rest, provider))
		}
	}

	// ¿Cambio directo? fuerte <x> | <número> | <id con / o . o ->
	strong := false
	sel := arg
	if l := normLow(arg); strings.HasPrefix(l, "fuerte ") || strings.HasPrefix(l, "strong ") {
		strong = true
		sel = strings.TrimSpace(arg[strings.Index(arg, " ")+1:])
	}
	if sel != "" {
		if id, ok := a.resolveModelSel(sel); ok {
			return det(a.applyModel(id, strong, provider))
		}
		// No es número ni ID conocido: se trata como filtro de lista.
		if strong {
			return det("No encontré «" + sel + "» 🐶. Dime /model para ver la lista numerada de tu API y luego /model fuerte <número>.")
		}
	}

	// Listar desde la API en vivo.
	models, err := a.Client.ListModels(context.Background())
	if err != nil {
		return det("No pude leer los modelos de tu API 🐶: " + err.Error() + "\nSigues con " + a.Client.Cheap + ", sin cambios.")
	}
	filter := normLow(sel)
	var shown []model.ModelInfo
	for _, m := range models {
		if filter == "" || strings.Contains(normLow(m.ID+" "+m.Name), filter) {
			shown = append(shown, m)
		}
	}
	if len(shown) == 0 {
		return det(fmt.Sprintf("Tu API (%s) tiene %d modelos, pero ninguno coincide con «%s» 🐶. Prueba /model sin filtro o con otra palabra (ej.: /model flash).", provider, len(models), sel))
	}
	ids := make([]string, len(shown))
	for i, m := range shown {
		ids[i] = m.ID
	}
	a.saveModelList(ids)

	var b strings.Builder
	fmt.Fprintf(&b, "Modelos en tu API 🐶 · %s · %d disponibles", provider, len(models))
	if filter != "" {
		fmt.Fprintf(&b, ", %d coinciden con «%s»", len(shown), sel)
	}
	fmt.Fprintf(&b, "\nDiario actual: %s", a.Client.Cheap)
	if a.Client.Strong != "" {
		fmt.Fprintf(&b, " · Fuerte: %s", a.Client.Strong)
	}
	b.WriteString("\n\n")
	n := len(shown)
	if n > modelListCap {
		n = modelListCap
	}
	for i := 0; i < n; i++ {
		b.WriteString(modelLine(i, shown[i], a.Client.Cheap) + "\n")
	}
	if len(shown) > n {
		fmt.Fprintf(&b, "… y %d más. Filtra con /model <palabra> (ej.: /model flash, /model deepseek, /model free).\n", len(shown)-n)
	}
	b.WriteString("\nPara cambiar y seguir trabajando: /model <número> (diario) o /model fuerte <número>. También vale el ID exacto. Queda guardado, sin reiniciar. 0 tokens.")
	return det(b.String())
}

// resolveModelSel turns a number (last shown list) or an exact ID
// present in the cached catalog into a model ID.
func (a *Agent) resolveModelSel(sel string) (string, bool) {
	ids := a.loadModelList()
	if n, err := strconv.Atoi(sel); err == nil {
		if n >= 1 && n <= len(ids) {
			return ids[n-1], true
		}
		return "", false
	}
	for _, id := range ids {
		if id == sel {
			return id, true
		}
	}
	// ID exacto aunque no hayamos listado en esta sesión: forma de
	// ID de catálogo (con / o con guión y punto) y sin espacios.
	if !strings.Contains(sel, " ") && (strings.Contains(sel, "/") ||
		(strings.Contains(sel, "-") && strings.Contains(sel, "."))) {
		return sel, true
	}
	return "", false
}

func (a *Agent) applyModel(id string, strong bool, provider string) string {
	key, tier := "CHASE_MODEL_CHEAP", "diario"
	if strong {
		key, tier = "CHASE_MODEL_STRONG", "fuerte"
		a.Client.SetStrong(id)
	} else {
		a.Client.SetDaily(id)
	}
	_ = os.Setenv(key, id)
	path := envfile.LoadedPath()
	if err := envfile.Set(path, key, id); err != nil {
		return fmt.Sprintf("Modelo %s cambiado en vivo a %s 🐶 (%s), pero no pude guardarlo en %s: %v. Al reiniciar volvería el anterior; dime y lo revisamos.", tier, id, provider, path, err)
	}
	return fmt.Sprintf("Listo 🐶: modelo %s = %s (%s), guardado en %s y activo desde ya, sin reiniciar. Pregúntame algo y trabajo con ese. Con /model ves la lista otra vez; con status ves saldo y tokens.", tier, id, provider, path)
}

// auxList renders the auxiliary slots by class. Local tools first:
// the slot is only consulted when the deterministic local path
// cannot do the job.
func (a *Agent) auxList() string {
	client := a.Client
	if client == nil {
		client = &model.Client{}
	}
	var b strings.Builder
	b.WriteString("Modelos auxiliares por clase 🐶 (herramientas locales primero siempre; el auxiliar solo entra cuando lo local no alcanza)\n")
	for _, slot := range client.AuxModels() {
		state := "sin configurar"
		if slot.Configured && slot.Auto {
			state = slot.Model + " (auto: tu modelo diario)"
		} else if slot.Configured {
			state = slot.Model
		} else if slot.Model != "" {
			state = slot.Model + " (falta clave/base para esa clase)"
		}
		fmt.Fprintf(&b, "· %s [%s]: %s\n", slot.LabelES, slot.Class, state)
	}
	b.WriteString("Para poner uno: /model vision (lista solo los de esa clase en tu API) y luego /model vision <número>. Igual con imagen, video, voz, transcripcion, embeddings y decisiones.")
	return b.String()
}

func (a *Agent) applyAux(class model.AuxClass, id, provider string) string {
	a.Client.SetAux(class, id)
	env := "CHASE_MODEL_" + strings.ToUpper(string(class))
	path := envfile.LoadedPath()
	if err := envfile.Set(path, env, id); err != nil {
		return fmt.Sprintf("Auxiliar de %s cambiado en vivo a %s 🐶 (%s), pero no pude guardarlo en %s: %v.", class, id, provider, path, err)
	}
	return fmt.Sprintf("Listo 🐶: modelo auxiliar de %s = %s (%s), guardado en %s y activo desde ya. Lo local sigue primero; este entra solo cuando lo local no alcanza. Con /model auxiliares ves todas las clases.", class, id, provider, path)
}

// listAuxClass lists only catalog models the API itself marks as
// serving this class (published modalities / clear ID hints).
func (a *Agent) listAuxClass(class model.AuxClass, filter, provider string) string {
	models, err := a.Client.ListModels(context.Background())
	if err != nil {
		return "No pude leer los modelos de tu API 🐶: " + err.Error()
	}
	f := normLow(filter)
	var shown []model.ModelInfo
	for _, m := range models {
		serves := false
		for _, c := range model.ClassifyModel(m) {
			if c == class {
				serves = true
			}
		}
		if serves && (f == "" || strings.Contains(normLow(m.ID+" "+m.Name), f)) {
			shown = append(shown, m)
		}
	}
	if len(shown) == 0 {
		return fmt.Sprintf("Tu API (%s) no publica modelos de la clase %s que coincidan 🐶. Puede que esa API no declare modalidades; igual puedes poner el ID exacto: /model %s <id>.", provider, class, class)
	}
	ids := make([]string, len(shown))
	for i, m := range shown {
		ids[i] = m.ID
	}
	a.saveModelList(ids)
	var b strings.Builder
	fmt.Fprintf(&b, "Modelos de %s en tu API 🐶 · %s · %d de esa clase\n\n", class, provider, len(shown))
	n := len(shown)
	if n > modelListCap {
		n = modelListCap
	}
	for i := 0; i < n; i++ {
		b.WriteString(modelLine(i, shown[i], "") + "\n")
	}
	if len(shown) > n {
		fmt.Fprintf(&b, "… y %d más. Filtra con /model %s <palabra>.\n", len(shown)-n, class)
	}
	fmt.Fprintf(&b, "\nPara ponerlo de auxiliar: /model %s <número>. 0 tokens.", class)
	return b.String()
}
