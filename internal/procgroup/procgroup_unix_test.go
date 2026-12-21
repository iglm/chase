//go:build !windows

package procgroup

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// El nieto huérfano muere con el grupo: sh lanza sleep en fondo y
// espera; al cancelar, ni sh ni sleep sobreviven.
func TestNietoHuerfanoMuereConElGrupo(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", "-c", "sleep 30 & echo $!; wait")
	Configurar(cmd)
	out, _ := cmd.Output()
	pidStr := strings.TrimSpace(string(out))
	pid, err := strconv.Atoi(pidStr)
	if err != nil {
		t.Fatalf("sin pid del nieto: %q", out)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if err := syscall.Kill(pid, 0); err != nil {
			return // nieto muerto: pasa
		}
		time.Sleep(50 * time.Millisecond)
	}
	_ = syscall.Kill(pid, syscall.SIGKILL)
	t.Fatalf("nieto %d sigue vivo tras cancelar el grupo", pid)
}
