package debloat

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Inventario es la foto del equipo antes de tocar nada: qué paquetes
// hay y cuáles están activos. Sin inventario fresco y del equipo
// correcto, la compuerta no abre.
type Inventario struct {
	Serial      string          `json:"serial"`
	CapturadoEn time.Time       `json:"capturado_en"`
	Paquetes    map[string]bool `json:"paquetes"` // true = activo, false = desactivado
	// HashGuardado es el hash calculado al capturar; si el inventario
	// guardado se edita después, Evaluar lo detecta.
	HashGuardado string `json:"hash,omitempty"`
}

// Hash es el SHA-256 canónico del inventario (serial + paquetes y su
// estado, ordenados). No incluye la fecha: dos fotos iguales del mismo
// equipo dan el mismo hash.
func (inv *Inventario) Hash() string {
	claves := make([]string, 0, len(inv.Paquetes))
	for k := range inv.Paquetes {
		claves = append(claves, k)
	}
	sort.Strings(claves)
	var b strings.Builder
	fmt.Fprintf(&b, "serial=%s\n", inv.Serial)
	for _, k := range claves {
		estado := "desactivado"
		if inv.Paquetes[k] {
			estado = "activo"
		}
		fmt.Fprintf(&b, "%s=%s\n", k, estado)
	}
	h := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(h[:])
}

// CapturarInventario lee el equipo por ADB: `pm list packages -e`
// (activos) y `-d` (desactivados). Solo lectura.
func CapturarInventario(ctx context.Context, runner Runner, serial string, ahora time.Time) (*Inventario, error) {
	if !SerialValido(serial) {
		return nil, fmt.Errorf("debloat: serial no válido %q", serial)
	}
	activos, err := runner.Run(ctx, "-s", serial, "shell", "pm", "list", "packages", "-e")
	if err != nil {
		return nil, fmt.Errorf("debloat: listar activos: %w", err)
	}
	desactivados, err := runner.Run(ctx, "-s", serial, "shell", "pm", "list", "packages", "-d")
	if err != nil {
		return nil, fmt.Errorf("debloat: listar desactivados: %w", err)
	}
	inv, err := ParsearInventario(serial, activos, desactivados, ahora)
	if err != nil {
		return nil, err
	}
	inv.HashGuardado = inv.Hash()
	return inv, nil
}

// ParsearInventario arma el inventario desde la salida de pm. Las
// líneas que no sean "package:<nombre válido>" se rechazan: una salida
// rara es señal de que algo no es lo que parece.
func ParsearInventario(serial, salidaActivos, salidaDesactivados string, ahora time.Time) (*Inventario, error) {
	inv := &Inventario{Serial: serial, CapturadoEn: ahora, Paquetes: map[string]bool{}}
	for _, par := range []struct {
		salida string
		activo bool
	}{{salidaActivos, true}, {salidaDesactivados, false}} {
		for _, linea := range strings.Split(par.salida, "\n") {
			linea = strings.TrimSpace(linea)
			if linea == "" {
				continue
			}
			pkg, ok := strings.CutPrefix(linea, "package:")
			if !ok || !PaqueteValido(pkg) {
				return nil, fmt.Errorf("debloat: línea de inventario no reconocida: %q", linea)
			}
			inv.Paquetes[pkg] = par.activo
		}
	}
	if len(inv.Paquetes) == 0 {
		return nil, fmt.Errorf("debloat: inventario vacío; ¿el equipo respondió?")
	}
	return inv, nil
}

// Respaldo describe la copia de seguridad previa. No basta con que
// exista: debe estar verificada (hash comprobado al restaurarla o al
// abrirla) y cubrir las categorías exigidas.
type Respaldo struct {
	ID         string    `json:"id"` // ruta, nombre o identificador de la copia
	CreadoEn   time.Time `json:"creado_en"`
	SHA256     string    `json:"sha256"`
	Verificado bool      `json:"verificado"`
	Categorias []string  `json:"categorias"` // fotos, contactos, documentos, chats…
}

var reSHA256 = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)

// CategoriasPorDefecto es lo mínimo que un respaldo debe cubrir antes
// de tocar el sistema.
var CategoriasPorDefecto = []string{"fotos", "contactos", "documentos", "chats"}

// Compuerta reúne las condiciones previas a ejecutar un plan. Todos
// los campos en cero significan "usar el valor por defecto" salvo
// Inventario y Respaldo, cuya ausencia bloquea.
type Compuerta struct {
	Inventario           *Inventario
	Respaldo             *Respaldo
	Bateria              *InformeBateria // si es crítica, bloquea
	Ahora                time.Time       // cero = time.Now()
	MaxEdadInventario    time.Duration   // cero = 24 h
	MaxEdadRespaldo      time.Duration   // cero = 7 días
	CategoriasRequeridas []string        // vacío = CategoriasPorDefecto
}

// Evaluar devuelve la lista de bloqueos; vacía = compuerta abierta.
// Cada bloqueo dice qué falta en lenguaje llano, para poder resolverlo.
func (c *Compuerta) Evaluar(serial string) []string {
	ahora := c.Ahora
	if ahora.IsZero() {
		ahora = time.Now()
	}
	maxInv := c.MaxEdadInventario
	if maxInv == 0 {
		maxInv = 24 * time.Hour
	}
	maxRes := c.MaxEdadRespaldo
	if maxRes == 0 {
		maxRes = 7 * 24 * time.Hour
	}
	var bloqueos []string

	// Inventario: presente, del equipo correcto, fresco e íntegro.
	switch {
	case c.Inventario == nil:
		bloqueos = append(bloqueos, "falta el inventario del equipo (captúralo antes de planear)")
	case len(c.Inventario.Paquetes) == 0:
		bloqueos = append(bloqueos, "el inventario está vacío")
	default:
		inv := c.Inventario
		if inv.Serial != serial {
			bloqueos = append(bloqueos, fmt.Sprintf(
				"el inventario es del equipo %q y el plan es para %q", inv.Serial, serial))
		}
		if inv.CapturadoEn.After(ahora.Add(5 * time.Minute)) {
			bloqueos = append(bloqueos, "el inventario tiene fecha futura; revisa el reloj")
		} else if ahora.Sub(inv.CapturadoEn) > maxInv {
			bloqueos = append(bloqueos, fmt.Sprintf(
				"inventario viejo (%s); recaptúralo, el máximo es %s",
				ahora.Sub(inv.CapturadoEn).Round(time.Hour), maxInv))
		}
		if inv.HashGuardado != "" && inv.HashGuardado != inv.Hash() {
			bloqueos = append(bloqueos, "el inventario no coincide con su hash guardado (¿editado?)")
		}
	}

	// Respaldo: presente, verificado, con hash, fresco y completo.
	switch {
	case c.Respaldo == nil:
		bloqueos = append(bloqueos, "falta el respaldo previo verificado")
	default:
		r := c.Respaldo
		if strings.TrimSpace(r.ID) == "" {
			bloqueos = append(bloqueos, "el respaldo no tiene identificador ni ruta")
		}
		if !r.Verificado {
			bloqueos = append(bloqueos, "el respaldo existe pero no está verificado (ábrelo o restaura una muestra)")
		}
		if !reSHA256.MatchString(r.SHA256) {
			bloqueos = append(bloqueos, "el respaldo no trae un SHA-256 válido")
		}
		if r.CreadoEn.After(ahora.Add(5 * time.Minute)) {
			bloqueos = append(bloqueos, "el respaldo tiene fecha futura; revisa el reloj")
		} else if ahora.Sub(r.CreadoEn) > maxRes {
			bloqueos = append(bloqueos, fmt.Sprintf(
				"respaldo viejo (%s); haz uno nuevo, el máximo es %s",
				ahora.Sub(r.CreadoEn).Round(time.Hour), maxRes))
		}
		requeridas := c.CategoriasRequeridas
		if len(requeridas) == 0 {
			requeridas = CategoriasPorDefecto
		}
		tiene := map[string]bool{}
		for _, cat := range r.Categorias {
			tiene[strings.ToLower(strings.TrimSpace(cat))] = true
		}
		for _, cat := range requeridas {
			if !tiene[strings.ToLower(cat)] {
				bloqueos = append(bloqueos, fmt.Sprintf("al respaldo le falta la categoría %q", cat))
			}
		}
	}

	// Batería: una hinchada o crítica manda parar todo.
	if c.Bateria != nil && c.Bateria.Critico {
		bloqueos = append(bloqueos,
			"la batería está en estado crítico (posible hinchazón o daño): no se toca el equipo hasta revisarla")
	}
	return bloqueos
}
