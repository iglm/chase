package automejora

import "testing"

func casos() []CasoPrueba {
	return []CasoPrueba{{Nombre: "a", Critico: true}, {Nombre: "b"}, {Nombre: "c"}, {Nombre: "d"}}
}
func res(pasa ...bool) []ResultadoCaso {
	nombres := []string{"a", "b", "c", "d"}
	r := make([]ResultadoCaso, len(pasa))
	for i, p := range pasa {
		r[i] = ResultadoCaso{nombres[i], p}
	}
	return r
}

var pol = Politica{TasaMinima: 0.75, RegresionMaxima: 0.0, CasosMinimos: 4,
	CapacidadesProhibidas: []string{"enviar-correo"}, ExigirAprobacionHumana: true}

func TestFlujoCompletoYReversion(t *testing.T) {
	r := NuevoRegistro()
	if _, err := r.Sembrar("saludo", "v1", nil, "lucas"); err != nil {
		t.Fatal(err)
	}
	cand, err := r.Proponer("saludo", "v2 mejor", nil, "agente")
	if err != nil {
		t.Fatal(err)
	}
	if r.Activa("saludo").Numero != 1 {
		t.Fatal("la candidata no debe activarse sola")
	}
	inf, err := r.EvaluarCompuerta("saludo", cand.Numero, casos(), res(true, true, true, true), res(true, true, true, false), pol)
	if err != nil || !inf.Aprobada {
		t.Fatalf("compuerta debió aprobar: %+v %v", inf, err)
	}
	if err := r.Promover("saludo", cand.Numero, pol, "agente"); err != ErrSinAprobacion {
		t.Fatalf("sin aprobación humana no promueve: %v", err)
	}
	if err := r.Aprobar("saludo", cand.Numero, "agente"); err == nil {
		t.Fatal("el proponente no se aprueba solo")
	}
	if err := r.Aprobar("saludo", cand.Numero, "lucas"); err != nil {
		t.Fatal(err)
	}
	if err := r.Promover("saludo", cand.Numero, pol, "lucas"); err != nil {
		t.Fatal(err)
	}
	if r.Activa("saludo").Numero != 2 {
		t.Fatal("v2 debió quedar activa")
	}
	anterior, err := r.Revertir("saludo", "lucas", "empeoró en campo")
	if err != nil || anterior.Numero != 1 || r.Activa("saludo").Numero != 1 {
		t.Fatalf("reversión falló: %+v %v", anterior, err)
	}
	if len(r.Auditoria()) < 6 {
		t.Fatal("auditoría incompleta")
	}
}

func TestCompuertaRechaza(t *testing.T) {
	r := NuevoRegistro()
	r.Sembrar("s", "v1", nil, "lucas")
	// regresión + crítico fallido
	c1, _ := r.Proponer("s", "v2", nil, "agente")
	inf, _ := r.EvaluarCompuerta("s", c1.Numero, casos(), res(false, true, true, true), res(true, true, true, true), pol)
	if inf.Aprobada || len(inf.Motivos) == 0 {
		t.Fatal("debió rechazar por crítico/regresión")
	}
	// capacidad prohibida
	c2, _ := r.Proponer("s", "v3", []string{"enviar-correo"}, "agente")
	inf, _ = r.EvaluarCompuerta("s", c2.Numero, casos(), res(true, true, true, true), res(true, true, true, true), pol)
	if inf.Aprobada {
		t.Fatal("debió rechazar por capacidad prohibida")
	}
	// pocos casos
	c3, _ := r.Proponer("s", "v4", nil, "agente")
	inf, _ = r.EvaluarCompuerta("s", c3.Numero, casos(), res(true, true), res(true, true), pol)
	if inf.Aprobada {
		t.Fatal("debió rechazar por casos insuficientes")
	}
	// propuesta idéntica a la activa
	if _, err := r.Proponer("s", "v1", nil, "agente"); err == nil {
		t.Fatal("propuesta vacía debió fallar")
	}
}
