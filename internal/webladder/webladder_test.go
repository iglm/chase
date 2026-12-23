package webladder

import "testing"

func TestXKitSolo(t *testing.T) {
	if p := Plan(true, true); len(p) != 1 || p[0] != XKit {
		t.Fatal(p)
	}
	if p := Plan(false, true); len(p) != 3 || p[1] != Lightpanda {
		t.Fatal(p)
	}
}
