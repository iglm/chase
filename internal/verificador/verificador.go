// Package verificador: verificador independiente tipo Canary
// (diseño y prototipo de Lucas, 2026-12-22). Chase produce, otro
// proceso verifica como adversario y nada se entrega como terminado
// si no pasa criterios deterministas con evidencia. La capa
// determinista local (0 tokens) manda: un modelo adversarial puede
// bloquear o pedir revisión humana, nunca aprobar solo. Solo stdlib;
// no ejecuta comandos arbitrarios del productor, solo chequeos
// registrados en código.
package verificador

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Severity string

const (
	Blocker Severity = "blocker"
	Warning Severity = "warning"
	Info    Severity = "info"
)

type Artifact struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256,omitempty"`
	Kind   string `json:"kind,omitempty"`
}

type Claim struct {
	Text     string   `json:"text"`
	Evidence []string `json:"evidence,omitempty"`
}

type Effect struct {
	Kind    string `json:"kind"`
	Target  string `json:"target"`
	Receipt string `json:"receipt,omitempty"`
}

type Criterion struct {
	ID          string            `json:"id"`
	Description string            `json:"description"`
	Required    bool              `json:"required"`
	Check       string            `json:"check"`
	Params      map[string]string `json:"params,omitempty"`
}

// Case es el contrato de entrada: pedido original sin parafrasear,
// productor distinto del verificador, criterios, artefactos,
// afirmaciones con evidencia, efectos con recibo y texto final.
type Case struct {
	ID            string      `json:"id"`
	Request       string      `json:"request"`
	Producer      string      `json:"producer"`
	Verifier      string      `json:"verifier"`
	Round         int         `json:"round,omitempty"` // ronda de corrección, 1-based
	RequiresHuman bool        `json:"requires_human,omitempty"`
	Criteria      []Criterion `json:"criteria"`
	Artifacts     []Artifact  `json:"artifacts,omitempty"`
	Claims        []Claim     `json:"claims,omitempty"`
	Effects       []Effect    `json:"effects,omitempty"`
	Text          string      `json:"text,omitempty"`
}

type Finding struct {
	Severity  Severity `json:"severity"`
	Code      string   `json:"code"`
	Criterion string   `json:"criterion,omitempty"`
	Message   string   `json:"message"`
	Evidence  string   `json:"evidence,omitempty"`
}

type Report struct {
	CaseID    string    `json:"case_id"`
	Verdict   string    `json:"verdict"` // pass, fail, needs_human
	Score     int       `json:"score"`
	Round     int       `json:"round"`
	Findings  []Finding `json:"findings"`
	CheckedAt string    `json:"checked_at"`
	CaseHash  string    `json:"case_hash"`
	Hash      string    `json:"hash"`
}

// Checker es un chequeo determinista local: no llama modelo y
// devuelve evidencia inspeccionable por una persona.
type Checker func(c Case, criterion Criterion) []Finding

// Adversary es opcional y con modelo: ataca, no aprueba. Sus
// hallazgos pueden bloquear; un pass sigue exigiendo que todo
// criterio determinista obligatorio pase.
type Adversary interface {
	Attack(c Case) ([]Finding, error)
}

var secretRe = regexp.MustCompile(`(?i)((api[_-]?key|token|password|secret|clave)\s*[:=]\s*[^\s]{8,}|bearer\s+[A-Za-z0-9._-]{12,}|sk-[A-Za-z0-9_-]{16,})`)

// refVerificable: evidencia/recibo no es cualquier cadena: URL,
// ruta existente, huella hex o identificador con dígitos.
func refVerificable(ref string) bool {
	ref = strings.TrimSpace(ref)
	if len(ref) < 8 {
		return false
	}
	if strings.HasPrefix(ref, "https://") || strings.HasPrefix(ref, "http://") {
		return true
	}
	if _, err := os.Stat(ref); err == nil {
		return true
	}
	if matched, _ := regexp.MatchString(`^[0-9a-fA-F]{32,}$`, ref); matched {
		return true
	}
	return strings.ContainsAny(ref, "0123456789")
}

// MaxRondasAutomaticas: a la tercera ronda sin pasar, needs_human
// para no quemar tokens ni entrar en bucle.
const MaxRondasAutomaticas = 2

// Registro devuelve los chequeos deterministas por tipo de entrega.
func Registro() map[string]Checker {
	return map[string]Checker{
		"file_contains":     FileContains,
		"file_not_contains": FileNotContains,
		"file_exists":       FileExists,
		"text_contains":     TextContains,
		"text_not_contains": TextNotContains,
		"json_valid":        JSONValid,
		"pdf_pages":         PDFPages,
		"xlsx_contains":     XLSXContains,
		"number_close":      NumberClose,
		"url_contains":      URLContains,
		"human_gate":        HumanGate,
	}
}

// CaseHash es la huella del contrato para caché: si nada cambió,
// no se vuelve a pagar verificación.
func CaseHash(c Case) string {
	encoded, _ := json.Marshal(c)
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:])
}

// Verify corre capa 0 (contrato), capa 1 (determinista) y, si se
// entrega, capa 2 adversarial. Sin registro usa Registro().
func Verify(c Case, checkers map[string]Checker, adversary Adversary) Report {
	if checkers == nil {
		checkers = Registro()
	}
	round := c.Round
	if round < 1 {
		round = 1
	}
	findings := []Finding{}
	add := func(s Severity, code, criterion, msg, evidence string) {
		findings = append(findings, Finding{Severity: s, Code: code, Criterion: criterion, Message: msg, Evidence: evidence})
	}
	if strings.TrimSpace(c.Request) == "" {
		add(Blocker, "missing_request", "", "No hay pedido original contra el cual verificar.", "")
	}
	if strings.TrimSpace(c.Producer) == "" || strings.TrimSpace(c.Verifier) == "" || strings.EqualFold(strings.TrimSpace(c.Producer), strings.TrimSpace(c.Verifier)) {
		add(Blocker, "producer_is_verifier", "", "El productor no puede aprobar su propio trabajo.",
			fmt.Sprintf("producer=%q verifier=%q", c.Producer, c.Verifier))
	}
	if len(c.Criteria) == 0 {
		add(Blocker, "missing_criteria", "", "No hay criterios de aceptación verificables.", "")
	}
	for _, criterion := range c.Criteria {
		checker, ok := checkers[criterion.Check]
		if !ok {
			sev := Warning
			if criterion.Required {
				sev = Blocker
			}
			add(sev, "missing_checker", criterion.ID, "No existe verificador determinista para este criterio.", criterion.Check)
			continue
		}
		for _, f := range checker(c, criterion) {
			if !criterion.Required && f.Severity == Blocker {
				f.Severity = Warning
			}
			findings = append(findings, f)
		}
	}
	for _, artifact := range c.Artifacts {
		if info, err := os.Stat(artifact.Path); err == nil && info.Size() > 64<<20 {
			add(Blocker, "artifact_too_large", "", "Artefacto demasiado grande para verificar en memoria.", artifact.Path)
			continue
		}
		data, err := os.ReadFile(artifact.Path)
		if err != nil {
			add(Blocker, "artifact_missing", "", "El artefacto prometido no se puede leer.", artifact.Path)
			continue
		}
		sum := sha256.Sum256(data)
		got := hex.EncodeToString(sum[:])
		if artifact.SHA256 != "" && !strings.EqualFold(artifact.SHA256, got) {
			add(Blocker, "artifact_hash_mismatch", "", "El artefacto cambió después de declarar su hash.",
				fmt.Sprintf("%s sha256=%s", artifact.Path, got))
		}
	}
	for _, claim := range c.Claims {
		ok := false
		for _, ev := range claim.Evidence {
			if refVerificable(ev) {
				ok = true
			}
		}
		if !ok {
			// Nunca el texto de la afirmación como evidencia: puede
			// contener el secreto que el escaneo bloquea.
			add(Blocker, "claim_without_evidence", "", "Afirmación sin evidencia verificable (URL, ruta existente, huella o identificador).", "redacted")
		}
	}
	for _, effect := range c.Effects {
		if !refVerificable(effect.Receipt) {
			add(Blocker, "effect_without_receipt", "", "Efecto externo sin recibo verificable.", effect.Kind+" -> "+effect.Target)
		}
	}
	// Secretos: bloquea sin mostrar el valor, en texto y afirmaciones.
	secretText := c.Text + "\n" + c.Request
	for _, claim := range c.Claims {
		secretText += "\n" + claim.Text + "\n" + strings.Join(claim.Evidence, "\n")
	}
	for _, criterion := range c.Criteria {
		secretText += "\n" + criterion.Description
		for _, v := range criterion.Params {
			secretText += "\n" + v
		}
	}
	for _, effect := range c.Effects {
		secretText += "\n" + effect.Kind + " " + effect.Target + " " + effect.Receipt
	}
	if secretRe.MatchString(secretText) {
		add(Blocker, "possible_secret_in_text", "", "El texto parece contener una credencial; se bloquea sin mostrar el valor.", "redacted")
	}
	if c.RequiresHuman {
		add(Warning, "human_gate", "", "Decisión reservada a la persona: gastar, firmar, publicar, enviar a terceros, borrar única copia, claves, cuentas, salud o derecho.", "")
	}
	if adversary != nil {
		extra, err := adversary.Attack(c)
		if err != nil {
			add(Warning, "adversary_unavailable", "", "El revisor adversarial no respondió; manda la capa determinista.", "redacted")
		} else {
			findings = append(findings, extra...)
		}
	}
	sort.Slice(findings, func(i, j int) bool {
		if findings[i].Severity != findings[j].Severity {
			return findings[i].Severity < findings[j].Severity
		}
		return findings[i].Code < findings[j].Code
	})
	score := 100
	verdict := "pass"
	for _, f := range findings {
		switch f.Severity {
		case Blocker:
			score -= 25
			verdict = "fail"
		case Warning:
			score -= 5
			if verdict == "pass" {
				verdict = "needs_human"
			}
		}
	}
	if verdict == "fail" && round > MaxRondasAutomaticas {
		// Tercera ronda sin pasar: lo decide la persona, con los
		// bloqueos listados; no se sigue quemando en bucle.
		verdict = "needs_human"
		findings = append(findings, Finding{Severity: Warning, Code: "max_rounds",
			Message: fmt.Sprintf("Ronda %d sin pasar (máximo %d automáticas): decide la persona.", round, MaxRondasAutomaticas)})
	}
	if score < 0 {
		score = 0
	}
	report := Report{CaseID: c.ID, Verdict: verdict, Score: score, Round: round,
		Findings: findings, CheckedAt: time.Now().Format(time.RFC3339), CaseHash: CaseHash(c)}
	encoded, _ := json.Marshal(report)
	sum := sha256.Sum256(encoded)
	report.Hash = hex.EncodeToString(sum[:])
	return report
}

func passFinding(criterion Criterion, evidence string) []Finding {
	return []Finding{{Severity: Info, Code: "criterion_passed", Criterion: criterion.ID,
		Message: criterion.Description, Evidence: evidence}}
}
func blockFinding(criterion Criterion, code, msg, evidence string) []Finding {
	return []Finding{{Severity: Blocker, Code: code, Criterion: criterion.ID, Message: msg, Evidence: evidence}}
}

// FileContains: params path, contains.
func FileContains(c Case, criterion Criterion) []Finding {
	path, needle := criterion.Params["path"], criterion.Params["contains"]
	if needle == "" {
		return blockFinding(criterion, "criterion_invalid", "Criterio sin texto esperado: no aprueba nada.", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return blockFinding(criterion, "file_unreadable", "No se pudo leer el archivo del criterio.", path)
	}
	if !strings.Contains(string(data), needle) {
		return blockFinding(criterion, "expected_text_missing", "Falta el texto o marcador esperado.", path)
	}
	return passFinding(criterion, path)
}

// FileNotContains: params path, contains (p. ej. «BORRADOR»).
func FileNotContains(c Case, criterion Criterion) []Finding {
	path, needle := criterion.Params["path"], criterion.Params["contains"]
	data, err := os.ReadFile(path)
	if err != nil {
		return blockFinding(criterion, "file_unreadable", "No se pudo leer el archivo del criterio.", path)
	}
	if needle != "" && strings.Contains(string(data), needle) {
		return blockFinding(criterion, "forbidden_text_present", "El archivo contiene texto prohibido para esta entrega.", path)
	}
	return passFinding(criterion, path)
}

// FileExists: params path, min_bytes opcional.
func FileExists(c Case, criterion Criterion) []Finding {
	path := criterion.Params["path"]
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return blockFinding(criterion, "file_missing", "El archivo prometido no existe.", path)
	}
	if min, err := strconv.ParseInt(criterion.Params["min_bytes"], 10, 64); err == nil && info.Size() < min {
		return blockFinding(criterion, "file_too_small", "El archivo es más pequeño de lo prometido.",
			fmt.Sprintf("%s bytes=%d", path, info.Size()))
	}
	return passFinding(criterion, fmt.Sprintf("%s bytes=%d", path, info.Size()))
}

// TextContains / TextNotContains revisan el texto final del caso.
func TextContains(c Case, criterion Criterion) []Finding {
	if criterion.Params["contains"] == "" {
		return blockFinding(criterion, "criterion_invalid", "Criterio sin texto esperado: no aprueba nada.", "")
	}
	if !strings.Contains(c.Text, criterion.Params["contains"]) {
		return blockFinding(criterion, "expected_text_missing", "Falta el texto esperado en la entrega.", "")
	}
	return passFinding(criterion, "")
}
func TextNotContains(c Case, criterion Criterion) []Finding {
	needle := criterion.Params["contains"]
	if needle != "" && strings.Contains(c.Text, needle) {
		return blockFinding(criterion, "forbidden_text_present", "La entrega contiene texto prohibido.", "")
	}
	return passFinding(criterion, "")
}

// JSONValid: params path.
func JSONValid(c Case, criterion Criterion) []Finding {
	path := criterion.Params["path"]
	data, err := os.ReadFile(path)
	if err != nil {
		return blockFinding(criterion, "file_unreadable", "No se pudo leer el archivo del criterio.", path)
	}
	if !json.Valid(data) {
		return blockFinding(criterion, "json_invalid", "El archivo no es JSON válido.", path)
	}
	return passFinding(criterion, path)
}

// PDFPages: params path, min_pages. Cuenta marcadores /Type /Page
// (aproximado y declarado; el hash del artefacto manda).
func PDFPages(c Case, criterion Criterion) []Finding {
	path := criterion.Params["path"]
	data, err := os.ReadFile(path)
	if err != nil {
		return blockFinding(criterion, "file_unreadable", "No se pudo leer el archivo del criterio.", path)
	}
	if !bytes.HasPrefix(data, []byte("%PDF")) {
		return blockFinding(criterion, "pdf_invalid", "El archivo no empieza como PDF.", path)
	}
	pages := len(regexp.MustCompile(`/Type\s*/Page(?:[^s]|$)`).FindAll(data, -1))
	min, _ := strconv.Atoi(criterion.Params["min_pages"])
	if pages < min {
		return blockFinding(criterion, "pdf_pages_missing", "El PDF tiene menos páginas de las prometidas.",
			fmt.Sprintf("%s paginas~%d", path, pages))
	}
	return passFinding(criterion, fmt.Sprintf("%s paginas~%d", path, pages))
}

// XLSXContains: params path, contains. Abre el zip y busca el texto
// en las hojas/cadenas compartidas; un Excel que no abre bloquea.
func XLSXContains(c Case, criterion Criterion) []Finding {
	path, needle := criterion.Params["path"], criterion.Params["contains"]
	if needle == "" {
		return blockFinding(criterion, "criterion_invalid", "Criterio sin texto esperado: no aprueba nada.", path)
	}
	r, err := zip.OpenReader(path)
	if err != nil {
		return blockFinding(criterion, "xlsx_unreadable", "El Excel no abre como xlsx.", path)
	}
	defer r.Close()
	for _, f := range r.File {
		if !strings.HasSuffix(f.Name, ".xml") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			continue
		}
		data, _ := io.ReadAll(io.LimitReader(rc, 16<<20))
		rc.Close()
		if strings.Contains(string(data), needle) {
			return passFinding(criterion, path+" "+f.Name)
		}
	}
	return blockFinding(criterion, "expected_text_missing", "Falta el texto o celda esperada en el Excel.", path)
}

// NumberClose recalcula una cifra: params expected, actual,
// tolerance opcional (absoluta).
func NumberClose(c Case, criterion Criterion) []Finding {
	expected, err1 := strconv.ParseFloat(strings.ReplaceAll(criterion.Params["expected"], ",", "."), 64)
	actual, err2 := strconv.ParseFloat(strings.ReplaceAll(criterion.Params["actual"], ",", "."), 64)
	if err1 != nil || err2 != nil {
		return blockFinding(criterion, "number_unparsable", "Cifra del criterio no numérica.", criterion.Params["expected"]+" vs "+criterion.Params["actual"])
	}
	tol, _ := strconv.ParseFloat(criterion.Params["tolerance"], 64)
	if math.Abs(expected-actual) > tol {
		return blockFinding(criterion, "number_mismatch", "La cifra no cuadra con el recálculo.",
			fmt.Sprintf("esperado=%v actual=%v", expected, actual))
	}
	return passFinding(criterion, fmt.Sprintf("esperado=%v actual=%v", expected, actual))
}

// URLContains lee el destino (no solo el código HTTP): params url,
// contains. Solo http/https, con timeout y lectura acotada.
func URLContains(c Case, criterion Criterion) []Finding {
	url, needle := criterion.Params["url"], criterion.Params["contains"]
	if !strings.HasPrefix(url, "https://") && !strings.HasPrefix(url, "http://") {
		return blockFinding(criterion, "url_invalid", "La URL del criterio no es http/https.", url)
	}
	if criterion.Params["allow_local"] != "true" {
		host := url
		if i := strings.Index(host, "://"); i >= 0 {
			host = host[i+3:]
		}
		host = strings.Split(strings.Split(host, "/")[0], ":")[0]
		if host == "localhost" || strings.HasPrefix(host, "127.") || strings.HasPrefix(host, "10.") ||
			strings.HasPrefix(host, "192.168.") || strings.HasPrefix(host, "169.254.") || host == "::1" {
			return blockFinding(criterion, "url_private", "Destino local/privado bloqueado (SSRF); allow_local=true solo en caso del dueño.", url)
		}
	}
	client := &http.Client{Timeout: 15 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 3 {
				return fmt.Errorf("demasiadas redirecciones")
			}
			return nil
		}}
	resp, err := client.Get(url)
	if err != nil {
		return blockFinding(criterion, "url_unreachable", "El destino no respondió.", url)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode != http.StatusOK {
		return blockFinding(criterion, "url_status", "El destino respondió con error.",
			fmt.Sprintf("%s status=%d", url, resp.StatusCode))
	}
	if needle != "" && !strings.Contains(string(data), needle) {
		return blockFinding(criterion, "expected_text_missing", "El destino no contiene lo prometido.", url)
	}
	return passFinding(criterion, url)
}

// HumanGate: criterio que solo la persona decide.
func HumanGate(c Case, criterion Criterion) []Finding {
	return []Finding{{Severity: Warning, Code: "human_gate", Criterion: criterion.ID,
		Message: "Decisión reservada a la persona: " + criterion.Description}}
}

// LoadCase lee un caso JSON de disco.
func LoadCase(path string) (Case, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Case{}, err
	}
	var c Case
	if err := json.Unmarshal(data, &c); err != nil {
		return Case{}, fmt.Errorf("caso JSON inválido: %w", err)
	}
	return c, nil
}

// SaveReport guarda el reporte junto al encargo, con hash y ronda.
func SaveReport(dir string, r Report) (string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	name := fmt.Sprintf("reporte-%s-ronda%d.json", sanitize(r.CaseID), r.Round)
	path := filepath.Join(dir, name)
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "", err
	}
	return path, os.WriteFile(path, append(data, '\n'), 0o600)
}

func sanitize(s string) string {
	if s == "" {
		return "caso"
	}
	return regexp.MustCompile(`[^A-Za-z0-9._-]+`).ReplaceAllString(s, "-")
}

// TextoReporte: resumen en español para chat y terminal.
func TextoReporte(r Report) string {
	var b strings.Builder
	icon := map[string]string{"pass": "✅", "fail": "⛔", "needs_human": "🙋"}[r.Verdict]
	fmt.Fprintf(&b, "%s Verificador independiente: %s (puntaje %d/100, ronda %d, caso %s)\n", icon, r.Verdict, r.Score, r.Round, r.CaseID)
	for _, f := range r.Findings {
		if f.Severity == Info {
			continue
		}
		fmt.Fprintf(&b, "• [%s] %s", f.Severity, f.Message)
		if f.Evidence != "" {
			fmt.Fprintf(&b, " (%s)", f.Evidence)
		}
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "Reporte hash %s · caso hash %s · %s", r.Hash, r.CaseHash, r.CheckedAt)
	return b.String()
}

// Ejemplo devuelve un caso de ejemplo listo para copiar y ajustar.
func Ejemplo() Case {
	return Case{
		ID: "ejemplo-1", Request: "crear el informe prometido",
		Producer: "chase-productor", Verifier: "chase-verificador", Round: 1,
		Criteria: []Criterion{{ID: "c1", Description: "el informe contiene el resultado",
			Required: true, Check: "file_contains",
			Params: map[string]string{"path": "informe.md", "contains": "resultado"}}},
		Artifacts: []Artifact{{Path: "informe.md", Kind: "documento"}},
		Claims:    []Claim{{Text: "informe creado", Evidence: []string{"informe.md"}}},
	}
}
