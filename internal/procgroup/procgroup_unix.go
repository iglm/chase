//go:build !windows

// Package procgroup cancela subprocesos por grupo: un comando
// colgado de Termux puede dejar nietos huérfanos (sleep, daemon)
// que siguen gastando batería. Al vencer el contexto: SIGTERM al
// grupo entero, gracia, y SIGKILL vía WaitDelay de os/exec.
package procgroup

import (
	"os/exec"
	"syscall"
	"time"
)

const Gracia = 2 * time.Second

func Configurar(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		// Grupo negativo: hijo y todos sus descendientes.
		if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM); err != nil {
			return cmd.Process.Signal(syscall.SIGTERM)
		}
		return nil
	}
	cmd.WaitDelay = Gracia // tras la gracia, os/exec mata (SIGKILL)
}
