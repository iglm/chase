//go:build windows

package procgroup

import (
	"os/exec"
	"syscall"
	"time"
)

const Gracia = 2 * time.Second
const createNewProcessGroup = 0x00000200 // CREATE_NEW_PROCESS_GROUP

func Configurar(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNewProcessGroup}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		// Windows no tiene SIGTERM de grupo sin consola compartida:
		// se pide cierre al proceso y WaitDelay fuerza el final.
		return cmd.Process.Kill()
	}
	cmd.WaitDelay = Gracia
}
