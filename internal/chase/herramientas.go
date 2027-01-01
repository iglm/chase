// Gestor de herramientas descargables desde el repo oficial iglm/chase.
// Núcleo liviano: Chase no trae un montón de herramientas, las descarga
// solo cuando Lucas lo pide explícitamente (sin autoaprobación), verifica
// SHA-256 contra el manifiesto antes de guardar/ejecutar, lista blanca de
// host y de tipos, permisos declarados, caché local para uso offline.
// Las herramientas son recetas declarativas JSON interpretadas por el
// núcleo: nunca se ejecuta código arbitrario descargado.
package chase

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

const RepoOficial = "https://raw.githubusercontent.com/iglm/chase/main/herramientas"

var tiposPermitidos = map[string]bool{"calculadora": true, "contar": true, "plantilla": true}
var permisosPermitidos = map[string]bool{"ninguno": true, "memoria-lectura": true}

type EntradaManifiesto struct {
	Nombre      string   `json:"nombre"`
	Archivo     string   `json:"archivo"`
	SHA256      string   `json:"sha256"`
	Descripcion string   `json:"descripcion"`
	Permisos    []string `json:"permisos"`
}
type Manifiesto struct {
	Version      int                 `json:"version"`
	Repo         string              `json:"repo"`
	Herramientas []EntradaManifiesto `json:"herramientas"`
}
type Receta struct {
	Nombre      string   `json:"nombre"`
	Descripcion string   `json:"descripcion"`
	Tipo        string   `json:"tipo"`
	Permisos    []string `json:"permisos"`
	Plantilla   string   `json:"plantilla"`
}

func (a *Agente) baseHerramientas() string {
	if v := os.Getenv("CHASE_REPO_URL"); v != "" {
		return strings.TrimRight(v, "/")
	}
	return RepoOficial
}
func verificarHost(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	if os.Getenv("CHASE_REPO_URL") != "" { // solo pruebas locales explícitas
		return nil
	}
	if u.Scheme != "https" || u.Host != "raw.githubusercontent.com" || !strings.HasPrefix(u.Path, "/iglm/chase/") {
		return fmt.Errorf("host no permitido: %s (solo repo oficial iglm/chase)", raw)
	}
	return nil
}
func descargar(raw string) ([]byte, error) {
	if err := verificarHost(raw); err != nil {
		return nil, err
	}
	c := &http.Client{Timeout: 15 * time.Second}
	resp, err := c.Get(raw)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("descarga %s: HTTP %d", raw, resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 1<<20))
}
func (a *Agente) dirCache() string { return filepath.Join(a.Dir, "herramientas") }

func (a *Agente) manifiesto() (Manifiesto, error) {
	var m Manifiesto
	datos, err := descargar(a.baseHerramientas() + "/manifiesto.json")
	if err != nil {
		// Offline: manifiesto en caché si existe.
		datos, err = os.ReadFile(filepath.Join(a.dirCache(), "manifiesto.json"))
		if err != nil {
			return m, fmt.Errorf("sin conexión y sin manifiesto en caché")
		}
	} else {
		_ = os.MkdirAll(a.dirCache(), 0700)
		_ = os.WriteFile(filepath.Join(a.dirCache(), "manifiesto.json"), datos, 0600)
	}
	err = json.Unmarshal(datos, &m)
	return m, err
}

func (a *Agente) ListarHerramientas() (string, error) {
	m, err := a.manifiesto()
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("Herramientas del repo oficial iglm/chase (instalar es explícito, nada se descarga solo):\n")
	for _, e := range m.Herramientas {
		estado := "no instalada"
		if _, err := os.Stat(filepath.Join(a.dirCache(), e.Archivo)); err == nil {
			estado = "en caché (offline ok)"
		}
		fmt.Fprintf(&b, "  %s — %s [%s] permisos:%s\n", e.Nombre, e.Descripcion, estado, strings.Join(e.Permisos, ","))
	}
	b.WriteString("Instalar: chase instalar <nombre> · Usar: chase usar <nombre> <args>")
	return b.String(), nil
}

func (a *Agente) Instalar(nombre string) (string, error) {
	m, err := a.manifiesto()
	if err != nil {
		return "", err
	}
	var entrada *EntradaManifiesto
	for i := range m.Herramientas {
		if m.Herramientas[i].Nombre == nombre {
			entrada = &m.Herramientas[i]
		}
	}
	if entrada == nil {
		return "", fmt.Errorf("herramienta no está en lista blanca del manifiesto: %s", nombre)
	}
	for _, p := range entrada.Permisos {
		if !permisosPermitidos[p] {
			return "", fmt.Errorf("permiso no permitido %q en %s", p, nombre)
		}
	}
	datos, err := descargar(a.baseHerramientas() + "/" + entrada.Archivo)
	if err != nil {
		return "", err
	}
	suma := sha256.Sum256(datos)
	if hex.EncodeToString(suma[:]) != entrada.SHA256 {
		return "", fmt.Errorf("huella SHA-256 no coincide para %s: no se guarda ni se ejecuta", nombre)
	}
	var r Receta
	if err := json.Unmarshal(datos, &r); err != nil || !tiposPermitidos[r.Tipo] || r.Nombre != nombre {
		return "", fmt.Errorf("receta inválida o tipo no permitido en %s", nombre)
	}
	if err := os.MkdirAll(a.dirCache(), 0700); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(a.dirCache(), entrada.Archivo), datos, 0600); err != nil {
		return "", err
	}
	return fmt.Sprintf("Instalada %s (SHA-256 verificado, permisos: %s). Úsala offline con: chase usar %s <args>", nombre, strings.Join(entrada.Permisos, ","), nombre), nil
}

func (a *Agente) Usar(nombre string, args []string) (string, error) {
	// Solo caché local: usar nunca descarga (offline, sin autoaprobación).
	datos, err := os.ReadFile(filepath.Join(a.dirCache(), nombre+".json"))
	if err != nil {
		return "", fmt.Errorf("%s no está instalada. Primero: chase instalar %s", nombre, nombre)
	}
	// Re-verificar huella contra manifiesto en caché antes de ejecutar.
	if mdatos, err := os.ReadFile(filepath.Join(a.dirCache(), "manifiesto.json")); err == nil {
		var m Manifiesto
		if json.Unmarshal(mdatos, &m) == nil {
			for _, e := range m.Herramientas {
				if e.Nombre == nombre {
					suma := sha256.Sum256(datos)
					if hex.EncodeToString(suma[:]) != e.SHA256 {
						return "", fmt.Errorf("huella de %s en caché no coincide: no se ejecuta", nombre)
					}
				}
			}
		}
	}
	var r Receta
	if err := json.Unmarshal(datos, &r); err != nil || !tiposPermitidos[r.Tipo] {
		return "", fmt.Errorf("receta inválida o tipo no permitido: %s", nombre)
	}
	switch r.Tipo {
	case "plantilla":
		return strings.ReplaceAll(r.Plantilla, "{args}", strings.Join(args, " ")), nil
	case "contar":
		texto := strings.Join(args, " ")
		return fmt.Sprintf("%d palabras, %d letras", len(strings.Fields(texto)), len([]rune(strings.ReplaceAll(texto, " ", "")))), nil
	case "calculadora":
		if len(args) != 3 {
			return "", fmt.Errorf("uso: chase usar calculadora <a> <+|-|*|/> <b>")
		}
		x, e1 := strconv.ParseFloat(args[0], 64)
		y, e2 := strconv.ParseFloat(args[2], 64)
		if e1 != nil || e2 != nil {
			return "", fmt.Errorf("números inválidos")
		}
		var res float64
		switch args[1] {
		case "+":
			res = x + y
		case "-":
			res = x - y
		case "*":
			res = x * y
		case "/":
			if y == 0 {
				return "", fmt.Errorf("división por cero")
			}
			res = x / y
		default:
			return "", fmt.Errorf("operador no permitido: %s", args[1])
		}
		return strconv.FormatFloat(res, 'f', -1, 64), nil
	}
	return "", fmt.Errorf("tipo no permitido: %s", r.Tipo)
}

var _ = sort.Strings
