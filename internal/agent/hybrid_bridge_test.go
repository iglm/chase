package agent

import "testing"

func TestHybridBridgeValidation(t *testing.T) {
	tool, payload, missing, err := ParseCanonicalExtraction("tool=cuota | monto=18000000, tasa=1.4", []string{"cuota"})
	if err != nil || tool != "cuota" || payload == "" || missing != "" {
		t.Fatalf("%s %s %v", tool, payload, err)
	}
	if _, _, missing, _ = ParseCanonicalExtraction("MISSING=tasa", []string{"cuota"}); missing != "tasa" {
		t.Fatal(missing)
	}
	if _, _, _, err = ParseCanonicalExtraction("tool=shell | cmd=rm", []string{"cuota"}); err == nil {
		t.Fatal("allowlist")
	}
	if _, _, _, err = ParseCanonicalExtraction("claro, calcula tú", []string{"cuota"}); err == nil {
		t.Fatal("formato")
	}
}
