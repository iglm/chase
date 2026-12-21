package termuxapi

// Puente APK <-> Termux (orden de Lucas, 2026-12-21: «chase apk
// por qué no está cableado a térmux DEBERIA ESTARLO», sin destruir
// la app). La APK no puede ejecutar los binarios de Termux: viven
// en el sandbox de otra app. La vía oficial es el intent
// RUN_COMMAND de Termux, que solo la capa Java de la APK puede
// enviar. Entonces: este proceso Go (embebido en la APK) le pide
// a su propia capa Java por loopback con token de sesión, Java
// dispara el intent con allowlist propia y devuelve stdout,
// stderr y código. Sin token no hay puente; sin Termux, sin
// Termux:API o sin permiso RUN_COMMAND, se degrada declarando
// qué falta, nunca se finge la capacidad.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// EnAPK: ¿este proceso es el binario embebido en Chase.apk?
func EnAPK() bool { return os.Getenv("CHASE_ANDROID_APK") == "1" }

// PuenteAPKURL es el loopback de la capa Java ("" = sin puente).
func PuenteAPKURL() string { return strings.TrimSpace(os.Getenv("CHASE_TERMUX_BRIDGE_URL")) }

// Disponible: hay una vía real para ejecutar Termux:API ahora,
// dentro de Termux o desde la APK por el puente.
func Disponible() bool { return EnTermux() || PuenteAPKURL() != "" }

// Via nombra la vía vigente para /termux y /status.
func Via() string {
	switch {
	case EnTermux():
		return "termux"
	case PuenteAPKURL() != "":
		return "apk-puente"
	default:
		return "ninguna"
	}
}

// EstadoPuente es lo que la capa Java reporta de la instalación.
type EstadoPuente struct {
	TermuxInstalado    bool  `json:"termux_instalado"`
	TermuxAPIInstalado bool  `json:"termux_api_instalado"`
	PermisoRunCommand  bool  `json:"permiso_run_command"`
	ModoCampo          bool  `json:"modo_campo"`
	Panico             bool  `json:"panico"`
	FirmasCompatibles  bool  `json:"firmas_compatibles"`
	Latido             int64 `json:"latido"`
}

var (
	puenteCacheMu sync.Mutex
	puenteCache   EstadoPuente
	puenteCacheEn time.Time
	puenteCacheOK bool
)

// EstadoDelPuente consulta la capa Java (caché corta: el dueño
// puede conceder el permiso y volver, debe verse pronto).
func EstadoDelPuente(ctx context.Context) (EstadoPuente, bool) {
	url := PuenteAPKURL()
	if url == "" {
		return EstadoPuente{}, false
	}
	puenteCacheMu.Lock()
	if puenteCacheOK && time.Since(puenteCacheEn) < 5*time.Second {
		e := puenteCache
		puenteCacheMu.Unlock()
		return e, true
	}
	puenteCacheMu.Unlock()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url+"/estado", nil)
	if err != nil {
		return EstadoPuente{}, false
	}
	req.Header.Set("X-Chase-Bridge-Token", os.Getenv("CHASE_TERMUX_BRIDGE_TOKEN"))
	resp, err := (&http.Client{Timeout: 3 * time.Second}).Do(req)
	if err != nil {
		return EstadoPuente{}, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return EstadoPuente{}, false
	}
	var e EstadoPuente
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&e); err != nil {
		return EstadoPuente{}, false
	}
	puenteCacheMu.Lock()
	puenteCache, puenteCacheEn, puenteCacheOK = e, time.Now(), true
	puenteCacheMu.Unlock()
	return e, true
}

// PuenteListo: Termux + Termux:API + permiso, según la capa Java.
func PuenteListo(ctx context.Context) bool {
	e, ok := EstadoDelPuente(ctx)
	return ok && e.TermuxInstalado && e.TermuxAPIInstalado && e.PermisoRunCommand
}

type puentePeticion struct {
	Binario      string   `json:"binario"`
	Args         []string `json:"args"`
	Idempotencia string   `json:"idempotencia,omitempty"`
}

type puenteRespuesta struct {
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr"`
	Codigo int    `json:"codigo"`
	Error  string `json:"error"`
}

// RunnerPuenteAPK ejecuta el binario declarado a través de la
// capa Java de la APK (intent RUN_COMMAND de Termux).
type RunnerPuenteAPK struct{}

func (RunnerPuenteAPK) Ejecutar(ctx context.Context, binario string, args []string) ([]byte, error) {
	url := PuenteAPKURL()
	if url == "" {
		return nil, fmt.Errorf("termuxapi: puente APK no disponible")
	}
	peticion := puentePeticion{Binario: binario, Args: args}
	// Reconexión idempotente: SMS/llamada reintentados tras un
	// corte no se duplican; la clave nace del contenido exacto.
	if binario == "termux-sms-send" || binario == "termux-telephony-call" {
		suma := sha256.Sum256([]byte(binario + "\x00" + strings.Join(args, "\x00")))
		peticion.Idempotencia = hex.EncodeToString(suma[:16])
	}
	cuerpo, err := json.Marshal(peticion)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url+"/ejecutar", bytes.NewReader(cuerpo))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Chase-Bridge-Token", os.Getenv("CHASE_TERMUX_BRIDGE_TOKEN"))
	resp, err := (&http.Client{}).Do(req)
	if err != nil {
		return nil, fmt.Errorf("termuxapi: puente APK no respondió: %w", err)
	}
	defer resp.Body.Close()
	var r puenteRespuesta
	if err := json.NewDecoder(io.LimitReader(resp.Body, 512<<10)).Decode(&r); err != nil {
		return nil, fmt.Errorf("termuxapi: respuesta del puente ilegible: %w", err)
	}
	if r.Error != "" {
		return nil, fmt.Errorf("termuxapi: %s", r.Error)
	}
	if r.Codigo != 0 {
		detalle := strings.TrimSpace(r.Stderr)
		if detalle == "" {
			detalle = strings.TrimSpace(r.Stdout)
		}
		return []byte(r.Stdout), fmt.Errorf("termuxapi: %s salió con código %d: %s", binario, r.Codigo, detalle)
	}
	return []byte(r.Stdout), nil
}

// GuiaActivacionAPK: activación del puente desde la APK en el
// Reno7/ColorOS, paso a paso y reversible.
func GuiaActivacionAPK() string {
	return "Para cablear Chase.apk con Termux, una sola vez en tu Android:\n" +
		"1. Instala Termux y Termux:API desde F-Droid (misma fuente para las dos; mezclar Play Store con F-Droid rompe la firma).\n" +
		"2. En Termux: «pkg install termux-api» y activa apps externas: crea o edita ~/.termux/termux.properties con la línea «allow-external-apps=true» y reinicia Termux. Es el interruptor oficial de Termux; sin él rechaza el puente y te avisa.\n" +
		"3. Ajustes > Apps > Chase > Permisos > Permisos adicionales > «Ejecutar comandos en el entorno de Termux»: concédelo solo a Chase.\n" +
		"4. Ajustes > Apps > Termux:API > Permisos: concede uno a uno solo los que quieras usar (Cámara, Micrófono, Ubicación, SMS, Teléfono, Contactos, Notificaciones).\n" +
		"5. En ColorOS/Reno7 además: Ajustes > Batería > Termux y Chase > «Permitir actividad en segundo plano» e «Inicio automático», para que el puente siga vivo con la pantalla apagada.\n" +
		"6. Vuelve a Chase.apk y dime «termux estado»: el tablero te confirma con semáforos qué quedó vivo y qué falta. Todo es reversible: quita el permiso o pon allow-external-apps=false y el puente se apaga sin tocar la app."
}
