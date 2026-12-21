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

// Lazy 0.38: Load deja solo el frontmatter residente; el cuerpo
// se lee de disco al pedirlo y se puede soltar (hibernación).
func TestLoadLazyCuerpoBajoDemanda(t *testing.T) {
	dir := t.TempDir()
	skillDir := filepath.Join(dir, "skills", "cafe")
	os.MkdirAll(skillDir, 0o755)
	os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(
		"---\nname: cafe\ndescription: Manejo del café\ntrigger: roya\n---\nCuerpo secreto de pasos de roya."), 0o644)
	skills := Load(dir)
	if len(skills) != 1 {
		t.Fatalf("skills=%+v", skills)
	}
	if skills[0].Body != "" {
		t.Fatal("el cuerpo no debe quedar residente tras Load")
	}
	if got := skills[0].BodyCapped(1500); !strings.Contains(got, "Cuerpo secreto") {
		t.Fatalf("BodyCapped no cargó de disco: %q", got)
	}
	skills[0].DropBody()
	if skills[0].Body != "" {
		t.Fatal("DropBody no soltó el cuerpo")
	}
	if got := skills[0].BodyCapped(10); !strings.Contains(got, "recortada") {
		t.Fatalf("corte por presupuesto no declarado: %q", got)
	}
}
