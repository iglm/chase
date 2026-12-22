package procgroup

// Reap recoge un subproceso ya arrancado con Start() para que no
// quede zombi: sin Wait, cada «abre esto» dejaba un hijo muerto
// sin recoger hasta que Chase salía. Una goroutine por lanzamiento,
// que termina cuando el hijo termina.
//
// timeout>0 mata SOLO al proceso lanzado si sigue vivo pasado el
// plazo (para abridores tipo xdg-open/open, que deben salir tras
// entregar el destino). Nunca mata el grupo: el navegador que
// xdg-open abrió es nieto y debe sobrevivir. timeout<=0 espera
// sin plazo (aplicaciones legítimas de vida larga: calculadora,
// bloc de notas; la goroutine muere cuando el usuario la cierra).

import (
	"os/exec"
	"time"
)

// Reap devuelve un canal que se cierra cuando el hijo fue recogido.
func Reap(cmd *exec.Cmd, timeout time.Duration) <-chan struct{} {
	done := make(chan struct{})
	if cmd == nil || cmd.Process == nil {
		close(done)
		return done
	}
	go func() {
		defer close(done)
		if timeout > 0 {
			timer := time.AfterFunc(timeout, func() {
				_ = cmd.Process.Kill()
			})
			defer timer.Stop()
		}
		_ = cmd.Wait()
	}()
	return done
}
