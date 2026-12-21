package ipredes

import (
	"net/netip"
	"testing"
)

// Valores del oráculo ipaddress de Python 3.12 (ver oraculo.py en la raíz).
func TestParidadIpaddress(t *testing.T) {
	casos := []struct {
		red, num, primera, ultima, mascara string
	}{
		{"192.168.1.0/24", "256", "192.168.1.0", "192.168.1.255", "255.255.255.0"},
		{"10.0.0.0/8", "16777216", "10.0.0.0", "10.255.255.255", "255.0.0.0"},
		{"172.16.0.0/12", "1048576", "172.16.0.0", "172.31.255.255", "255.240.0.0"},
		{"2001:db8::/32", "79228162514264337593543950336", "2001:db8::", "2001:db8:ffff:ffff:ffff:ffff:ffff:ffff", "ffff:ffff::"},
		{"192.168.1.7/32", "1", "192.168.1.7", "192.168.1.7", "255.255.255.255"},
		{"0.0.0.0/0", "4294967296", "0.0.0.0", "255.255.255.255", "0.0.0.0"},
	}
	for _, c := range casos {
		r, err := AnalizarRed(c.red)
		if err != nil {
			t.Fatal(err)
		}
		if NumDirecciones(r).String() != c.num || Primera(r).String() != c.primera ||
			Ultima(r).String() != c.ultima || Mascara(r) != c.mascara {
			t.Errorf("%s: %s %s %s %s", c.red, NumDirecciones(r), Primera(r), Ultima(r), Mascara(r))
		}
	}
	r, _ := AnalizarRed("192.168.1.0/24")
	subs, err := Subredes(r, 26, 100)
	if err != nil {
		t.Fatal(err)
	}
	esperadas := []string{"192.168.1.0/26", "192.168.1.64/26", "192.168.1.128/26", "192.168.1.192/26"}
	for i, s := range subs {
		if s.String() != esperadas[i] {
			t.Errorf("subred %d = %s", i, s)
		}
	}
	a, _ := AnalizarRed("192.168.1.128/25")
	b, _ := AnalizarRed("192.168.1.0/25")
	if !Solapa(r, a) || Solapa(a, b) {
		t.Error("solapa")
	}
	if !Contiene(r, netip.MustParseAddr("192.168.1.50")) || Contiene(r, netip.MustParseAddr("192.168.2.1")) {
		t.Error("contiene")
	}
	// Clasificación que coincide con ipaddress.
	if EsPrivada(netip.MustParseAddr("192.168.1.1")) != true ||
		EsGlobal(netip.MustParseAddr("8.8.8.8")) != true ||
		EsLoopback(netip.MustParseAddr("::1")) != true ||
		EsEnlaceLocal(netip.MustParseAddr("fe80::1")) != true ||
		EsMulticast(netip.MustParseAddr("224.0.0.1")) != true ||
		EsPrivada(netip.MustParseAddr("100.64.1.1")) != false {
		t.Error("clasificación")
	}
}

func TestAnfitriones(t *testing.T) {
	r, _ := AnalizarRed("192.168.1.0/30")
	hosts, err := Anfitriones(r, 10)
	if err != nil || len(hosts) != 2 || hosts[0].String() != "192.168.1.1" {
		t.Fatalf("%v %v", hosts, err)
	}
	grande, _ := AnalizarRed("10.0.0.0/8")
	if _, err := Anfitriones(grande, 1000); err == nil {
		t.Error("debió negarse a enumerar un /8")
	}
	// AnalizarRed enmascara como strict=False.
	r2, _ := AnalizarRed("192.168.1.7/24")
	if r2.String() != "192.168.1.0/24" {
		t.Error(r2)
	}
}
