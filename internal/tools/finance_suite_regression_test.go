package tools

import "testing"

// Regression M-220: "partir" contains "tir" and must not be
// hijacked into the TIR/VPN/payback branch.
func TestFinanceSuitePartirNoEsTIR(t *testing.T) {
	if out, ok := RunFinanceSuite("quiero partir la aplicación en dos módulos"); ok {
		t.Fatalf("'partir la aplicación' no debe entrar a finanzas: %q", out)
	}
	if out, ok := TryUniversal("partir la aplicación en dos partes iguales", ""); ok && out != "" {
		// Other universal tools may answer; it must not be finance.
		if len(out) >= 3 && (out[:3] == "TIR" || out[:3] == "VPN") {
			t.Fatalf("respuesta financiera indebida: %q", out)
		}
	}
	// Whole-word triggers still work.
	if _, ok := RunFinanceSuite("calcula tir y vpn al 10% de inversión -50000 y flujos 15000, 20000, 25000"); !ok {
		t.Fatal("tir/vpn como palabras completas deben seguir entrando")
	}
	if _, ok := RunFinanceSuite("payback al 10% de -50000, 15000, 20000, 25000"); !ok {
		t.Fatal("payback como palabra completa debe seguir entrando")
	}
}
