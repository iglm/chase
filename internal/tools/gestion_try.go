package tools

// Gestión (0.32) en el despacho sin identidad: el catálogo la
// declara y el prefijo explícito «gestion: …» reclama aquí, pero
// registrar dinero exige identidad de usuario, que solo tiene el
// agente por canal. Sin raíz configurada se declara honesto y se
// deriva al chat; con CHASE_GESTION_ROOT corre real como dueño
// local. Nunca se escribe en una cubeta anónima compartida.

import (
	"os"
	"strings"

	"github.com/iglm/chase/internal/gestion"
)

func tryGestion(payload, folded string) (string, bool) {
	for _, pre := range []string{"gestion:", "contabilidad:"} {
		if strings.HasPrefix(folded, pre) {
			rest := strings.TrimSpace(payload[len(pre):])
			if rest == "" {
				return "Gestión: di por ejemplo «gestion: vendí café por 2 millones en el lote 3», «gestion: balance de este mes» o «gestion: mis caficultores». En el chat puedes decirlo sin prefijo, en palabras ordinarias.", true
			}
			root := strings.TrimSpace(os.Getenv("CHASE_GESTION_ROOT"))
			if root == "" {
				return "Eso se registra en el chat, donde Chase sabe quién eres y guarda tu contabilidad separada de la de otros: escríbelo sin prefijo, por ejemplo «" + rest + "». Aquí, sin identidad, no escribo dinero en una cubeta anónima.", true
			}
			out, handled, err := gestion.New(root).Handle("dueno-local", rest)
			if err != nil {
				return "No pude registrar eso en tu gestión: " + err.Error(), true
			}
			if !handled {
				return "Gestión no reconoció esa orden; usa verbos explícitos: «vendí…», «compré…», «me deben…», «balance de este mes», «mis caficultores».", true
			}
			return out, true
		}
	}
	return "", false
}
