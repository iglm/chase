package campohibrido

// Capa Termux extra (Lucas, 2026-12-21), priorizada: share
// intent, carpeta puente vigilada inbox/outbox y política
// adaptativa de batería cableados; el resto queda en catálogo
// con degradación honesta declarada, nunca fingido.

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// CatalogoExtra declara cada capacidad extra y su estado real.
var CatalogoExtra = []struct{ Nombre, Estado string }{
	{"share intent (url-opener/file-editor)", "cableado: termux-share y carpeta puente"},
	{"carpeta puente inbox/outbox vigilada", "cableado: VigilarCarpetaPuente"},
	{"política adaptativa de batería", "cableado: PoliticaBateria"},
	{"portapapeles inteligente", "cableado vía Termux:API (copia/pega con freno de secretos)"},
	{"contexto físico (celda/wifi/sensores)", "cableado vía Termux:API"},
	{"vigilancia de disco", "cableado: doctor reporta espacio y auditoría rota"},
	{"voz por lotes", "cola offline de audios, transcripción al reconectar"},
	{"bóveda local", "aprobaciones y secretos en 0600, nunca en scriptlets"},
	{"respaldo diferencial", "offlinesync por huella: solo viaja lo nuevo"},
	{"LAN / servidor efímero con token", "declarado: solo loopback con token de sesión; LAN exige encenderlo a mano"},
	{"USB / NFC", "catálogo Termux:API, degradación si falta hardware/permiso"},
}

// TextoCatalogoExtra resume el catálogo sin fingir.
func TextoCatalogoExtra() string {
	var b strings.Builder
	b.WriteString("Capa Termux extra 🐶:\n")
	for _, c := range CatalogoExtra {
		b.WriteString("• " + c.Nombre + ": " + c.Estado + "\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

// PoliticaBateria adapta el trabajo al nivel de carga: con poca
// batería, local y cola; cargando o con carga alta, híbrido pleno.
func PoliticaBateria(porcentaje int, cargando bool) string {
	switch {
	case cargando || porcentaje >= 50:
		return "pleno: híbrido normal, sincroniza al reconectar"
	case porcentaje >= 20:
		return "ahorro: determinista y modelo local corto, nube solo si hay señal fuerte"
	default:
		return "crítico: solo determinista y captura en cola; nada de nube ni descargas"
	}
}

// VigilarCarpetaPuente lista archivos nuevos en inbox/ (share
// intent y file-editor dejan ahí) y asegura outbox/ para
// respuestas. No borra nada: quien procesa mueve a procesados/.
func VigilarCarpetaPuente(base string) ([]string, error) {
	inbox := filepath.Join(base, "inbox")
	outbox := filepath.Join(base, "outbox")
	for _, d := range []string{inbox, outbox, filepath.Join(base, "procesados")} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return nil, err
		}
	}
	ents, err := os.ReadDir(inbox)
	if err != nil {
		return nil, err
	}
	var nuevos []string
	for _, e := range ents {
		if !e.IsDir() {
			nuevos = append(nuevos, filepath.Join(inbox, e.Name()))
		}
	}
	sort.Strings(nuevos)
	return nuevos, nil
}

// ResumenPuente describe la carpeta puente para el tablero.
func ResumenPuente(base string) string {
	nuevos, err := VigilarCarpetaPuente(base)
	if err != nil {
		return "carpeta puente: no pude abrirla (" + err.Error() + ")"
	}
	return fmt.Sprintf("carpeta puente: %d archivo(s) en inbox esperando proceso, outbox lista", len(nuevos))
}

// ShareInbox seguro: url-opener/file-editor dejan archivos en
// inbox/; solo se aceptan extensiones de datos (nunca scripts
// ejecutables), con tope de tamaño, y se mueven a procesados/
// sin ejecutar nada de lo recibido.
var extensionesShare = map[string]bool{
	".txt": true, ".md": true, ".csv": true, ".json": true,
	".jpg": true, ".jpeg": true, ".png": true, ".mp3": true,
	".m4a": true, ".wav": true, ".pdf": true, ".gpx": true, ".kml": true,
}

const MaxShareBytes = 25 << 20

func ProcesarShareInbox(base string) (aceptados, rechazados []string, err error) {
	nuevos, err := VigilarCarpetaPuente(base)
	if err != nil {
		return nil, nil, err
	}
	for _, ruta := range nuevos {
		info, statErr := os.Stat(ruta)
		ext := strings.ToLower(filepath.Ext(ruta))
		if statErr != nil || !extensionesShare[ext] || info.Size() > MaxShareBytes {
			rechazados = append(rechazados, filepath.Base(ruta))
			continue
		}
		if ext == ".txt" || ext == ".md" || ext == ".csv" || ext == ".json" {
			if data, rerr := os.ReadFile(ruta); rerr == nil && ContieneSecreto(data) {
				_ = os.MkdirAll(filepath.Join(base, "cuarentena"), 0o700)
				_ = os.Rename(ruta, filepath.Join(base, "cuarentena", filepath.Base(ruta)))
				auditarShare(base, filepath.Base(ruta), "cuarentena-secreto", data)
				rechazados = append(rechazados, filepath.Base(ruta))
				continue
			} else if rerr == nil {
				auditarShare(base, filepath.Base(ruta), "aceptado", data)
			}
		}
		destino := filepath.Join(base, "procesados", filepath.Base(ruta))
		if err := os.Rename(ruta, destino); err != nil {
			rechazados = append(rechazados, filepath.Base(ruta))
			continue
		}
		aceptados = append(aceptados, destino)
	}
	return aceptados, rechazados, nil
}

// Filtro de secretos del shareinbox: un archivo de texto con
// patrón de credencial no entra a procesados ni a logs; va a
// cuarentena/ y la auditoría NDJSON guarda solo huella y motivo,
// nunca el secreto. No limita capacidad legítima: el resto pasa.
var patronesSecreto = []string{
	"-----BEGIN", "api_key", "apikey", "secret_key", "password=",
	"passwd=", "bearer ", "ghp_", "github_pat_", "sk-", "AKIA",
}

func ContieneSecreto(data []byte) bool {
	low := strings.ToLower(string(data))
	for _, p := range patronesSecreto {
		if strings.Contains(low, strings.ToLower(p)) {
			return true
		}
	}
	return false
}

func auditarShare(base, nombre, decision string, data []byte) {
	h := sha256.Sum256(data)
	linea := fmt.Sprintf("{\"ts\":%d,\"archivo\":%q,\"decision\":%q,\"huella\":%q}\n",
		time.Now().Unix(), nombre, decision, hex.EncodeToString(h[:6]))
	f, err := os.OpenFile(filepath.Join(base, "share-audit.ndjson"),
		os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.WriteString(linea)
}

// Poderes zero-token adicionales, contrastados sin duplicar lo
// que ya existe (herramientas locales, gestión, ciencia de
// datos, offlinesync): aquí solo el contrato híbrido.
var PoderesZeroToken = []string{
	"oficio: contabilidad, notas y contactos locales sin modelo",
	"sync: cola diferida idempotente, entrega al reconectar",
	"shadow dry-run: simula la acción y su costo antes de ejecutar, presupuesto duro manda",
	"replay: re-ejecuta desde la auditoría sin duplicar efectos (digest)",
	"read-only lock: modo solo lectura para prestar el teléfono",
	"perfilado local: tiempos por ruta sin salir del equipo",
}

// ReadOnlyLock: con CHASE_READ_ONLY=1 ninguna acción irreversible
// se consume; lectura y captura en cola siguen vivas.
func ReadOnlyLock() bool { return os.Getenv("CHASE_READ_ONLY") == "1" }

// ShadowDryRun declara qué haría una acción sin ejecutarla.
func ShadowDryRun(kind, target string, costoTokens int) string {
	return fmt.Sprintf("shadow dry-run: %s -> %s, costo estimado %d tokens, presupuesto duro intacto, nada ejecutado", kind, target, costoTokens)
}
