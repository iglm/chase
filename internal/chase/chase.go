// Chase: agente liviano en español, Go stdlib, sin dependencias.
// Puerta huérfanos: toda herramienta registrada debe tener comando y prueba.
package chase

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Nota struct {
	Texto string `json:"texto"`
	Fecha string `json:"fecha"`
}
type Memoria struct {
	Notas []Nota `json:"notas"`
}
type Herramienta struct {
	Nombre, Descripcion string
	Ejecutar            func([]string) (string, error)
}

type Agente struct {
	Dir          string
	Herramientas map[string]Herramienta
}

func Nuevo(dir string) *Agente {
	a := &Agente{Dir: dir, Herramientas: map[string]Herramienta{}}
	a.Registrar(Herramienta{"ayuda", "Muestra comandos", func([]string) (string, error) { return a.Ayuda(), nil }})
	a.Registrar(Herramienta{"recordar", "Guarda nota: chase recordar <texto>", func(args []string) (string, error) {
		if len(args) == 0 {
			return "", fmt.Errorf("uso: chase recordar <texto>")
		}
		m, _ := a.Cargar()
		m.Notas = append(m.Notas, Nota{strings.Join(args, " "), time.Now().Format(time.RFC3339)})
		if err := a.Guardar(m); err != nil {
			return "", err
		}
		return "Recordado.", nil
	}})
	a.Registrar(Herramienta{"memoria", "Lista notas guardadas", func([]string) (string, error) {
		m, _ := a.Cargar()
		if len(m.Notas) == 0 {
			return "Sin notas.", nil
		}
		var b strings.Builder
		for i, n := range m.Notas {
			fmt.Fprintf(&b, "%d. %s (%s)\n", i+1, n.Texto, n.Fecha)
		}
		return strings.TrimSpace(b.String()), nil
	}})
	a.Registrar(Herramienta{"hora", "Fecha y hora local", func([]string) (string, error) { return time.Now().Format("2006-01-02 15:04:05 -07"), nil }})
	a.Registrar(Herramienta{"eco", "Repite texto (prueba cableado)", func(args []string) (string, error) { return strings.Join(args, " "), nil }})
	a.Registrar(Herramienta{"herramientas", "Lista herramientas del repo oficial iglm/chase", func([]string) (string, error) { return a.ListarHerramientas() }})
	a.Registrar(Herramienta{"instalar", "Descarga y verifica herramienta: chase instalar <nombre>", func(args []string) (string, error) {
		if len(args) != 1 {
			return "", fmt.Errorf("uso: chase instalar <nombre>")
		}
		return a.Instalar(args[0])
	}})
	a.Registrar(Herramienta{"usar", "Usa herramienta en caché (offline): chase usar <nombre> <args>", func(args []string) (string, error) {
		if len(args) == 0 {
			return "", fmt.Errorf("uso: chase usar <nombre> <args>")
		}
		return a.Usar(args[0], args[1:])
	}})
	return a
}
func (a *Agente) Registrar(h Herramienta) { a.Herramientas[h.Nombre] = h }
func (a *Agente) Ayuda() string {
	nombres := make([]string, 0, len(a.Herramientas))
	for n := range a.Herramientas {
		nombres = append(nombres, n)
	}
	sort.Strings(nombres)
	var b strings.Builder
	b.WriteString("Chase — agente liviano de Lucas Mateo Tabares Franco\nComandos:\n")
	for _, n := range nombres {
		fmt.Fprintf(&b, "  chase %s — %s\n", n, a.Herramientas[n].Descripcion)
	}
	b.WriteString("Sin claves en chat. Sin autoaprobación. Herramientas solo lista blanca.")
	return b.String()
}

// VerificarHuérfanos: falla si herramienta sin descripción o sin función.
func (a *Agente) VerificarHuerfanos() error {
	for n, h := range a.Herramientas {
		if h.Descripcion == "" || h.Ejecutar == nil {
			return fmt.Errorf("huérfana: %s", n)
		}
	}
	return nil
}
func (a *Agente) ruta() string { return filepath.Join(a.Dir, "memoria.json") }
func (a *Agente) Cargar() (Memoria, error) {
	var m Memoria
	datos, err := os.ReadFile(a.ruta())
	if err != nil {
		return m, nil
	}
	err = json.Unmarshal(datos, &m)
	return m, err
}
func (a *Agente) Guardar(m Memoria) error {
	if err := os.MkdirAll(a.Dir, 0700); err != nil {
		return err
	}
	datos, _ := json.MarshalIndent(m, "", "  ")
	tmp := a.ruta() + ".tmp"
	if err := os.WriteFile(tmp, datos, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, a.ruta())
}
func (a *Agente) Ejecutar(args []string) (string, error) {
	if err := a.VerificarHuerfanos(); err != nil {
		return "", err
	}
	if len(args) == 0 {
		return a.Ayuda(), nil
	}
	h, ok := a.Herramientas[args[0]]
	if !ok {
		return "", fmt.Errorf("comando no permitido: %s\n%s", args[0], a.Ayuda())
	}
	return h.Ejecutar(args[1:])
}
