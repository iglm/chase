package model

// Optional auxiliary pack (Lucas 2026-12-24, M-437): putting an
// OpenRouter API key in Chase is enough. Chase discovers the full
// catalog (output_modalities=all), proposes per class the cheap
// option that serves, the balanced one and the quality one, and
// leaves sensible cheap defaults. OpenRouter is never a hard
// dependency: with no key, a fallen API or no balance, Chase keeps
// its local routes and declares the limit. Every auxiliary call is
// capped monthly, audited, and sensitive data never leaves.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// AuxPackClasses are the classes the one-step pack configures.
var AuxPackClasses = []AuxClass{
	AuxEmbeddings, AuxRerank, AuxDecision, AuxTranscription,
	AuxSpeech, AuxImage, AuxVideoGeneration, AuxVision, AuxVideo,
	AuxAudioDecision,
}

// AuxTier is one of the three plain-language options per class.
type AuxTier struct {
	Name string // barata | equilibrada | calidad
	Rec  Recommendation
	Free bool // free route: temporary, never the base
}

// FreeTemporary reports whether a catalog entry is a free route.
// Free tiers throttle and disappear, so Chase marks them temporary
// and never builds its functioning on them.
func FreeTemporary(m ModelInfo) bool {
	if m.RequestUSD > 0 {
		return false // prompt 0 con cobro por petición no es gratis
	}
	if strings.HasSuffix(strings.ToLower(m.ID), ":free") {
		return true
	}
	cost, ok := m.effectiveCost()
	return ok && cost == 0 && m.HasPricing
}

// AuxTiers returns up to three distinct options for a class:
// cheapest that serves, balanced (Chase's recommendation) and
// quality (widest context among the recommended pool).
func AuxTiers(class AuxClass, catalog []ModelInfo) []AuxTier {
	recs := antiSentinel(RecommendAux(class, catalog, 0))
	if len(recs) == 0 {
		return nil
	}
	balanced := recs[0]
	cheap := recs[0]
	cheapCost, cheapOK := cheap.Model.effectiveCostFor(class)
	for _, r := range recs[1:] {
		c, ok := r.Model.effectiveCostFor(class)
		if ok && (!cheapOK || c < cheapCost) {
			cheap, cheapCost, cheapOK = r, c, true
		}
	}
	quality := recs[0]
	for _, r := range recs[1:] {
		if r.Model.ContextLength > quality.Model.ContextLength {
			quality = r
		}
	}
	var out []AuxTier
	seen := map[string]bool{}
	for _, t := range []AuxTier{
		{"barata", cheap, FreeTemporary(cheap.Model)},
		{"equilibrada", balanced, FreeTemporary(balanced.Model)},
		{"calidad", quality, FreeTemporary(quality.Model)},
	} {
		if seen[t.Rec.Model.ID] {
			continue
		}
		seen[t.Rec.Model.ID] = true
		out = append(out, t)
	}
	return out
}

// AuxPack is the one-step default pack: the balanced option per
// class the catalog actually publishes. Classes the catalog does
// not publish are absent, never invented.
func AuxPack(catalog []ModelInfo) map[AuxClass]string {
	pack := map[AuxClass]string{}
	for _, class := range AuxPackClasses {
		if recs := antiSentinel(RecommendAux(class, catalog, 1)); len(recs) > 0 {
			pack[class] = recs[0].Model.ID
		}
	}
	return pack
}

// Sensitive markers that must never leave to an auxiliary API:
// credentials, the Luisa case, health and legal matters. The gate
// only blocks the auxiliary call; local tools and the main model
// path are untouched, so a false positive costs an auxiliary, not
// the answer.
var auxSensitiveMarkers = []string{
	"luisa fernanda", "caso luisa", "eps s.o.s", "eps sos",
	"supersalud", "tutela", "historia clínica", "historia clinica",
	"diagnóstico médico", "diagnostico medico", "contraseña",
	"password", "api_key", "apikey", "sk-or-", "bearer ",
	"clave de acceso", "token de acceso", "#privado", "privado/",
}

// SensitiveForAux reports whether text carries a sensitive marker.
func SensitiveForAux(text string) (bool, string) {
	low := strings.ToLower(text)
	for _, m := range auxSensitiveMarkers {
		if strings.Contains(low, m) {
			return true, m
		}
	}
	return false, ""
}

// DefaultAuxCapUSD is the declared monthly cap for all auxiliary
// calls together when the owner set none. Visible in status and
// overridable: CHASE_AUX_MAX_USD_MES (global) or
// CHASE_MODEL_<CLASS>_MAX_USD_MES (per class); explicit 0 means
// the owner declared no cap.
const DefaultAuxCapUSD = 5.0

func auxCapEnv(name string) (float64, bool) {
	v := strings.TrimSpace(os.Getenv(name))
	if v == "" {
		return 0, false
	}
	f, err := strconv.ParseFloat(strings.Replace(v, ",", ".", 1), 64)
	if err != nil || f < 0 {
		return 0, false
	}
	return f, true
}

// AuxCapUSD resolves the monthly cap for a class.
func AuxCapUSD(class AuxClass) float64 {
	if f, ok := auxCapEnv(auxEnv(class) + "_MAX_USD_MES"); ok {
		return f
	}
	if f, ok := auxCapEnv("CHASE_AUX_MAX_USD_MES"); ok {
		return f
	}
	return DefaultAuxCapUSD
}

// AuxAuditRecord is one auditable auxiliary call. It never carries
// message text or keys: class, model, tokens, cost, latency and
// result only. CostUSD -1 means the API reported no cost.
type AuxAuditRecord struct {
	Time      string  `json:"time"`
	Class     string  `json:"class"`
	Model     string  `json:"model"`
	InputTok  int     `json:"input_tokens"`
	OutputTok int     `json:"output_tokens"`
	CostUSD   float64 `json:"cost_usd"`
	LatencyMS int64   `json:"latency_ms"`
	Result    string  `json:"result"` // ok | error | bloqueado
	Detail    string  `json:"detail,omitempty"`
}

func auxAuditPath() string {
	if p := strings.TrimSpace(os.Getenv("CHASE_AUX_AUDIT_PATH")); p != "" {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return filepath.Join(".chase", "aux-audit.jsonl")
	}
	return filepath.Join(home, ".chase", "aux-audit.jsonl")
}

// RecordAuxAudit appends one record. A failure is returned so the
// caller can surface it; audit is never silently swallowed.
func RecordAuxAudit(r AuxAuditRecord) error {
	if r.Time == "" {
		r.Time = time.Now().Format(time.RFC3339)
	}
	path := auxAuditPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	_, err = f.Write(append(b, '\n'))
	return err
}

// AuxMonthSpend sums this month's reported auxiliary cost. Unknown
// costs (-1) are not invented into the sum; they are counted apart
// so status can declare them.
func AuxMonthSpend(class AuxClass) (usd float64, unknown int) {
	data, err := os.ReadFile(auxAuditPath())
	if err != nil {
		return 0, 0
	}
	month := time.Now().Format("2006-01")
	for _, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var r AuxAuditRecord
		if json.Unmarshal([]byte(line), &r) != nil {
			continue
		}
		if !strings.HasPrefix(r.Time, month) || r.Result != "ok" {
			continue
		}
		if class != "" && r.Class != string(class) {
			continue
		}
		if r.CostUSD < 0 {
			unknown++
		} else {
			usd += r.CostUSD
		}
	}
	return usd, unknown
}

// CheckAuxCap fails closed when the month's reported auxiliary
// spend reached the cap. Cap 0 is the owner's explicit no-cap.
func CheckAuxCap(class AuxClass) error {
	capUSD := AuxCapUSD(class)
	if capUSD <= 0 {
		return nil
	}
	// Per-class cap reads that class; the global default reads all.
	scope := class
	if _, perClass := auxCapEnv(auxEnv(class) + "_MAX_USD_MES"); !perClass {
		scope = ""
	}
	spent, _ := AuxMonthSpend(scope)
	if spent >= capUSD {
		return fmt.Errorf("tope auxiliar del mes alcanzado (US$%.2f de US$%.2f); sigo en modo local, sube CHASE_AUX_MAX_USD_MES si quieres más", spent, capUSD)
	}
	return nil
}

// AuxStatusLine is the plain-Spanish state of the auxiliary pack:
// cap, month spend and where the audit lives. No keys, ever.
func AuxStatusLine() string {
	spent, unknown := AuxMonthSpend("")
	s := fmt.Sprintf("Auxiliares OpenRouter: tope US$%.2f/mes, gastado reportado US$%.4f este mes", AuxCapUSD(""), spent)
	if unknown > 0 {
		s += fmt.Sprintf(", %d llamadas sin costo reportado por la API", unknown)
	}
	s += "; registro en " + auxAuditPath() + ". Sin API, Chase sigue en modo local."
	return s
}

// SortedPackClasses gives the pack a stable display order.
func SortedPackClasses(pack map[AuxClass]string) []AuxClass {
	out := make([]AuxClass, 0, len(pack))
	for _, c := range AuxPackClasses {
		if _, ok := pack[c]; ok {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// antiSentinel drops catalog entries whose price is the -1
// sentinel (dynamic routers) or unknown, so a naive cheapest
// pick never lands on a hidden-charge route. The person can
// still set such an ID by hand; Chase just never proposes it.
func antiSentinel(recs []Recommendation) []Recommendation {
	out := recs[:0]
	for _, r := range recs {
		m := r.Model
		if m.PromptUSD < 0 && m.OutputUSD < 0 && !m.HasBlended && m.RequestUSD <= 0 && m.ImageUSD <= 0 {
			continue
		}
		out = append(out, r)
	}
	return out
}

// AuxMode is the person's per-class choice: local downloaded,
// OpenRouter with their key, or off. CHASE_AUX_<CLASS>_MODO.
func AuxMode(class AuxClass) string {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("CHASE_AUX_" + strings.ToUpper(string(class)) + "_MODO"))) {
	case "local":
		return "local"
	case "apagado", "off", "no":
		return "apagado"
	default:
		return "openrouter"
	}
}

// DefaultOffClasses stay configured but disabled until the person
// turns them on: decision and video generation have not yet
// demonstrated value in a measurable batch (Gemini audit
// 2026-12-24, contrasted with Lucas's order that putting the API
// is enough for the classes the catalog supports).
var DefaultOffClasses = map[AuxClass]bool{AuxDecision: true, AuxVideoGeneration: true}
