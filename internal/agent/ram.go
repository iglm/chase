package agent

// Gobierno de RAM del agente (0.38, adopción jcode): actividad
// compartida entre clones, hibernación idle de cachés derivadas,
// arranque perezoso del motor local y devolución de heap tras
// picos pesados. Lo canónico (cerebro en disco, sesiones en
// sessions.json, SKILL.md) nunca se toca: solo se suelta RAM.

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/iglm/chase/internal/localmodel"
	"github.com/iglm/chase/internal/ramguard"
)

// actividadHolder es compartido por todos los clones (puntero):
// el daemon tiene UN agente y muchos canales; la inactividad se
// mide sobre el proceso, no sobre un chat.
type actividadHolder struct {
	ultimoTurno atomic.Int64 // unix nano
	enCurso     atomic.Int64 // turnos ejecutándose ahora
	errMotor    sync.Once    // declarar el fallo del motor una vez
}

func (h *actividadHolder) tocar() {
	if h != nil {
		h.ultimoTurno.Store(time.Now().UnixNano())
	}
}

// IdleHibernateAfter lee CHASE_IDLE_HIBERNATE_MIN (defecto 15
// minutos; 0 = apagado).
func IdleHibernateAfter() time.Duration {
	if v := strings.TrimSpace(os.Getenv("CHASE_IDLE_HIBERNATE_MIN")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			return time.Duration(n) * time.Minute
		}
	}
	return 15 * time.Minute
}

// HibernateIdle suelta las cachés derivadas si el proceso lleva
// idleFor sin turnos (y ninguno en curso): cuerpos de skills
// cargados bajo demanda, copia en RAM de sesiones (canónico en
// sessions.json), caché de búsqueda web y caché LRU de términos.
// Devuelve si hibernó y un resumen declarado de lo soltado.
func (a *Agent) HibernateIdle(now time.Time, idleFor time.Duration) (bool, string) {
	if a == nil || idleFor <= 0 {
		return false, ""
	}
	a.ensureShared()
	if a.actividad.enCurso.Load() > 0 {
		return false, ""
	}
	last := a.actividad.ultimoTurno.Load()
	if last != 0 && now.UnixNano()-last < int64(idleFor) {
		return false, ""
	}
	cuerpos := 0
	for i := range a.Skills {
		if a.Skills[i].DropBody() {
			cuerpos++
		}
	}
	sesiones := 0
	if a.Sessions != nil {
		sesiones = a.Sessions.Hibernate()
	}
	busquedas := busquedaCacheGlobal.Vaciar()
	terminos := termSearchCache.Clear()
	// Tocar actividad: no re-hibernar en cada tick del vigilante.
	a.actividad.ultimoTurno.Store(now.UnixNano())
	ramguard.ReleaseNow(false)
	return true, fmt.Sprintf("hibernación idle: %d cuerpos de skill, %d sesiones (canónico en disco), %d búsquedas y %d términos soltados de RAM",
		cuerpos, sesiones, busquedas, terminos)
}

// WatchIdle vigila la inactividad hasta ctx.Done: cada minuto
// intenta hibernar. Es la goroutine que el daemon y los modos
// residentes comparten; sin turnos, el heap vuelve al sistema.
func (a *Agent) WatchIdle(ctx context.Context) {
	idleFor := IdleHibernateAfter()
	if idleFor <= 0 {
		<-ctx.Done()
		return
	}
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-tick.C:
			if ok, resumen := a.HibernateIdle(now, idleFor); ok {
				fmt.Fprintln(os.Stderr, "chase:", resumen)
			}
		}
	}
}

// ensureLocalEngines es el gancho perezoso del cliente de modelo:
// el motor local (y la reserva offline) arrancan en la primera
// llamada real al modelo, no al nacer el proceso. Publica los
// endpoints dinámicos en el cliente compartido una sola vez.
func (a *Agent) ensureLocalEngines() {
	started, err := localmodel.EnsureEnginesFromEnv()
	if err != nil {
		a.ensureShared()
		a.actividad.errMotor.Do(func() {
			fmt.Fprintln(os.Stderr, "modelo local (arranque perezoso):", err)
		})
		return
	}
	if !started || a.Client == nil {
		return
	}
	if base := os.Getenv("CHASE_API_BASE"); base != "" &&
		(a.Client.Snapshot().Provider == "llamacpp" || a.Client.Snapshot().Provider == "") {
		a.Client.SetBaseURL(base)
	}
	if ob, om := os.Getenv("CHASE_OFFLINE_BASE_URL"), os.Getenv("CHASE_OFFLINE_MODEL_ID"); ob != "" && om != "" {
		a.Client.AddOfflineFallback(ob, om)
	}
}
