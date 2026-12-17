//go:build windows

package localmodel

import (
	"os/exec"
	"strconv"
	"syscall"
)

// prepareEngineCmd starts the engine in a new process group so
// its tree can be killed whole on shutdown.
func prepareEngineCmd(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP,
	}
}

// killEngineTree kills the engine and every child it spawned
// (taskkill /T), falling back to killing the engine alone.
func killEngineTree(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	kill := exec.Command("taskkill", "/PID", strconv.Itoa(cmd.Process.Pid), "/T", "/F")
	kill.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := kill.Run(); err != nil {
		_ = cmd.Process.Kill()
	}
}
