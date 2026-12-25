package turnlog

import "testing"

func TestRingOrderAndLimit(t *testing.T) {
	r := NewRing(3, "")
	r.Record(Trace{Route: "a", TotalMs: 1})
	r.Record(Trace{Route: "b", TotalMs: 2})
	r.Record(Trace{Route: "c", TotalMs: 3})
	r.Record(Trace{Route: "d", TotalMs: 4})
	got := r.List(2)
	if len(got) != 2 || got[0].Route != "d" || got[1].Route != "c" {
		t.Fatalf("unexpected order: %+v", got)
	}
	all := r.List(0)
	if len(all) != 3 || all[2].Route != "b" {
		t.Fatalf("ring wrap wrong: %+v", all)
	}
}
