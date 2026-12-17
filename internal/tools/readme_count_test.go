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
	cat := Catalog()
	master := MasterCatalog120()
	names := map[string]bool{}
	for _, tl := range cat {
		names[tl.Name] = true
	}
	overlap := 0
	for _, m := range master {
		if names[m.Name] {
			overlap++
		}
	}
	callable := len(cat) - 1 + len(master) - overlap // el maestro es 1 entrada que despacha 120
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
