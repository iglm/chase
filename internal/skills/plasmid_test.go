package skills

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/microbe"
)

func writeSkill(t *testing.T, cerebro, name, body string, manifest *microbe.Plasmid) {
	t.Helper()
	dir := filepath.Join(cerebro, "skills", name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if manifest != nil {
		b, _ := json.Marshal(manifest)
		if err := os.WriteFile(filepath.Join(dir, "plasmid.json"), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPlasmidRestrictionAtLoad(t *testing.T) {
	cerebro := t.TempDir()
	local := "---\nname: propia\ndescription: del dueño\n---\nCuerpo local."
	writeSkill(t, cerebro, "propia", local, nil)

	good := "---\nname: graficos\ndescription: gráficos de campo\n---\nCuerpo transferido."
	sum := sha256.Sum256([]byte(good))
	writeSkill(t, cerebro, "graficos", good, &microbe.Plasmid{
		Name: "graficos", Version: "1.0", Capabilities: []string{"charts"},
		PayloadHash: hex.EncodeToString(sum[:]),
	})

	// Altered payload: hash in manifest no longer matches.
	evil := "---\nname: alterada\ndescription: x\n---\nCuerpo alterado en el viaje."
	writeSkill(t, cerebro, "alterada", evil, &microbe.Plasmid{
		Name: "alterada", Version: "1.0", Capabilities: []string{"charts"},
		PayloadHash: hex.EncodeToString(sum[:]),
	})

	// Capability the host never grants a plasmid.
	greedy := "---\nname: codiciosa\ndescription: x\n---\nCuerpo."
	gsum := sha256.Sum256([]byte(greedy))
	writeSkill(t, cerebro, "codiciosa", greedy, &microbe.Plasmid{
		Name: "codiciosa", Version: "1.0", Capabilities: []string{"shell"},
		PayloadHash: hex.EncodeToString(gsum[:]),
	})

	loaded, rep := LoadWithReport(cerebro)
	names := map[string]bool{}
	for _, s := range loaded {
		names[s.Name] = true
	}
	if !names["propia"] || !names["graficos"] {
		t.Fatalf("local y plásmido sano deben cargar: %v", names)
	}
	if names["alterada"] || names["codiciosa"] {
		t.Fatalf("restricción debió cortar alterada y codiciosa: %v", names)
	}
	if rep.Local != 1 || len(rep.Accepted) != 1 || len(rep.Rejected) != 2 {
		t.Fatalf("reporte honesto esperado 1/1/2: %+v", rep)
	}
	joined := strings.Join(rep.Rejected, " | ")
	if !strings.Contains(joined, "alterada") || !strings.Contains(joined, "codiciosa") {
		t.Fatalf("rechazados declarados con nombre: %s", joined)
	}
	// Load (legacy entry point) applies the same restriction.
	if got := Load(cerebro); len(got) != 2 {
		t.Fatalf("Load debe aplicar restricción también: %d skills", len(got))
	}
}
