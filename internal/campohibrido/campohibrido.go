// Package campohibrido es el modo campo híbrido de Chase
// (Lucas, 2026-12-21): en campo sin internet Chase sigue
// trabajando —determinista a 0 tokens primero, modelo local sin
// señal, nube cuando haya señal— y la UI (APK, panel, widget) es
// cliente enchufable opcional: el núcleo en Termux es
// autosuficiente sin depender de la APK. ui_bridge y el panel
// local nacen apagados; sin ellos todo degrada limpio y las
// aprobaciones viven en la cola local, que es la fuente de
// verdad (CLI, notificación, widget o cola; la notificación
// nunca aprueba sola).
package campohibrido

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"strings"
	"time"

	"github.com/iglm/chase/internal/offlinesync"
)

// Ruta es la decisión híbrida de un turno.
type Ruta string

const (
	RutaDeterminista Ruta = "determinista"
	RutaLocal        Ruta = "modelo-local"
	RutaNube         Ruta = "nube"
	RutaCampo        Ruta = "campo-sin-modelo"
)

// Senales es lo que el motor sabe del entorno en este turno.
type Senales struct {
	Determinista bool // una herramienta local ya resuelve a 0 tokens
	EnLinea      bool // hay señal alcanzable ahora
	NubeOK       bool // el proveedor nube responde (cortacircuitos cerrado)
	ModeloLocal  bool // hay modelo local corriendo en loopback
}

// Decidir aplica local-primero: determinista manda; sin señal o
// con la nube caída cae al modelo local conservando contexto; con
// señal y nube sana usa la nube; sin nada, campo honesto que
// encola y no inventa.
func Decidir(s Senales) Ruta {
	if s.Determinista {
		return RutaDeterminista
	}
	if s.EnLinea && s.NubeOK {
		return RutaNube
	}
	if s.ModeloLocal {
		return RutaLocal
	}
	return RutaCampo
}

// EnLinea sondea señal con un dial corto; inyectable en pruebas.
var EnLinea = func() bool {
	c, err := net.DialTimeout("tcp", "1.1.1.1:53", 800*time.Millisecond)
	if err != nil {
		return false
	}
	_ = c.Close()
	return true
}

// UIBridgeEnabled: la UI enchufable nace apagada. Solo
// CHASE_UI_BRIDGE=1 la enciende; apagada, degradación limpia.
func UIBridgeEnabled() bool { return os.Getenv("CHASE_UI_BRIDGE") == "1" }

// PanelLocalEnabled: el panel local nace apagado por defecto.
func PanelLocalEnabled() bool { return os.Getenv("CHASE_PANEL_LOCAL") == "1" }

// EstadoUI describe la UI enchufable sin fingir.
func EstadoUI() string {
	if !UIBridgeEnabled() {
		return "ui_bridge: disabled (núcleo autosuficiente en Termux; la APK/panel es cliente opcional, CHASE_UI_BRIDGE=1 lo enciende)"
	}
	if PanelLocalEnabled() {
		return "ui_bridge: enabled, panel local encendido"
	}
	return "ui_bridge: enabled, panel local apagado por defecto (CHASE_PANEL_LOCAL=1 lo enciende)"
}

// Semaforo es una luz del tablero híbrido.
type Semaforo struct {
	Nombre string
	OK     bool
	Nota   string
}

// Tablero arma los semáforos únicos del modo campo híbrido.
func Tablero(s Senales, termuxOK bool, pendientes int, biblioteca bool) string {
	luces := []Semaforo{
		{"señal", s.EnLinea, nota(s.EnLinea, "hay cobertura", "sin cobertura: trabajo local y cola")},
		{"nube", s.EnLinea && s.NubeOK, nota(s.NubeOK, "proveedor responde", "cortacircuitos abierto o sin señal: cae a local")},
		{"modelo local", s.ModeloLocal, nota(s.ModeloLocal, "corriendo en el equipo", "no corre: dime «descárgalo» con señal y queda offline")},
		{"Termux", termuxOK, nota(termuxOK, "puente vivo", "no detectado: el núcleo sigue sin APK")},
		{"cola offline", pendientes == 0, fmt.Sprintf("%d pendiente(s) por sincronizar", pendientes)},
		{"biblioteca local", biblioteca, nota(biblioteca, "libros/documentos en el equipo", "sin índice local todavía")},
	}
	var b strings.Builder
	b.WriteString("🌱 Modo campo híbrido 🐶 — ruta ahora: " + string(Decidir(s)) + "\n")
	for _, l := range luces {
		icono := "🟢"
		if !l.OK {
			icono = "🟡"
		}
		b.WriteString(icono + " " + l.Nombre + ": " + l.Nota + "\n")
	}
	b.WriteString(EstadoUI() + "\n")
	b.WriteString("Captura sin señal: «nota de campo: …», «gps de campo: lat,lon», foto y audio van a la cola; al volver la señal sincronizo solo, sin duplicar.")
	return b.String()
}

func nota(ok bool, si, no string) string {
	if ok {
		return si
	}
	return no
}

// EncolarNota guarda una nota de campo en la cola offline
// idempotente por huella: la misma nota dos veces es una.
func EncolarNota(store *offlinesync.Store, texto string) (offlinesync.Entry, bool, error) {
	texto = strings.TrimSpace(texto)
	if texto == "" {
		return offlinesync.Entry{}, false, fmt.Errorf("nota vacía")
	}
	h := sha256.Sum256([]byte(texto))
	nombre := "nota-campo-" + hex.EncodeToString(h[:6]) + ".md"
	return store.Add(nombre, "nota", []byte(texto+"\n"))
}

// EncolarGPS guarda una fijación GPS en la cola offline.
func EncolarGPS(store *offlinesync.Store, lat, lon float64) (offlinesync.Entry, bool, error) {
	if lat < -90 || lat > 90 || lon < -180 || lon > 180 {
		return offlinesync.Entry{}, false, fmt.Errorf("coordenadas fuera de rango")
	}
	cuerpo := fmt.Sprintf("lat,lon\n%.6f,%.6f\n", lat, lon)
	h := sha256.Sum256([]byte(cuerpo))
	nombre := "gps-campo-" + hex.EncodeToString(h[:6]) + ".csv"
	return store.Add(nombre, "gps", []byte(cuerpo))
}

// SincronizarAlReconectar entrega la cola solo si hay señal;
// sin señal no toca nada y declara. Idempotente: reintentar al
// reconectar no duplica (offlinesync por huella).
func SincronizarAlReconectar(store *offlinesync.Store, destino string, enLinea func() bool) (offlinesync.Report, bool, error) {
	if enLinea == nil {
		enLinea = EnLinea
	}
	if destino == "" || !enLinea() {
		return offlinesync.Report{}, false, nil
	}
	rep, err := store.Sync(offlinesync.DirDestination{Dir: destino})
	return rep, true, err
}
