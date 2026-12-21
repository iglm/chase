package fertilizacion

import (
	"math"
	"testing"
)

func TestMezclaExacta(t *testing.T) {
	urea := Catalogo["urea"]
	urea.PrecioKg = 2000
	dap := Catalogo["dap"]
	dap.PrecioKg = 3000
	kcl := Catalogo["kcl"]
	kcl.PrecioKg = 2500
	m, err := MezclaExacta(Requerimiento{120, 46, 60}, [3]Fuente{urea, dap, kcl})
	if err != nil {
		t.Fatal(err)
	}
	// DAP: 46/0,46=100 kg (aporta 18 N); KCl 100 kg; urea (120-18)/0,46=221,74
	esperado := []float64{221.7391304347826, 100, 100}
	for i, linea := range m.Lineas {
		if math.Abs(linea.KgHa-esperado[i]) > 1e-9 {
			t.Errorf("línea %d: %v != %v", i, linea.KgHa, esperado[i])
		}
	}
	if math.Abs(m.Aporte.N-120) > 1e-9 || math.Abs(m.Aporte.P2O5-46) > 1e-9 || math.Abs(m.Aporte.K2O-60) > 1e-9 {
		t.Errorf("aporte %+v", m.Aporte)
	}
	costo := 221.7391304347826*2000 + 100*3000 + 100*2500
	if math.Abs(m.CostoTotalHa-costo) > 1e-6 {
		t.Errorf("costo %v != %v", m.CostoTotalHa, costo)
	}
}

func TestMezclaImposible(t *testing.T) {
	// Pedir mucho N y poco P con DAP como única fuente de P y N: urea negativa
	// no; pedir P sin N con DAP+urea+KCl es imposible (DAP aporta N).
	_, err := MezclaExacta(Requerimiento{0, 46, 60},
		[3]Fuente{Catalogo["urea"], Catalogo["dap"], Catalogo["kcl"]})
	if err == nil {
		t.Error("mezcla imposible debió fallar")
	}
}

func TestSecuencialYGrado(t *testing.T) {
	m, err := MezclaSecuencial(Requerimiento{120, 46, 60},
		Catalogo["dap"], Catalogo["kcl"], Catalogo["urea"])
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(m.Aporte.N-120) > 1e-9 {
		t.Errorf("aporte N %v", m.Aporte.N)
	}
	// Exceso de N del DAP declarado, urea en cero.
	m2, _ := MezclaSecuencial(Requerimiento{10, 92, 0},
		Catalogo["dap"], Catalogo["kcl"], Catalogo["urea"])
	if m2.Lineas[2].KgHa != 0 || m2.Aporte.N <= 10 {
		t.Errorf("exceso DAP: %+v", m2)
	}
	g, err := GradoDeMezcla([]Fuente{Catalogo["urea"], Catalogo["kcl"]}, []float64{50, 50})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(g.N-23) > 1e-9 || math.Abs(g.K2O-30) > 1e-9 {
		t.Errorf("grado %+v", g)
	}
}

func TestCostoNutrienteYBultos(t *testing.T) {
	urea := Catalogo["urea"]
	urea.PrecioKg = 1840
	c, err := CostoPorKgNutriente(urea, "N")
	if err != nil || math.Abs(c-4000) > 1e-9 {
		t.Errorf("costo kg N %v %v", c, err)
	}
	d, _ := DosisPorPlantaG(250, 5000)
	if d != 50 {
		t.Errorf("g/planta %v", d)
	}
	b, sobra, _ := BultosParaArea(230, 2)
	if b != 10 || sobra != 40 {
		t.Errorf("bultos %d sobra %v", b, sobra)
	}
}
