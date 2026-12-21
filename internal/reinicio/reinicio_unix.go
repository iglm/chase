//go:build !windows

package reinicio

import (
	"os"
	"syscall"
)

// Reejecutar reemplaza la imagen del proceso por el mismo binario
// con los mismos argumentos (exec): mismo PID, válido en terminal,
// systemd, Docker y Termux. El nonce viaja en el entorno.
func Reejecutar(nonce string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	env := append(os.Environ(), EnvNonce+"="+nonce)
	return syscall.Exec(exe, os.Args, env)
}
