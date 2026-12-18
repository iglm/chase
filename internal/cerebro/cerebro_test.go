package cerebro

import (
	"context"
	"testing"
	"time"
)

func TestRutaFallback(t *testing.T) {
	if Ruta(Estado{ModeloBarato: true}) != "modelo-barato" {
		t.Fatal()
	}
	if Ruta(Estado{}) != "reglas" {
		t.Fatal()
	}
}
func TestLimites(t *testing.T) {
	if ok, _ := PuedeSeguir(Estado{Vueltas: 8}, "x"); ok {
		t.Fatal()
	}
	if ok, _ := PuedeSeguir(Estado{UltimaLlamada: "a"}, "a"); ok {
		t.Fatal()
	}
}
func TestToolcallIdempotente(t *testing.T) {
	h := map[string]string{}
	n := 0
	fn := func(context.Context) (string, error) { n++; return "ok", nil }
	l := Llamada{Mano: "calculo"}
	Ejecutar(context.Background(), l, fn, time.Second, h)
	Ejecutar(context.Background(), l, fn, time.Second, h)
	if n != 1 {
		t.Fatal(n)
	}
}
func TestRiesgoYCifras(t *testing.T) {
	if Validar(Llamada{Mano: "enviar", Riesgo: 3}) == nil {
		t.Fatal()
	}
	if len(VerificarCifras("son 99", "son 10")) != 1 {
		t.Fatal()
	}
}
func TestMemoria(t *testing.T) {
	m := Memoria{Historial: []string{"a", "b", "c"}, Estado: map[string]string{"tema": "cafe"}}
	m.Compactar(2)
	if m.Resumen["turnos_compactados"] != "1" || len(m.Historial) != 2 {
		t.Fatal(m)
	}
}
