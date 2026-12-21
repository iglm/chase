package agent

// Gestión general (0.32): contabilidad de finca o cualquier
// negocio, notas de gestión y contactos/caficultores, en palabras
// ordinarias y a 0 tokens. El paquete internal/gestion solo
// reclama verbos explícitos (handled=false deja seguir la
// conversación); aquí se cablea el almacén por usuario, el
// respaldo determinista y la herramienta del modelo.

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/gestion"
)

// gestionInitMu serializa la inicialización perezosa: clones en
// paralelo llamaban gestionStore sobre el mismo base y la
// escritura de a.Gestion corría contra la lectura (race CI
// 0.33, TestDocumentoConcurrenteMismoHash).
var gestionInitMu sync.Mutex

// gestionStore devuelve el almacén compartido; perezoso para
// agentes construidos sin New (tests) y con raíz temporal si no
// hay ledger, igual que notes.FromEnv.
func (a *Agent) gestionStore() *gestion.Store {
	gestionInitMu.Lock()
	defer gestionInitMu.Unlock()
	if a.Gestion != nil {
		return a.Gestion
	}
	root := ""
	if dir := a.stateDir(); dir != "" {
		root = filepath.Join(dir, "gestion")
	} else {
		root = filepath.Join(os.TempDir(), "chase-state", "gestion")
	}
	a.Gestion = gestion.New(root)
	if loc, err := time.LoadLocation(envOrTZ()); err == nil {
		a.Gestion.Now = func() time.Time { return time.Now().In(loc) }
	}
	return a.Gestion
}

// gestionUser: identidad de datos del turno. Canales locales del
// dueño (desktop, CLI, API con token, sin sesión) comparten una
// sola contabilidad; Telegram y WhatsApp aíslan por principal,
// para que cada persona tenga lo suyo y nadie lea lo ajeno.
func (a *Agent) gestionUser() string {
	id := a.confirmID
	switch id.canal {
	case "", "sin-sesion", "local", "desktop", "cli", "api":
		return "dueno-local"
	}
	if id.principal == "" {
		return "dueno-local"
	}
	return id.canal + ":" + id.principal
}

// gestionAnswer es el respaldo determinista: solo verbos
// explícitos de gestión reclaman; la charla abierta no se toca.
func (a *Agent) gestionAnswer(msg string) (Reply, bool) {
	// La bóveda de notas y la agenda existentes siguen siendo
	// dueñas de «anota/recuérdame» generales; gestión reclama
	// notas solo vía herramienta del modelo o búsqueda explícita.
	low := normLow(strings.TrimSpace(msg))
	for _, pre := range []string{"anota ", "nota:", "guardame esta nota", "recuerdame ", "recuerda "} {
		if strings.HasPrefix(low, pre) {
			return Reply{}, false
		}
	}
	if strings.HasPrefix(low, "reporte") &&
		!strings.Contains(low, "negocio") && !strings.Contains(low, "finca") &&
		!strings.Contains(low, "mes") && !strings.Contains(low, "caja") &&
		!strings.Contains(low, "contab") {
		return Reply{}, false
	}
	out, handled, err := a.gestionStore().Handle(a.gestionUser(), msg)
	if err != nil {
		if handled {
			return det("No pude registrar eso en tu gestión: "+err.Error(), "gestion")
		}
		return Reply{}, false
	}
	if !handled {
		return Reply{}, false
	}
	return det(out, "gestion")
}

// gestionTool es la herramienta del modelo: la consulta va en
// palabras ordinarias al mismo Handle determinista, de modo que
// el modelo decide cuándo y Go ejecuta exacto. Respaldo con
// ruta fijada por el adaptador, nunca por el argumento.
func (a *Agent) gestionTool(val string) (string, string) {
	low := normLow(strings.TrimSpace(val))
	if strings.HasPrefix(low, "respaldo") || strings.HasPrefix(low, "backup") {
		path, sha, err := a.gestionStore().Backup(a.gestionUser(), "")
		if err != nil {
			return "", "INVALID_ARGS: " + err.Error()
		}
		return "Respaldo de tu gestión guardado en " + path + " (sha256 " + sha[:16] + "…). La restauración se pide en el chat y valida el hash antes de tocar tus datos.", ""
	}
	out, handled, err := a.gestionStore().Handle(a.gestionUser(), val)
	if err != nil {
		if errors.Is(err, gestion.ErrAmbiguous) || errors.Is(err, gestion.ErrNotFound) {
			return "", "INVALID_ARGS: " + err.Error()
		}
		return "", "INVALID_ARGS: " + err.Error()
	}
	if !handled {
		return "", "INVALID_ARGS: consulta de gestión no reconocida; usa verbos explícitos: «vendí…», «compré…», «me deben…», «debo…», «cobré…», «pagué…», «balance de este mes», «cuentas por cobrar», «anota: …», «agrega caficultor…», «ficha de…», «mis caficultores», «respaldo»"
	}
	return out, ""
}

func stripGestionPrefix(s string) string {
	low := normLow(strings.TrimSpace(s))
	for _, pre := range []string{"gestion:", "contabilidad:"} {
		if strings.HasPrefix(low, pre) {
			return strings.TrimSpace(strings.TrimSpace(s)[len(pre):])
		}
	}
	return s
}
