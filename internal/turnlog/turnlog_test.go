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

func TestStatsAndPersistence(t *testing.T) {
	p := t.TempDir() + "/traces.jsonl"
	r := NewRing(10, p)
	r.Record(Trace{Route: "r1", TotalMs: 10, CacheHit: true})
	r.Record(Trace{Route: "r2", TotalMs: 20})
	r.Record(Trace{Route: "r3", TotalMs: 100, Error: "boom"})
	st := r.Stats()
	if st.Count != 3 || st.CacheHits != 1 || st.Errors != 1 || st.P50Ms != 20 || st.P95Ms < 20 {
		t.Fatalf("unexpected stats: %+v", st)
	}
	r2 := NewRing(10, p)
	if st2 := r2.Stats(); st2.Count != 3 || st2.Errors != 1 {
		t.Fatalf("expected reload of 3 traces, got %+v", st2)
	}
}
