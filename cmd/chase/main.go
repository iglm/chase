package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/iglm/chase/internal/chase"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "Chase:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	c := chase.Nuevo()
	if len(args) == 0 {
		args = []string{"ayuda"}
	}
	switch args[0] {
	case "ayuda", "help", "-h", "--help":
		fmt.Print(chase.Ayuda)
		return nil
	case "hora":
		fmt.Println(c.Hora())
		return nil
	case "eco":
		fmt.Println(strings.Join(args[1:], " "))
		return nil
	case "recordar":
		return c.Recordar(strings.Join(args[1:], " "))
	case "memoria":
		m, err := c.Memoria()
		fmt.Print(m)
		return err
	case "herramientas":
		return c.ListarHerramientas(os.Stdout)
	case "instalar":
		if len(args) < 2 {
			return fmt.Errorf("uso: chase instalar <herramienta>")
		}
		return c.Instalar(args[1], os.Stdout)
	case "usar":
		if len(args) < 2 {
			return fmt.Errorf("uso: chase usar <herramienta> [datos]")
		}
		out, err := c.Usar(args[1], args[2:])
		fmt.Println(out)
		return err
	case "mision", "misión":
		si := false
		rest := args[1:]
		if len(rest) > 0 && rest[0] == "--si" {
			si = true
			rest = rest[1:]
		}
		mision := strings.Join(rest, " ")
		if strings.TrimSpace(mision) == "" {
			return fmt.Errorf("uso: chase mision [--si] <lo que necesitas en lenguaje natural>")
		}
		preguntar := func(texto string) bool {
			if si {
				return true
			}
			fmt.Print(texto + " [s/N] ")
			line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
			line = strings.ToLower(strings.TrimSpace(line))
			return line == "s" || line == "si" || line == "sí"
		}
		out, err := c.Mision(mision, preguntar, os.Stdout)
		if out != "" {
			fmt.Println(out)
		}
		return err
	case "api":
		if len(args) > 1 && args[1] == "probar" {
			out, err := c.ProbarAPI()
			fmt.Println(out)
			return err
		}
		fmt.Println(c.EstadoAPI())
		return nil
	case "preguntar":
		out, err := c.PreguntarModelo(strings.Join(args[1:], " "))
		fmt.Println(out)
		return err
	default:
		return fmt.Errorf("comando no permitido %q; escribe chase ayuda", args[0])
	}
}
