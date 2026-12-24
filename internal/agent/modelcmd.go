package agent

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/iglm/chase/internal/envfile"
	"github.com/iglm/chase/internal/localmodel"
	"github.com/iglm/chase/internal/model"
)

// /model (Lucas 2026-12-15): Chase lee los modelos disponibles
// desde la API configurada (GET /models, 0 tokens) y deja cambiar
// de modelo para seguir trabajando sin reiniciar ni repetir setup:
//
//	/model                    lista numerada (con filtro si son muchos)
//	/model deepseek           filtra por texto
//	/model 12                 diario = número 12 de la última lista
//	12                        igual, pelado tras la lista (Lucas 2026-12-20:
//	                          /model listó 44 y respondió solo «42»)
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
	// Precio siempre visible (Lucas 2026-12-15): el que lista tu
	// propia API, o declarado sin precio cuando no lo publica.
	if price := m.PriceLabel("es"); price != "" {
		s += " · " + price
	} else {
		s += " · sin precio publicado en tu API"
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
	case low == "auxiliares locales" || low == "modelos auxiliares locales" || low == "/model auxiliares locales" || low == "auxiliares en local":
		arg = "auxiliares-locales"
	case low == "modelo actual" || low == "que modelo usas" || low == "qué modelo usas" || low == "/model actual":
		arg = "actual"
	default:
		return Reply{}, false
	}

	if normLow(arg) == "auxiliares activar" || normLow(arg) == "auxiliares openrouter" || low == "activa los auxiliares" || low == "activar auxiliares" {
		return det(a.applyAuxPack())
	}
	if normLow(arg) == "auxiliares" {
		return det(a.auxListWithRecommendations())
	}
	if arg == "auxiliares-locales" {
		return det(a.auxLocalList())
	}
	if a.Client == nil || !a.Client.Available() {
		return det("Todavía no hay API con clave configurada 🐶, así que no tengo catálogo que leer. Corre «chase setup», elige tu proveedor (OpenRouter viene listo, solo pegas la clave) y luego dime /model.")
	}
	provider := model.ProviderName(a.Client.Snapshot().BaseURL)

	if normLow(arg) == "actual" {
		base := a.Client.Snapshot().BaseURL
		if model.IsLegacyBase(base) {
			base = "configuración existente; recomendado migrar a OpenRouter u oficial/local"
		}
		s := fmt.Sprintf("Modelo actual 🐶\n· Proveedor: %s (%s)\n· Diario: %s", provider, base, a.Client.Snapshot().Cheap)
		if a.Client.Snapshot().Strong != "" {
			s += "\n· Fuerte: " + a.Client.Snapshot().Strong
		}
		s += "\n· " + a.fuenteModeloLinea()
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
	models, err := a.Client.ListModels(a.ctxTurno())
	if err != nil {
		return det("No pude leer los modelos de tu API 🐶: " + err.Error() + "\nSigues con " + a.Client.Snapshot().Cheap + ", sin cambios.")
	}
	byPrice := normLow(sel) == "baratos" || normLow(sel) == "precios" || normLow(sel) == "precio"
	filter := normLow(sel)
	if byPrice {
		filter = ""
	}
	var shown []model.ModelInfo
	for _, m := range models {
		if filter == "" || strings.Contains(normLow(m.ID+" "+m.Name), filter) {
			shown = append(shown, m)
		}
	}
	if len(shown) == 0 {
		return det(fmt.Sprintf("Tu API (%s) tiene %d modelos, pero ninguno coincide con «%s» 🐶. Prueba /model sin filtro o con otra palabra (ej.: /model flash).", provider, len(models), sel))
	}
	if byPrice {
		model.SortByPrice(shown)
	}
	ids := make([]string, len(shown))
	for i, m := range shown {
		ids[i] = m.ID
	}
	a.saveModelList(ids)
	// Elección pendiente (Lucas, 2026-12-20): tras listar, el
	// turno siguiente acepta el número pelado («42»), «fuerte
	// 42» o el ID exacto, sin obligar a repetir /model. Antes
	// solo la guardaba «cambia de modelo» y /model directo
	// dejaba el «42» sin reclamar.
	a.savePendingChoice("modelo", ids)

	var b strings.Builder
	fmt.Fprintf(&b, "Modelos en tu API 🐶 · %s · %d disponibles", provider, len(models))
	if filter != "" {
		fmt.Fprintf(&b, ", %d coinciden con «%s»", len(shown), sel)
	}
	if byPrice {
		b.WriteString(", ordenados del más barato al más caro según el precio de tu API")
	}
	fmt.Fprintf(&b, "\nDiario actual: %s", a.Client.Snapshot().Cheap)
	if a.Client.Snapshot().Strong != "" {
		fmt.Fprintf(&b, " · Fuerte: %s", a.Client.Snapshot().Strong)
	}
	fmt.Fprintf(&b, "\n%s\n\n", a.fuenteModeloLinea())
	n := len(shown)
	if n > modelListCap {
		n = modelListCap
	}
	for i := 0; i < n; i++ {
		b.WriteString(modelLine(i, shown[i], a.Client.Snapshot().Cheap) + "\n")
	}
	if len(shown) > n {
		fmt.Fprintf(&b, "… y %d más. Filtra con /model <palabra> (ej.: /model flash, /model deepseek, /model free).\n", len(shown)-n)
	}
	b.WriteString("\nPrecios tal como los lista tu API (por 1M de tokens); si tu API no publica el de un modelo, la línea lo dice, nunca lo invento. /model baratos ordena del más barato al más caro.\nPara cambiar y seguir trabajando responde solo el número (ej.: «42») y lo pongo de diario; «fuerte 42» lo pone de fuerte. También vale el ID exacto pelado, o /model <número>. Queda guardado, sin reiniciar. 0 tokens.")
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
	a.clearPendingChoice()
	key, tier := "CHASE_MODEL_CHEAP", "diario"
	if strong {
		key, tier = "CHASE_MODEL_STRONG", "fuerte"
		a.Client.SetStrong(id)
	} else {
		a.Client.SetDaily(id)
	}
	_ = os.Setenv(key, id)
	// Estado compartido entre canales y reinicios
	// (modelo_estado.go): es lo que manda en la llamada
	// siguiente de Telegram, API, WhatsApp y scheduler. El
	// chase.env de este proceso se sigue escribiendo como
	// antes, pero ya no es la única memoria del cambio: en el
	// servidor ese archivo era relativo al directorio de cada
	// servicio y el entorno de systemd lo pisaba al reiniciar
	// (caso Lucas 2026-12-22).
	estado, errEstado := a.guardarEleccionModelo(func(e *eleccionModelo) {
		if strong {
			e.Fuerte = id
		} else {
			e.Diario = id
		}
	})
	path := envfile.LoadedPath()
	errEnv := envfile.Set(path, key, id)
	if errEstado != nil {
		return fmt.Sprintf("Modelo %s cambiado en vivo a %s 🐶 (%s) en este canal, pero no pude guardarlo en el estado compartido %s: %v. En otros canales y al reiniciar podría volver el anterior; dime y lo revisamos.", tier, id, provider, estado, errEstado)
	}
	_ = errEnv // el estado compartido ya manda; chase.env es respaldo local
	return fmt.Sprintf("Listo 🐶: modelo %s = %s (%s), guardado en %s y activo desde ya en todos los canales, sin reiniciar. Pregúntame algo y trabajo con ese. Con /model ves la lista otra vez; con status ves saldo y tokens.", tier, id, provider, estado)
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
		if slot.Configured && slot.Local {
			state = slot.Model + " (local en tu equipo, sin API)"
		} else if slot.Configured && slot.Auto {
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

// auxListWithRecommendations is /model auxiliares: the slots plus,
// per class, the model Chase itself recommends from the owner's
// live catalog, with the price that catalog lists (OpenRouter
// publishes it). One catalog read, 0 tokens. If the catalog cannot
// be read, the plain slot list still answers and says why.
func (a *Agent) auxListWithRecommendations() string {
	base := a.auxList()
	if a.Client == nil || !a.Client.Available() {
		return base + "\n\nSin API configurada no puedo recomendarte modelos con precio 🐶: corre «chase setup» (OpenRouter recomendado, solo pegas la clave) y vuelve a pedirme /model auxiliares."
	}
	catalog, err := a.Client.ListModels(a.ctxTurno())
	if err != nil {
		return base + "\n\nNo pude leer el catálogo de tu API para recomendarte con precio 🐶: " + err.Error()
	}
	var b strings.Builder
	b.WriteString(base)
	b.WriteString("\n\n★ Lo que Chase te recomienda por clase (precio tal como lo lista tu API; criterio: sirve para la clase, precio listado, contexto y rapidez; herramientas locales primero siempre):\n")
	any := false
	for _, slot := range a.Client.AuxModels() {
		recs := model.RecommendAux(slot.Class, catalog, 1)
		if len(recs) == 0 {
			fmt.Fprintf(&b, "· %s [%s]: sin candidatos en el catálogo de tu API (puedes poner el ID exacto: /model %s <id>)\n", slot.LabelES, slot.Class, slot.Class)
			continue
		}
		any = true
		r := recs[0]
		line := fmt.Sprintf("· %s [%s]: ★ %s", slot.LabelES, slot.Class, r.Model.ID)
		if price := r.Model.PriceLabel("es"); price != "" {
			line += " · " + price
		} else {
			line += " · sin precio publicado en el catálogo"
		}
		if len(r.Reasons) > 0 {
			line += " — " + strings.Join(r.Reasons, "; ")
		}
		fmt.Fprintf(&b, "%s\n", line)
		for _, tier := range model.AuxTiers(slot.Class, catalog) {
			extra := ""
			if tier.Free {
				extra = " (gratis temporal: puede limitarse o desaparecer, nunca es la base)"
			}
			fmt.Fprintf(&b, "    %s: %s%s\n", tier.Name, tier.Rec.Model.ID, extra)
		}
		fmt.Fprintf(&b, "  Ponlo con: /model %s 1\n", slot.Class)
	}
	if !any {
		b.WriteString("Tu API no publica modalidades por clase, así que no puedo recomendar sin inventar 🐶. Igual puedes poner el ID exacto: /model vision <id>.\n")
	}
	b.WriteString("Para ver la lista completa de una clase, ya ordenada por mi recomendación y con precios: /model vision (igual imagen, video, voz, transcripcion, embeddings, decisiones, rerank).\n")
	b.WriteString("Con solo tu API puesta basta: dime «/model auxiliares activar» y dejo el paquete equilibrado por clase, con tope y registro. " + model.AuxStatusLine())
	return b.String()
}

func (a *Agent) applyAux(class model.AuxClass, id, provider string) string {
	a.clearPendingChoice()
	a.Client.SetAux(class, id)
	env := "CHASE_MODEL_" + strings.ToUpper(string(class))
	estado, errEstado := a.guardarEleccionModelo(func(e *eleccionModelo) {
		if e.Auxiliares == nil {
			e.Auxiliares = map[string]string{}
		}
		e.Auxiliares[string(class)] = id
	})
	_ = envfile.Set(envfile.LoadedPath(), env, id)
	if errEstado != nil {
		return fmt.Sprintf("Auxiliar de %s cambiado en vivo a %s 🐶 (%s) en este canal, pero no pude guardarlo en el estado compartido %s: %v.", class, id, provider, estado, errEstado)
	}
	return fmt.Sprintf("Listo 🐶: modelo auxiliar de %s = %s (%s), guardado en %s y activo desde ya en todos los canales. Lo local sigue primero; este entra solo cuando lo local no alcanza. Con /model auxiliares ves todas las clases.", class, id, provider, estado)
}

// listAuxClass lists only catalog models the API itself marks as
// serving this class, ordered by Chase's own recommendation
// (Lucas 2026-12-15): the ★ top picks first, each line with the
// price exactly as the catalog lists it (OpenRouter publishes
// pricing per model). Numbering follows this order, so
// /model vision 1 puts Chase's top recommendation.
func (a *Agent) listAuxClass(class model.AuxClass, filter, provider string) string {
	models, err := a.Client.ListModels(a.ctxTurno())
	if err != nil {
		return "No pude leer los modelos de tu API 🐶: " + err.Error()
	}
	f := normLow(filter)
	var pool []model.ModelInfo
	for _, m := range models {
		if f == "" || strings.Contains(normLow(m.ID+" "+m.Name), f) {
			pool = append(pool, m)
		}
	}
	recs := model.RecommendAux(class, pool, 0)
	if len(recs) == 0 {
		return fmt.Sprintf("Tu API (%s) no publica modelos de la clase %s que coincidan 🐶. Puede que esa API no declare modalidades; igual puedes poner el ID exacto: /model %s <id>.", provider, class, class)
	}
	ids := make([]string, len(recs))
	for i, r := range recs {
		ids[i] = r.Model.ID
	}
	a.saveModelList(ids)
	a.savePendingChoice("aux:"+string(class), ids)
	current := ""
	for _, slot := range a.Client.AuxModels() {
		if slot.Class == class && !slot.Auto {
			current = slot.Model
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Modelos de %s en tu API 🐶 · %s · %d de esa clase, ordenados por mi recomendación\n", class, provider, len(recs))
	b.WriteString("★ = recomendado por Chase (criterio: sirve para la clase, precio listado en tu API, contexto y rapidez). Herramientas locales primero siempre; el auxiliar solo entra cuando lo local no alcanza.\n\n")
	n := len(recs)
	if n > modelListCap {
		n = modelListCap
	}
	for i := 0; i < n; i++ {
		r := recs[i]
		line := modelLine(i, r.Model, current)
		if i < 5 {
			line += fmt.Sprintf("  ★ recomendado #%d", i+1)
			if len(r.Reasons) > 0 {
				line += " — " + strings.Join(r.Reasons, "; ")
			}
		}
		b.WriteString(line + "\n")
	}
	if len(recs) > n {
		fmt.Fprintf(&b, "… y %d más. Filtra con /model %s <palabra>.\n", len(recs)-n, class)
	}
	fmt.Fprintf(&b, "\nPara ponerlo de auxiliar responde solo el número, el ID exacto pelado, o /model %s <número> (el 1 es mi recomendación). 0 tokens.", class)
	return b.String()
}

// applyAuxPack is the one-step activation (Lucas 2026-12-24):
// with the API key already put, Chase reads the full catalog and
// leaves the balanced pack per class configured, capped and
// audited. No key or no catalog: Chase stays local and says so.
func (a *Agent) applyAuxPack() string {
	if a.Client == nil || !a.Client.Available() {
		return "Todavía no hay API con clave 🐶. Corre «chase setup», pega tu API de OpenRouter y con eso basta: luego dime «/model auxiliares activar». Mientras tanto sigo en modo local, sin depender de ninguna API."
	}
	catalog, err := a.Client.ListModels(a.ctxTurno())
	if err != nil {
		return "No pude leer el catálogo completo de tu API 🐶: " + err.Error() + "\nNo cambié nada; sigo en modo local."
	}
	pack := model.AuxPack(catalog)
	if len(pack) == 0 {
		return "Tu API no publica clases auxiliares que pueda leer 🐶, así que no configuro nada a ciegas. Sigo en modo local."
	}
	provider := model.ProviderName(a.Client.Snapshot().BaseURL)
	var lines []string
	for _, class := range model.SortedPackClasses(pack) {
		id := pack[class]
		a.Client.SetAux(class, id)
		_, _ = a.guardarEleccionModelo(func(e *eleccionModelo) {
			if e.Auxiliares == nil {
				e.Auxiliares = map[string]string{}
			}
			e.Auxiliares[string(class)] = id
		})
		_ = envfile.Set(envfile.LoadedPath(), "CHASE_MODEL_"+strings.ToUpper(string(class)), id)
		note := ""
		if model.DefaultOffClasses[class] {
			// Capacidad lista con interruptor, apagada por defecto
			// hasta demostrar valor en un lote medible.
			_ = os.Setenv("CHASE_MODEL_"+strings.ToUpper(string(class))+"_ENABLED", "false")
			_ = envfile.Set(envfile.LoadedPath(), "CHASE_MODEL_"+strings.ToUpper(string(class))+"_ENABLED", "false")
			note = " (apagada por defecto hasta demostrar valor; enciéndela cuando la necesites)"
		}
		lines = append(lines, fmt.Sprintf("· %s: %s%s", class, id, note))
	}
	warn := ""
	if kl, err := a.Client.OpenRouterKeyLimit(a.ctxTurno()); err == nil && kl.WarningES != "" {
		warn = "\n⚠️ " + kl.WarningES
	}
	return fmt.Sprintf("Listo 🐶: con solo tu API de %s dejé activado el paquete auxiliar equilibrado por clase:\n%s\nLo local sigue primero; el auxiliar solo entra cuando lo local no alcanza. %s\nLo marcado #privado y los secretos nunca salen a un auxiliar, y pido retención cero y no entrenar con tus datos. Con /model auxiliares ves barata, equilibrada y calidad por clase.%s", provider, strings.Join(lines, "\n"), model.AuxStatusLine(), warn)
}

// auxLocalList answers "auxiliares locales" (Lucas 2026-12-16):
// which auxiliary classes run on this machine with Chase's own
// managed engine — no Ollama, no API — and which honestly do not
// yet, with the local-first route for each. Nothing is faked: the
// tested local catalog is text-only, so vision/video never claim
// the local model can see.
func (a *Agent) auxLocalList() string {
	client := a.Client
	if client == nil {
		client = &model.Client{}
	}
	slots := map[model.AuxClass]model.AuxSlot{}
	for _, s := range client.AuxModels() {
		slots[s.Class] = s
	}
	var b strings.Builder
	b.WriteString("Auxiliares locales 🐶 (en tu equipo, con mi motor propio; sin Ollama y sin API)\n")
	if h := localModelDetect(); h.RAMGB > 0 {
		if m, ok := localmodel.Recommend(h); ok {
			fmt.Fprintf(&b, "Para este equipo (%.1f GB de RAM) mi recomendado es %s: con él, texto auxiliar, decisiones y memoria por significado corren aquí mismo; reordenar solo si la RAM alcanza cómodo (4 GB+).\n", h.RAMGB, m.Name)
		} else {
			fmt.Fprintf(&b, "Este equipo tiene %.1f GB de RAM: no te propongo modelo local que lo ahogue; auxiliares de API o herramientas locales.\n", h.RAMGB)
		}
	}
	for _, class := range model.AuxClasses() {
		slot := slots[class]
		switch {
		case slot.Configured && slot.Local:
			fmt.Fprintf(&b, "✅ %s: local, %s en mi motor propio.\n", slot.LabelES, slot.Model)
		case class == model.AuxRerank && slots[model.AuxDecision].Configured:
			where := "tu API"
			if slots[model.AuxDecision].Local {
				where = "mi motor propio"
			}
			fmt.Fprintf(&b, "✅ %s: lo ordeno con el auxiliar de decisiones en %s; el ranking local BM25 va primero.\n", slot.LabelES, where)
		case slot.Configured:
			fmt.Fprintf(&b, "☁️ %s: hoy en tu API (%s). Las herramientas locales siguen primero.\n", slot.LabelES, slot.Model)
		default:
			fmt.Fprintf(&b, "· %s: %s\n", slot.LabelES, auxLocalGap(class))
		}
	}
	b.WriteString("\nModelos locales descargables por clase (nada precargado; descargo solo con tu confirmación, con licencia, tamaño y huella verificados):\n")
	seen := map[string]bool{}
	for _, la := range localmodel.LocalAuxCatalog {
		if seen[la.Class] {
			continue
		}
		seen[la.Class] = true
		opts := localmodel.LocalAuxOptions(la.Class, localmodel.Detect())
		if len(opts) > 0 {
			best := opts[len(opts)-1]
			fmt.Fprintf(&b, "· %s: %s (%.0f MB, %s, escalón %s, %d opciones locales por equipo) — %s\n", la.Class, best.Model.Name, float64(best.Model.SizeBytes)/1e6, best.Model.License, best.Tier, len(opts), best.NoteES)
		} else {
			fmt.Fprintf(&b, "· %s: no listo en local — %s\n", la.Class, la.NoteES)
		}
	}
	b.WriteString("Por clase escoges: local descargado, OpenRouter con tu API, o apagado (CHASE_AUX_<CLASE>_MODO). Lo local va primero cuando sirve.\n")
	b.WriteString("\nSi todavía no tienes mi modelo local, dime «modelo local» y te recomiendo el adecuado para tu RAM; con «descárgalo» lo descargo y lo uso yo mismo, igual en Telegram y en terminal. Con /model auxiliares ves también las opciones de tu API con precio.")
	return b.String()
}

func auxLocalGap(class model.AuxClass) string {
	switch class {
	case model.AuxText, model.AuxDecision, model.AuxEmbeddings:
		return "sin configurar; con mi modelo local descargado corre en tu equipo, sin API."
	case model.AuxVision, model.AuxVideo:
		return "sin auxiliar; mi modelo local es solo texto y no finjo ver. OCR y herramientas locales primero; visión real sería un modelo de visión en tu API o uno local que tú apuntes."
	case model.AuxSpeech:
		return "la voz del dispositivo va primero (en el celular ya la tienes); TTS local propio todavía no, API opcional."
	case model.AuxTranscription:
		return "el dictado del dispositivo va primero; transcripción local propia todavía no, API opcional."
	case model.AuxImage, model.AuxVideoGeneration:
		return "sin motor local todavía; generar esto en un PC humilde no es honesto prometerlo, API opcional."
	case model.AuxRerank:
		return "el ranking local BM25 ya ordena sin modelo; con auxiliar de decisiones lo refino."
	case model.AuxAudioDecision:
		return "sin auxiliar; clasificar audio necesita modelo de audio, API opcional."
	}
	return "sin configurar."
}
