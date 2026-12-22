//go:build !windows && !linux

package localmodel

import (
	"os/exec"
	"syscall"
	"time"
)

// prepareEngineCmd puts the engine in its own process group so
// Stop can kill the whole tree (engine + anything it spawns)
// instead of orphaning grandchildren.
func prepareEngineCmd(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// killEngineTree kills the engine's whole process group.
func killEngineTree(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL); err != nil {
		_ = cmd.Process.Kill()
	}
	// WaitDelay acota la espera de las tuberías al matar el
	// grupo. El Cancel lo pone StartEngine: ponerlo aquí
	// rompería a quien prepare un exec.Command sin contexto.
	cmd.WaitDelay = 5 * time.Second
}
