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
	if len(LocalTextCandidates) != 8 {
		t.Fatalf("candidatos = %d, quiero 8", len(LocalTextCandidates))
	}
	for _, c := range LocalTextCandidates {
		if c.Available {
			t.Fatalf("%s no debe estar disponible ni recomendado aun", c.Model.ID)
		}
		if c.Model.SizeBytes <= 0 || len(c.Model.SHA256) != 64 || c.MinRAMGB <= 0 {
			t.Fatalf("%s sin tamano, huella o RAM", c.Model.ID)
		}
	}
}

func TestLocalAuxTiersEmbeddings(t *testing.T) {
	opts := LocalAuxOptions("embeddings", Hardware{RAMGB: 16})
	if len(opts) < 5 {
		t.Fatalf("embeddings locales = %d, quiero >=5 familias/escalones", len(opts))
	}
	dims := map[int]bool{}
	for _, o := range opts {
		if o.Dimension <= 0 || o.Tier == "" {
			t.Fatalf("%s sin dimensión o escalón", o.Model.ID)
		}
		dims[o.Dimension] = true
	}
	if len(dims) < 3 {
		t.Fatalf("dimensiones embeddings = %v", dims)
	}
	if la, ok, _ := LocalAuxFor("decision", Hardware{RAMGB: 16}); !ok || la.Tier != "calidad" {
		t.Fatalf("decisión local 16GB = %+v ok=%v", la, ok)
	}
	if la, ok, _ := LocalAuxFor("transcription", Hardware{RAMGB: 2}); !ok || la.Model.ID != "whisper-base-q5_1" {
		t.Fatalf("transcripción humilde = %s ok=%v", la.Model.ID, ok)
	}
}
