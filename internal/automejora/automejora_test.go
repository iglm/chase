package automejora

import (
	"strings"
	"testing"
	"time"
)

func TestBucleHermesConFrenos(t *testing.T) {
	if !ShouldLearn(Signal{ToolCalls: 6}) || ShouldLearn(Signal{ToolCalls: 2}) {
		t.Fatal("umbral")
	}
	p := NewProposal("precios-producto", "Flamma api_key=abc123 disculpa", "enruta a búsqueda", "Buscar precio web con citas")
	if strings.Contains(p.Case, "abc123") {
		t.Fatal("secreto sin redactar")
	}
	if p.Gate(false) || !p.Quarantined {
		t.Fatal("cuarentena")
	}
	if !p.Gate(true) || p.Quarantined {
		t.Fatal("puerta")
	}
	if !strings.Contains(p.SkillMarkdown(), "name: precios-producto") {
		t.Fatal("skill md")
	}
	if !Forbidden("borrar memoria") || Forbidden("parchear skill") {
		t.Fatal("forbidden")
	}
	now := time.Now()
	if CuratorState(now.Add(-15*24*time.Hour), now) != "obsoleta" {
		t.Fatal("curador")
	}
	if len([]rune(TrimMemory(strings.Repeat("a", 3000), MemoryCapChars))) != MemoryCapChars {
		t.Fatal("tope memoria")
	}
}
