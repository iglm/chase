package agent

import (
	"strings"
	"testing"

	"github.com/iglm/chase/internal/session"
)

// Batería cosecha Hermes sin destruir Chase (Lucas 2026-12-19):
// sesiones buscables, skills reutilizables, cron natural,
// subagentes aislados y salida compacta.
func TestBucleHermesHerramientas(t *testing.T) {
	a := testAgent(t, nil)
	a.Cerebro = t.TempDir()
	a.Sessions = session.New(t.TempDir() + "/sessions.json")
	a.Sessions.Record("chat-viejo", "hablamos del riego del Cesar", "quedaron 16 posiciones por hectarea", "modelo")
	out, errStr := a.execTool(toolCall{Tool: "buscar_sesiones", Args: map[string]any{"consulta": "riego Cesar"}})
	if errStr != "" || !strings.Contains(out, "16 posiciones") || !strings.Contains(out, "chat-viejo") {
		t.Fatalf("buscar_sesiones: %q %q", out, errStr)
	}
	out, errStr = a.execTool(toolCall{Tool: "guardar_skill", Args: map[string]any{"consulta": "riego-cesar|diseno de riego|riego cesar|verificar filtro de discos antes de arrancar"}})
	if errStr != "" || !strings.Contains(out, "riego-cesar") || len(a.Skills) != 1 {
		t.Fatalf("guardar_skill: %q %q skills=%d", out, errStr, len(a.Skills))
	}
	if got := pruneObs(strings.Repeat("x", 20000)); len([]rune(got)) > 6100 {
		t.Fatalf("salida no compacta: %d", len([]rune(got)))
	}
	if rep, ok := a.swarmAnswer("subagentes: cuanto es 2+2; convierte 5 kg a libras", false); !ok || rep.Text == "" {
		t.Fatalf("subagentes: ok=%v %q", ok, rep.Text)
	}
}
