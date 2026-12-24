package localmodel

import "testing"

func TestLocalAuxCatalogVerified(t *testing.T) {
	for _, la := range LocalAuxCatalog {
		if !la.Available {
			continue
		}
		if err := validateCatalogModel(la.Model); err != nil {
			t.Fatalf("%s: %v", la.Class, err)
		}
	}
	if _, ok, _ := LocalAuxFor("embeddings", Hardware{RAMGB: 4}); !ok {
		t.Fatal("embeddings local debe caber en 4 GB")
	}
	if _, ok, why := LocalAuxFor("video_generation", Hardware{RAMGB: 16}); ok || why == "" {
		t.Fatal("video local debe declararse no listo")
	}
}
