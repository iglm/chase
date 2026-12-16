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

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/iglm/chase/internal/model"
)

func (a *Agent) auxToolAnswer(trim, low string) (Reply, bool) {
	det := func(s string) (Reply, bool) { return Reply{Text: s, Route: "tool"}, true }
	needSlot := func(class model.AuxClass) string {
		return fmt.Sprintf("Esa es tarea del modelo auxiliar de %s 🐶 y todavía no tienes uno puesto. Dime /model %s, escoge uno de tu API con /model %s <número> y repíteme el pedido. Lo local sigue primero; este entra solo para esto.", class, class, class)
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
				return det(needSlot(model.AuxImage))
			}
			url, err := a.Client.GenerateImage(prompt)
			if err != nil {
				return det("No pude generar la imagen 🐶: " + err.Error())
			}
			if strings.HasPrefix(url, "http") {
				return det("Imagen generada 🐶 (modelo auxiliar de imagen):\n" + url)
			}
			dir := filepath.Dir(a.LedgerPath)
			if dir == "" || dir == "." {
				dir = a.Cerebro
			}
			path := filepath.Join(dir, "chase-imagen-"+time.Now().Format("20060102-150405")+".b64.txt")
			if err := os.WriteFile(path, []byte(url), 0o600); err != nil {
				return det("La imagen se generó pero no pude guardarla 🐶: " + err.Error())
			}
			return det("Imagen generada 🐶 y guardada en " + path + " (base64; tu API no devolvió enlace).")
		}
	}

	for _, pre := range []string{"di en voz alta: ", "di en voz alta ", "lee en voz alta: ", "lee en voz alta "} {
		if strings.HasPrefix(low, pre) {
			text := strings.TrimSpace(trim[len(pre):])
			if text == "" {
				return Reply{}, false
			}
			if !slotOK(model.AuxSpeech) {
				return det(needSlot(model.AuxSpeech) + " En el celular, la voz del dispositivo sigue siendo la primera opción local.")
			}
			audio, _, err := a.Client.Speech(text, "")
			if err != nil {
				return det("No pude sintetizar la voz 🐶: " + err.Error())
			}
			dir := filepath.Dir(a.LedgerPath)
			if dir == "" || dir == "." {
				dir = a.Cerebro
			}
			path := filepath.Join(dir, "chase-voz-"+time.Now().Format("20060102-150405")+".mp3")
			if err := os.WriteFile(path, audio, 0o600); err != nil {
				return det("La voz se generó pero no pude guardarla 🐶: " + err.Error())
			}
			return det(fmt.Sprintf("Voz generada 🐶 (%d bytes) y guardada en %s", len(audio), path))
		}
	}

	for _, pre := range []string{"clasifica esto: ", "clasifica: ", "decide sobre esto: "} {
		if strings.HasPrefix(low, pre) {
			text := strings.TrimSpace(trim[len(pre):])
			if text == "" {
				return Reply{}, false
			}
			ans, inTok, outTok, err := a.Client.AskAux(model.AuxDecision,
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
