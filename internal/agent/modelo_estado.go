package agent

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/model"
)

// Elección de modelo compartida entre canales y reinicios
// (Lucas, 2026-12-22, caso 12:59): escribió «gpt-6.3-astra» en
// Telegram, Chase anunció «guardado en chase.env y activo desde
// ya, sin reiniciar» y /model lo marcaba diario y fuerte, pero la
// respuesta siguiente llamó glm-5.3-flash y el aviso de respaldo
// nombró ese como principal. Raíz probada en el servidor: cada
// proceso (telegram, api, whatsapp, scheduler) tiene su propio
// cliente en memoria y /model persistía en ./chase.env relativo
// al directorio de trabajo de ESE proceso (/opt/chase/chase.env
// en Telegram, /chase.env en la API), mientras el arranque carga
// el entorno de systemd (/etc/chase/chase.env) y envfile.Load
// nunca pisa una variable ya puesta: al reiniciar (despliegue
// 0.50 entre la elección y el mensaje siguiente) el motor volvió
// al modelo del entorno y la elección quedó solo en un archivo
// que nadie manda.
//
// Arreglo de raíz: la elección del dueño vive en UN archivo de
// estado compartido (modelo-actual.json) que todos los canales
// leen antes de cada turno y al arrancar. La elección guardada
// manda sobre el entorno de arranque; cambiar de modelo en un
// canal manda en la llamada siguiente de todos, sin reiniciar.
// Ruta: CHASE_MODEL_STATE si el dueño la fija (en el servidor
// apunta al directorio de estado común de los cuatro servicios);
// si no, junto al ledger (dirEstado), que ya es el directorio de
// estado compartido de la casa.

type eleccionModelo struct {
	Diario      string            `json:"diario,omitempty"`
	Fuerte      string            `json:"fuerte,omitempty"`
	Auxiliares  map[string]string `json:"auxiliares,omitempty"`
	Proveedor   string            `json:"proveedor,omitempty"`
	BaseHost    string            `json:"base_host,omitempty"`
	Actualizado string            `json:"actualizado,omitempty"`
}

// modeloEstadoHolder cachea la última lectura aplicada para no
// releer el archivo en cada turno si no cambió; compartido por
// clones como el resto del estado de la casa.
type modeloEstadoHolder struct {
	mu       sync.Mutex
	hash     string
	aplicada bool // la elección guardada está mandando en el cliente
	ignorada string
	eleccion eleccionModelo
	leida    bool
}

func (a *Agent) modeloEstado() *modeloEstadoHolder {
	a.ensureShared()
	return a.modeloEleccion
}

func (a *Agent) rutaEleccionModelo() string {
	if v := strings.TrimSpace(os.Getenv("CHASE_MODEL_STATE")); v != "" {
		return v
	}
	return filepath.Join(a.dirEstado(), "modelo-actual.json")
}

func hostDeBase(base string) string {
	h := strings.TrimPrefix(strings.TrimPrefix(base, "https://"), "http://")
	if i := strings.Index(h, "/"); i >= 0 {
		h = h[:i]
	}
	return strings.ToLower(h)
}

// guardarEleccionModelo fusiona el cambio con la elección ya
// guardada y escribe atómico (0600): un canal que cambia el
// diario no borra el fuerte que puso otro canal.
func (a *Agent) guardarEleccionModelo(mut func(*eleccionModelo)) (string, error) {
	path := a.rutaEleccionModelo()
	// Candado entre procesos: dos canales eligiendo a la vez
	// (diario en Telegram, fuerte en la API) no se pisan la
	// fusión leer-modificar-escribir.
	soltar := candadoArchivo(path + ".lock")
	defer soltar()
	var e eleccionModelo
	if b, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(b, &e)
	}
	// Elección de otra base: no heredar su fuerte/auxiliares
	// sobre la API nueva; se parte limpio para esta base.
	if a.Client != nil && e.BaseHost != "" &&
		e.BaseHost != hostDeBase(a.Client.Snapshot().BaseURL) {
		e = eleccionModelo{}
	}
	mut(&e)
	if a.Client != nil {
		snap := a.Client.Snapshot()
		e.Proveedor = snap.Provider
		e.BaseHost = hostDeBase(snap.BaseURL)
	}
	e.Actualizado = time.Now().UTC().Format(time.RFC3339)
	b, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return path, err
	}
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return path, err
		}
	} else {
		dir = "."
	}
	f, err := os.CreateTemp(dir, ".modelo-actual-*")
	if err != nil {
		return path, err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if err := f.Chmod(0o600); err != nil {
		f.Close()
		return path, err
	}
	if _, err := f.Write(append(b, '\n')); err != nil {
		f.Close()
		return path, err
	}
	if err := f.Close(); err != nil {
		return path, err
	}
	if err := os.Rename(tmp, path); err != nil {
		return path, err
	}
	// La próxima lectura de este proceso ya conoce este estado:
	// se marca aplicado para no pelear con el cliente en vivo.
	h := a.modeloEstado()
	h.mu.Lock()
	h.hash = hashBytes(b)
	h.eleccion, h.leida, h.aplicada, h.ignorada = e, true, true, ""
	h.mu.Unlock()
	return path, nil
}

// refrescarEleccionModelo aplica al cliente en vivo la elección
// guardada si el archivo cambió desde la última lectura. Se
// llama al arrancar (agent.New: la elección manda sobre el
// entorno) y al inicio de cada turno (answerChatCtx: el cambio
// hecho en otro canal manda en la llamada siguiente de este).
// Una elección guardada para otro proveedor/base se ignora y se
// declara, nunca se aplica a ciegas sobre otra API.
func (a *Agent) refrescarEleccionModelo() { a.refrescarEleccion(false) }

// refrescarEleccionModeloForzada reevalúa aunque el archivo no
// haya cambiado: hace falta cuando el cliente se reconstruyó
// desde el entorno (cambio de proveedor), porque la caché de
// lectura diría «ya aplicado» sobre un cliente nuevo que nació
// con el modelo del entorno.
func (a *Agent) refrescarEleccionModeloForzada() { a.refrescarEleccion(true) }

func (a *Agent) refrescarEleccion(forzada bool) {
	if a == nil || a.Client == nil {
		return
	}
	path := a.rutaEleccionModelo()
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}
	// Hash de contenido, no mtime/tamaño: dos elecciones del
	// mismo tamaño en el mismo segundo no se pierden.
	h := a.modeloEstado()
	h.mu.Lock()
	if !forzada && h.leida && h.hash == hashBytes(b) {
		h.mu.Unlock()
		return
	}
	h.mu.Unlock()
	var e eleccionModelo
	if json.Unmarshal(b, &e) != nil {
		return
	}
	snap := a.Client.Snapshot()
	host := hostDeBase(snap.BaseURL)
	h.mu.Lock()
	h.hash, h.eleccion, h.leida = hashBytes(b), e, true
	h.mu.Unlock()
	if e.BaseHost != "" && host != "" && e.BaseHost != host {
		h.mu.Lock()
		h.aplicada = false
		h.ignorada = "elección guardada para " + e.BaseHost + ", no para " + host
		h.mu.Unlock()
		return
	}
	if e.Diario != "" {
		a.Client.SetDaily(e.Diario)
		_ = os.Setenv("CHASE_MODEL_CHEAP", e.Diario)
	}
	if e.Fuerte != "" {
		a.Client.SetStrong(e.Fuerte)
		_ = os.Setenv("CHASE_MODEL_STRONG", e.Fuerte)
	}
	for clase, id := range e.Auxiliares {
		if c, ok := model.ParseAuxClass(clase); ok && id != "" {
			a.Client.SetAux(c, id)
		}
	}
	h.mu.Lock()
	h.aplicada = e.Diario != "" || e.Fuerte != ""
	h.ignorada = ""
	h.mu.Unlock()
}

// fuenteModeloLinea declara de dónde sale el modelo efectivo que
// /model y /status muestran: elección guardada del dueño o
// configuración de arranque. Nunca se muestra solo lo guardado
// como si fuera lo efectivo, ni al revés.
func (a *Agent) fuenteModeloLinea() string {
	h := a.modeloEstado()
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.ignorada != "" {
		return "Fuente: configuración de arranque (hay una " + h.ignorada + "; dime /model y elige de nuevo para que mande)."
	}
	if h.aplicada {
		s := "Fuente: tu elección guardada en " + a.rutaEleccionModelo()
		if h.eleccion.Actualizado != "" {
			s += " (" + h.eleccion.Actualizado + ")"
		}
		return s + "; manda en todos los canales sin reiniciar."
	}
	return "Fuente: configuración de arranque; dime /model y elige uno y queda mandando en todos los canales sin reiniciar."
}

func hashBytes(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// candadoArchivo es un candado entre procesos por creación
// exclusiva, portable (sin flock): espera acotada y rompe un
// candado huérfano viejo para no colgar la elección del dueño.
func candadoArchivo(path string) func() {
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		_ = os.MkdirAll(dir, 0o700)
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			_ = f.Close()
			return func() { _ = os.Remove(path) }
		}
		if fi, serr := os.Stat(path); serr == nil &&
			time.Since(fi.ModTime()) > 10*time.Second {
			_ = os.Remove(path) // huérfano de un proceso muerto
			continue
		}
		if time.Now().After(deadline) {
			return func() {}
		}
		time.Sleep(20 * time.Millisecond)
	}
}
