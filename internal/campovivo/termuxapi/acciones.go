package termuxapi

// Acciones tipadas sobre la allowlist y cola offline: lo recogido
// en campo sin señal (foto, audio) entra a la bandeja de salida
// idempotente de offlinesync y se entrega una sola vez al
// reconectar, sin duplicar ni sobrescribir originales.

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/iglm/chase/internal/efectos"
	"github.com/iglm/chase/internal/envfile"
	"github.com/iglm/chase/internal/offlinesync"
)

// ClienteReal es el cliente de producción: dentro de Termux
// ejecuta el binario; en la APK va por el puente Java (intent
// RUN_COMMAND oficial de Termux).
func ClienteReal() Cliente {
	// WAL de efectos perezoso junto al cerebro (Frente B): el
	// primer SMS/llamada lo abre; construir el cliente no toca
	// disco. CHASE_EFECTOS_DIR manda si está.
	holder := &efectosHolder{dir: efectos.DirPorDefecto(envfile.DefaultCerebro())}
	if PuenteAPKURL() != "" && !EnTermux() {
		return Cliente{Runner: RunnerPuenteAPK{}, holder: holder}
	}
	return Cliente{Runner: RunnerExec{}, holder: holder}
}

func (c Cliente) Foto(ctx context.Context, camara int, ruta string) error {
	_, err := c.Ejecutar(ctx, "foto", "-c", fmt.Sprint(camara), ruta)
	if err != nil {
		return err
	}
	// Vía puente APK la foto queda en almacenamiento compartido,
	// que la APK no siempre puede leer por scoped storage: el
	// código 0 de Termux es la confirmación y la ruta se declara.
	if PuenteAPKURL() != "" && !EnTermux() {
		return nil
	}
	if st, err := os.Stat(ruta); err != nil || st.Size() == 0 {
		return fmt.Errorf("termuxapi: la foto no quedó en %s (¿Termux en primer plano y permiso Cámara?)", ruta)
	}
	return nil
}

func (c Cliente) GrabarAudio(ctx context.Context, ruta string, segundos int) error {
	_, err := c.Ejecutar(ctx, "grabar-audio", "-f", ruta, "-l", fmt.Sprint(segundos))
	return err
}

func (c Cliente) Hablar(ctx context.Context, texto string) error {
	_, err := c.Ejecutar(ctx, "hablar", "-l", "es", texto)
	return err
}

func (c Cliente) Linterna(ctx context.Context, encender bool) error {
	v := "off"
	if encender {
		v = "on"
	}
	_, err := c.Ejecutar(ctx, "linterna", v)
	return err
}

func (c Cliente) PortapapelesLeer(ctx context.Context) (string, error) {
	b, err := c.Ejecutar(ctx, "portapapeles")
	return strings.TrimSpace(string(b)), err
}

func (c Cliente) PortapapelesEscribir(ctx context.Context, texto string) error {
	_, err := c.Ejecutar(ctx, "portapapeles-escribir", texto)
	return err
}

// JSONGenerico ejecuta y devuelve la salida JSON tal cual, acotada,
// para comandos cuya forma varía por Android (wifi, sensores,
// contactos, SMS): se presenta, no se inventa estructura.
func (c Cliente) JSONGenerico(ctx context.Context, nombre string, args ...string) (string, error) {
	b, err := c.Ejecutar(ctx, nombre, args...)
	if err != nil {
		return "", err
	}
	s := strings.TrimSpace(string(b))
	if s == "" {
		return "(sin salida: ¿permiso concedido a Termux:API?)", nil
	}
	var v any
	if json.Unmarshal([]byte(s), &v) == nil {
		if bonito, err := json.MarshalIndent(v, "", " "); err == nil {
			s = string(bonito)
		}
	}
	if len(s) > 4000 {
		s = s[:4000] + "\n… (salida acotada)"
	}
	return s, nil
}

// CarpetaCampo es donde viven foto/audio recogidos en el teléfono.
// Vía APK debe ser compartida: Termux no puede escribir en el
// sandbox privado de Chase.apk.
func CarpetaCampo(estadoDir string) string {
	if EnAPK() && !EnTermux() {
		return "/storage/emulated/0/Download/Chase-campo"
	}
	return filepath.Join(estadoDir, "termux-campo")
}

// NombreArchivoCampo: nombre con fecha, sin colisión práctica.
func NombreArchivoCampo(prefijo, ext string) string {
	return prefijo + "-" + time.Now().Format("20060102-150405") + ext
}

// EncolarOffline mete un archivo recogido en la bandeja de salida
// idempotente (misma huella = mismo registro, no duplica).
func EncolarOffline(estadoDir, rutaArchivo string) (offlinesync.Entry, bool, error) {
	store, err := offlinesync.Open(filepath.Join(estadoDir, "offline-sync"), offlinesync.Options{})
	if err != nil {
		return offlinesync.Entry{}, false, err
	}
	return store.AddFile(rutaArchivo)
}

// PendientesOffline cuenta lo que espera señal para entregarse.
func PendientesOffline(estadoDir string) (int, error) {
	store, err := offlinesync.Open(filepath.Join(estadoDir, "offline-sync"), offlinesync.Options{})
	if err != nil {
		return 0, err
	}
	st, err := store.Stats()
	if err != nil {
		return 0, err
	}
	return st.Pending + st.Failed, nil
}
