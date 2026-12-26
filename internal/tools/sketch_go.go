package tools

import (
	"hash/fnv"
	"math"
	"math/bits"
	"strings"
	"unicode"
)

const (
	// fnvOffset64 and fnvPrime64 match Go's standard library hash/fnv (FNV-1a 64-bit).
	fnvOffset64 uint64 = 14695981039346656037
	fnvPrime64  uint64 = 1099511628211

	// bloomSaltPrefix domain-separates the second FNV-1a hash used in double hashing.
	bloomSaltPrefix = "\x9e\x37\x79\xb9\x7f\x4a\x7c\x15"
)

// SimHash64 computes a 64-bit Charikar SimHash fingerprint for text using
// FNV-1a 64-bit hashes over Unicode letter/digit tokens (lowercased).
func SimHash64(text string) uint64 {
	tokens := tokenizeSketch(text)
	if len(tokens) == 0 {
		return 0
	}

	var weights [64]int
	h := fnv.New64a()
	for _, tok := range tokens {
		h.Reset()
		_, _ = h.Write([]byte(tok))
		v := h.Sum64()
		for i := 0; i < 64; i++ {
			if (v>>i)&1 == 1 {
				weights[i]++
			} else {
				weights[i]--
			}
		}
	}

	var fp uint64
	for i := 0; i < 64; i++ {
		if weights[i] > 0 {
			fp |= 1 << i
		}
	}
	return fp
}

// HammingDistance64 returns the number of differing bit positions between a and b.
func HammingDistance64(a, b uint64) int {
	return bits.OnesCount64(a ^ b)
}

// NearDuplicate reports whether the SimHash64 fingerprints of a and b are
// within maxDist bits of each other. Returns false if maxDist < 0.
func NearDuplicate(a, b string, maxDist int) bool {
	if maxDist < 0 {
		return false
	}
	return HammingDistance64(SimHash64(a), SimHash64(b)) <= maxDist
}

// BloomFilter is a compact, pure-Go probabilistic set backed by a []uint64
// bitset and FNV-1a Kirsch-Mitzenmacher double hashing.
type BloomFilter struct {
	bits      []uint64
	numBits   uint64
	numHashes uint64
	count     uint64
}

// NewBloomFilter allocates a BloomFilter sized for expectedItems and the
// target false-positive rate fpRate (0 < fpRate < 1).
// Out-of-range inputs are clamped to safe defaults (1 item, 0.01 fpRate).
func NewBloomFilter(expectedItems int, fpRate float64) *BloomFilter {
	n := float64(expectedItems)
	if expectedItems < 1 {
		n = 1
	}
	if fpRate <= 0 || fpRate >= 1 || math.IsNaN(fpRate) {
		fpRate = 0.01
	}

	ln2 := math.Ln2
	m := math.Ceil(-n * math.Log(fpRate) / (ln2 * ln2))
	if m < 1 {
		m = 1
	}
	k := math.Round((m / n) * ln2)
	if k < 1 {
		k = 1
	}

	numBits := uint64(m)
	numWords := (numBits + 63) / 64

	return &BloomFilter{
		bits:      make([]uint64, numWords),
		numBits:   numBits,
		numHashes: uint64(k),
	}
}

// Add inserts item into the Bloom filter.
func (bf *BloomFilter) Add(item string) {
	if bf == nil || bf.numBits == 0 {
		return
	}
	h1, h2 := bloomHashPair(item)
	for i := uint64(0); i < bf.numHashes; i++ {
		idx := (h1 + i*h2) % bf.numBits
		bf.bits[idx>>6] |= 1 << (idx & 63)
	}
	bf.count++
}

// MightContain reports whether item may be a member of the filter.
// False negatives never occur; false positives occur with probability
// approximated by FalsePositiveEstimate.
func (bf *BloomFilter) MightContain(item string) bool {
	if bf == nil || bf.numBits == 0 {
		return false
	}
	h1, h2 := bloomHashPair(item)
	for i := uint64(0); i < bf.numHashes; i++ {
		idx := (h1 + i*h2) % bf.numBits
		if (bf.bits[idx>>6] & (1 << (idx & 63))) == 0 {
			return false
		}
	}
	return true
}

// FalsePositiveEstimate returns the theoretical false-positive probability
// (1 - exp(-k*n/m))^k based on the number of items added so far.
func (bf *BloomFilter) FalsePositiveEstimate() float64 {
	if bf == nil || bf.numBits == 0 || bf.count == 0 {
		return 0
	}
	k := float64(bf.numHashes)
	n := float64(bf.count)
	m := float64(bf.numBits)
	return math.Pow(1-math.Exp(-k*n/m), k)
}

func bloomHashPair(item string) (uint64, uint64) {
	h1 := fnvOffset64
	for i := 0; i < len(item); i++ {
		h1 ^= uint64(item[i])
		h1 *= fnvPrime64
	}

	h2 := fnvOffset64
	for i := 0; i < len(bloomSaltPrefix); i++ {
		h2 ^= uint64(bloomSaltPrefix[i])
		h2 *= fnvPrime64
	}
	for i := 0; i < len(item); i++ {
		h2 ^= uint64(item[i])
		h2 *= fnvPrime64
	}
	if h2 == 0 {
		h2 = 0x9e3779b97f4a7c15
	}
	return h1, h2
}

func tokenizeSketch(text string) []string {
	lower := strings.ToLower(text)
	return strings.FieldsFunc(lower, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}
