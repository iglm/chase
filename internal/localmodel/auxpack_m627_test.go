package localmodel

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// M-627: el paquete auxiliar local es propio por clase, medido en
// disco, y las líneas de entorno ya no apuntan cada auxiliar al
// modelo principal.
func TestAuxPackPropioYMedido(t *testing.T) {
	pack := LocalAuxPack()
	if len(pack) != 4 {
		t.Fatalf("paquete auxiliar debe traer 4 clases, trae %d", len(pack))
	}
	classes := map[string]bool{}
	var total int64
	for _, la := range pack {
		classes[la.Class] = true
		total += la.Model.SizeBytes
		if err := validateCatalogModel(la.Model); err != nil {
			t.Fatalf("auxiliar %s inválido: %v", la.Class, err)
		}
	}
	for _, c := range []string{"embeddings", "transcription", "speech", "rerank"} {
		if !classes[c] {
			t.Fatalf("falta clase auxiliar %s", c)
		}
	}
	if total > 500<<20 {
		t.Fatalf("paquete auxiliar demasiado pesado: %d bytes", total)
	}
	dir := t.TempDir()
	for _, it := range AuxPackStatus(dir) {
		if it.Present {
			t.Fatalf("%s presente sin descargar", it.Class)
		}
	}
	// Archivo con tamaño exacto = presente; otro tamaño no.
	emb := pack[0]
	if err := os.MkdirAll(AuxDir(dir), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(AuxDir(dir), emb.Model.File))
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(emb.Model.SizeBytes); err != nil {
		t.Fatal(err)
	}
	f.Close()
	st := AuxPackStatus(dir)
	if !st[0].Present || st[0].Class != "embeddings" {
		t.Fatalf("embeddings exacto no medido presente: %+v", st[0])
	}
}

func TestEnvLinesSinAuxiliarDisfrazado(t *testing.T) {
	m := Catalog[0]
	lines := strings.Join(m.EnvLines("/tmp/modelos/x.gguf"), "\n")
	for _, bad := range []string{"CHASE_MODEL_TEXT=" + m.ID, "CHASE_MODEL_DECISION=" + m.ID, "CHASE_MODEL_EMBEDDINGS=" + m.ID} {
		if strings.Contains(lines, bad) {
			t.Fatalf("EnvLines sigue disfrazando el principal de auxiliar: %s", bad)
		}
	}
}
