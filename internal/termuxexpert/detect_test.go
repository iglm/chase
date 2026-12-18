package termuxexpert

import (
	"strings"
	"testing"
)

func TestParsers(t *testing.T) {
	if got := ParseMeminfoRAMGB("MemTotal:        6000000 kB\n"); got != 6 {
		t.Fatalf("ram=%d want 6", got)
	}
	if ParseAndroidMajor("14.0") != 14 || ParseAndroidMajor("") != 0 {
		t.Fatal("android major")
	}
	if BrandFromManufacturer("OPPO") != "oppo" || BrandFromManufacturer("Redmi") != "xiaomi" {
		t.Fatal("brand")
	}
}

func TestVerdictAndDebloat(t *testing.T) {
	ok, _ := Verdict(Measurement{FreeGB: 10, WhatsAppOpenS: 3}, Measurement{FreeGB: 25, WhatsAppOpenS: 1})
	if !ok {
		t.Fatal("mejora medida debe conservar")
	}
	ok, msg := Verdict(Measurement{}, Measurement{})
	if ok || !strings.Contains(msg, "medir primero") {
		t.Fatal("sin medición no hay veredicto")
	}
	batches, refused := DebloatBatches([]string{"a", "b", "c", "d", "e", "f", "WhatsApp", "Banco X"})
	if len(batches) != 2 || len(batches[0]) != 5 || len(refused) != 2 {
		t.Fatalf("batches=%v refused=%v", batches, refused)
	}
	if len(ABPlan("oppo")) < 4 {
		t.Fatal("AB plan")
	}
	d := Doctor(Profile{Brand: "oppo", AndroidMajor: 14, RAMGB: 6, StorageGB: 128, Arch: "arm64"})
	if !strings.Contains(d, "completo") || !strings.Contains(d, "GOMEMLIMIT=512MiB") {
		t.Fatal("doctor reno7: " + d)
	}
}
