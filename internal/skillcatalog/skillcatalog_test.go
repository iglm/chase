package skillcatalog

import "testing"

func TestCatalogo(t *testing.T) {
	idx, err := Load()
	if err != nil || len(idx.Skills) != 25 {
		t.Fatalf("catálogo: %v %d", err, len(idx.Skills))
	}
	seen := map[string]bool{}
	for _, s := range idx.Skills {
		if seen[s.Name] || s.Description == "" || s.Entrypoint == "" {
			t.Fatalf("skill inválida %+v", s)
		}
		seen[s.Name] = true
	}
	if got := Search(idx, "google cloud"); len(got) == 0 {
		t.Fatal("búsqueda nube vacía")
	}
	if got := LocalOnly(idx); len(got) < 5 {
		t.Fatalf("núcleo local insuficiente: %d", len(got))
	}
}
