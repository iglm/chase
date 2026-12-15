//go:build !linux && !windows

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Fallback secret reader for non-Linux builds: plain line. The
// wizard still never echoes the value back in its summary.
func readSecret(r *bufio.Reader, prompt string) (string, error) {
	fmt.Fprint(os.Stdout, prompt)
	s, err := r.ReadString('\n')
	return strings.TrimSpace(s), err
}
