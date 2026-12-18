package platformexpert

import (
	"strings"
	"testing"
)

func TestAdaptersAllPlatforms(t *testing.T) {
	for _, p := range Platforms() {
		a := AdapterFor(p)
		if a.Platform != p || a.Install == "" || a.Friction == "" || a.FirstSuccess == "" {
			t.Fatalf("adaptador incompleto %s: %+v", p, a)
		}
	}
	if AdapterFor("plan9").Platform != Generic {
		t.Fatal("desconocida debe ser genérica declarada")
	}
}

func TestNormalizeAndLimits(t *testing.T) {
	cases := map[string]string{"darwin": MacOS, "Windows 11": Windows, "termux": Termux, "ChaseOS": ChaseOS, "android": Android, "linux": Linux}
	for in, want := range cases {
		if got := Normalize(in); got != want {
			t.Fatalf("Normalize(%q)=%s want %s", in, got, want)
		}
	}
	if mem, _ := LimitsFor(6); mem != 512 {
		t.Fatalf("6GB mem=%d want 512", mem)
	}
	if mem, _ := LimitsFor(0); mem != 0 {
		t.Fatal("RAM no leída no inventa tope")
	}
	d := Doctor(Windows, 8, "amd64")
	if !strings.Contains(d, "SmartScreen") || !strings.Contains(d, "Capa cero") {
		t.Fatal("doctor windows sin fricción honesta")
	}
}
