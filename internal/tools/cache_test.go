package tools

import "testing"

// Caché 0.38: catálogo y registro se construyen una vez; las
// slices devueltas son copias ordenables sin tocar la caché, y
// RegistrySpec resuelve por índice (nombre y alias, sin acentos).
func TestCatalogoYRegistroCacheados(t *testing.T) {
	a, b := Catalog(), Catalog()
	if len(a) == 0 || len(a) != len(b) {
		t.Fatalf("catálogo inconsistente: %d vs %d", len(a), len(b))
	}
	a[0].Name = "mutado"
	if Catalog()[0].Name == "mutado" {
		t.Fatal("mutar la copia tocó la caché del catálogo")
	}
	r1, r2 := Registry(), Registry()
	if len(r1) != len(a) || len(r1) != len(r2) {
		t.Fatalf("registro inconsistente: %d %d catálogo %d", len(r1), len(r2), len(a))
	}
	r1[0].Name = "mutado"
	if Registry()[0].Name == "mutado" {
		t.Fatal("mutar la copia tocó la caché del registro")
	}
	spec, ok := RegistrySpec(r2[0].Name)
	if !ok || spec.Name != r2[0].Name {
		t.Fatalf("RegistrySpec por nombre: %+v %v", spec, ok)
	}
	if len(r2[0].Aliases) > 0 {
		if _, ok := RegistrySpec(r2[0].Aliases[0]); !ok {
			t.Fatalf("RegistrySpec por alias %q falló", r2[0].Aliases[0])
		}
	}
	if _, ok := RegistrySpec("herramienta-que-no-existe-xyz"); ok {
		t.Fatal("RegistrySpec inventó una herramienta")
	}
	if err := ValidateRegistry(Registry()); err != nil {
		t.Fatal(err)
	}
}
