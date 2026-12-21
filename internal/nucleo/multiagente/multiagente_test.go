package multiagente

import "testing"

func TestSeparacionRolesYArbitro(t *testing.T) {
	m := NuevaMesa()
	m.Asignar("p1", "artículo", "prod")
	if err := m.Dictaminar("p1", "prod", Revisor, true, "yo mismo"); err == nil {
		t.Fatal("productor no se aprueba")
	}
	if err := m.Dictaminar("p1", "rev", Revisor, true, "qa 32/32"); err != nil {
		t.Fatal(err)
	}
	if err := m.Dictaminar("p1", "rev", Verificador, true, "también yo"); err == nil {
		t.Fatal("revisor no verifica lo suyo")
	}
	if _, err := m.Arbitrar("p1", "juez"); err == nil {
		t.Fatal("sin verificación no cierra")
	}
	m.Dictaminar("p1", "ver", Verificador, true, "md5 en destino")
	if _, err := m.Arbitrar("p1", "rev"); err == nil {
		t.Fatal("quien dictaminó no arbitra")
	}
	v, err := m.Arbitrar("p1", "juez")
	if err != nil || v[:4] != "PASA" {
		t.Fatal(v, err)
	}
	// Dictamen en rojo: NO PASA, no cierra
	m.Asignar("p2", "video", "prod")
	m.Dictaminar("p2", "rev", Revisor, false, "falla audio")
	m.Dictaminar("p2", "ver", Verificador, true, "ok")
	v, _ = m.Arbitrar("p2", "juez")
	if v[:7] != "NO PASA" {
		t.Fatal(v)
	}
	if est, _ := m.Estado("p2"); est.Cerrada {
		t.Fatal("no pasa no cierra")
	}
}
