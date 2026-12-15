//go:build linux

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"syscall"
	"unsafe"
)

// No-echo secret reading on Linux with the standard library only:
// TCGETS/TCSETS ioctls clear the ECHO flag while keeping canonical
// mode (backspace still works), then restore the terminal. Secrets
// are read from /dev/tty when available so a piped stdin cannot
// leak them into a log; without a TTY it falls back to a plain line.

const (
	tcgets = 0x5401
	tcsets = 0x5402
	echo   = 0x00000008
)

type termios struct {
	Iflag  uint32
	Oflag  uint32
	Cflag  uint32
	Lflag  uint32
	Line   byte
	Cc     [32]byte
	Ispeed uint32
	Ospeed uint32
}

func ioctlTermios(fd uintptr, req uintptr, t *termios) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, req, uintptr(unsafe.Pointer(t)))
	if errno != 0 {
		return errno
	}
	return nil
}

func readSecret(r *bufio.Reader, prompt string) (string, error) {
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		fmt.Fprint(os.Stdout, prompt)
		s, err := r.ReadString('\n')
		return strings.TrimSpace(s), err
	}
	defer tty.Close()
	fd := tty.Fd()
	var old termios
	if err := ioctlTermios(fd, tcgets, &old); err != nil {
		fmt.Fprint(tty, prompt)
		s, err := bufio.NewReader(tty).ReadString('\n')
		return strings.TrimSpace(s), err
	}
	hidden := old
	hidden.Lflag &^= echo
	fmt.Fprint(tty, prompt)
	if err := ioctlTermios(fd, tcsets, &hidden); err != nil {
		return "", err
	}
	s, readErr := bufio.NewReader(tty).ReadString('\n')
	_ = ioctlTermios(fd, tcsets, &old)
	fmt.Fprintln(tty)
	if readErr != nil && strings.TrimSpace(s) == "" {
		return "", readErr
	}
	return strings.TrimSpace(s), nil
}
