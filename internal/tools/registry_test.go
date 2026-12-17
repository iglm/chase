package tools

import (
	"strings"
	"testing"
)

// Frente 5: el registro es único y completo — una Spec por
// herramienta del catálogo, sin duplicados ni huérfanas, cada
// una con slots, precondiciones, costo y riesgo declarados.
func TestRegistryUniqueAndComplete(t *testing.T) {
	specs := Registry()
	if err := ValidateRegistry(specs); err != nil {
		t.Fatal(err)
	}
	cat := Catalog()
	if len(specs) != len(cat) {
		t.Fatalf("registro %d != catálogo %d", len(specs), len(cat))
	}
	byName := map[string]Spec{}
	for _, s := range specs {
		byName[s.Name] = s
	}
	for _, tl := range cat {
		s, ok := byName[tl.Name]
		if !ok {
			t.Fatalf("herramienta fuera del registro único: %s", tl.Name)
		}
		if s.CostTokens != tl.CostTokens {
			t.Fatalf("%s: costo registro %d != catálogo %d", tl.Name, s.CostTokens, tl.CostTokens)
		}
	}
	// Excepciones declaradas: red, generadores no idempotentes.
	if s, _ := RegistrySpec("red-diagnostico"); !s.NeedsNetwork || s.Risk != RiskMedium {
		t.Fatalf("red-diagnostico debe declarar red y riesgo medio: %+v", s)
	}
	if s, _ := RegistrySpec("contraseña"); s.Idempotent || s.Risk != RiskMedium {
		t.Fatalf("contrasena por alias: no idempotente, riesgo medio: %+v", s)
	}
	if s, ok := RegistrySpec("cuánto es"); !ok || s.Name != "calculadora" {
		t.Fatalf("alias con acentos debe resolver: %+v %v", s, ok)
	}
	if _, ok := RegistrySpec("herramienta-que-no-existe"); ok {
		t.Fatal("nombre inventado no debe resolver")
	}
}

// Corpus dorado: todo positivo lo reclama Try con respuesta no
// vacía y ningún negativo conversacional (sin slots) es
// secuestrado. Si una ruta cambia, este test rompe en CI.
func TestRegistryGoldenCorpus(t *testing.T) {
	pos, neg := 0, 0
	for _, s := range Registry() {
		for _, ex := range s.Positive {
			pos++
			out, ok := Try(ex)
			if !ok || strings.TrimSpace(out) == "" {
				t.Errorf("dorado positivo no reclamado [%s]: %q -> ok=%v %q", s.Name, ex, ok, out)
			}
		}
		for _, ex := range s.Negative {
			neg++
			if out, ok := Try(ex); ok {
				t.Errorf("dorado negativo secuestrado [%s]: %q -> %q", s.Name, ex, out)
			}
		}
	}
	if pos == 0 || neg == 0 {
		t.Fatalf("corpus vacío: positivo %d negativo %d", pos, neg)
	}
	t.Logf("corpus dorado: %d positivos, %d negativos", pos, neg)
}

// Slots: el pedido incompleto nombra solo el slot que falta y
// conserva los dados; completo no falta ninguno.
func TestRegistryMissingSlots(t *testing.T) {
	s, ok := RegistrySpec("conversiones")
	if !ok {
		t.Fatal("conversiones fuera del registro")
	}
	missing := s.MissingSlots(map[string]string{"cantidad": "10", "unidad_origen": "arrobas"})
	if len(missing) != 1 || missing[0] != "unidad_destino" {
		t.Fatalf("debe faltar solo unidad_destino: %v", missing)
	}
	full := map[string]string{"cantidad": "10", "unidad_origen": "arrobas", "unidad_destino": "kg"}
	if m := s.MissingSlots(full); len(m) != 0 {
		t.Fatalf("pedido completo sin faltantes: %v", m)
	}
	if err := ValidateRegistry([]Spec{{Name: "x"}}); err == nil {
		t.Fatal("spec sin slots/precondiciones/corpus debe fallar la validación")
	}
	dup := Registry()
	dup = append(dup, dup[0])
	if err := ValidateRegistry(dup); err == nil {
		t.Fatal("registro con duplicado debe fallar la validación")
	}
}
