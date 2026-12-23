package memoryledger

import "testing"

func TestAprobacionYRollback(t *testing.T) {
	var l Ledger
	id := l.Propose("prefiere café sin azúcar", "usuario")
	if len(l.Active()) != 0 {
		t.Fatal("propuesta no aprobada activa")
	}
	l.Approve(id)
	if len(l.Active()) != 1 || !l.Forget(id) || len(l.Active()) != 0 {
		t.Fatal("rollback falló")
	}
}
