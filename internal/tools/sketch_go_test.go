package tools

import (
	"fmt"
	"hash/fnv"
	"math"
	"testing"
)

func TestSketchGoSimHash64Basic(t *testing.T) {
	if got := SimHash64(""); got != 0 {
		t.Fatalf("expected 0 for empty string, got %#x", got)
	}
	if got := SimHash64("   --- !!! ... "); got != 0 {
		t.Fatalf("expected 0 for punctuation-only string, got %#x", got)
	}

	s1 := "El rápido zorro marrón salta sobre el perro perezoso"
	s2 := "el rápido zorro marrón, salta sobre el perro perezoso!"
	h1 := SimHash64(s1)
	h2 := SimHash64(s2)
	if h1 == 0 {
		t.Fatal("expected non-zero fingerprint for non-empty text")
	}
	if h1 != h2 {
		t.Fatalf("expected case/punctuation invariance: %#x != %#x", h1, h2)
	}
	if d := HammingDistance64(h1, h2); d != 0 {
		t.Fatalf("expected distance 0 for equivalent texts, got %d", d)
	}
}

func TestSketchGoSimHash64DeterminismAndUnicode(t *testing.T) {
	text := "Agricultura sostenible en café y cacao 2026 日本語"
	first := SimHash64(text)
	for i := 0; i < 5; i++ {
		if got := SimHash64(text); got != first {
			t.Fatalf("SimHash64 not deterministic: iteration %d got %#x want %#x", i, got, first)
		}
	}
}

func TestSketchGoHammingDistance64(t *testing.T) {
	cases := []struct {
		name string
		a, b uint64
		want int
	}{
		{"both zero", 0, 0, 0},
		{"identical", 0xdeadbeefcafebabe, 0xdeadbeefcafebabe, 0},
		{"all flipped", 0, math.MaxUint64, 64},
		{"single bit lsb", 0, 1, 1},
		{"single bit msb", 0, 1 << 63, 1},
		{"alternating", 0xaaaaaaaaaaaaaaaa, 0x5555555555555555, 64},
		{"known nibble", 0b1101, 0b0111, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := HammingDistance64(tc.a, tc.b); got != tc.want {
				t.Fatalf("HammingDistance64(%#x, %#x) = %d, want %d", tc.a, tc.b, got, tc.want)
			}
			if got := HammingDistance64(tc.b, tc.a); got != tc.want {
				t.Fatalf("symmetry failed: HammingDistance64(%#x, %#x) = %d, want %d", tc.b, tc.a, got, tc.want)
			}
		})
	}
}

func TestSketchGoNearDuplicate(t *testing.T) {
	base := "the quick brown fox jumps over the lazy dog near the quiet river bank every single morning"
	near := "the quick brown fox jumps over the lazy dog near the quiet river bank every single evening"
	diff := "quantum chromodynamics lattice gauge theory renormalization perturbation integral operator spectrum"

	distNear := HammingDistance64(SimHash64(base), SimHash64(near))
	distDiff := HammingDistance64(SimHash64(base), SimHash64(diff))

	if distNear >= distDiff {
		t.Fatalf("expected near-duplicate distance (%d) < unrelated distance (%d)", distNear, distDiff)
	}
	if NearDuplicate(base, base, -1) {
		t.Fatal("expected false for negative maxDist")
	}
	if !NearDuplicate(base, base, 0) {
		t.Fatal("expected identical strings to be near-duplicates with maxDist=0")
	}
	if !NearDuplicate(base, near, distNear) {
		t.Fatalf("expected true at exact boundary maxDist=%d", distNear)
	}
	if distNear > 0 && NearDuplicate(base, near, distNear-1) {
		t.Fatalf("expected false below boundary maxDist=%d", distNear-1)
	}
}

func TestSketchGoBloomFilterBasicAndNoFalseNegatives(t *testing.T) {
	const n = 10000
	const targetFP = 0.01
	bf := NewBloomFilter(n, targetFP)

	if bf.FalsePositiveEstimate() != 0 {
		t.Fatalf("expected 0 FP estimate for empty filter, got %f", bf.FalsePositiveEstimate())
	}
	if bf.MightContain("missing-item") {
		t.Fatal("empty BloomFilter must not report membership")
	}

	for i := 0; i < n; i++ {
		bf.Add(fmt.Sprintf("item-%d", i))
	}

	for i := 0; i < n; i++ {
		key := fmt.Sprintf("item-%d", i)
		if !bf.MightContain(key) {
			t.Fatalf("false negative detected for %q", key)
		}
	}

	fpEstimate := bf.FalsePositiveEstimate()
	if fpEstimate <= 0 || fpEstimate > targetFP*2 {
		t.Fatalf("unexpected FP estimate at capacity: got %f (target %f)", fpEstimate, targetFP)
	}

	const probes = 10000
	falsePositives := 0
	for i := 0; i < probes; i++ {
		if bf.MightContain(fmt.Sprintf("unseen-%d", i)) {
			falsePositives++
		}
	}
	observedFP := float64(falsePositives) / float64(probes)
	if observedFP > 0.025 {
		t.Fatalf("observed false-positive rate too high: %f (target %f, estimate %f)", observedFP, targetFP, fpEstimate)
	}
}

func TestSketchGoBloomFilterMonotonicEstimate(t *testing.T) {
	bf := NewBloomFilter(1000, 0.01)
	prev := bf.FalsePositiveEstimate()
	for i := 1; i <= 500; i++ {
		bf.Add(fmt.Sprintf("k-%d", i))
		if i%100 == 0 {
			cur := bf.FalsePositiveEstimate()
			if cur <= prev {
				t.Fatalf("expected FP estimate to increase monotonically: prev=%f cur=%f at i=%d", prev, cur, i)
			}
			prev = cur
		}
	}
}

func TestSketchGoBloomFilterEdgeCasesAndNilSafety(t *testing.T) {
	var nilBF *BloomFilter
	nilBF.Add("x") // must not panic
	if nilBF.MightContain("x") {
		t.Fatal("nil BloomFilter must return false for MightContain")
	}
	if nilBF.FalsePositiveEstimate() != 0 {
		t.Fatal("nil BloomFilter must return 0 for FalsePositiveEstimate")
	}

	cases := []struct {
		name string
		n    int
		fp   float64
	}{
		{"zero items", 0, 0.01},
		{"negative items", -50, 0.05},
		{"zero fp", 100, 0},
		{"negative fp", 100, -0.2},
		{"one fp", 100, 1.0},
		{"gt one fp", 100, 2.5},
		{"nan fp", 100, math.NaN()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bf := NewBloomFilter(tc.n, tc.fp)
			if bf.numBits == 0 || bf.numHashes == 0 {
				t.Fatalf("invalid sizing: numBits=%d numHashes=%d", bf.numBits, bf.numHashes)
			}
			bf.Add("alpha")
			if !bf.MightContain("alpha") {
				t.Fatal("added item must be found")
			}
		})
	}
}

func TestSketchGoBloomHashMatchesStdlibFNV1a(t *testing.T) {
	item := "iglm/chase-sketch-test"
	h1, h2 := bloomHashPair(item)

	std := fnv.New64a()
	_, _ = std.Write([]byte(item))
	want1 := std.Sum64()

	std.Reset()
	_, _ = std.Write([]byte(bloomSaltPrefix))
	_, _ = std.Write([]byte(item))
	want2 := std.Sum64()

	if h1 != want1 {
		t.Fatalf("h1 mismatch: got %#x, want %#x", h1, want1)
	}
	if h2 != want2 {
		t.Fatalf("h2 mismatch: got %#x, want %#x", h2, want2)
	}
}
