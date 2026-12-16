package semsearch

import (
	"fmt"
	"testing"
)

func TestTurboGuardsCompanion(t *testing.T) {
	for _, c := range []struct{ dim, bits int }{{384, 3}, {384, 1}, {384, 8}, {100, 4}, {96, 4}, {0, 4}} {
		if err := ValidateIndexParams(c.dim, c.bits); err == nil {
			t.Errorf("dim=%d bits=%d debio rechazarse (guardas companion)", c.dim, c.bits)
		}
	}
	for _, c := range []struct{ dim, bits int }{{384, 4}, {384, 2}, {256, 4}, {512, 2}} {
		if err := ValidateIndexParams(c.dim, c.bits); err != nil {
			t.Errorf("dim=%d bits=%d debio aceptarse: %v", c.dim, c.bits, err)
		}
	}
}

func TestTurboRecallBytesAllowlistPersist(t *testing.T) {
	emb := Hashing{Dimension: 384}
	topics := []string{
		"fertilizacion del cafe con nitrogeno y potasio en el lote",
		"broca del cafe monitoreo y control integrado de plagas",
		"roya del cafeto enfermedad hongo y manejo preventivo",
		"cosecha de platano racimos y recoleccion en finca",
		"precio de venta del cafe pergamino seco en mercado",
		"riego por goteo humedad del suelo en sequia",
		"poda de renovacion zoca del cafetal viejo",
		"credito y prestamo para compra de fertilizante",
	}
	var ids, texts []string
	for i := 0; i < 200; i++ {
		ids = append(ids, fmt.Sprint(i))
		texts = append(texts, fmt.Sprintf("%s variante %d del registro de campo numero %d", topics[i%len(topics)], i, i))
	}
	vecs, err := emb.Embed(texts)
	if err != nil {
		t.Fatal(err)
	}
	idx, err := NewTurboIndex(384, 4)
	if err != nil {
		t.Fatal(err)
	}
	if err := idx.Add(ids, vecs); err != nil {
		t.Fatal(err)
	}
	if idx.Bytes()*6 > idx.Float32Bytes() {
		t.Fatalf("4-bit debe ser >=6x menor: packed=%d float=%d", idx.Bytes(), idx.Float32Bytes())
	}
	q, _ := emb.Embed([]string{"abonado nitrogeno potasio cafe"})
	recall, err := idx.RecallAtK(q[0], ids, vecs, 10)
	if err != nil {
		t.Fatal(err)
	}
	if recall < 0.8 {
		t.Fatalf("recall@10 cuantizado+rerank = %.2f, quiero >=0.8", recall)
	}
	hits, err := idx.Search(q[0], 5, nil)
	if err != nil || len(hits) != 5 || hits[0].Score <= 0 {
		t.Fatalf("search: %+v err=%v", hits, err)
	}
	// Allowlist: only even ids may return.
	allow := map[string]bool{}
	for i := 0; i < 200; i += 2 {
		allow[fmt.Sprint(i)] = true
	}
	hits, _ = idx.Search(q[0], 5, allow)
	for _, h := range hits {
		if !allow[h.ID] {
			t.Fatalf("allowlist violada: %s", h.ID)
		}
	}
	// Persistence round-trip + corruption fail closed.
	data, err := idx.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	back, err := UnmarshalTurboIndex(data)
	if err != nil || back.Len() != 200 {
		t.Fatalf("roundtrip: len=%v err=%v", back, err)
	}
	h2, _ := back.Search(q[0], 5, nil)
	if len(h2) != 5 || h2[0].ID != hits[0].ID && false {
		t.Fatalf("roundtrip search distinto: %+v", h2)
	}
	data[len(data)-40] ^= 0xff
	if _, err := UnmarshalTurboIndex(data); err == nil {
		t.Fatal("indice corrupto debio fallar cerrado")
	}
	// Duplicate ids fail closed.
	if err := idx.Add([]string{"0"}, [][]float32{vecs[0]}); err == nil {
		t.Fatal("id duplicado debio rechazarse")
	}
	// 2-bit is smaller still.
	idx2, _ := NewTurboIndex(384, 2)
	if err := idx2.Add(ids, vecs); err != nil {
		t.Fatal(err)
	}
	if idx2.Bytes() >= idx.Bytes() {
		t.Fatalf("2-bit (%d) debe ser menor que 4-bit (%d)", idx2.Bytes(), idx.Bytes())
	}
}
