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

func TestLocalTextCandidatesNotRecommended(t *testing.T) {
	if len(LocalTextCandidates) != 8 { t.Fatalf("candidatos = %d, quiero 8", len(LocalTextCandidates)) }
	for _, c := range LocalTextCandidates {
		if c.Available { t.Fatalf("%s no debe estar disponible ni recomendado aun", c.Model.ID) }
		if c.Model.SizeBytes <= 0 || len(c.Model.SHA256) != 64 || c.MinRAMGB <= 0 { t.Fatalf("%s sin tamano, huella o RAM", c.Model.ID) }
	}
}
