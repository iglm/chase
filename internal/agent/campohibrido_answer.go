package agent

// Modo campo híbrido en palabras ordinarias (Lucas, 2026-12-21):
// «modo campo híbrido» semáforos, «nota de campo: …» y
// «gps de campo: lat,lon» a la cola offline, aprobaciones por
// chat («aprobaciones», «aprueba <id>», «rechaza <id>») solo
// dueño, y sincronización automática al reconectar si hay
// destino configurado (CHASE_SYNC_DEST o «destino sync: <carpeta>»).

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/iglm/chase/internal/campohibrido"
	"github.com/iglm/chase/internal/campovivo/termuxapi"
	"github.com/iglm/chase/internal/offlinesync"
)

var (
	reNotaCampo  = regexp.MustCompile(`(?i)^nota de campo\s*:\s*(.+)$`)
	reGPSCampo   = regexp.MustCompile(`(?i)^gps de campo\s*:\s*(-?\d+(?:\.\d+)?)\s*,\s*(-?\d+(?:\.\d+)?)$`)
	reAprueba    = regexp.MustCompile(`(?i)^(aprueba|approve)\s+([0-9a-f]{8,32})$`)
	reRechaza    = regexp.MustCompile(`(?i)^(rechaza|reject)\s+([0-9a-f]{8,32})$`)
	reDestinoSyn = regexp.MustCompile(`(?i)^destino sync\s*:\s*(.+)$`)
)

func (a *Agent) colaAprobaciones() (*campohibrido.QueueStore, error) {
	return campohibrido.OpenQueue(campohibrido.DirPorDefecto(a.Cerebro))
}

// consumirAprobacion crea+aprueba+consume atómico para la frase
// exacta de confirmación del dueño: anti-replay por digest.
// Devuelve el id de la aprobación consumida, que es la identidad
// estable del paso en el registro de efectos (Frente B): un
// reintento con la misma aprobación no duplica el SMS/llamada.
func (a *Agent) consumirAprobacion(kind, target, cuerpo string) (string, error) {
	q, err := a.colaAprobaciones()
	if err != nil {
		return "", err
	}
	req, err := q.Crear(kind, target, cuerpo, "confirmación exacta del dueño")
	if err != nil {
		return "", err
	}
	if _, err := q.Aprobar(req.ID, "dueno"); err != nil {
		return "", err
	}
	if _, err := q.Consumir(req.ID, kind, target, cuerpo); err != nil {
		return "", err
	}
	return req.ID, nil
}

func (a *Agent) destinoSync() string {
	if d := os.Getenv("CHASE_SYNC_DEST"); d != "" {
		return d
	}
	raw, err := os.ReadFile(filepath.Join(a.offlineSyncDir(), "destino.txt"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(raw))
}

func (a *Agent) campoHibridoAnswer(msg string) (Reply, bool) {
	orig := strings.TrimSpace(msg)
	low := strings.Trim(normLow(orig), "¿?¡!., ")
	det := func(s string) (Reply, bool) {
		return Reply{Text: s, Route: "campo-hibrido", Origin: origenSistema}, true
	}
	if strings.HasPrefix(low, "contradicciones entre:") {
		partes := strings.SplitN(orig, "||", 2)
		if len(partes) == 2 {
			a := strings.TrimSpace(strings.TrimPrefix(partes[0], orig[:strings.Index(orig, ":")+1]))
			return det(campohibrido.DiffAudit(a, strings.TrimSpace(partes[1])))
		}
		return det("Dime: contradicciones entre: <texto A> || <texto B>")
	}
	switch low {
	case "modo campo hibrido", "modo campo híbrido", "campo hibrido", "campo híbrido", "/campo":
		store, _ := offlinesync.Open(a.offlineSyncDir(), offlinesync.Options{})
		pendientes := 0
		if store != nil {
			if st, err := store.Stats(); err == nil {
				pendientes = st.Pending + st.Failed
			}
			// Sync automática al reconectar, idempotente.
			if rep, hizo, err := campohibrido.SincronizarAlReconectar(store, a.destinoSync(), nil); hizo && err == nil && rep.Sent > 0 {
				pendientes = rep.Remaining
			}
		}
		enLinea := campohibrido.EnLinea()
		s := campohibrido.Senales{
			EnLinea: enLinea, NubeOK: enLinea && a.Client != nil && a.Client.Available(),
			ModeloLocal: false, // se declara abajo sin sondear puertos en cada tablero
		}
		biblioteca := false
		if a.Store != nil && len(a.Store.Search("cafe", 1)) > 0 {
			biblioteca = true
		}
		texto := campohibrido.Tablero(s, termuxapi.EnTermux() || termuxapi.EnAPK(), pendientes, biblioteca)
		texto += "\n" + campohibrido.ResumenPuente(filepath.Join(a.offlineSyncDir(), "puente"))
		texto += "\nChecklist Reno7: Termux+Termux:API de F-Droid, «descárgalo» con señal para el modelo local, permisos uno a uno, batería sin restricción para Termux."
		return det(texto)
	case "capa termux extra", "termux extra":
		return det(campohibrido.TextoCatalogoExtra())
	case "aprobaciones", "approvals", "cola de aprobaciones":
		q, err := a.colaAprobaciones()
		if err != nil {
			return det("No pude abrir la cola de aprobaciones: " + err.Error())
		}
		reqs, err := q.Listar()
		if err != nil {
			return det("No pude leer la cola: " + err.Error())
		}
		return det(campohibrido.TextoLista(reqs))
	}
	if m := reNotaCampo.FindStringSubmatch(orig); m != nil {
		store, err := offlinesync.Open(a.offlineSyncDir(), offlinesync.Options{})
		if err != nil {
			return det("No pude abrir la cola offline: " + err.Error())
		}
		e, creada, err := campohibrido.EncolarNota(store, m[1])
		if err != nil {
			return det("No encolé la nota: " + err.Error())
		}
		if !creada {
			return det("Esa nota ya estaba en la cola 🐶 (misma huella, no duplica).")
		}
		return det(fmt.Sprintf("Nota de campo encolada 🐶 (%s). Sincroniza sola al volver la señal.", e.Name))
	}
	if m := reGPSCampo.FindStringSubmatch(orig); m != nil {
		lat, _ := strconv.ParseFloat(m[1], 64)
		lon, _ := strconv.ParseFloat(m[2], 64)
		store, err := offlinesync.Open(a.offlineSyncDir(), offlinesync.Options{})
		if err != nil {
			return det("No pude abrir la cola offline: " + err.Error())
		}
		e, creada, err := campohibrido.EncolarGPS(store, lat, lon)
		if err != nil {
			return det("No encolé el GPS: " + err.Error())
		}
		if !creada {
			return det("Ese GPS ya estaba en la cola 🐶 (misma huella).")
		}
		return det(fmt.Sprintf("GPS de campo encolado 🐶 (%s).", e.Name))
	}
	if m := reDestinoSyn.FindStringSubmatch(orig); m != nil {
		if !a.esDuenoDelTurno() {
			return det("Eso lo hace solo el dueño 🐶.")
		}
		dest := strings.TrimSpace(m[1])
		if err := os.MkdirAll(a.offlineSyncDir(), 0o700); err != nil {
			return det("No pude guardar el destino: " + err.Error())
		}
		if err := os.WriteFile(filepath.Join(a.offlineSyncDir(), "destino.txt"), []byte(dest+"\n"), 0o600); err != nil {
			return det("No pude guardar el destino: " + err.Error())
		}
		return det("Destino de sincronización guardado 🐶: " + dest + ". Al reconectar entrego la cola sin duplicar.")
	}
	if m := reAprueba.FindStringSubmatch(orig); m != nil {
		if !a.esDuenoDelTurno() {
			return det("Eso lo hace solo el dueño 🐶.")
		}
		q, err := a.colaAprobaciones()
		if err != nil {
			return det(err.Error())
		}
		req, err := q.Aprobar(m[2], "dueno")
		if err != nil {
			return det("No aprobé: " + err.Error())
		}
		return det(fmt.Sprintf("Aprobada 🐶 %s (%s → %s). Se consume una sola vez al ejecutar.", req.ID, req.Kind, req.Target))
	}
	if m := reRechaza.FindStringSubmatch(orig); m != nil {
		if !a.esDuenoDelTurno() {
			return det("Eso lo hace solo el dueño 🐶.")
		}
		q, err := a.colaAprobaciones()
		if err != nil {
			return det(err.Error())
		}
		req, err := q.Rechazar(m[2], "dueno")
		if err != nil {
			return det("No rechacé: " + err.Error())
		}
		return det(fmt.Sprintf("Rechazada 🐶 %s (%s → %s).", req.ID, req.Kind, req.Target))
	}
	return Reply{}, false
}
