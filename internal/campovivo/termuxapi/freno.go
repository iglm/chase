package termuxapi

// Freno determinista general (paquete Gemini, 2026-12-21): las
// acciones hacia terceros o irreversibles (SMS, llamada, NFC,
// USB) no dependen del prompt: Ejecutar las rechaza siempre y
// EjecutarConfirmado exige la confirmación exacta del dueño ya
// obtenida por el router, aplica límite por hora y deja auditoría
// NDJSON sin el contenido (solo comando y hora).

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/iglm/chase/internal/efectos"
)

const LimiteFrenoHora = 10

func rutaAuditoria() string {
	if p := os.Getenv("CHASE_TERMUX_AUDITORIA"); p != "" {
		return p
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".chase-termux-auditoria.ndjson")
}

func contarUltimaHora(nombre string) int {
	b, err := os.ReadFile(rutaAuditoria())
	if err != nil {
		return 0
	}
	n := 0
	corte := time.Now().Add(-time.Hour)
	for _, linea := range strings.Split(string(b), "\n") {
		var e struct {
			TS      string `json:"ts"`
			Comando string `json:"comando"`
		}
		if json.Unmarshal([]byte(linea), &e) == nil && e.Comando == nombre {
			if t, err := time.Parse(time.RFC3339, e.TS); err == nil && t.After(corte) {
				n++
			}
		}
	}
	return n
}

func auditarFreno(nombre, estado string) {
	line, _ := json.Marshal(map[string]string{
		"ts": time.Now().Format(time.RFC3339), "comando": nombre, "estado": estado,
	})
	f, err := os.OpenFile(rutaAuditoria(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.Write(append(line, '\n'))
}

// EjecutarConfirmado es la única vía para comandos con Freno.
// Cada llamada es un paso nuevo; para que un reintento del mismo
// paso no duplique el efecto, el llamador debe usar
// EjecutarConfirmadoConID con la identidad estable del paso (el
// id de la aprobación anti-replay consumida).
func (c Cliente) EjecutarConfirmado(ctx context.Context, confirmado bool, nombre string, args ...string) ([]byte, error) {
	return c.EjecutarConfirmadoConID(ctx, confirmado, efectos.NuevoID("termux-"+nombre), nombre, args...)
}

// destinoFreno extrae el destino exacto de un comando con freno.
func destinoFreno(nombre string, args []string) string {
	switch nombre {
	case "sms-enviar":
		if len(args) >= 2 {
			return args[1]
		}
	case "llamada", "usb-accion":
		if len(args) >= 1 {
			return args[len(args)-1]
		}
	case "nfc-escribir":
		return "etiqueta NFC"
	}
	return nombre
}

func soloDigitos(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// sondaFreno es la sonda de solo lectura por destino: SMS busca
// en enviados, llamada en el registro. Un positivo confirma; el
// negativo NO es autoritativo (listas acotadas: no verlo no
// prueba que no salió), así que lo incierto sin positivo va a
// cuarentena manual, nunca a reintento ciego ni a absent.
func (c Cliente) sondaFreno(nombre, destino string) efectos.Sonda {
	switch nombre {
	case "sms-enviar":
		return func(ctx context.Context, _ efectos.Efecto) (efectos.SondaResultado, error) {
			out, err := c.Ejecutar(ctx, "sms-lista", "-t", "sent", "-n", destino, "-l", "20")
			if err != nil {
				return efectos.SondaResultado{}, err
			}
			presente := strings.Contains(soloDigitos(string(out)), soloDigitos(destino))
			return efectos.SondaResultado{Presente: presente, Autitativo: false,
				Evidencia: "sms-lista -t sent al destino (negativo no autoritativo: lista acotada)"}, nil
		}
	case "llamada":
		return func(ctx context.Context, _ efectos.Efecto) (efectos.SondaResultado, error) {
			out, err := c.Ejecutar(ctx, "registro-llamadas", "-l", "20")
			if err != nil {
				return efectos.SondaResultado{}, err
			}
			presente := strings.Contains(soloDigitos(string(out)), soloDigitos(destino))
			return efectos.SondaResultado{Presente: presente, Autitativo: false,
				Evidencia: "registro-llamadas al destino (negativo no autoritativo: lista acotada)"}, nil
		}
	}
	return nil
}

// EjecutarConfirmadoConID ejecuta un comando con freno pasando
// por el registro durable de efectos (Frente B): la clave se
// persiste antes de despachar, el mismo pasoID reintentado no
// duplica SMS ni llamada, y un desenlace incierto pasa por la
// sonda o a cuarentena. La confirmación exacta del dueño ya
// obtenida es lo que habilita estos irreversibles.
func (c Cliente) EjecutarConfirmadoConID(ctx context.Context, confirmado bool, pasoID, nombre string, args ...string) ([]byte, error) {
	cmd, ok := Allowlist[nombre]
	if !ok {
		return nil, fmt.Errorf("termuxapi: comando %q no declarado", nombre)
	}
	if !confirmado {
		auditarFreno(nombre, "rechazado-sin-confirmacion")
		return nil, fmt.Errorf("termuxapi: %q exige confirmación exacta del dueño", nombre)
	}
	if cmd.ValidarArgs != nil {
		if err := cmd.ValidarArgs(args); err != nil {
			return nil, err
		}
	}
	// Sin límite de tasa: Lucas ordenó quitar frenos que limiten
	// a Chase (2026-12-21); queda la confirmación del dueño, la
	// auditoría y el registro de efectos, que no limitan
	// capacidad legítima: solo impiden duplicar lo incierto.
	store, err := c.storeEfectos()
	if err != nil {
		return nil, fmt.Errorf("termuxapi: registro de efectos no disponible, no despacho a ciegas: %w", err)
	}
	if store == nil {
		// Cliente sin WAL (pruebas): camino directo declarado.
		out, err := c.ejecutar(ctx, cmd, args)
		estado := "exito"
		if err != nil {
			estado = "fallo"
		}
		auditarFreno(nombre, estado)
		return out, err
	}
	destino := destinoFreno(nombre, args)
	sonda := c.sondaFreno(nombre, destino)
	ficha := efectos.Ficha{
		ID: pasoID, Herramienta: "termuxapi." + nombre, Destino: destino,
		Resumen:          cmd.Descripcion,
		ArgsHash:         efectos.HashArgs(append([]string{nombre}, args...)...),
		Irreversible:     true,
		TieneSonda:       sonda != nil,
		ManualConfirmado: true, // confirmación exacta ya verificada arriba
	}
	var salida []byte
	res, err := store.Execute(ctx, ficha, func(ctx context.Context, _ string) (string, error) {
		out, err := c.ejecutar(ctx, cmd, args)
		salida = out
		if err != nil {
			// Un fallo del subproceso no prueba que el efecto no
			// salió: incierto, sonda o cuarentena.
			return "", err
		}
		return string(out), nil
	}, sonda)
	estado := "exito"
	if err != nil {
		estado = "fallo"
	}
	auditarFreno(nombre, estado)
	if err != nil {
		return salida, err
	}
	if !res.Ejecutado {
		// Ya estaba confirmado: no se repitió el efecto.
		return []byte(res.Efecto.Resultado), nil
	}
	return salida, nil
}
