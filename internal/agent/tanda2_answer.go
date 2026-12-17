package agent

// Cableado tanda 2 (M-342): los núcleos desktopbackend y nucleo
// dejan de ser paquetes probados pero invisibles y entran al
// binario por el router determinista, a 0 tokens, en lenguaje
// natural. Solo funciones puras/locales; nada de sesiones,
// cookies, hardware ni claves del dueño.

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/iglm/chase/internal/desktopbackend"
	"github.com/iglm/chase/internal/nucleo"
)

var (
	tanda2FertRe     = regexp.MustCompile(`(?i)fertilizante.*?(\d+(?:[.,]\d+)?)\s*kg(?:/ha| por hect[aá]rea)?.*?(\d+(?:[.,]\d+)?)\s*(?:ha|hect[aá]reas)`)
	tanda2ContrRe    = regexp.MustCompile(`(?i)contraste\s+(#[0-9a-fA-F]{6})\s+(#[0-9a-fA-F]{6})`)
	tanda2ModoRe     = regexp.MustCompile(`(?i)modo ligero(?:\s+(\d+(?:[.,]\d+)?)\s*gb)?`)
	tanda2PerfilRe   = regexp.MustCompile(`(?i)^perfil\s+(personal|finca|trabajo)\s*$`)
)

func tanda2Num(s string) float64 {
	v, _ := strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64)
	return v
}

func (a *Agent) tanda2Answer(msg string) (Reply, bool) {
	low := normLow(msg)
	switch {
	case low == "tanda 2" || low == "estado tanda 2" || strings.Contains(low, "nucleos tanda 2"):
		return Reply{Route: "deterministic", Text: "🧩 Tanda 2 cableada al binario (0 tokens):\n" +
			"• «perfil finca» / «perfil personal» / «perfil trabajo» — perfiles con datos aislados (D43)\n" +
			"• «compara textos: antes ||| después» — diff legible por líneas (D14/D24)\n" +
			"• «fertilizante 100 kg/ha en 2 ha» — mini-app de dosis (D17)\n" +
			"• «contraste #000000 #ffffff» — ratio WCAG (D96)\n" +
			"• «modo ligero 4 gb» — presupuesto equipo humilde (D83)\n" +
			"• Desktop local: notas, preview, memoria, proyecto y perfil por HTTP con token (D14/D18/D22/D41/D43/D48)\n" +
			"Honesto: hardware/motor real, keystore Android y firma siguen bloqueados o cancelados; no se fingen."}, true
	case tanda2PerfilRe.MatchString(strings.TrimSpace(msg)):
		nombre := tanda2PerfilRe.FindStringSubmatch(strings.TrimSpace(msg))[1]
		p := desktopbackend.NuevosPerfiles()
		if err := p.Cambiar(strings.ToLower(nombre)); err != nil {
			return Reply{Route: "deterministic", Text: "No pude cambiar de perfil: " + err.Error()}, true
		}
		return Reply{Route: "deterministic", Text: "👤 Perfil activo: " + p.Indicador() + ". Sus datos quedan aislados de los demás perfiles."}, true
	case strings.HasPrefix(low, "compara textos:"):
		rest := strings.TrimSpace(msg[len("compara textos:"):])
		antes, despues, ok := strings.Cut(rest, "|||")
		if !ok {
			return Reply{Route: "deterministic", Text: "Pásame los dos textos separados por ||| y te muestro el diff por líneas, a 0 tokens."}, true
		}
		d := desktopbackend.DiffLineas(strings.TrimSpace(antes), strings.TrimSpace(despues))
		return Reply{Route: "deterministic", Text: "🔍 Diff (espacio=igual, -=quita, +=agrega):\n" + desktopbackend.DiffLegible(d)}, true
	case tanda2FertRe.MatchString(msg):
		m := tanda2FertRe.FindStringSubmatch(msg)
		total, err := nucleo.MiniAppFertilizante(tanda2Num(m[1]), tanda2Num(m[2]))
		if err != nil {
			return Reply{Route: "deterministic", Text: "Dosis o área inválida: " + err.Error()}, true
		}
		return Reply{Route: "deterministic", Text: fmt.Sprintf("🌱 Mini-app fertilizante: %s kg/ha × %s ha = %.2f kg en total (0 tokens).", m[1], m[2], total)}, true
	case tanda2ContrRe.MatchString(msg):
		m := tanda2ContrRe.FindStringSubmatch(msg)
		ratio, err := nucleo.ContrasteWCAG(m[1], m[2])
		if err != nil {
			return Reply{Route: "deterministic", Text: "Color inválido: " + err.Error()}, true
		}
		veredicto := "no pasa AA para texto normal (mínimo 4.5)"
		if ratio >= 4.5 {
			veredicto = "pasa AA para texto normal (mínimo 4.5)"
		}
		return Reply{Route: "deterministic", Text: fmt.Sprintf("🎨 Contraste %s sobre %s: %.2f — %s.", m[1], m[2], ratio, veredicto)}, true
	case tanda2ModoRe.MatchString(msg):
		ram := 4.0
		if m := tanda2ModoRe.FindStringSubmatch(msg); m[1] != "" {
			ram = tanda2Num(m[1])
		}
		modo := nucleo.ElegirModo(ram, "")
		return Reply{Route: "deterministic", Text: fmt.Sprintf("🪶 Modo %s para %.0f GB: contexto %d tokens, concurrencia %d, animaciones %v, miniaturas %v, precarga de modelos %v.", modo.Nombre, ram, modo.MaxContextoTok, modo.Concurrencia, modo.Animaciones, modo.Miniaturas, modo.PrecargaModelos)}, true
	}
	return Reply{}, false
}
