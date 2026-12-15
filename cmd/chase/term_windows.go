//go:build windows

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"syscall"
	"unsafe"
)

// readSecret hides the key while typing on Windows too. The old
// fallback echoed it in PowerShell; never again.
func readSecret(r *bufio.Reader, prompt string) (string, error) {
	fmt.Fprint(os.Stdout, prompt)
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	getMode := kernel32.NewProc("GetConsoleMode")
	setMode := kernel32.NewProc("SetConsoleMode")
	handle := uintptr(syscall.Stdin)
	var mode uint32
	ok, _, _ := getMode.Call(handle, uintptr(unsafe.Pointer(&mode)))
	const enableEchoInput = 0x0004
	if ok != 0 {
		_, _, _ = setMode.Call(handle, uintptr(mode&^enableEchoInput))
		defer setMode.Call(handle, uintptr(mode))
	}
	s, err := r.ReadString('\n')
	fmt.Fprintln(os.Stdout)
	return strings.TrimSpace(s), err
}
