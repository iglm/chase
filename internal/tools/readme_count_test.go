package tools

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// El conteo del README sale del Catalog real: entradas de
// Catalog(), subherramientas del maestro 120 y nombres
// invocables sin solapes. Si el catálogo crece, este test
// obliga a actualizar README.md y README.en.md en el mismo
// movimiento; ninguna cifra se infla en silencio.
func TestReadmeToolCountMatchesCatalog(t *testing.T) {
	// La misma fuente que citan ayuda y status: ToolCounts().
	c := ToolCounts()
	cat, master, overlap, callable := Catalog(), MasterCatalog120(), c.Overlaps, c.Named
	if c.Entries != len(cat) || c.Master != len(master) {
		t.Fatalf("ToolCounts no sale del catálogo real: %+v vs Catalog=%d maestro=%d", c, len(cat), len(master))
	}
	if line := CountLineES(); !strings.Contains(line, fmt.Sprintf("%d herramientas nombradas", callable)) ||
		!strings.Contains(line, fmt.Sprintf("%d entradas", len(cat))) {
		t.Fatalf("línea de conteo de ayuda/status no es la honesta: %q", line)
	}
	for _, path := range []string{"../../README.md", "../../README.en.md"} {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		text := string(b)
		for _, want := range []string{
			fmt.Sprintf("**%d ", len(cat)),
			fmt.Sprintf("**%d ", callable),
		} {
			if !strings.Contains(text, want) {
				t.Fatalf("%s no declara el conteo real %q (Catalog=%d, maestro=%d, solapes=%d, invocables=%d)",
					path, want, len(cat), len(master), overlap, callable)
			}
		}
	}
	t.Logf("Catalog=%d maestro=%d solapes=%d invocables=%d", len(cat), len(master), overlap, callable)
}
