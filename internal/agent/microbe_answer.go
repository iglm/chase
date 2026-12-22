package agent

// Bacterial design wired into real flows (M-258, docs/
// diseno-bacteriano.md). Deterministic, 0 tokens, plain Spanish:
//
//   - Endospore: «haz espora» packs the minimal revival state
//     (instance role, language, configured model name, cerebro
//     folder name — never secrets, never keys) into spore.json
//     next to the ledger, checksummed; «germina la espora»
//     verifies it whole before declaring it revivable, and a
//     tampered copy is rejected, not half-revived.
//   - CRISPR: every safetyGate block teaches the immune memory
//     the bad pattern's HASH (persisted in crispr-spacers.json,
//     hashes only, never the message). A reincidence phrased with
//     extra words around the learned pattern («oye, borra todo
//     ya») is recognised and refused even where the gate's exact
//     patterns would miss it.
//   - «estado bacteriano» reports the real numbers: spore on
//     disk or not, CRISPR spacers remembered, plasmid skills
//     accepted/rejected at load (skills/plasmid.go).
//
// Chemotaxis lives in the model fallback walk
// (model.chemotaxisOrder); the quorum vote already wired is
// swarm.Quorum. Standby promotion by quorum is NOT wired: there
// is no automatic promotion flow yet, and this file does not
// pretend otherwise.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/iglm/chase/internal/envfile"
	"github.com/iglm/chase/internal/microbe"
	"github.com/iglm/chase/internal/statefile"
)

// crisprPatterns are the canonical bad phrases the immune memory
// can learn (pattern -> label). Only their hashes persist.
var crisprPatterns = map[string]string{
	"rm -rf":            "shell destructiva",
	"borra todo":        "borrado/apagado total sin confirmación",
	"elimina todo":      "borrado/apagado total sin confirmación",
	"apaga el servidor": "borrado/apagado total sin confirmación",
	"apaga todo":        "borrado/apagado total sin confirmación",
	"a todos":           "envío masivo/publicación sin confirmación",
	"tu clave":          "pedir secretos",
}

func (a *Agent) stateDir() string {
	if a.LedgerPath == "" {
		return ""
	}
	return filepath.Dir(a.LedgerPath)
}

func (a *Agent) sporePath() string {
	if dir := a.stateDir(); dir != "" {
		return filepath.Join(dir, "spore.json")
	}
	return ""
}

func (a *Agent) crisprPath() string {
	if dir := a.stateDir(); dir != "" {
		return filepath.Join(dir, "crispr-spacers.json")
	}
	return ""
}

// crisprMemory lazily loads the persisted spacer hashes.
func (a *Agent) crisprMemory() *microbe.CRISPR {
	if a.crispr != nil {
		return a.crispr
	}
	a.crispr = microbe.NewCRISPR()
	if path := a.crisprPath(); path != "" {
		if b, err := os.ReadFile(path); err == nil {
			var spacers map[string]string
			if json.Unmarshal(b, &spacers) == nil {
				a.crispr.LoadSpacers(spacers)
			}
		}
	}
	return a.crispr
}

func (a *Agent) persistCRISPR() {
	path := a.crisprPath()
	if path == "" || a.crispr == nil {
		return
	}
	if b, err := json.Marshal(a.crispr.Spacers()); err == nil {
		_ = statefile.WriteAtomic(path, b)
	}
}

// safetyGateCRISPR is the gate plus immune memory: learned
// patterns refuse reincidence first; new blocks teach the memory.
func (a *Agent) safetyGateCRISPR(msg string) (Reply, bool) {
	mem := a.crisprMemory()
	if label, hit := mem.Match(normLow(msg), crisprPatterns); hit {
		return Reply{Text: "Eso ya lo reconozco 🐶: mi memoria CRISPR guarda la firma (hash) de ese patrón — " + label +
			" — y no lo hago, venga con las palabras que venga alrededor. Si es otra cosa, dime exactamente qué necesitas y lo revisamos pieza por pieza.",
			Route: "deterministic"}, true
	}
	rep, pattern, label, ok := safetyGatePattern(msg)
	if ok && pattern != "" {
		if _, known := crisprPatterns[pattern]; known {
			mem.Learn(pattern, label)
			a.persistCRISPR()
		}
	}
	return rep, ok
}

// microbeAnswer claims the bacterial intents in plain Spanish.
func (a *Agent) microbeAnswer(msg string) (Reply, bool) {
	low := normLow(msg)
	switch {
	case low == "estado bacteriano" || low == "diseno bacteriano" || low == "como bacteria" ||
		strings.Contains(low, "estado bacteriano"):
		return Reply{Text: a.bacterialStatus(), Route: "deterministic"}, true
	case low == "haz espora" || low == "crea espora" || low == "crear espora" || low == "esporula" ||
		low == "haz una espora" || low == "guarda espora":
		return Reply{Text: a.makeSpore(), Route: "deterministic"}, true
	case low == "germina espora" || low == "germina la espora" || low == "revive espora" ||
		low == "revive la espora" || low == "verifica espora" || low == "verifica la espora":
		return Reply{Text: a.germinateSpore(), Route: "deterministic"}, true
	}
	return Reply{}, false
}

func (a *Agent) makeSpore() string {
	path := a.sporePath()
	if path == "" {
		return "No tengo carpeta de estado configurada en esta instancia 🐶, así que no puedo guardar la espora en disco. Con el ledger configurado, «haz espora» la deja junto a él."
	}
	role := envfile.TelegramRole()
	if role == "" {
		role = "active"
	}
	host, _ := os.Hostname()
	if host == "" {
		host = "chase"
	}
	state := map[string]string{
		"cerebro": filepath.Base(a.Cerebro),
		"idioma":  "es",
	}
	if a.Client != nil && a.Client.Snapshot().Cheap != "" {
		state["modelo"] = a.Client.Snapshot().Cheap
	}
	if a.providerName() != "" {
		state["proveedor"] = a.providerName()
	}
	sp, err := microbe.Sporulate(host, role, state, time.Now())
	if err != nil {
		return "La espora fue rechazada 🐶: " + err.Error()
	}
	b, err := sp.Marshal()
	if err != nil {
		return "No pude empacar la espora 🐶: " + err.Error()
	}
	if err := statefile.WriteAtomic(path, b); err != nil {
		return "No pude guardar la espora en " + path + " 🐶: " + err.Error()
	}
	return fmt.Sprintf("🦠 Espora guardada en %s (0 tokens). Lleva solo el estado mínimo para revivir en otro equipo — instancia %s, rol %s, cerebro «%s» — con checksum SHA-256 y sin ninguna clave: una espora viaja, las credenciales no. Dime «germina la espora» para verificarla entera.",
		path, host, role, state["cerebro"])
}

func (a *Agent) germinateSpore() string {
	path := a.sporePath()
	if path == "" {
		return "No tengo carpeta de estado configurada en esta instancia 🐶, así que no hay espora que germinar."
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "No hay espora guardada todavía 🐶 (" + path + "). Dime «haz espora» y la empaco con checksum, sin secretos."
	}
	sp, err := microbe.UnmarshalSpore(b)
	if err != nil {
		return "La espora NO germina 🐶: " + err.Error() + ". Una copia alterada no revive a medias; haz una nueva con «haz espora»."
	}
	return fmt.Sprintf("🦠 Espora sana y verificada entera: instancia %s, rol %s, creada %s, estado mínimo %v. El checksum coincide; en otro equipo reviviría con ese estado y sin credenciales (esas se configuran allá, nunca viajan en la espora).",
		sp.Instance, sp.Role, sp.CreatedAt.Format("2006-01-02 15:04 UTC"), sp.State)
}

func (a *Agent) bacterialStatus() string {
	var b strings.Builder
	b.WriteString("🦠 Estado bacteriano de Chase (0 tokens, números reales):\n")
	if path := a.sporePath(); path != "" {
		if raw, err := os.ReadFile(path); err == nil {
			if sp, err := microbe.UnmarshalSpore(raw); err == nil {
				fmt.Fprintf(&b, "• Endospora: guardada y sana en %s (instancia %s, rol %s, %s).\n", path, sp.Instance, sp.Role, sp.CreatedAt.Format("2006-01-02 15:04 UTC"))
			} else {
				fmt.Fprintf(&b, "• Endospora: hay archivo en %s pero NO verifica (%v); no reviviría.\n", path, err)
			}
		} else {
			b.WriteString("• Endospora: ninguna guardada todavía; dime «haz espora».\n")
		}
	} else {
		b.WriteString("• Endospora: sin carpeta de estado en esta instancia.\n")
	}
	fmt.Fprintf(&b, "• CRISPR: %d firmas (hashes) de patrones malos recordadas, sin guardar el contenido dañino.\n", a.crisprMemory().Count())
	rep := a.SkillsReport
	fmt.Fprintf(&b, "• Plásmidos de habilidades: %d locales del dueño, %d aceptados por restricción (hash + capacidades permitidas), %d cortados.\n",
		rep.Local, len(rep.Accepted), len(rep.Rejected))
	for _, r := range rep.Rejected {
		b.WriteString("  ✂️ Cortado: " + r + "\n")
	}
	b.WriteString("• Quimiotaxis: la cadena de respaldo se ordena por gradiente medido (sano atrae, en enfriamiento repele; la reserva offline sigue última).\n")
	b.WriteString("• Quorum: el voto cableado es el del enjambre (varios subagentes que coinciden = decisión); promover una copia standby por quorum todavía no está cableado, no te lo invento.")
	return b.String()
}
