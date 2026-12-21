package contratos

import "testing"

func planRiego() Plan {
	return Plan{ID: "riego-1", Dominio: RiegoFisico, Descripcion: "regar lote A",
		Pasos:          []string{"abrir válvula simulada", "regar 20 min", "cerrar"},
		DuracionMaxSeg: 1800, VolumenMaxLitros: 800, PropuestoPor: "agente"}
}
func entornoRiegoOK() Entorno {
	return Entorno{OperadorPresente: true, SensorEdadSeg: 60, HumedadSueloPct: 40,
		NivelTanquePct: 80, LluviaPrevistaMM: 0, PresionBar: 2.5}
}

func TestFlujoRiegoSimulado(t *testing.T) {
	c, err := NuevoContrato(planRiego(), PoliticaRiego())
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Aprobar("lucas"); err != ErrSinSimulacion {
		t.Fatalf("sin simular no aprueba: %v", err)
	}
	if d := c.Simular(entornoRiegoOK(), "agente"); !d.Permitido {
		t.Fatalf("simulación debió pasar: %v", d.Fallos)
	}
	if err := c.Aprobar("agente"); err == nil {
		t.Fatal("el proponente no se aprueba solo")
	}
	if err := c.Aprobar("lucas"); err != nil {
		t.Fatal(err)
	}
	traza, err := c.EjecutarSimulado(entornoRiegoOK(), "agente")
	if err != nil || len(traza) != 3 {
		t.Fatalf("ejecución simulada: %v %v", traza, err)
	}
	if err := c.EjecutarReal(); err != ErrActuacionReal {
		t.Fatal("actuación real siempre prohibida")
	}
}

func TestInterlocksBloquean(t *testing.T) {
	casos := []struct {
		nombre string
		mutar  func(*Entorno)
	}{
		{"suelo húmedo", func(e *Entorno) { e.HumedadSueloPct = 85 }},
		{"lluvia prevista", func(e *Entorno) { e.LluviaPrevistaMM = 20 }},
		{"sensor viejo", func(e *Entorno) { e.SensorEdadSeg = 9999 }},
		{"sin operador", func(e *Entorno) { e.OperadorPresente = false }},
		{"presión alta", func(e *Entorno) { e.PresionBar = 9 }},
		{"tanque vacío", func(e *Entorno) { e.NivelTanquePct = 5 }},
	}
	for _, caso := range casos {
		e := entornoRiegoOK()
		caso.mutar(&e)
		if d := EvaluarInterlocks(planRiego(), e, PoliticaRiego()); d.Permitido {
			t.Errorf("%s debió bloquear", caso.nombre)
		}
	}
	// dron: viento y geocerca
	planDron := Plan{ID: "d1", Dominio: DronSensores, Pasos: []string{"despegar simulado"},
		DuracionMaxSeg: 600, AlturaMaxM: 40, PropuestoPor: "agente"}
	eDron := Entorno{OperadorPresente: true, BateriaPct: 90, VientoMS: 15, DentroGeocerca: false, SensorEdadSeg: 5}
	if d := EvaluarInterlocks(planDron, eDron, PoliticaDron()); d.Permitido || len(d.Fallos) < 2 {
		t.Errorf("dron con viento y fuera de geocerca debió bloquear: %v", d.Fallos)
	}
	// sandbox sin aislar
	planSB := Plan{ID: "s1", Dominio: ComputadorSandbox, Pasos: []string{"organizar archivos"},
		DuracionMaxSeg: 300, PropuestoPor: "agente"}
	if d := EvaluarInterlocks(planSB, Entorno{OperadorPresente: true}, PoliticaSandbox()); d.Permitido {
		t.Error("sandbox sin aislar debió bloquear")
	}
	// modelo local con datos sensibles y red
	planML := Plan{ID: "m1", Dominio: ModeloLocalMultimodal, Pasos: []string{"inferir"},
		DuracionMaxSeg: 60, PropuestoPor: "agente"}
	eML := Entorno{ModeloLocalVerificado: true, DatosSensibles: true, RedDesactivada: false}
	if d := EvaluarInterlocks(planML, eML, PoliticaModeloLocal()); d.Permitido {
		t.Error("sensible con red debió bloquear")
	}
}

func TestParadaManualPestillo(t *testing.T) {
	c, _ := NuevoContrato(planRiego(), PoliticaRiego())
	c.Simular(entornoRiegoOK(), "agente")
	c.Aprobar("lucas")
	c.AccionarParadaManual("lucas")
	if _, err := c.EjecutarSimulado(entornoRiegoOK(), "agente"); err != ErrParadaManual {
		t.Fatalf("con pestillo nada corre: %v", err)
	}
	if err := c.RearmarParadaManual(""); err == nil {
		t.Fatal("rearme sin identidad debió fallar")
	}
	if err := c.RearmarParadaManual("lucas"); err != nil {
		t.Fatal(err)
	}
	// tras rearme hay que simular y aprobar de nuevo
	if _, err := c.EjecutarSimulado(entornoRiegoOK(), "agente"); err != ErrSinAprobacion {
		t.Fatalf("tras rearme exige nueva aprobación: %v", err)
	}
	if len(c.Auditoria()) < 5 {
		t.Fatal("auditoría incompleta")
	}
}
