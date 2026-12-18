package filita

import (
	"errors"
	"testing"
)

func TestNoSoportadoNoResucita(t *testing.T) {
	c := Nueva()
	m, _ := c.Encolar("x.bin", "leer", []byte("zz"))
	c.Drenar(func(m *Mision) (string, error) { return "", ErrorPermanente{"ese tipo de archivo aún no lo leo"} })
	if m.Estado != Fallida {
		t.Fatal(m.Estado)
	}
	m2, nueva := c.Encolar("x.bin", "leer", []byte("zz"))
	if nueva || m2.Estado != Fallida {
		t.Fatal("resucitó")
	}
}
func TestTransitorioAcotado(t *testing.T) {
	c := Nueva()
	m, _ := c.Encolar("a", "t", []byte("1"))
	c.Drenar(func(m *Mision) (string, error) { return "", errors.New("red") })
	if m.Estado != Fallida || m.Intentos != 2 {
		t.Fatalf("%s %d", m.Estado, m.Intentos)
	}
}

// Un resultado vacío nunca es «completada»: sin texto no hay leído.
func TestResultadoVacioNoCompleta(t *testing.T) {
	c := Nueva()
	m, _ := c.Encolar("a.txt", "texto", []byte("x"))
	c.Drenar(func(m *Mision) (string, error) { return "  ", nil })
	if m.Estado != Fallida || m.Resultado != "" || m.Motivo == "" {
		t.Fatalf("vacío contó como leído: %+v", m)
	}
}

// Un pánico del ejecutor cierra la misión fallida, no tumba la cola.
func TestPanicoCierraFallida(t *testing.T) {
	c := Nueva()
	m, _ := c.Encolar("a.txt", "texto", []byte("x"))
	c.Drenar(func(m *Mision) (string, error) { panic("boom") })
	if m.Estado != Fallida || m.Motivo == "" {
		t.Fatalf("pánico sin estado final: %+v", m)
	}
}

// La misión lleva su contenido al ejecutor genérico y lo libera al
// cerrar; el hash distingue la frontera tarea/contenido.
func TestContenidoViajaYSeLibera(t *testing.T) {
	if IDDe("ab", []byte("c")) == IDDe("a", []byte("bc")) {
		t.Fatal("hash ambiguo tarea/contenido")
	}
	c := Nueva()
	m, _ := c.Encolar("a.txt", "texto", []byte("hola"))
	c.Drenar(func(m *Mision) (string, error) {
		if string(m.Contenido) != "hola" || m.Tarea != "texto" {
			t.Fatalf("ejecutor sin su misión: %+v", m)
		}
		return "ficha", nil
	})
	if m.Estado != Completada || m.Contenido != nil {
		t.Fatalf("contenido no liberado al cerrar: %+v", m)
	}
	if copia, ok := c.Buscar(m.ID); !ok || copia.Estado != Completada || copia.Resultado != "ficha" {
		t.Fatalf("Buscar: ok=%v %+v", ok, copia)
	}
}
