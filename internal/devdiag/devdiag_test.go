package devdiag

import (
	"strings"
	"testing"
)

func TestIntentLenguajeNatural(t *testing.T) {
	for _, msg := range []string{
		"repara mi celular",
		"mejor mi celular",
		"mejor celular",
		"mejora celular",
		"mejor el celular",
		"arregla celular",
		"celular lento",
		"optimiza mi telefono",
		"hazte cargo del celular",
		"encárgate de mi celular",
		"cuida mi celular",
		"diagnostica mi celular",
		"mi celular está lento",
		"haz mi celular mejor",
		"no quiero comprar celular nuevo",
		"oppo reno 7",
		"mi Reno7 está lento, ¿qué hago?",
		"revisa mi equipo, va mal",
		"¿todavía sirve mi celular o debo cambiar?",
	} {
		if !Intent(msg) {
			t.Fatalf("%q debió activar el diagnóstico local", msg)
		}
	}
	for _, msg := range []string{
		"¿cuánto cuesta el Reno7?",
		"busca un celular nuevo barato",
		"hola chase",
		"limpia la cocina por favor",
		"qué opinas del oppo reno 7",
	} {
		if Intent(msg) {
			t.Fatalf("%q no debió activar el diagnóstico local", msg)
		}
	}
}

func TestReportCelularSano(t *testing.T) {
	s := Snapshot{
		OS: "android", Manufacturer: "OPPO", Model: "CPH2387", OSVersion: "Android 14",
		RAMTotalGB: 8, RAMAvailGB: 3.5,
		StorageTotalGB: 128, StorageFreeGB: 40,
		BatteryPct: 88, BatteryTempC: 31, BatteryState: "Discharging",
		Load1: 1.2, NumCPU: 8,
		BigFolders: []Folder{{Path: "/storage/emulated/0/WhatsApp", GB: 6.5}},
	}
	out := Report(s)
	for _, want := range []string{
		"0 tokens", "OPPO CPH2387", "Android 14", "8 GB",
		"todavía sirve", "no necesitas comprar uno nuevo",
		"WhatsApp", "Borrar caché", "exige técnico", "sin root",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("falta %q en:\n%s", want, out)
		}
	}
}

func TestReportAlmacenamientoAhogado(t *testing.T) {
	s := Snapshot{
		OS: "android", RAMTotalGB: 8, RAMAvailGB: 0.5,
		StorageTotalGB: 128, StorageFreeGB: 3,
		BatteryPct: -1, Load1: -1, NumCPU: 8,
	}
	out := Report(s)
	for _, want := range []string{
		"almacenamiento casi lleno", "10%", "no la pude leer",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("falta %q en:\n%s", want, out)
		}
	}
}

func TestReportSinDatosNoInventa(t *testing.T) {
	out := Report(Snapshot{OS: "android", BatteryPct: -1, Load1: -1})
	if !strings.Contains(out, "no pude leer") {
		t.Fatalf("sin datos debe decir que no pudo leer:\n%s", out)
	}
	if strings.Contains(out, "OPPO") || strings.Contains(out, "128 GB") {
		t.Fatalf("inventó datos:\n%s", out)
	}
}
