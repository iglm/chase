package emparejamiento

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// Uso es la ayuda del subcomando chase emparejar.
const Uso = "uso: chase emparejar estado | conectar <url-de-tu-GemBridge> | pausar | reanudar | revocar\n" +
	"Conectar no te pide copiar códigos ni tokens: Chase te muestra un enlace, tú apruebas en tu propio GemBridge y la conexión queda guardada solo en este equipo, en solo lectura (/mcp/ro). Pausar es el interruptor local: corta el uso ya mismo, sin depender de la red. Revocar borra la conexión guardada."

// Run ejecuta chase emparejar|pair con sus subacciones en español o
// inglés. Todo el texto para el dueño va en español y sin secretos.
func Run(ctx context.Context, args []string, salida io.Writer) error {
	return correr(ctx, args, salida, PorDefecto())
}

func correr(ctx context.Context, args []string, salida io.Writer, a *Almacen) error {
	if salida == nil {
		salida = io.Discard
	}
	accion := "estado"
	if len(args) > 0 {
		accion = strings.ToLower(strings.TrimSpace(args[0]))
	}
	switch accion {
	case "estado", "status", "ver":
		pub, err := a.Publico()
		if err != nil {
			return err
		}
		fmt.Fprintln(salida, pub.Texto(a.ahora()))
		return nil
	case "conectar", "connect", "emparejar", "pair":
		if len(args) < 2 {
			return errors.New(Uso)
		}
		pub, err := a.Conectar(ctx, OpcionesConexion{
			URL: args[1],
			Avisar: func(urlAutorizacion string) {
				fmt.Fprintln(salida, "Abre este enlace y aprueba la conexión en tu propio GemBridge. Chase pide solo lectura (/mcp/ro) y no te pedirá copiar ningún código ni token:")
				fmt.Fprintln(salida, urlAutorizacion)
				fmt.Fprintln(salida, "Estoy esperando tu aprobación en tu GemBridge (la ventana se cierra sola en 5 minutos si no apruebas)...")
				abrirNavegador(urlAutorizacion)
			},
		})
		if err != nil {
			return err
		}
		fmt.Fprintln(salida, "Listo: Chase quedó conectado a tu GemBridge en solo lectura, sin que copiaras ningún token.")
		fmt.Fprintln(salida, pub.Texto(a.ahora()))
		return nil
	case "pausar", "pause":
		pub, err := a.Pausar()
		if err != nil {
			return err
		}
		fmt.Fprintln(salida, "Pausado: Chase ya no usa tu GemBridge, aunque la conexión siga guardada. Es un corte local, no depende de la red.")
		fmt.Fprintln(salida, pub.Texto(a.ahora()))
		return nil
	case "reanudar", "resume":
		pub, err := a.Reanudar()
		if err != nil {
			return err
		}
		fmt.Fprintln(salida, "Reanudado: Chase puede volver a usar tu GemBridge en solo lectura.")
		fmt.Fprintln(salida, pub.Texto(a.ahora()))
		return nil
	case "revocar", "revoke", "borrar":
		habia, err := a.Revocar()
		if err != nil {
			return err
		}
		if !habia {
			fmt.Fprintln(salida, "No había ninguna conexión guardada que revocar en este equipo.")
			return nil
		}
		fmt.Fprintln(salida, "Revocado: borré la conexión guardada en este equipo, tokens incluidos. Chase ya no puede usar tu GemBridge hasta que vuelvas a conectar y aprobar en tu GemBridge.")
		return nil
	case "ayuda", "help", "-h", "--help":
		fmt.Fprintln(salida, Uso)
		return nil
	default:
		return errors.New(Uso)
	}
}

// abrirNavegador intenta abrir el enlace de aprobación en el
// navegador del dueño; si no se puede (servidor sin pantalla,
// Termux sin navegador), el enlace ya quedó impreso para abrirlo a
// mano. CHASE_EMPAREJAR_SIN_NAVEGADOR=1 lo apaga.
func abrirNavegador(urlAutorizacion string) {
	if os.Getenv("CHASE_EMPAREJAR_SIN_NAVEGADOR") == "1" {
		return
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", urlAutorizacion)
	case "darwin":
		cmd = exec.Command("open", urlAutorizacion)
	default:
		cmd = exec.Command("xdg-open", urlAutorizacion)
	}
	_ = cmd.Start()
}
