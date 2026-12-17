//go:build windows

package main

import (
	"os/exec"
	"syscall"
)

// detachProcess: el hijo `chase api` sobrevive al proceso padre.
func detachProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP,
	}
}
