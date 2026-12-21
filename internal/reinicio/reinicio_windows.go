//go:build windows

package reinicio

import (
	"os"
	"os/exec"
)

// Reejecutar en Windows: spawn del mismo binario con los mismos
// argumentos y salida de este proceso (no hay exec que reemplace).
func Reejecutar(nonce string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, os.Args[1:]...)
	cmd.Env = append(os.Environ(), EnvNonce+"="+nonce)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Start(); err != nil {
		return err
	}
	os.Exit(0)
	return nil
}
