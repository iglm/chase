package sincronia

import "testing"

func TestOfflineSinDuplicarYConflicto(t *testing.T) {
	telefono := NuevaReplica("telefono")
	servidor := NuevaReplica("servidor")
	telefono.Poner("visita-1", "cumbarco") // sin señal
	servidor.Poner("visita-2", "jardin")
	if c := Sincronizar(telefono, servidor); len(c) != 0 {
		t.Fatal(c)
	}
	if v, _ := servidor.Obtener("visita-1"); v != "cumbarco" {
		t.Fatal(v)
	}
	// Idempotente: resincronizar no duplica ni conflicta
	if c := Sincronizar(telefono, servidor); len(c) != 0 {
		t.Fatal("idempotencia", c)
	}
	// Concurrente distinto = conflicto declarado en ambos
	telefono.Poner("nota", "version telefono")
	servidor.Poner("nota", "version servidor")
	c := Sincronizar(telefono, servidor)
	if len(c) != 1 || c[0] != "nota" {
		t.Fatalf("conflicto: %v", c)
	}
	telefono.ResolverConflicto("nota", "version acordada")
	Sincronizar(telefono, servidor)
	if v, _ := servidor.Obtener("nota"); v != "version acordada" {
		t.Fatal("resolución no propagó", v)
	}
	// Borrado sincroniza por tumba
	telefono.Borrar("visita-1")
	Sincronizar(telefono, servidor)
	if _, ok := servidor.Obtener("visita-1"); ok {
		t.Fatal("tumba no propagó")
	}
	if Comparar(Vector{"a": 1}, Vector{"a": 1, "b": 1}) != Antes {
		t.Fatal("comparar vectores")
	}
}
