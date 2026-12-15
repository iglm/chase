package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDailyNotesListsTasks(t *testing.T) {
	a, _ := naturalAgent(t)
	steps := []struct{ in, want string }{
		{"anota que la clave del wifi es campo2026", "Anotado en [wifi]"},
		{"qué te dije del wifi", "campo2026"},
		{"agrega café, leche y huevos al mercado", "Agregado a mercado"},
		{"qué hay en mercado", "café"},
		{"ya compré el café", "Tachado"},
		{"crea tarea revisar el lote de café", "Tarea creada"},
		{"mis tareas", "revisar el lote"},
		{"resumen de la mañana", "Buenos días"},
	}
	for _, s := range steps {
		rep, err := a.Answer(s.in, false)
		if err != nil || !strings.Contains(rep.Text, s.want) {
			t.Fatalf("%q -> %+v %v, want %q", s.in, rep, err, s.want)
		}
		if rep.Input+rep.Output != 0 {
			t.Fatalf("%q gastó tokens: %+v", s.in, rep)
		}
	}
}

func TestDailyBackupAndOffice(t *testing.T) {
	a, _ := naturalAgent(t)
	rep, _ := a.Answer("haz copia de mis datos", false)
	if !strings.Contains(rep.Text, "Copia lista") {
		t.Fatalf("backup: %+v", rep)
	}
	dir := t.TempDir()
	csv := filepath.Join(dir, "ventas.csv")
	if err := os.WriteFile(csv, []byte("producto;cantidad\ncafe;10\nplatano;5\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	rep, _ = a.Answer("lee "+csv+" busca cafe", false)
	if !strings.Contains(rep.Text, "cafe") || rep.Route != "office" {
		t.Fatalf("office: %+v", rep)
	}
}
