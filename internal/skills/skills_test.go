package skills

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadMatchIndex(t *testing.T) {
	dir := t.TempDir()
	skillDir := filepath.Join(dir, "skills", "cafe")
	os.MkdirAll(skillDir, 0o755)
	os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(
		"---\nname: cafe\ndescription: Manejo del café\ntrigger: roya, fertilización café\n---\nCuerpo de la skill con pasos."), 0o644)
	skills := Load(dir)
	if len(skills) != 1 || skills[0].Name != "cafe" {
		t.Fatalf("skills=%+v", skills)
	}
	if !strings.Contains(Index(skills), "Manejo del café") {
		t.Fatal("índice sin descripción")
	}
	if Match(skills, "¿cómo trato la roya?") == nil {
		t.Fatal("trigger roya debió coincidir")
	}
	if Match(skills, "skill: cafe") == nil {
		t.Fatal("match explícito falló")
	}
	if Match(skills, "hola, ¿qué hora es?") != nil {
		t.Fatal("saludo no debe cargar skill")
	}
}
