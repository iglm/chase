package semsearch

import "testing"

type fakeExternal struct{ Hashing }

func (fakeExternal) Local() bool { return false }

func TestHashingAccentAndEntity(t *testing.T) {
	c, err := NewCorpus("libros", "publico", []Doc{
		{ID: "a", Source: "cafe.md", Title: "Café robusta", Text: "fertilización del café robusta en Sevilla"},
		{ID: "b", Source: "platano.md", Title: "Plátano", Text: "manejo de sigatoka en plátano"},
	}, Hashing{})
	if err != nil {
		t.Fatal(err)
	}
	hits, err := c.Search("cafe robusta fertilizacion", 1)
	if err != nil || len(hits) != 1 || hits[0].Doc.ID != "a" || hits[0].Score <= 0 {
		t.Fatalf("hits=%+v err=%v", hits, err)
	}
}

func TestPrivateRefusesExternalAndSecretsRejected(t *testing.T) {
	if _, err := NewCorpus("distrito", "privado", []Doc{{ID: "x", Text: "hola finca"}}, fakeExternal{}); err == nil {
		t.Fatal("private corpus accepted external embedder")
	}
	c, err := NewCorpus("cerebro", "privado", []Doc{
		{ID: "ok", Text: "regla productor verificador"},
		{ID: "bad", Text: "api_key=supersecreto123"},
	}, Hashing{})
	if err != nil {
		t.Fatal(err)
	}
	if c.Rejected != 1 || len(c.Docs) != 1 {
		t.Fatalf("rejected=%d docs=%d", c.Rejected, len(c.Docs))
	}
	if !IsPIIColumn("Teléfono caficultor") || IsPIIColumn("area_hectareas") {
		t.Fatal("PII column guard wrong")
	}
}

func TestRRFFuse(t *testing.T) {
	got, err := RRFFuse([][]string{{"a", "b", "c"}, {"b", "a", "d"}}, nil, 60)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 4 || got[0] != "a" {
		t.Fatalf("got=%v", got)
	} // tie a/b: first-seen wins
	if _, err := RRFFuse([][]string{{"a"}}, []float64{0}, 60); err == nil {
		t.Fatal("zero weight accepted")
	}
}

func TestConceptSynonymAndStem(t *testing.T) {
	c, err := NewCorpus("libros", "privado", []Doc{
		{ID: "cafe", Title: "Café", Text: "la fertilización del cafeto con urea"},
		{ID: "platano", Title: "Plátano", Text: "manejo de sigatoka y deshoje"},
	}, Hashing{})
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"abonado", "fertilizantes", "nutrition"} {
		hits, err := c.Search(q, 1)
		if err != nil || len(hits) != 1 || hits[0].Doc.ID != "cafe" || hits[0].Score <= 0 {
			t.Fatalf("q=%q hits=%+v err=%v", q, hits, err)
		}
	}
	if ConceptOf("Abonado") != "fertilizacion" || ConceptOf("xyzzy") != "" {
		t.Fatal("ConceptOf wrong")
	}
}

func TestQuantizeRoundTrip(t *testing.T) {
	emb := Hashing{Dimension: 128}
	vecs, err := emb.Embed([]string{"fertilización del café", "sigatoka en plátano"})
	if err != nil {
		t.Fatal(err)
	}
	row := Quantize(vecs[0])
	if len(row) != 128 {
		t.Fatalf("row len=%d", len(row))
	}
	if self := DotQuantized(vecs[0], row); self < 0.99 {
		t.Fatalf("self dot=%f", self)
	}
	if other := DotQuantized(vecs[1], row); other >= DotQuantized(vecs[0], row) {
		t.Fatalf("other dot=%f must lose", other)
	}
	if DotQuantized(vecs[0], make([]int8, 128)) != 0 {
		t.Fatal("zero row must score 0")
	}
}
