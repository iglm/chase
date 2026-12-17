package d51d100

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// ---------- D81: instalación verificable, datos separados ----------

// VerificarHuella comprueba un instalador/archivo contra la huella
// publicada antes de ejecutarlo.
func VerificarHuella(contenido []byte, huellaPublicada string) bool {
	return HuellaFuente(string(contenido)) == strings.ToLower(strings.TrimSpace(huellaPublicada))
}

// DatosSeparados: los datos del usuario nunca viven dentro de la
// carpeta del programa (desinstalar no borra datos por accidente).
func DatosSeparados(dirPrograma, dirDatos string) bool {
	p, err1 := filepath.Abs(dirPrograma)
	d, err2 := filepath.Abs(dirDatos)
	if err1 != nil || err2 != nil {
		return false
	}
	return d != p && !strings.HasPrefix(d, p+string(filepath.Separator))
}

// ---------- D82: actualización atómica con reversión ----------

// AplicarActualizacion verifica la huella, escribe a temporal en el
// mismo directorio y renombra (atómico). Si algo falla, el binario
// anterior sigue intacto; el anterior queda como .prev para volver.
func AplicarActualizacion(destino string, nuevo []byte, huellaEsperada string) error {
	if !VerificarHuella(nuevo, huellaEsperada) {
		return fmt.Errorf("huella no coincide: actualización rechazada, la versión anterior sigue funcionando")
	}
	dir := filepath.Dir(destino)
	tmp, err := os.CreateTemp(dir, ".chase-update-*")
	if err != nil {
		return err
	}
	tmpNombre := tmp.Name()
	defer os.Remove(tmpNombre)
	if _, err := tmp.Write(nuevo); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if _, err := os.Stat(destino); err == nil {
		anterior, err := os.ReadFile(destino)
		if err != nil {
			return err
		}
		if err := os.WriteFile(destino+".prev", anterior, 0o755); err != nil {
			return err
		}
	}
	return os.Rename(tmpNombre, destino)
}

// RevertirActualizacion vuelve a la versión .prev si el arranque falla.
func RevertirActualizacion(destino string) error {
	prev := destino + ".prev"
	if _, err := os.Stat(prev); err != nil {
		return fmt.Errorf("no hay versión anterior guardada")
	}
	return os.Rename(prev, destino)
}

// ---------- D85: notificaciones útiles, no spam ----------

// PoliticaNotificaciones: solo fin de tarea, confirmación,
// presupuesto y errores accionables; horario silencioso y sin
// duplicadas.
type PoliticaNotificaciones struct {
	SilencioDesde int // hora 0-23
	SilencioHasta int
	vistas        map[string]bool
}

func (p *PoliticaNotificaciones) DebeNotificar(tipo, clave string, ahora time.Time) bool {
	switch tipo {
	case "fin-tarea", "confirmacion", "presupuesto", "error-accionable":
	default:
		return false
	}
	if p.vistas == nil {
		p.vistas = map[string]bool{}
	}
	if p.vistas[clave] {
		return false
	}
	h := ahora.Hour()
	enSilencio := false
	if p.SilencioDesde <= p.SilencioHasta {
		enSilencio = h >= p.SilencioDesde && h < p.SilencioHasta
	} else {
		enSilencio = h >= p.SilencioDesde || h < p.SilencioHasta
	}
	if enSilencio && tipo != "confirmacion" {
		return false
	}
	p.vistas[clave] = true
	return true
}

// ---------- D88: copia de seguridad cifrada y restaurable ----------

func derivarClave(frase string, sal []byte) []byte {
	// KDF iterada con SHA-256 (stdlib): 100k vueltas. Declarado tal
	// cual; no sustituye el llavero del sistema para claves de API.
	semilla := append(append([]byte{}, sal...), frase...)
	h := sha256.Sum256(semilla)
	for i := 0; i < 100000; i++ {
		h = sha256.Sum256(h[:])
	}
	return h[:]
}

// CifrarRespaldo cifra con AES-256-GCM. Formato: sal(16)|nonce|texto.
func CifrarRespaldo(datos []byte, frase string) ([]byte, error) {
	sal := make([]byte, 16)
	if _, err := rand.Read(sal); err != nil {
		return nil, err
	}
	bloque, err := aes.NewCipher(derivarClave(frase, sal))
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(bloque)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	out := append([]byte{}, sal...)
	out = append(out, nonce...)
	return gcm.Seal(out, nonce, datos, nil), nil
}

// DescifrarRespaldo verifica integridad (GCM): frase errada o
// archivo alterado = error, nunca datos a medias.
func DescifrarRespaldo(cifrado []byte, frase string) ([]byte, error) {
	if len(cifrado) < 16+12 {
		return nil, fmt.Errorf("respaldo truncado")
	}
	sal, resto := cifrado[:16], cifrado[16:]
	bloque, err := aes.NewCipher(derivarClave(frase, sal))
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(bloque)
	if err != nil {
		return nil, err
	}
	nonce, texto := resto[:gcm.NonceSize()], resto[gcm.NonceSize():]
	datos, err := gcm.Open(nil, nonce, texto, nil)
	if err != nil {
		return nil, fmt.Errorf("no pude abrir el respaldo: frase incorrecta o archivo alterado")
	}
	return datos, nil
}

// ---------- D89: multi-ventana con disposición recordada ----------

type Ventana struct {
	ID      string `json:"id"`
	X, Y    int
	Ancho   int
	Alto    int
	Monitor int
}

func GuardarDisposicion(vs []Ventana) ([]byte, error) { return json.Marshal(vs) }

func CargarDisposicion(b []byte) ([]Ventana, error) {
	var vs []Ventana
	err := json.Unmarshal(b, &vs)
	return vs, err
}

// ---------- D90: diagnóstico guiado sin secretos ----------

// Chequeo es una comprobación inyectable (red, disco, modelo,
// permisos) para poder simular fallos en pruebas.
type Chequeo struct {
	Nombre string
	Correr func() (ok bool, detalle string, arreglo string)
}

type ResultadoDiagnostico struct {
	Nombre  string `json:"nombre"`
	OK      bool   `json:"ok"`
	Detalle string `json:"detalle"`
	Arreglo string `json:"arreglo,omitempty"`
}

// Diagnosticar corre los chequeos y redacta secretos del reporte
// exportable.
func Diagnosticar(chequeos []Chequeo) []ResultadoDiagnostico {
	out := make([]ResultadoDiagnostico, 0, len(chequeos))
	for _, c := range chequeos {
		ok, detalle, arreglo := c.Correr()
		out = append(out, ResultadoDiagnostico{c.Nombre, ok, RedactarSecretos(detalle), arreglo})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Nombre < out[j].Nombre })
	return out
}

// ChequeoDisco real: espacio libre aproximado escribiendo en el dir.
func ChequeoDisco(dir string) Chequeo {
	return Chequeo{"disco", func() (bool, string, string) {
		f, err := os.CreateTemp(dir, ".chase-diag-*")
		if err != nil {
			return false, "no puedo escribir en " + dir + ": " + err.Error(), "revisa permisos o espacio y reintenta"
		}
		nombre := f.Name()
		f.Close()
		os.Remove(nombre)
		return true, "escritura OK en " + dir, ""
	}}
}
