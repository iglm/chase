package skills

import (
	"strings"
	"testing"
)

func testSkills() []Skill {
	return []Skill{
		{Name: "cafe-roya", Description: "Manejo de roya y fertilización del café", Trigger: "roya, fertilización café", Body: "Pasos roya."},
		{Name: "cacao", Description: "Poda y monilia del cacao", Trigger: "monilia", Body: "Pasos cacao."},
		{Name: "contabilidad", Description: "Libros contables y facturación", Trigger: "factura", Body: "Pasos contables."},
		{Name: "riego", Description: "Riego por goteo y humedad del suelo", Trigger: "goteo", Body: "Pasos riego."},
	}
}

func TestSearchBM25RelevantOnly(t *testing.T) {
	hits := Search(testSkills(), "¿cómo fertilizo el café contra la roya?", 3)
	if len(hits) == 0 || hits[0].Skill.Name != "cafe-roya" {
		t.Fatalf("hits=%+v", hits)
	}
	if len(Search(testSkills(), "hola, ¿qué hora es?", 3)) != 0 {
		t.Fatal("mensaje ajeno no debe cargar skills")
	}
	if len(Search(testSkills(), "café cacao riego factura", 99)) > 3 {
		t.Fatal("tope de 3 skills")
	}
}

func TestIndexCompactAndBodies(t *testing.T) {
	idx := IndexCompact(testSkills(), 20)
	if strings.Count(idx, "\n") != 3 || strings.Contains(idx, "Pasos") {
		t.Fatalf("índice no compacto: %q", idx)
	}
	hits := Search(testSkills(), "monilia en cacao", 2)
	body := BodiesOnDemand(hits, 100, 200)
	if !strings.Contains(body, "[skill:cacao]") || strings.Contains(body, "contables") {
		t.Fatalf("cuerpos=%q", body)
	}
}
