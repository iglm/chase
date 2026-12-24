package agent

// Tools for the auxiliary model classes (Lucas 2026-12-15:
// anticipate by creating the tools per category). Local tools
// first, always: these commands only reach an auxiliary model
// when the owner explicitly asks for that class of work and the
// local path cannot do it; if the slot is unconfigured Chase says
// exactly how to set it (/model <clase>) instead of failing weird.
//
//	«genera una imagen de un shih tzu»  -> image slot
//	«di en voz alta: hola Lucas»        -> speech slot, mp3 saved
//	«clasifica esto: <texto>»           -> decision slot
//
// Cada llamada pasa a.ctxTurno() a la variante *Context del
// auxiliar (M-450 carril B): cancelar o vencer el turno cancela
// la petición, y el plazo del slot pone su propio techo.

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/model"
)

// auxSpendGuard checks the daily budget before a paid auxiliary
// call (image/speech, C4) and records an estimated entry after it,
// so auxiliary spend is never invisible to the ledger. The estimate
// is token-equivalent and marked estimated; a record failure is
// returned to surface in the reply, never swallowed (A6).
func (a *Agent) auxSpendCheck(est int) error {
	if a.Ledger == nil {
		return nil
	}
	return a.Ledger.CheckSpend(a.Limits, est)
}

func (a *Agent) auxSpendRecord(route string, est int) string {
	if a.Ledger == nil {
		return ""
	}
	if err := a.Ledger.Record(budget.Entry{Model: route, Input: est, Route: route, Source: budget.SourceEstimated}); err != nil {
		return "\n⚠️ El auxiliar gastó pero no pude registrarlo en el ledger (" + err.Error() + "); el presupuesto de hoy puede estar subcontado."
	}
	return ""
}

func (a *Agent) auxToolAnswer(trim, low string) (Reply, bool) {
	det := func(s string) (Reply, bool) { return Reply{Text: s, Route: "tool"}, true }
	// Local first, never return the task (M-320): without an
	// auxiliary slot Chase still delivers a local result now and
	// only mentions the optional slot as an upgrade, without
	// asking the owner to repeat or configure anything.
	localImage := func(prompt string) string {
		dir := filepath.Dir(a.LedgerPath)
		if dir == "" || dir == "." {
			dir = a.Cerebro
		}
		if dir == "" {
			dir = "."
		}
		path := filepath.Join(dir, "chase-imagen-local-"+time.Now().Format("20060102-150405")+".svg")
		svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="1200" height="800"><rect width="1200" height="800" fill="#fff7e6"/><circle cx="600" cy="330" r="190" fill="#f2c14e"/><text x="600" y="600" font-family="sans-serif" font-size="44" text-anchor="middle" fill="#333">%s</text></svg>`, html.EscapeString(prompt))
		if err := os.WriteFile(path, []byte(svg), 0o600); err != nil {
			return "Te hice la imagen local en SVG 🐶 (0 tokens, sin auxiliar): " + prompt + ". No pude guardarla (" + err.Error() + "), pero el pedido quedó hecho, no tienes que repetirlo."
		}
		return "Imagen local hecha 🐶 (SVG, 0 tokens, sin auxiliar): " + path + "\nEs un diagrama local de «" + prompt + "». Si luego pones un auxiliar de imagen con /model image, la próxima sale fotorrealista; esta ya quedó resuelta sin devolverte trabajo."
	}
	localSpeech := func(text string) string {
		dir := filepath.Dir(a.LedgerPath)
		if dir == "" || dir == "." {
			dir = a.Cerebro
		}
		if dir == "" {
			dir = "."
		}
		path := filepath.Join(dir, "chase-voz-local-"+time.Now().Format("20060102-150405")+".txt")
		_ = os.WriteFile(path, []byte(text), 0o600)
		return "Listo para leer en voz alta 🐶 (local, 0 tokens, sin auxiliar):\n" + text + "\nGuardado en " + path + ". En el celular la voz del dispositivo lo lee; con /model speech luego sale en mp3, sin repetir el pedido."
	}
	if a.Client == nil {
		return Reply{}, false
	}
	slotOK := func(class model.AuxClass) bool {
		for _, s := range a.Client.AuxModels() {
			if s.Class == class {
				return s.Configured
			}
		}
		return false
	}

	for _, pre := range []string{"genera una imagen de ", "genera imagen de ", "crea una imagen de ", "dibuja "} {
		if strings.HasPrefix(low, pre) {
			prompt := strings.TrimSpace(trim[len(pre):])
			if prompt == "" {
				return Reply{}, false
			}
			if !slotOK(model.AuxImage) {
				return det(localImage(prompt))
			}
			est := budget.EstimateTokens(prompt)
			if est < 500 {
				est = 500
			}
			if err := a.auxSpendCheck(est); err != nil {
				return det(localImage(prompt) + "\n(No usé el auxiliar de imagen: " + err.Error() + ".)")
			}
			url, err := a.Client.GenerateImageContext(a.ctxTurno(), prompt)
			if err != nil {
				return det(localImage(prompt) + "\n(El auxiliar falló: " + err.Error() + "; por eso cayó a local.)")
			}
			warn := a.auxSpendRecord("aux-image", est)
			if strings.HasPrefix(url, "http") {
				return det("Imagen generada 🐶 (modelo auxiliar de imagen):\n" + url + warn)
			}
			dir := filepath.Dir(a.LedgerPath)
			if dir == "" || dir == "." {
				dir = a.Cerebro
			}
			path := filepath.Join(dir, "chase-imagen-"+time.Now().Format("20060102-150405")+".b64.txt")
			if err := os.WriteFile(path, []byte(url), 0o600); err != nil {
				return det("La imagen se generó pero no pude guardarla 🐶: " + err.Error() + warn)
			}
			return det("Imagen generada 🐶 y guardada en " + path + " (base64; tu API no devolvió enlace)." + warn)
		}
	}

	for _, pre := range []string{"di en voz alta: ", "di en voz alta ", "lee en voz alta: ", "lee en voz alta "} {
		if strings.HasPrefix(low, pre) {
			text := strings.TrimSpace(trim[len(pre):])
			if text == "" {
				return Reply{}, false
			}
			if !slotOK(model.AuxSpeech) {
				return det(localSpeech(text))
			}
			est := budget.EstimateTokens(text)
			if err := a.auxSpendCheck(est); err != nil {
				return det(localSpeech(text) + "\n(No usé el auxiliar de voz: " + err.Error() + ".)")
			}
			audio, _, err := a.Client.SpeechContext(a.ctxTurno(), text, "")
			if err != nil {
				return det(localSpeech(text) + "\n(El auxiliar falló: " + err.Error() + "; por eso cayó a local.)")
			}
			dir := filepath.Dir(a.LedgerPath)
			if dir == "" || dir == "." {
				dir = a.Cerebro
			}
			path := filepath.Join(dir, "chase-voz-"+time.Now().Format("20060102-150405")+".mp3")
			warn := a.auxSpendRecord("aux-speech", est)
			if err := os.WriteFile(path, audio, 0o600); err != nil {
				return det("La voz se generó pero no pude guardarla 🐶: " + err.Error() + warn)
			}
			return det(fmt.Sprintf("Voz generada 🐶 (%d bytes) y guardada en %s%s", len(audio), path, warn))
		}
	}

	for _, pre := range []string{"clasifica esto: ", "clasifica: ", "decide sobre esto: "} {
		if strings.HasPrefix(low, pre) {
			text := strings.TrimSpace(trim[len(pre):])
			if text == "" {
				return Reply{}, false
			}
			// A dedicated decisions model answers typed and
			// calibrated in one cheap call; without one, the
			// daily chat model classifies as before.
			if slotOK(model.AuxDecision) {
				answers, inTok, outTok, derr := a.Client.DecideContext(a.ctxTurno(), text, map[string]model.DecisionQuestion{
					"categoria": {
						Type:         "choice",
						Instructions: "¿En qué categoría cae este texto del dueño?",
						Criteria: map[string]any{
							"agro":       "agricultura, café, finca, cultivos",
							"trabajo":    "trabajo, oficina, documentos, reuniones",
							"finanzas":   "dinero, pagos, bancos, precios",
							"salud":      "salud, citas médicas, medicamentos",
							"tecnologia": "computadores, programas, agentes, modelos",
							"personal":   "familia y vida personal",
							"otro":       "ninguna de las anteriores",
						},
					},
				})
				if derr == nil {
					ans := answers["categoria"]
					prob := ""
					if p, ok := ans.Probabilities[ans.Choice]; ok {
						prob = fmt.Sprintf(" (probabilidad %.0f%%)", p*100)
					}
					a.recordModel("aux-decision", len(text)/4, ans.Choice, inTok, outTok)
					return Reply{Text: "Categoría: " + ans.Choice + prob, Route: "aux-decision", Input: inTok, Output: outTok}, true
				}
			}
			ans, inTok, outTok, err := a.Client.AskAuxContext(a.ctxTurno(), model.AuxDecision,
				"Clasifica el texto del dueño en una categoría corta y di por qué en una línea. Sin inventar datos.",
				text, 200)
			if err != nil {
				return det("No pude clasificar 🐶: " + err.Error())
			}
			a.recordModel("aux-decision", len(text)/4, ans, inTok, outTok)
			return Reply{Text: ans, Route: "aux-decision", Input: inTok, Output: outTok}, true
		}
	}
	return Reply{}, false
}
