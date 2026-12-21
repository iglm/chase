// Package reinicio es el auto-reinicio real de Chase (orden de
// Lucas 2026-12-20: «como reinicio chase» nunca se responde con un
// tutorial; Chase se reinicia él mismo). Mecanismo: se escribe una
// marca con canal/chat destino y, tras una pausa corta para que la
// respuesta salga, el proceso se re-ejecuta con los mismos
// argumentos y entorno (exec en Unix/Termux —mismo PID, válido bajo
// systemd y Docker—; spawn+salida en Windows). Al volver, el canal
// consume la marca y avisa «ya volví» al mismo chat con versión y
// tiempo fuera. La marca lleva un nonce que viaja en el entorno del
// proceso nuevo: un one-shot `chase /restart` no entra en bucle.
package reinicio

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/iglm/chase/internal/buildinfo"
	"github.com/iglm/chase/internal/statefile"
)

// EnvNonce marca el proceso ya reiniciado (anti-bucle one-shot).
const EnvNonce = "CHASE_REINICIO_NONCE"

// Marca es el aviso pendiente de «ya volví».
type Marca struct {
	Nonce   string    `json:"nonce"`
	Canal   string    `json:"canal"`   // telegram | whatsapp | terminal | desktop | api
	Destino string    `json:"destino"` // chat id / número / sesión
	Version string    `json:"version"`
	PID     int       `json:"pid"`
	At      time.Time `json:"at"`
}

// RutaMarca: CHASE_RESTART_MARKER o junto al ledger/cerebro dado.
func RutaMarca(dir string) string {
	if p := os.Getenv("CHASE_RESTART_MARKER"); p != "" {
		return p
	}
	if dir == "" {
		dir = "."
	}
	return filepath.Join(dir, ".reinicio.json")
}

// Programar escribe la marca y re-ejecuta el proceso tras `pausa`
// (para que la respuesta del comando alcance a salir por el canal).
// Devuelve error solo si la marca no se pudo escribir; el reinicio
// mismo corre en goroutine y, si la re-ejecución falla, queda
// registrado en la marca para que /doctor lo declare.
func Programar(dir, canal, destino string, pausa time.Duration) (Marca, error) {
	m := Marca{
		Nonce:   fmt.Sprintf("%d-%d", time.Now().UnixNano(), os.Getpid()),
		Canal:   canal,
		Destino: destino,
		Version: buildinfo.Version,
		PID:     os.Getpid(),
		At:      time.Now(),
	}
	data, err := json.Marshal(m)
	if err != nil {
		return m, err
	}
	if err := statefile.WriteAtomic(RutaMarca(dir), data); err != nil {
		return m, fmt.Errorf("no pude escribir la marca de reinicio: %w", err)
	}
	go func() {
		time.Sleep(pausa)
		_ = Reejecutar(m.Nonce)
		// Si Reejecutar vuelve, falló: salir con código acordado
		// para que systemd/Docker relance; en terminal, el aviso
		// queda en la marca y el proceso muere declarado.
		os.Exit(75)
	}()
	return m, nil
}

// YaReiniciado dice si este proceso ya es el resultado de un
// reinicio con esa marca (anti-bucle en one-shot).
func YaReiniciado(m Marca) bool {
	return m.Nonce != "" && os.Getenv(EnvNonce) == m.Nonce
}

// Pendiente lee la marca sin consumirla.
func Pendiente(dir string) (Marca, bool) {
	data, err := os.ReadFile(RutaMarca(dir))
	if err != nil {
		return Marca{}, false
	}
	var m Marca
	if json.Unmarshal(data, &m) != nil || m.Nonce == "" {
		return Marca{}, false
	}
	return m, true
}

// Consumir lee y borra la marca (una sola vez: el aviso no se repite).
func Consumir(dir string) (Marca, bool) {
	m, ok := Pendiente(dir)
	if !ok {
		return m, false
	}
	_ = os.Remove(RutaMarca(dir))
	return m, true
}

// Aviso es el «ya volví» con versión y tiempo fuera medidos.
func (m Marca) Aviso(ahora time.Time) string {
	fuera := ahora.Sub(m.At).Round(time.Second)
	if fuera < 0 {
		fuera = 0
	}
	return fmt.Sprintf("🐶 Ya volví: Chase %s reiniciado de verdad (fuera %s, PID %d → %d). El hilo y la memoria siguen donde iban.",
		buildinfo.Version, fuera, m.PID, os.Getpid())
}
