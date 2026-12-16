package telemetry

import (
	"path/filepath"
	"testing"
	"time"
)

func TestCorrectionAndThreshold(t *testing.T) {
	if !DetectUserCorrection("no me refería a eso, hablaba de otra cosa") {
		t.Fatal("no detectó")
	}
	if DetectUserCorrection("gracias, eso era") {
		t.Fatal("falso positivo")
	}
	if AdjustedThreshold(70, 3) != 85 || AdjustedThreshold(70, 99) != 92 {
		t.Fatal("umbral")
	}
}
func TestStoreCountsWithoutText(t *testing.T) {
	s := &Store{Path: filepath.Join(t.TempDir(), "fp.json")}
	n, err := s.Record("cuota", time.Now())
	if err != nil || n != 1 || s.Count("cuota") != 1 {
		t.Fatalf("%d %v", n, err)
	}
}
