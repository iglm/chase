package main

import (
	"reflect"
	"testing"
)

// Termux/Android: the launcher inserted the binary path as argv[1],
// so `chase setup` reached the router as a message starting with
// /data/data/com.termux/... and answered "comando no lo conozco".
func TestNormalizeArgsTermux(t *testing.T) {
	self := "/data/data/com.termux/files/usr/bin/chase"
	cases := []struct {
		in   []string
		want []string
	}{
		{[]string{"chase", self, "setup"}, []string{"chase", "setup"}},
		{[]string{"chase", self}, []string{"chase"}},
		{[]string{"chase", self, "-version"}, []string{"chase", "-version"}},
		{[]string{"chase", "setup"}, []string{"chase", "setup"}},
		{[]string{"chase"}, []string{"chase"}},
		// A user message mentioning a chase path is not argv shift.
		{[]string{"chase", self, "hola"}, []string{"chase", self, "hola"}},
		{[]string{"chase", "cuanto es 2+2"}, []string{"chase", "cuanto es 2+2"}},
	}
	for _, c := range cases {
		got := normalizeArgs(append([]string{}, c.in...), self)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("normalizeArgs(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// APK: [libchase.so -cerebro dir -ledger file desktop] debe abrir el
// desktop, no tratar "desktop" como mensaje (degradado sin modelo).
func TestReorderModeAfterFlagsAPK(t *testing.T) {
	in := []string{"libchase.so", "-cerebro", "/data/cerebro", "-ledger", "/data/ledger.jsonl", "desktop"}
	want := []string{"libchase.so", "desktop", "-cerebro", "/data/cerebro", "-ledger", "/data/ledger.jsonl"}
	if got := reorderModeAfterFlags(append([]string{}, in...)); !reflect.DeepEqual(got, want) {
		t.Errorf("reorder = %q, want %q", got, want)
	}
	msg := []string{"chase", "-cerebro", "/data/cerebro", "hola chase"}
	if got := reorderModeAfterFlags(append([]string{}, msg...)); !reflect.DeepEqual(got, msg) {
		t.Errorf("mensaje movido: %q", got)
	}
}
