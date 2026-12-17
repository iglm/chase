//go:build !windows

package localmodel

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// fakeEngine starts a shell "engine" that spawns a grandchild
// sleep, like llama-server spawning helpers. Returns the engine
// and the grandchild pid.
func fakeEngine(t *testing.T) (*RunningEngine, int) {
	t.Helper()
	pidFile := filepath.Join(t.TempDir(), "grandchild.pid")
	cmd := exec.Command("sh", "-c",
		"sleep 60 & echo $! > "+pidFile+"; wait")
	prepareEngineCmd(cmd)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan struct{})
	go func() { _ = cmd.Wait(); close(exited) }()
	eng := &RunningEngine{cmd: cmd, exited: exited}
	registerEngine(eng)
	deadline := time.Now().Add(5 * time.Second)
	for {
		if b, err := os.ReadFile(pidFile); err == nil {
			if pid, err := strconv.Atoi(strings.TrimSpace(string(b))); err == nil && pid > 0 {
				return eng, pid
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("el nieto no arrancó")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func assertDead(t *testing.T, pid int, what string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if err := syscall.Kill(pid, 0); err != nil {
			return // ESRCH: muerto, no huérfano
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s (pid %d) sigue vivo: huérfano", what, pid)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// Stop mata el grupo completo: el nieto no queda huérfano.
func TestStopMataGrupoHijos(t *testing.T) {
	eng, grandchild := fakeEngine(t)
	eng.Stop()
	assertDead(t, grandchild, "nieto tras Stop")
	eng.Stop() // dos veces, sin pánico
}

// StopAllEngines (cierre de API/Telegram) mata todo motor vivo,
// incluido el arrancado en pleno chat.
func TestStopAllEnginesMataTodos(t *testing.T) {
	_, g1 := fakeEngine(t)
	_, g2 := fakeEngine(t)
	StopAllEngines()
	assertDead(t, g1, "nieto 1 tras StopAllEngines")
	assertDead(t, g2, "nieto 2 tras StopAllEngines")
	StopAllEngines() // sin motores: no-op
}
