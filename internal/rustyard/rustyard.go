// Package rustyard da a Chase la capacidad de buscar
// alternativas Rust e instalarlas con Rustyard (tienda/gestor de
// apps Rust, MIT, fork iglm/rustyard de rustyardorg/rustyard;
// CLI estática que corre en Alpine, MCP local «rustyard mcp»,
// instalación verificada por checksum por el propio Rustyard).
//
// Freno de la casa, como el de SMS/llamada: buscar y comparar es
// lectura libre; instalar exige la frase exacta de confirmación
// del dueño con la app nombrada («confirmo instalar <app> con
// rustyard») y nunca corre en silencio ni por herramienta del
// modelo sin esa frase. La CLI se detecta en PATH (o
// CHASE_RUSTYARD_BIN) y si falta se explica en humano cómo
// obtenerla, sin instalar nada por cuenta propia. La ruta MCP
// gobernada ya existe en Chase (conectores MCP stdio): Rustyard
// se declara ahí como plantilla, no se duplica un cliente MCP.
// La instalación pasa por el registro de efectos inciertos de
// la 0.44 cuando hay WAL: se asienta antes de despachar y lo
// incierto va a cuarentena, sin reintento a ciegas.
package rustyard

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/iglm/chase/internal/efectos"
)

// FraseConfirmacion es la frase exacta que el dueño debe decir
// para instalar una app. Lleva la app nombrada a propósito: una
// confirmación genérica no instala nada.
func FraseConfirmacion(app string) string {
	return "confirmo instalar " + app + " con rustyard"
}

var reApp = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

// AppValida rechaza nombres con espacios, barras o metacaracteres:
// la CLI se ejecuta sin shell y con argumentos cerrados.
func AppValida(app string) bool { return reApp.MatchString(app) }

// Runner ejecuta la CLI sin shell. Inyectable para pruebas con
// binario falso.
type Runner func(ctx context.Context, bin string, args ...string) (string, error)

// Cliente es la capacidad Rustyard de Chase.
type Cliente struct {
	Bin    string // ruta o nombre; "" = CHASE_RUSTYARD_BIN o "rustyard" en PATH
	Runner Runner // nil = exec real sin shell
	// SinEfectos desactiva el registro de efectos (pruebas).
	SinEfectos bool
}

func (c *Cliente) bin() string {
	if c.Bin != "" {
		return c.Bin
	}
	if env := os.Getenv("CHASE_RUSTYARD_BIN"); env != "" {
		return env
	}
	return "rustyard"
}

// Ruta devuelve la ruta resuelta de la CLI si está en PATH.
func (c *Cliente) Ruta() (string, bool) {
	ruta, err := exec.LookPath(c.bin())
	if err != nil {
		return "", false
	}
	return ruta, true
}

// MensajeFaltaCLI es el mensaje humano cuando la CLI no está.
func MensajeFaltaCLI() string {
	return "Rustyard no está instalado en este equipo, así que no puedo buscar ni instalar apps Rust todavía. " +
		"Se obtiene con el instalador oficial (en Linux/macOS: curl -fsSL https://rustyard.store/install.sh | sh; " +
		"en Alpine sirve wget en vez de curl porque la CLI es estática; en Windows: irm https://rustyard.store/install.ps1 | iex en PowerShell). " +
		"No lo instalo por mi cuenta: cuando lo tengas, dime «busca alternativa rust para grep» y lo uso; " +
		"instalar una app siempre pedirá tu frase exacta de confirmación con la app nombrada."
}

func (c *Cliente) correr(ctx context.Context, args ...string) (string, error) {
	bin := c.bin()
	if _, ok := c.Ruta(); !ok && c.Runner == nil {
		return "", fmt.Errorf("%s", MensajeFaltaCLI())
	}
	if c.Runner != nil {
		return c.Runner(ctx, bin, args...)
	}
	ctx, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	out, err := cmd.Output()
	salida := strings.TrimSpace(string(out))
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			detalle := strings.TrimSpace(string(ee.Stderr))
			if detalle != "" {
				return salida, fmt.Errorf("rustyard %s falló (código %d): %s", strings.Join(args, " "), ee.ExitCode(), acotar(detalle, 500))
			}
			return salida, fmt.Errorf("rustyard %s falló (código %d)", strings.Join(args, " "), ee.ExitCode())
		}
		return salida, err
	}
	return acotar(salida, 12000), nil
}

func acotar(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "\n…[salida acotada]"
}

// Estado dice si la CLI está y dónde, sin ejecutar nada que
// cambie el equipo.
func (c *Cliente) Estado() string {
	ruta, ok := c.Ruta()
	if !ok {
		return MensajeFaltaCLI()
	}
	return fmt.Sprintf("Rustyard está en %s. Puedo buscar alternativas Rust y compararlas sin pedirte permiso porque es solo lectura; "+
		"instalar exige tu frase exacta «confirmo instalar <app> con rustyard» con la app nombrada, y la descarga la verifica Rustyard por checksum antes de instalar.", ruta)
}

// Buscar es lectura libre: alternativas Rust a un programa.
func (c *Cliente) Buscar(ctx context.Context, consulta string) (string, error) {
	consulta = strings.TrimSpace(consulta)
	if consulta == "" || len(consulta) > 80 || strings.ContainsAny(consulta, "\n\r;|&$`\\\"'") {
		return "", fmt.Errorf("rustyard: consulta de búsqueda inválida")
	}
	return c.correr(ctx, "search", consulta)
}

// Comparar es lectura libre: comparación por características.
func (c *Cliente) Comparar(ctx context.Context, apps ...string) (string, error) {
	if len(apps) < 2 || len(apps) > 6 {
		return "", fmt.Errorf("rustyard: comparar pide entre 2 y 6 apps")
	}
	for _, a := range apps {
		if !AppValida(a) {
			return "", fmt.Errorf("rustyard: nombre de app inválido %q", a)
		}
	}
	return c.correr(ctx, append([]string{"compare"}, apps...)...)
}

// Instalar instala una app solo con la frase exacta del dueño.
// Sin frase, o con frase de otra app, no corre nada. Con frase,
// corre una vez y queda asentado en el registro de efectos
// inciertos si hay WAL.
func (c *Cliente) Instalar(ctx context.Context, app, frase string) (string, error) {
	if !AppValida(app) {
		return "", fmt.Errorf("rustyard: nombre de app inválido %q", app)
	}
	if !fraseExacta(frase, app) {
		return "", fmt.Errorf("rustyard: no instalo %s sin tu confirmación exacta. Si quieres instalarla, dime exactamente: «%s»", app, FraseConfirmacion(app))
	}
	if _, ok := c.Ruta(); !ok && c.Runner == nil {
		return "", fmt.Errorf("%s", MensajeFaltaCLI())
	}
	despacho := func(ctx context.Context, _ string) (string, error) {
		salida, err := c.correr(ctx, "install", app)
		if err != nil {
			// La CLI rechazó o falló antes de completar: si el
			// error trae código de salida, el efecto no se da
			// por hecho y queda declarado, no reintentado.
			return salida, err
		}
		return salida, nil
	}
	if c.SinEfectos {
		return despacho(ctx, "")
	}
	ficha := efectos.Ficha{
		ID:               efectos.NuevoID("rustyard"),
		Herramienta:      "rustyard.install",
		Destino:          app,
		Resumen:          "instalar " + app + " con Rustyard (checksum verificado por Rustyard)",
		ArgsHash:         efectos.HashArgs("install", app),
		Irreversible:     false, // se desinstala con rustyard uninstall
		TieneSonda:       true,  // rustyard list
		ManualConfirmado: true,  // frase exacta del dueño ya verificada
	}
	return efectos.EjecutarExterno(ctx, ficha, despacho)
}

// fraseExacta compara normalizando mayúsculas, acentos y signos
// de apertura/cierre, pero el texto debe ser la frase completa
// con la app nombrada: ni un «sí» ni la frase de otra app valen.
func fraseExacta(frase, app string) bool {
	return normalizar(frase) == normalizar(FraseConfirmacion(app))
}

func normalizar(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	r := strings.NewReplacer(
		"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n",
		"¿", "", "?", "", "¡", "", "!", "", ".", "", ",", "", "«", "", "»", "", "\"", "")
	s = r.Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

// DeclaracionMCP describe la ruta MCP gobernada existente: Chase
// ya tiene conectores MCP stdio, así que Rustyard se declara
// como plantilla y no se duplica un cliente.
const DeclaracionMCP = "Ruta MCP gobernada: Chase ya trae conectores MCP stdio; Rustyard se declara como plantilla «mcp-rustyard» (comando: rustyard, args: [mcp]) desactivada por defecto. " +
	"Al activarla en la configuración de conectores, sus herramientas de lectura corren libres y las de cambio piden tu aprobación, igual que por CLI. No hay un segundo cliente MCP duplicado."
