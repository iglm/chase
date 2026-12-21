package proyectos

import (
	"testing"
	"time"
)

func TestCierreConEvidenciaBloqueoYVencidos(t *testing.T) {
	g := Nuevo()
	ahora := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	g.Reloj = func() time.Time { return ahora }
	c1 := g.Crear("libro", "capítulo 3", "ana", ahora.Add(-time.Hour))
	c2 := g.Crear("libro", "portada", "ana", ahora.Add(time.Hour))
	if err := g.Cerrar(c1.ID, ""); err == nil {
		t.Fatal("cierre sin evidencia debe fallar")
	}
	g.Bloquear(c2.ID, "espera foto")
	tab := g.Tablero("libro")
	if len(tab.Bloqueados) != 1 || len(tab.Vencidos) != 1 {
		t.Fatalf("tablero: %+v", tab)
	}
	if err := g.Cerrar(c1.ID, "md5 abc verificado en destino"); err != nil {
		t.Fatal(err)
	}
	if len(g.VencidosDe("ana")) != 0 {
		t.Fatal("cerrado no cuenta vencido")
	}
}
