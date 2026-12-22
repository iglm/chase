package agent

// Frente D (Lucas, 2026-12-21): potenciación del celular, no
// diagnóstico. «Mejor mi celular» ya no basta con mirar: lo pesado
// se descarga al servidor propio de Lucas, Chase local se duerme
// solo (hibernación idle 0.38 + ramguard), el almacenamiento se
// desahoga con vista previa y confirmación exacta moviendo a
// papelera (nunca borrado definitivo) y los ajustes ColorOS se
// guían con verificación. Sintaxis cerrada del dueño, Go antes
// que el modelo; sin servidor configurado o sin señal, lo pesado
// va a la cola offline idempotente en vez de ahogar el teléfono.

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/iglm/chase/internal/campohibrido"
	"github.com/iglm/chase/internal/devdiag"
	"github.com/iglm/chase/internal/offlinesync"
	"github.com/iglm/chase/internal/potencia"
)

var (
	reMandaServidor = regexp.MustCompile(`(?i)^manda(?:lo)? al servidor\s*:\s*(.+)$`)
	reConfirmaPapel = regexp.MustCompile(`^CONFIRMO MOVER A PAPELERA ([0-9a-f]{12}(?:,[0-9a-f]{12})*)$`)
)

// entornoPotencia lee el equipo real (devdiag) y la configuración
// del servidor propio sin exponer ningún secreto.
func (a *Agent) entornoPotencia() (potencia.Entorno, potencia.Config, devdiag.Snapshot) {
	snap := devdiag.CollectContext(a.ctxTurno())
	cfg := potencia.ConfigDesdeEnv(os.Getenv)
	env := potencia.Entorno{
		EnLinea:             campohibrido.EnLinea(),
		ServidorConfigurado: cfg.Configurado(),
		BateriaPct:          snap.BatteryPct,
		Cargando:            strings.Contains(strings.ToLower(snap.BatteryState), "charg"),
		RAMLibreGB:          snap.RAMAvailGB,
		AlmacenLibreGB:      snap.StorageFreeGB,
	}
	return env, cfg, snap
}

// raicesDesahogo: dónde se busca peso. En Android el almacenamiento
// compartido; en computador, la casa del dueño. Solo lectura.
func raicesDesahogo(snap devdiag.Snapshot) []string {
	if snap.OS == "android" {
		if _, err := os.Stat("/storage/emulated/0"); err == nil {
			return []string{"/storage/emulated/0"}
		}
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return []string{home}
	}
	return nil
}

func (a *Agent) papeleraDir() string {
	dir := filepath.Dir(a.LedgerPath)
	if dir == "" || dir == "." {
		dir = a.Cerebro
	}
	if dir == "" {
		dir = localModelDir()
	}
	return filepath.Join(dir, "papelera-potencia")
}

// potenciaAnswer reclama solo formas cerradas del dueño.
func (a *Agent) potenciaAnswer(msg string) (Reply, bool) {
	orig := strings.TrimSpace(msg)
	low := strings.Trim(normLow(orig), "¿?¡!., ")
	det := func(s string) (Reply, bool) {
		return Reply{Text: s, Route: "potencia-celular", Origin: origenSistema}, true
	}
	esFrase := false
	switch low {
	case "potencia mi celular", "potencia celular", "potencializa mi celular",
		"potencia estado", "potencia", "/potencia",
		"haz mi celular mas veloz", "acelera mi celular",
		"desahoga mi celular", "desahogo de almacenamiento", "desahoga el almacenamiento",
		"guia coloros", "ajustes coloros", "guia de velocidad coloros":
		esFrase = true
	}
	mServidor := reMandaServidor.FindStringSubmatch(orig)
	mPapelera := reConfirmaPapel.FindStringSubmatch(orig)
	if !esFrase && mServidor == nil && mPapelera == nil {
		return Reply{}, false
	}
	if !a.esDuenoDelTurno() {
		return det("Eso lo hace solo el dueño 🐶.")
	}
	env, cfg, snap := a.entornoPotencia()

	// Confirmación exacta del desahogo: re-escanear y mover solo
	// los ID confirmados a la papelera de Chase. Sin frase exacta
	// esta rama ni entra; con ID que ya no existe, se declara.
	if mPapelera != nil {
		ids := []string{}
		for _, p := range strings.Split(mPapelera[1], ",") {
			if p = strings.TrimSpace(p); p != "" {
				ids = append(ids, p)
			}
		}
		cands, err := potencia.Escanear(a.ctxTurno(), raicesDesahogo(snap), potencia.Opciones{})
		if err != nil {
			return det("No pude re-escanear para confirmar 🐶: " + err.Error() + ". Nada se movió.")
		}
		frase := "CONFIRMO MOVER A PAPELERA " + strings.Join(ids, ",")
		movidos, bytes, err := potencia.EjecutarDesahogo(cands, ids, frase, a.papeleraDir())
		if err != nil {
			if len(movidos) == 0 {
				return det("No moví nada 🐶: " + err.Error())
			}
			return det(fmt.Sprintf("Desahogo parcial 🐶: sí moví %d archivo(s) (%.1f GB) a mi papelera en %s, y esto falló y quedó quieto: %s. Nada se borró definitivo; el espacio se libera cuando vacíes la papelera, y de ahí se puede devolver lo movido.",
				len(movidos), float64(bytes)/1024/1024/1024, a.papeleraDir(), err.Error()))
		}
		return det(fmt.Sprintf("Desahogo hecho 🐶: moví %d archivo(s) (%.1f GB) a mi papelera en %s. Nada se borró definitivo: de ahí se puede devolver, y el espacio se libera cuando vacíes la papelera (hasta entonces el espacio libre no cambia).",
			len(movidos), float64(bytes)/1024/1024/1024, a.papeleraDir()))
	}

	// Lo pesado al servidor propio; sin señal o sin servidor, cola.
	if mServidor != nil {
		instruccion := strings.TrimSpace(mServidor[1])
		tarea := potencia.Tarea{Tipo: "modelo-grande", Texto: instruccion}
		dec := potencia.Decidir(tarea, env)
		if dec.Ruta == "servidor" {
			out, err := cfg.Ejecutar(a.ctxTurno(), tarea, instruccion)
			if err != nil {
				return det("El servidor no respondió 🐶 (" + err.Error() + "). No lo corrí en el teléfono para no ahogarlo; dime «manda al servidor: …» otra vez con señal o revisa la configuración con «potencia estado».")
			}
			return det("Hecho en tu servidor 🐶, el teléfono solo capturó y muestra:\n\n" + out)
		}
		store, err := offlinesync.Open(a.offlineSyncDir(), offlinesync.Options{})
		if err == nil {
			if _, creada, err := campohibrido.EncolarNota(store, "tarea-servidor: "+instruccion); err == nil {
				estado := "encolada"
				if !creada {
					estado = "ya estaba encolada (misma huella, no duplica)"
				}
				return det("Tarea pesada " + estado + " 🐶: " + dec.Motivo + ". Queda anotada en la cola offline; al volver la señal dime otra vez «manda al servidor: …» y se hace en tu servidor sin cargar el teléfono (todavía no se despacha sola).")
			}
		}
		return det("No pude encolar la tarea 🐶. " + dec.Motivo + ".")
	}

	switch low {
	case "desahoga mi celular", "desahogo de almacenamiento", "desahoga el almacenamiento":
		cands, err := potencia.Escanear(a.ctxTurno(), raicesDesahogo(snap), potencia.Opciones{})
		if err != nil {
			return det("No pude escanear el almacenamiento 🐶: " + err.Error() + ". Nada se tocó.")
		}
		return det(potencia.PlanDesahogo(cands, snap.StorageFreeGB, snap.StorageTotalGB))
	case "guia coloros", "ajustes coloros", "guia de velocidad coloros":
		return det(potencia.GuiaColorOS(potencia.Datos{
			LibreGB: snap.StorageFreeGB, TotalGB: snap.StorageTotalGB,
			RAMGB: snap.RAMTotalGB, BateriaPct: snap.BatteryPct,
		}))
	default:
		texto := potencia.TextoPotencia(env, cfg.Configurado())
		texto += "\n\nChase local ultraligero: lo exacto se resuelve aquí a 0 tokens, el modelo local solo sin señal, y tras 15 minutos sin turnos suelto cachés y devuelvo la memoria al sistema (hibernación idle); el proceso residente no se come tu RAM para ayudarte."
		if snap.StorageTotalGB > 0 {
			texto += fmt.Sprintf("\nAlmacenamiento ahora: %.0f GB libres de %.0f GB. Dime «desahoga mi celular» y te muestro la vista previa con lo que más pesa, sin borrar nada sin tu confirmación exacta.", snap.StorageFreeGB, snap.StorageTotalGB)
		}
		return det(texto)
	}
}
