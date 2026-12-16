package swapadv

import "testing"

func TestAssess(t *testing.T) {
	if Assess(Input{GOOS: "linux", RAMMB: 2048}).Needed {
		t.Fatal("sin modelo local no debe recomendar swap")
	}
	if Assess(Input{GOOS: "linux", RAMMB: 8192, ModelMB: 1888}).Needed {
		t.Fatal("modelo que cabe no necesita swap")
	}
	v := Assess(Input{GOOS: "linux", RAMMB: 2048, ModelMB: 3596, FS: "exfat", FreeUSBMB: 8192})
	if !v.Needed || v.RecommendedMB != 2060 || len(v.Warnings) == 0 {
		t.Fatalf("emergencia mal evaluada: %+v", v)
	}
}
func TestLinuxPlan(t *testing.T) {
	if _, err := LinuxPlan("/media/usb/swapfile", 1024, "exfat"); err == nil {
		t.Fatal("exfat debe rechazarse")
	}
	p, err := LinuxPlan("/media/usb/swapfile", 1024, "ext4")
	if err != nil || len(p) != 7 {
		t.Fatalf("plan ext4: %v %v", p, err)
	}
	if _, err := LinuxPlan("../swapfile", 1024, "ext4"); err == nil {
		t.Fatal("ruta relativa debe rechazarse")
	}
}
