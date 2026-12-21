package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/agent"
)

// Parseo de canales del daemon: alias, deduplicación, desconocido
// declarado y automático = todos.
func TestParseDaemonChannels(t *testing.T) {
	auto, err := parseDaemonChannels("")
	if err != nil || len(auto) != 5 {
		t.Fatalf("automático: %v %v", auto, err)
	}
	got, err := parseDaemonChannels("tg, cron, api, escritorio, telegram")
	if err != nil {
		t.Fatal(err)
	}
	want := "telegram,scheduler,api,desktop"
	if strings.Join(got, ",") != want {
		t.Fatalf("canales=%v, quiero %s", got, want)
	}
	if _, err := parseDaemonChannels("telegram,inexistente"); err == nil {
		t.Fatal("canal desconocido debe ser error declarado")
	}
}

// Canal explícito sin configurar: error antes de arrancar nada.
func TestDaemonCanalExplicitoSinConfigurar(t *testing.T) {
	t.Setenv("CHASE_TELEGRAM_BOT_TOKEN", "")
	a, err := agent.New(t.TempDir(), filepath.Join(t.TempDir(), "l.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	err = runDaemon(context.Background(), a, filepath.Join(t.TempDir(), "l.jsonl"), "telegram")
	if err == nil || !strings.Contains(err.Error(), "CHASE_TELEGRAM_BOT_TOKEN") {
		t.Fatalf("debió fallar declarado sin token: %v", err)
	}
}

// Daemon real: scheduler+api en un proceso sobre un agente; la
// API responde y el contexto cierra limpio.
func TestDaemonSchedulerYAPIUnProceso(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	t.Setenv("CHASE_API_ADDR", fmt.Sprintf("127.0.0.1:%d", port))
	dir := t.TempDir()
	a, err := agent.New(dir, filepath.Join(dir, "l.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- runDaemon(ctx, a, filepath.Join(dir, "l.jsonl"), "scheduler,api") }()
	deadline := time.Now().Add(15 * time.Second)
	ok := false
	for time.Now().Before(deadline) {
		resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/v1/models", port))
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				ok = true
				break
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !ok {
		cancel()
		t.Fatal("la API del daemon no respondió /v1/models")
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("cierre del daemon con error: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("el daemon no cerró con el contexto")
	}
	_ = os.Getenv
}
