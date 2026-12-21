package desktop

// Centro de control del desktop (inspiración Hermes: sesiones a la
// izquierda, inspector vivo a la derecha y paneles reales en el
// centro; sin copiar código de nadie). Cada botón de filita,
// memoria, archivos, herramientas y presupuesto lee o escribe el
// estado real de este Chase —cola de misiones en disco, índice de
// memoria, carpeta cerebro, registro de herramientas y ledger de
// presupuesto— a 0 tokens. Nada aquí inventa datos: si una fuente
// no existe todavía, se devuelve vacía y se dice. Los secretos no
// salen: archivos con nombre de credencial ni se listan, el
// contenido con pinta de secreto no se sirve y los fragmentos de
// memoria pasan por RedactSecrets además del filtro del índice.

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/memory"
	"github.com/iglm/chase/internal/missionqueue"
	"github.com/iglm/chase/internal/tools"
)

// requireMethod deja pasar solo el método declarado; el resto es
// 405 en claro, nunca un 200 disfrazado.
func requireMethod(w http.ResponseWriter, r *http.Request, method string) bool {
	if r.Method != method {
		w.Header().Set("Allow", method)
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return false
	}
	return true
}

func decodeBounded(w http.ResponseWriter, r *http.Request, v any) bool {
	return decodeBoundedSize(w, r, v, 64*1024)
}

func decodeBoundedSize(w http.ResponseWriter, r *http.Request, v any, max int64) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, max)).Decode(v); err != nil {
		http.Error(w, "datos inválidos", http.StatusBadRequest)
		return false
	}
	return true
}

func truncRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

// ---------- herramientas + habilidades ----------

type herramientaInfo struct {
	Name         string   `json:"name"`
	Aliases      []string `json:"aliases,omitempty"`
	Description  string   `json:"description"`
	Examples     []string `json:"examples,omitempty"`
	Slots        []string `json:"slots,omitempty"`
	Risk         string   `json:"risk"`
	Idempotent   bool     `json:"idempotent"`
	CostTokens   int      `json:"cost_tokens"`
	NeedsNetwork bool     `json:"needs_network"`
}

type habilidadInfo struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Trigger     string `json:"trigger,omitempty"`
}

// herramientas sirve el registro real (tools.Registry) filtrado por
// texto y riesgo, más las habilidades cargadas del cerebro. El
// conteo es el honesto de tools.ToolCounts, nunca una cifra fija.
func (s *Server) herramientas(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodGet) {
		return
	}
	q := fold(strings.TrimSpace(r.URL.Query().Get("q")))
	riesgo := strings.TrimSpace(r.URL.Query().Get("riesgo"))
	limit := 60
	if n, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && n > 0 {
		limit = n
	}
	if limit > 200 {
		limit = 200
	}
	var out []herramientaInfo
	total := 0
	for _, spec := range tools.Registry() {
		if riesgo != "" && string(spec.Risk) != riesgo {
			continue
		}
		if q != "" {
			hay := fold(spec.Name + " " + strings.Join(spec.Aliases, " ") + " " +
				spec.Description + " " + strings.Join(spec.Positive, " "))
			if !strings.Contains(hay, q) {
				continue
			}
		}
		total++
		if len(out) >= limit {
			continue
		}
		out = append(out, herramientaInfo{
			Name: spec.Name, Aliases: spec.Aliases, Description: spec.Description,
			Examples: spec.Positive, Slots: spec.RequiredSlots(),
			Risk: string(spec.Risk), Idempotent: spec.Idempotent,
			CostTokens: spec.CostTokens, NeedsNetwork: spec.NeedsNetwork,
		})
	}
	if out == nil {
		out = []herramientaInfo{}
	}
	var habs []habilidadInfo
	for _, sk := range s.Agent.Skills {
		if q != "" && !strings.Contains(fold(sk.Name+" "+sk.Description+" "+sk.Trigger), q) {
			continue
		}
		habs = append(habs, habilidadInfo{Name: sk.Name, Description: sk.Description, Trigger: sk.Trigger})
	}
	if habs == nil {
		habs = []habilidadInfo{}
	}
	c := tools.ToolCounts()
	writeJSON(w, map[string]any{
		"herramientas": out, "total_filtradas": total,
		"nombradas": c.Named, "entradas": c.Entries, "maestro": c.Master,
		"habilidades": habs, "habilidades_total": len(s.Agent.Skills),
	})
}

// herramientasProbar ejecuta un ejemplo contra el despachador local
// real (tools.Try): cálculo/texto puro, sin red ni disco, 0 tokens.
// Si ninguna herramienta lo reclama, se dice en claro en vez de
// fingir un resultado.
func (s *Server) herramientasProbar(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodPost) {
		return
	}
	var req struct {
		Ejemplo string `json:"ejemplo"`
	}
	if !decodeBounded(w, r, &req) {
		return
	}
	ej := strings.TrimSpace(req.Ejemplo)
	if ej == "" || len([]rune(ej)) > 2000 {
		http.Error(w, "ejemplo requerido (máx. 2000 caracteres)", http.StatusBadRequest)
		return
	}
	out, ok := tools.Try(ej)
	if !ok {
		writeJSON(w, map[string]any{"ok": false,
			"message": "Ninguna herramienta local reclamó ese ejemplo; en el chat lo tomaría el modelo o la memoria. Prueba con uno de los ejemplos de la ficha."})
		return
	}
	writeJSON(w, map[string]any{"ok": true, "message": out, "tokens": 0})
}

// ---------- presupuesto ----------

type modeloUsoInfo struct {
	Model  string `json:"model"`
	Calls  int    `json:"calls"`
	Input  int    `json:"input_tokens"`
	Output int    `json:"output_tokens"`
	Total  int    `json:"total_tokens"`
}

func usoInfo(list []budget.ModelUsage) []modeloUsoInfo {
	out := []modeloUsoInfo{}
	for _, u := range list {
		out = append(out, modeloUsoInfo{Model: u.Model, Calls: u.Calls,
			Input: u.Input, Output: u.Output, Total: u.Total()})
	}
	return out
}

// presupuesto sirve el ledger real: hoy, semana, histórico, por
// modelo y la ventana de días pedida (7/14/30). Sin ledger, ceros
// honestos con la nota de que aún no hay gasto registrado.
func (s *Server) presupuesto(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodGet) {
		return
	}
	dias := 14
	switch r.URL.Query().Get("dias") {
	case "7":
		dias = 7
	case "30":
		dias = 30
	case "", "14":
	default:
		http.Error(w, "dias debe ser 7, 14 o 30", http.StatusBadRequest)
		return
	}
	a := s.Agent
	out := map[string]any{
		"limites": a.Limits, "dias": dias,
		"hoy_por_modelo": []modeloUsoInfo{}, "todo_por_modelo": []modeloUsoInfo{},
	}
	if a.Ledger == nil {
		out["nota"] = "Sin ledger de presupuesto en esta sesión: todavía no hay gasto que medir."
		out["tokens_hoy"], out["tokens_semana"], out["tokens_todo"] = 0, 0, 0
		rem, pct, state := budgetSnapshot(0, a.Limits.MaxPerDay)
		out["restantes"], out["usado_pct"], out["estado"] = rem, pct, state
		writeJSON(w, out)
		return
	}
	now := time.Now()
	det, err := a.Ledger.Detail(now)
	if err != nil {
		http.Error(w, "no pude leer el ledger: "+err.Error(), http.StatusInternalServerError)
		return
	}
	rep, err := a.Ledger.Report(dias, now, budget.BaselineFromEnv())
	if err != nil {
		http.Error(w, "no pude leer el reporte: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if rep.Rows == nil {
		rep.Rows = []budget.DayUsage{}
	}
	rem, pct, state := budgetSnapshot(det.TodayTotalTokens(), a.Limits.MaxPerDay)
	out["tokens_hoy"] = det.TodayTotalTokens()
	out["hoy_entrada"], out["hoy_salida"] = det.TodayInput, det.TodayOutput
	out["hoy_llamadas"] = det.TodayCalls
	out["hoy_turnos"], out["hoy_turnos_cero"], out["hoy_turnos_modelo"] =
		det.TodayTurns, det.TodayZeroTurns, det.TodayModelTurns
	out["tokens_semana"] = det.WeekInput + det.WeekOutput
	out["tokens_todo"] = det.AllInput + det.AllOutput
	out["llamadas_todo"] = det.AllCalls
	out["hoy_por_modelo"] = usoInfo(det.TodayByModel)
	out["todo_por_modelo"] = usoInfo(det.AllByModel)
	out["ultimo_modelo"], out["ultima_llamada"] = det.LastModel, det.LastCallAt
	out["lineas_corruptas"] = det.CorruptLines
	out["restantes"], out["usado_pct"], out["estado"] = rem, pct, state
	out["reporte"] = rep
	writeJSON(w, out)
}

// ---------- memoria ----------

type fragmentoInfo struct {
	Path       string  `json:"path"`
	Text       string  `json:"text"`
	Score      float64 `json:"score"`
	Date       string  `json:"date,omitempty"`
	Provenance string  `json:"provenance,omitempty"`
	Citation   string  `json:"citation"`
}

// memoria busca en el índice real del cerebro (BM25+semántico local)
// y devuelve fragmentos citados y redactados, con el estado del
// índice. Sin consulta, devuelve el estado y las notas recientes.
func (s *Server) memoria(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodGet) {
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len([]rune(q)) > 500 {
		http.Error(w, "consulta demasiado larga", http.StatusBadRequest)
		return
	}
	a := s.Agent
	frags := []fragmentoInfo{}
	if q != "" && a.Store != nil {
		for _, sn := range a.Store.Search(q, 12000) {
			frags = append(frags, fragmentoInfo{
				Path: sn.Path, Text: truncRunes(memory.RedactSecrets(sn.Text), 1200),
				Score: sn.Score, Date: sn.Date, Provenance: sn.Provenance,
				Citation: sn.Citation(),
			})
		}
	}
	paragraphs, terms := 0, 0
	indexed, rejected, packed, _ := 0, 0, 0, 0
	quarantine := 0
	var truncated []string
	if a.Store != nil {
		paragraphs, terms = a.Store.Stats()
		indexed, rejected, packed, _ = a.Store.HybridStats()
		quarantine = a.Store.QuarantinedParagraphs()
		truncated = a.Store.TruncatedFiles()
	}
	if truncated == nil {
		truncated = []string{}
	}
	todas := listNotes(a.Cerebro, "")
	recientes := todas
	if len(recientes) > 10 {
		recientes = recientes[:10]
	}
	if recientes == nil {
		recientes = []noteInfo{}
	}
	writeJSON(w, map[string]any{
		"consulta": q, "fragmentos": frags,
		"parrafos": paragraphs, "terminos": terms,
		"indexados_semantico": indexed, "secretos_excluidos": rejected,
		"bytes_empaquetados": packed, "en_cuarentena": quarantine,
		"archivos_recortados": truncated,
		"notas":               len(todas),
		"habilidades":         len(a.Skills),
		"recientes":           recientes,
	})
}

// ---------- archivos del cerebro ----------

var textoExts = map[string]bool{
	".md": true, ".markdown": true, ".txt": true, ".csv": true, ".tsv": true,
	".json": true, ".log": true, ".py": true, ".go": true, ".js": true,
	".ts": true, ".html": true, ".css": true, ".yaml": true, ".yml": true,
	".toml": true, ".xml": true, ".sh": true, ".sql": true, ".ini": true,
	".cfg": true,
}

// nombreSecreto: credenciales por nombre jamás se listan ni se
// sirven desde el desktop, aunque vivan dentro del cerebro.
func nombreSecreto(name string) bool {
	low := strings.ToLower(name)
	switch {
	case low == ".env" || strings.HasPrefix(low, ".env."):
		return true
	case strings.HasPrefix(low, "id_rsa") || strings.HasPrefix(low, "id_ed25519"):
		return true
	}
	for _, frag := range []string{"secret", "credential", "credencial", "password", "contrasena", "contraseña",
		"api_key", "api-key", "apikey", "private_key", "private-key"} {
		if strings.Contains(low, frag) {
			return true
		}
	}
	switch filepath.Ext(low) {
	case ".pem", ".key", ".p12", ".pfx":
		return true
	}
	return false
}

type archivoInfo struct {
	Path     string    `json:"path"`
	Name     string    `json:"name"`
	Ext      string    `json:"ext"`
	Size     int64     `json:"size"`
	Updated  time.Time `json:"updated"`
	Readable bool      `json:"readable"`
}

func listArchivos(root, q, ext string) (out []archivoInfo, total int, bytesTotal int64, porExt map[string]int) {
	porExt = map[string]int{}
	if root == "" {
		return nil, 0, 0, porExt
	}
	q = fold(strings.TrimSpace(q))
	ext = strings.ToLower(strings.TrimSpace(ext))
	if ext != "" && !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if path != root && (strings.HasPrefix(name, ".") || name == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 || strings.HasPrefix(name, ".") || nombreSecreto(name) {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil || strings.HasPrefix(rel, "..") {
			return nil
		}
		rel = filepath.ToSlash(rel)
		e := strings.ToLower(filepath.Ext(name))
		if ext != "" && e != ext {
			return nil
		}
		if q != "" && !strings.Contains(fold(rel), q) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		total++
		bytesTotal += info.Size()
		key := e
		if key == "" {
			key = "(sin extensión)"
		}
		porExt[key]++
		if len(out) < 500 {
			out = append(out, archivoInfo{Path: rel, Name: name, Ext: e,
				Size: info.Size(), Updated: info.ModTime(), Readable: textoExts[e]})
		}
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].Updated.After(out[j].Updated) })
	return out, total, bytesTotal, porExt
}

func (s *Server) archivos(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodGet) {
		return
	}
	list, total, bytesTotal, porExt := listArchivos(s.Agent.Cerebro,
		r.URL.Query().Get("q"), r.URL.Query().Get("ext"))
	if list == nil {
		list = []archivoInfo{}
	}
	writeJSON(w, map[string]any{
		"archivos": list, "total": total, "bytes_total": bytesTotal,
		"por_extension": porExt,
		"cerebro":       filepath.Base(filepath.Clean(s.Agent.Cerebro)),
	})
}

// rutaOculta: algún componente empieza con punto (.env, .git/…,
// .oculta.md). Los listados ya los saltan; leer/crear también.
func rutaOculta(rel string) bool {
	for _, part := range strings.Split(rel, string(os.PathSeparator)) {
		if strings.HasPrefix(part, ".") && part != "." && part != ".." {
			return true
		}
	}
	return false
}

// cerebroReal es la raíz del cerebro con symlinks resueltos: el
// confinamiento se mide contra el destino real, no contra la
// ruta léxica (un enlace intermedio apuntando fuera escapaba).
func (s *Server) cerebroReal() (string, bool) {
	if s.Agent.Cerebro == "" {
		return "", false
	}
	abs, err := filepath.Abs(s.Agent.Cerebro)
	if err != nil {
		return "", false
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", false
	}
	return real, true
}

func dentroDe(root, path string) bool {
	return path == root || strings.HasPrefix(path, root+string(os.PathSeparator))
}

// resolveCerebroFile confina una ruta relativa al cerebro: sin
// escapes, sin symlinks (ni el archivo ni ningún directorio
// intermedio), sin ocultos, sin nombres de credencial.
func (s *Server) resolveCerebroFile(w http.ResponseWriter, relRaw string) (abs, rel string, ok bool) {
	rel = filepath.Clean(filepath.FromSlash(relRaw))
	if rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) ||
		filepath.IsAbs(rel) || rutaOculta(rel) || nombreSecreto(filepath.Base(rel)) {
		http.Error(w, "archivo no válido", http.StatusBadRequest)
		return "", "", false
	}
	realRoot, okRoot := s.cerebroReal()
	if !okRoot {
		http.Error(w, "sin carpeta cerebro", http.StatusNotFound)
		return "", "", false
	}
	absPath := filepath.Join(realRoot, rel)
	if !dentroDe(realRoot, absPath) {
		http.Error(w, "fuera del cerebro", http.StatusForbidden)
		return "", "", false
	}
	if fi, err := os.Lstat(absPath); err != nil || fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
		http.Error(w, "archivo no encontrado", http.StatusNotFound)
		return "", "", false
	}
	real, err := filepath.EvalSymlinks(absPath)
	if err != nil || !dentroDe(realRoot, real) {
		http.Error(w, "fuera del cerebro", http.StatusForbidden)
		return "", "", false
	}
	return real, filepath.ToSlash(rel), true
}

// leerAcotado lee como mucho max+1 bytes: truncated dice si sobró.
func leerAcotado(abs string, max int64) (data []byte, truncated bool, err error) {
	f, err := os.Open(abs)
	if err != nil {
		return nil, false, err
	}
	defer f.Close()
	data, err = io.ReadAll(io.LimitReader(f, max+1))
	if err != nil {
		return nil, false, err
	}
	if int64(len(data)) > max {
		return data[:max], true, nil
	}
	return data, false, nil
}

func (s *Server) archivoLeer(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodGet) {
		return
	}
	abs, rel, ok := s.resolveCerebroFile(w, r.URL.Query().Get("path"))
	if !ok {
		return
	}
	if !textoExts[strings.ToLower(filepath.Ext(rel))] {
		http.Error(w, "ese archivo no es texto legible aquí; descárgalo o pregúntale a Chase por él", http.StatusUnsupportedMediaType)
		return
	}
	data, truncated, err := leerAcotado(abs, 256*1024)
	if err != nil {
		http.Error(w, "no pude leer el archivo", http.StatusInternalServerError)
		return
	}
	if memory.LooksSecretText(string(data)) {
		http.Error(w, "ese archivo parece contener un secreto: no lo muestro en el desktop", http.StatusForbidden)
		return
	}
	writeJSON(w, map[string]any{"path": rel, "content": string(data), "truncated": truncated})
}

func (s *Server) archivoDescargar(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodGet) {
		return
	}
	abs, rel, ok := s.resolveCerebroFile(w, r.URL.Query().Get("path"))
	if !ok {
		return
	}
	f, err := os.Open(abs)
	if err != nil {
		http.Error(w, "no pude abrir el archivo", http.StatusInternalServerError)
		return
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil || fi.Size() > 25*1024*1024 {
		http.Error(w, "archivo demasiado grande para descargar desde el desktop (máx. 25 MB)", http.StatusRequestEntityTooLarge)
		return
	}
	// Descargar no es una puerta trasera de leer: un texto con
	// pinta de secreto se bloquea igual (máx. 25 MB en memoria).
	if textoExts[strings.ToLower(filepath.Ext(rel))] {
		data, err := io.ReadAll(io.LimitReader(f, 25*1024*1024))
		if err != nil {
			http.Error(w, "no pude leer el archivo", http.StatusInternalServerError)
			return
		}
		if memory.LooksSecretText(string(data)) {
			http.Error(w, "ese archivo parece contener un secreto: no lo descargo desde el desktop", http.StatusForbidden)
			return
		}
		ct := mime.TypeByExtension(strings.ToLower(filepath.Ext(rel)))
		if ct == "" {
			ct = "application/octet-stream"
		}
		w.Header().Set("Content-Type", ct)
		w.Header().Set("Content-Disposition",
			"attachment; filename*=UTF-8''"+url.PathEscape(filepath.Base(rel)))
		w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		_, _ = w.Write(data)
		return
	}
	ct := mime.TypeByExtension(strings.ToLower(filepath.Ext(rel)))
	if ct == "" {
		ct = "application/octet-stream"
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Content-Disposition",
		"attachment; filename*=UTF-8''"+url.PathEscape(filepath.Base(rel)))
	w.Header().Set("Content-Length", strconv.FormatInt(fi.Size(), 10))
	_, _ = io.Copy(w, f)
}

// ---------- filita: cola de misiones ----------

// filitaQueuePath replica la ruta que usa el agente en el chat
// (ola1_answer.go): misma cola, misma verdad en disco.
func (s *Server) filitaQueuePath() string {
	if p := os.Getenv("CHASE_MISSION_QUEUE"); p != "" {
		return p
	}
	if s.Agent.LedgerPath != "" {
		return filepath.Join(filepath.Dir(s.Agent.LedgerPath), "cola-misiones.json")
	}
	if s.Agent.Cerebro != "" {
		return filepath.Join(s.Agent.Cerebro, "cola-misiones.json")
	}
	return "cola-misiones.json"
}

func (s *Server) filitaCola() *missionqueue.Queue {
	return &missionqueue.Queue{Path: s.filitaQueuePath()}
}

func (s *Server) filita(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodGet) {
		return
	}
	q := s.filitaCola()
	counts, err := q.Counts()
	if err != nil {
		http.Error(w, "no pude leer la filita: "+err.Error(), http.StatusInternalServerError)
		return
	}
	ms, err := q.List("")
	if err != nil {
		http.Error(w, "no pude listar la filita: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if ms == nil {
		ms = []missionqueue.Mission{}
	}
	if len(ms) > 200 {
		ms = ms[:200]
	}
	out := map[string]any{"misiones": ms, "conteos": counts}
	if step, ok, err := q.NextSmart(); err == nil && ok {
		out["siguiente"] = step.Mission
		out["siguiente_motivo"] = step.Reason
	}
	if plan, err := q.Plan(); err == nil {
		out["plan"] = plan.Explain()
	}
	writeJSON(w, out)
}

func (s *Server) filitaAgregar(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodPost) {
		return
	}
	var req struct {
		Title string `json:"title"`
		Size  string `json:"size"`
	}
	if !decodeBounded(w, r, &req) {
		return
	}
	title := strings.TrimSpace(req.Title)
	size := missionqueue.Size(strings.ToUpper(strings.TrimSpace(req.Size)))
	if title == "" || len([]rune(title)) > 300 || !size.Valid() {
		http.Error(w, "título requerido y tamaño S, M o L", http.StatusBadRequest)
		return
	}
	m, err := s.filitaCola().Enqueue(title, size)
	if err != nil {
		http.Error(w, "no pude registrar la misión: "+err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{"ok": true, "mision": m,
		"message": "🧭 Misión " + m.ID + " registrada en la filita (" + string(m.Size) + ", " + string(m.State) + "), verificada en disco."})
}

// filitaEstado mueve una misión por la máquina de estados real:
// completada exige evidencia y bloqueada exige motivo; las
// transiciones imposibles las rechaza la cola, no la interfaz.
func (s *Server) filitaEstado(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodPost) {
		return
	}
	var req struct {
		ID       string `json:"id"`
		State    string `json:"state"`
		Reason   string `json:"reason"`
		Evidence string `json:"evidence"`
	}
	if !decodeBounded(w, r, &req) {
		return
	}
	to := missionqueue.State(strings.TrimSpace(req.State))
	if strings.TrimSpace(req.ID) == "" || !to.Valid() {
		http.Error(w, "id y estado válido requeridos", http.StatusBadRequest)
		return
	}
	var ev []missionqueue.Evidence
	if ref := strings.TrimSpace(req.Evidence); ref != "" {
		ev = append(ev, missionqueue.Evidence{Kind: "desktop", Ref: truncRunes(ref, 500), At: time.Now()})
	}
	m, err := s.filitaCola().Transition(strings.TrimSpace(req.ID), to, "desktop",
		truncRunes(strings.TrimSpace(req.Reason), 500), ev...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, map[string]any{"ok": true, "mision": m,
		"message": "🧭 " + m.ID + " ahora está " + string(m.State) + "."})
}

// ---------- sesiones: duplicar y limpiar ----------

// duplicarChat crea un chat paralelo con copia de los turnos del
// origen (principal o paralelo; los canales no se duplican).
func (s *Server) duplicarChat(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodPost) {
		return
	}
	var req struct {
		ID string `json:"id"`
	}
	if !decodeBounded(w, r, &req) {
		return
	}
	if req.ID != MainChatID && !strings.HasPrefix(req.ID, parallelPrefix) {
		http.Error(w, "solo se duplican el chat principal y los paralelos", http.StatusBadRequest)
		return
	}
	src := s.sessions().Get(req.ID)
	if src == nil {
		http.Error(w, "chat no encontrado", http.StatusNotFound)
		return
	}
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		http.Error(w, "sin aleatoriedad para el id", http.StatusInternalServerError)
		return
	}
	id := parallelPrefix + hex.EncodeToString(b)
	title := truncRunes("Copia de "+chatTitle(src), 80)
	s.sessions().Ensure(id, title, "paralelo")
	for _, t := range src.Turns {
		s.sessions().Record(id, t.User, t.Assistant, t.Route)
	}
	s.sessions().SetTitle(id, title, false)
	writeJSON(w, toInfo(s.sessions().Get(id), true))
}

// limpiarChat vacía los turnos de un chat de trabajo y lo deja
// listo para seguir hablando (el chat sigue existiendo).
func (s *Server) limpiarChat(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodPost) {
		return
	}
	var req struct {
		ID string `json:"id"`
	}
	if !decodeBounded(w, r, &req) {
		return
	}
	if req.ID != MainChatID && !strings.HasPrefix(req.ID, parallelPrefix) {
		http.Error(w, "solo se limpian el chat principal y los paralelos", http.StatusBadRequest)
		return
	}
	kind := "paralelo"
	title := ""
	if req.ID == MainChatID {
		kind, title = "principal", "Chat principal"
	} else if src := s.sessions().Get(req.ID); src != nil {
		title = chatTitle(src)
	} else {
		// Limpiar un paralelo que no existe no lo crea fantasma.
		http.Error(w, "chat no encontrado", http.StatusNotFound)
		return
	}
	s.sessions().Clear(req.ID)
	sess := s.sessions().Ensure(req.ID, title, kind)
	writeJSON(w, map[string]any{"ok": true, "chat": toInfo(sess, true),
		"message": "🧹 Chat limpio: turnos borrados, el chat sigue aquí."})
}

// ---------- crear archivo / nota de memoria / ver habilidad ----------

// slugNombre convierte un título en nombre de archivo seguro.
func slugNombre(s string) string {
	s = fold(strings.TrimSpace(s))
	var b strings.Builder
	lastDash := false
	for _, r := range s {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			lastDash = false
		case !lastDash && b.Len() > 0:
			b.WriteByte('-')
			lastDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if len(out) > 60 {
		out = strings.Trim(out[:60], "-")
	}
	if out == "" {
		out = "nota"
	}
	return out
}

// crearEnCerebro escribe un archivo de texto NUEVO dentro del
// cerebro (nunca sobrescribe, nunca credenciales, nunca secretos).
func (s *Server) crearEnCerebro(rel, content string) (string, error) {
	realRoot, okRoot := s.cerebroReal()
	if !okRoot {
		return "", errTexto("sin carpeta cerebro configurada")
	}
	rel = filepath.Clean(filepath.FromSlash(rel))
	if rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) ||
		filepath.IsAbs(rel) || rutaOculta(rel) ||
		nombreSecreto(filepath.Base(rel)) ||
		!textoExts[strings.ToLower(filepath.Ext(rel))] {
		return "", errTexto("ruta o extensión no válida para crear aquí")
	}
	if memory.LooksSecretText(content) {
		return "", errTexto("el contenido parece contener un secreto: no lo guardo desde el desktop")
	}
	abs := filepath.Join(realRoot, rel)
	if !dentroDe(realRoot, abs) {
		return "", errTexto("fuera del cerebro")
	}
	// El ancestro que ya existe debe resolver dentro del cerebro
	// ANTES de MkdirAll: si un enlace intermedio apunta fuera,
	// crear directorios ya sería escribir fuera.
	ancestro := filepath.Dir(abs)
	for {
		if _, err := os.Lstat(ancestro); err == nil {
			break
		}
		padre := filepath.Dir(ancestro)
		if padre == ancestro {
			break
		}
		ancestro = padre
	}
	if real, err := filepath.EvalSymlinks(ancestro); err != nil || !dentroDe(realRoot, real) {
		return "", errTexto("fuera del cerebro")
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return "", err
	}
	if real, err := filepath.EvalSymlinks(filepath.Dir(abs)); err != nil || !dentroDe(realRoot, real) {
		return "", errTexto("fuera del cerebro")
	}
	f, err := os.OpenFile(abs, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", err
	}
	if _, err := f.WriteString(content); err != nil {
		_ = f.Close()
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	return filepath.ToSlash(rel), nil
}

type errTexto string

func (e errTexto) Error() string { return string(e) }

func (s *Server) archivoCrear(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodPost) {
		return
	}
	var req struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}
	if !decodeBoundedSize(w, r, &req, 320*1024) {
		return
	}
	if strings.TrimSpace(req.Path) == "" || len(req.Content) > 256*1024 {
		http.Error(w, "ruta requerida y contenido máx. 256 KB", http.StatusBadRequest)
		return
	}
	rel, err := s.crearEnCerebro(req.Path, req.Content)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, map[string]any{"ok": true, "path": rel,
		"message": "🗂 Archivo creado en tu cerebro: " + rel})
}

// memoriaNota guarda una nota rápida del dueño en el cerebro; el
// índice la recoge en la siguiente búsqueda (refresh por mtime).
func (s *Server) memoriaNota(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodPost) {
		return
	}
	var req struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}
	if !decodeBounded(w, r, &req) {
		return
	}
	title := strings.TrimSpace(req.Title)
	content := strings.TrimSpace(req.Content)
	if title == "" || content == "" || len(content) > 64*1024 {
		http.Error(w, "título y contenido requeridos (máx. 64 KB)", http.StatusBadRequest)
		return
	}
	rel := "notas-desktop/" + time.Now().Format("2006-01-02") + "-" + slugNombre(title) + ".md"
	body := "# " + title + "\n\n" + content + "\n"
	saved, err := s.crearEnCerebro(rel, body)
	if err != nil {
		// Mismo título el mismo día: sufijo por hora, sin pisar.
		rel = "notas-desktop/" + time.Now().Format("2006-01-02-150405") + "-" + slugNombre(title) + ".md"
		saved, err = s.crearEnCerebro(rel, body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}
	writeJSON(w, map[string]any{"ok": true, "path": saved,
		"message": "🧠 Nota guardada en tu memoria: " + saved})
}

// habilidadVer devuelve el cuerpo de una habilidad cargada,
// redactado y acotado: progressive disclosure también en desktop.
func (s *Server) habilidadVer(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodGet) {
		return
	}
	name := fold(strings.TrimSpace(r.URL.Query().Get("name")))
	for _, sk := range s.Agent.Skills {
		if fold(sk.Name) == name {
			writeJSON(w, map[string]any{"name": sk.Name, "description": sk.Description,
				"trigger": sk.Trigger,
				"body":    truncRunes(memory.RedactSecrets(sk.BodyCapped(12000)), 12000)}) // cuerpo bajo demanda (0.38)
			return
		}
	}
	http.Error(w, "habilidad no encontrada", http.StatusNotFound)
}
