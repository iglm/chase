//go:build !windows

package updater

import (
	"os"
	"syscall"
)

// processAlive en Unix: señal 0 solo comprueba existencia.
func processAlive(pid int) bool {
	p, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	return p.Signal(syscall.Signal(0)) == nil
}

// detachAttr: el ayudante queda en su propia sesión.
func detachAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setsid: true}
}
