//go:build windows

package updater

import "syscall"

// processAlive en Windows: abre el proceso y pregunta sin esperar.
func processAlive(pid int) bool {
	const (
		processQueryLimitedInformation = 0x1000
		synchronize                    = 0x00100000
		waitObject0                    = 0x00000000
		waitTimeout                    = 0x00000102
	)
	h, err := syscall.OpenProcess(processQueryLimitedInformation|synchronize, false, uint32(pid))
	if err != nil {
		return false // no existe (o ya salió)
	}
	defer syscall.CloseHandle(h)
	event, err := syscall.WaitForSingleObject(h, 0)
	if err != nil {
		return false
	}
	return event == waitTimeout
}

// detachAttr: el ayudante sobrevive a que el Chase anterior salga
// y no comparte su consola.
func detachAttr() *syscall.SysProcAttr {
	const (
		detachedProcess       = 0x00000008
		createNewProcessGroup = 0x00000200
	)
	return &syscall.SysProcAttr{CreationFlags: detachedProcess | createNewProcessGroup}
}
