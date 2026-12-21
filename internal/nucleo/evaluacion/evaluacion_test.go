package evaluacion

import (
	"path/filepath"
	"testing"
)

func TestRegresionDetectada(t *testing.T) {
	s := Suite{}
	s.Agregar(Caso{ID: "saludo", Entrada: "hola", Contiene: []string{"Lucas"}, Origen: "corrección"})
	s.Agregar(Caso{ID: "sin-bot", Entrada: "x", NoContiene: []string{"como modelo"}, Origen: "corrección"})
	buena := func(e string) (string, error) { return "Hola Lucas", nil }
	inf := s.Correr(buena, nil)
	if inf.Pasan != 2 {
		t.Fatalf("%+v", inf)
	}
	rota := func(e string) (string, error) { return "como modelo de lenguaje", nil }
	inf2 := s.Correr(rota, inf.LineaBase())
	if len(inf2.Regresiones) != 2 {
		t.Fatalf("regresiones: %+v", inf2)
	}
	ruta := filepath.Join(t.TempDir(), "suite.json")
	if err := s.Guardar(ruta); err != nil {
		t.Fatal(err)
	}
	cargada, err := Cargar(ruta)
	if err != nil || len(cargada.Casos) != 2 {
		t.Fatal(cargada, err)
	}
}
