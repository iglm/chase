package semsearch

// TurboIndex is Chase's pure-Go integration of the technology and
// the house improvements of Lucas Mateo Tabares Franco's own
// turbovec-companion (MIT, iglm/turbovec-companion), which wraps
// upstream turbovec (RyanCodrai/turbovec, MIT) in Python/Rust.
//
// Why a reimplementation instead of linking turbovec itself: Chase
// is one static binary for Windows, macOS, Linux, Android and
// Termux. A Rust/Python native dependency would break that (and
// the APK). What is integrated here is the measured companion
// design, not a claim of upstream's SIMD kernels:
//
//   - IdMap: stable caller-owned string ids, duplicates fail closed.
//   - Scalar quantization at bit_width 4 (default) or 2 only —
//     companion guard for upstream #561/#543/#568 (3 is a worse 4,
//     1 does not exist). 384 dims at 4-bit = 192 bytes/vector
//     instead of 1536 as float32 (8x), at 2-bit = 96 bytes (16x).
//   - Weak-block dims rejected (largest power-of-two divisor < 64,
//     upstream #309 guard): use 256, 384 or 512.
//   - Oversample x4 preselection by packed integer dot, then exact
//     cosine rerank over the dequantized vectors — quantization
//     only preselects, as in the companion (recall@10 0.9667 ->
//     1.0 in its audit sample after rerank).
//   - Allowlist filtering (companion tema/idioma filter), one
//     serialized search per index (upstream #569/#336 guard), and
//     bounded chunk adds (upstream #571 guard).
//   - RecallAtK audit against exact search, so "it works" is a
//     number, not an adjective.
//   - Binary persistence with SHA-256 checksum, fail closed on
//     corruption. Index files are local state, never published.
//
// Honest limit: this is scalar quantization + rerank in stdlib Go,
// not turbovec's product-quantization SIMD search. At Chase's
// personal scale (memory, library, catalogs) the measured win is
// size and 0-token local recall; a corpus of millions would want
// upstream turbovec itself, via the companion, outside the binary.

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"sort"
	"sync"
)

// AddChunkRows bounds one internal add batch (companion #571 guard).
const AddChunkRows = 1024

// ValidateIndexParams applies the companion's upstream guards.
func ValidateIndexParams(dim, bitWidth int) error {
	if bitWidth != 2 && bitWidth != 4 {
		return fmt.Errorf("semsearch: bit_width=%d no soportado: usar 2 o 4 (3 ocupa como 4 con peor recall; 1-bit no existe)", bitWidth)
	}
	if dim <= 0 || dim%8 != 0 {
		return errors.New("semsearch: dim must be a positive multiple of 8")
	}
	if block := dim & -dim; block < 64 {
		return fmt.Errorf("semsearch: dim=%d tiene bloque debil %d (<64): recall cae en datos dispersos/hashing; usar 256, 384 o 512", dim, block)
	}
	return nil
}

// TurboIndex is a packed quantized vector index with stable ids.
type TurboIndex struct {
	mu         sync.Mutex // serialized search (companion guard)
	Dim        int
	BitWidth   int
	Oversample int // preselection multiplier, default 4
	ids        []string
	pos        map[string]int
	packed     []byte // rows of packed codes, rowBytes each
	scales     []float32
	norms      []float64 // dequantized row norms, for exact rerank
}

func (t *TurboIndex) rowBytes() int { return t.Dim * t.BitWidth / 8 }

// NewTurboIndex validates params like the companion does.
func NewTurboIndex(dim, bitWidth int) (*TurboIndex, error) {
	if err := ValidateIndexParams(dim, bitWidth); err != nil {
		return nil, err
	}
	return &TurboIndex{Dim: dim, BitWidth: bitWidth, Oversample: 4, pos: map[string]int{}}, nil
}

// Len reports indexed vectors.
func (t *TurboIndex) Len() int { return len(t.ids) }

// Bytes is the packed index size (codes + scales), vs Float32Bytes.
func (t *TurboIndex) Bytes() int { return len(t.packed) + 4*len(t.scales) }

// Float32Bytes is what the same vectors cost unquantized.
func (t *TurboIndex) Float32Bytes() int { return len(t.ids) * t.Dim * 4 }

func (t *TurboIndex) levels() (lo, hi int) {
	if t.BitWidth == 4 {
		return -8, 7
	}
	return -2, 1
}

// Add inserts vectors under stable ids, in bounded chunks.
// Duplicate or empty ids, wrong dims and non-finite values fail
// closed and add nothing from that chunk.
func (t *TurboIndex) Add(ids []string, vecs [][]float32) error {
	if len(ids) != len(vecs) {
		return errors.New("semsearch: un id por vector")
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	for start := 0; start < len(ids); start += AddChunkRows {
		end := start + AddChunkRows
		if end > len(ids) {
			end = len(ids)
		}
		seen := map[string]bool{}
		for i := start; i < end; i++ {
			if ids[i] == "" || seen[ids[i]] {
				return errors.New("semsearch: duplicate or empty doc id, fail closed")
			}
			if _, dup := t.pos[ids[i]]; dup {
				return errors.New("semsearch: duplicate or empty doc id, fail closed")
			}
			seen[ids[i]] = true
			if len(vecs[i]) != t.Dim {
				return errors.New("semsearch: vector con dim distinta")
			}
			for _, x := range vecs[i] {
				if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) {
					return errors.New("semsearch: vector no finito, fail closed")
				}
			}
		}
		for i := start; i < end; i++ {
			t.addOne(ids[i], vecs[i])
		}
	}
	return nil
}

func (t *TurboIndex) addOne(id string, v []float32) {
	lo, hi := t.levels()
	maxAbs := float32(0)
	for _, x := range v {
		if a := float32(math.Abs(float64(x))); a > maxAbs {
			maxAbs = a
		}
	}
	scale := maxAbs / float32(hi)
	if scale == 0 {
		scale = 1 // zero vector: codes all zero, norm 0, never matches
	}
	row := make([]byte, t.rowBytes())
	var norm float64
	for j, x := range v {
		code := int(math.Round(float64(x / scale)))
		if code < lo {
			code = lo
		}
		if code > hi {
			code = hi
		}
		dq := float64(code) * float64(scale)
		norm += dq * dq
		u := uint(code - lo) // 0..15 (4-bit) or 0..3 (2-bit)
		if t.BitWidth == 4 {
			if j%2 == 0 {
				row[j/2] |= byte(u << 4)
			} else {
				row[j/2] |= byte(u)
			}
		} else {
			row[j/4] |= byte(u << (6 - 2*(j%4)))
		}
	}
	t.pos[id] = len(t.ids)
	t.ids = append(t.ids, id)
	t.packed = append(t.packed, row...)
	t.scales = append(t.scales, scale)
	t.norms = append(t.norms, math.Sqrt(norm))
}

func (t *TurboIndex) codeAt(row, j int) int {
	lo, _ := t.levels()
	b := t.packed[row*t.rowBytes():]
	var u uint
	if t.BitWidth == 4 {
		if j%2 == 0 {
			u = uint(b[j/2] >> 4)
		} else {
			u = uint(b[j/2] & 0x0f)
		}
	} else {
		u = uint(b[j/4]>>(6-2*(j%4))) & 0x03
	}
	return int(u) + lo
}

// TurboHit is one reranked result.
type TurboHit struct {
	ID    string
	Score float64 // exact cosine over dequantized vector
	Rank  int
}

// Search preselects Oversample*k candidates by packed dot, then
// reranks by exact dequantized cosine. allowlist, when non-nil,
// restricts to those ids (companion tema/idioma filter). k<=0
// returns nothing; a zero query matches nothing.
func (t *TurboIndex) Search(query []float32, k int, allowlist map[string]bool) ([]TurboHit, error) {
	if k <= 0 || len(t.ids) == 0 {
		return nil, nil
	}
	if len(query) != t.Dim {
		return nil, errors.New("semsearch: query con dim distinta")
	}
	var qNorm float64
	for _, x := range query {
		if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) {
			return nil, errors.New("semsearch: query no finita, fail closed")
		}
		qNorm += float64(x) * float64(x)
	}
	if qNorm == 0 {
		return nil, nil
	}
	qNorm = math.Sqrt(qNorm)

	t.mu.Lock()
	defer t.mu.Unlock()
	type cand struct {
		row    int
		approx float64
	}
	var cands []cand
	for row, id := range t.ids {
		if allowlist != nil && !allowlist[id] {
			continue
		}
		if t.norms[row] == 0 {
			continue
		}
		var dot float64
		scale := float64(t.scales[row])
		for j := 0; j < t.Dim; j++ {
			dot += float64(query[j]) * float64(t.codeAt(row, j)) * scale
		}
		cands = append(cands, cand{row, dot})
	}
	sort.SliceStable(cands, func(i, j int) bool { return cands[i].approx > cands[j].approx })
	over := t.Oversample
	if over <= 0 {
		over = 4
	}
	if n := k * over; n < len(cands) {
		cands = cands[:n]
	}
	hits := make([]TurboHit, 0, len(cands))
	for _, c := range cands {
		// Exact rerank: cosine, not raw dot — row norms differ
		// after quantization and must not reward long vectors.
		score := c.approx / (qNorm * t.norms[c.row])
		hits = append(hits, TurboHit{ID: t.ids[c.row], Score: score})
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].Score > hits[j].Score })
	if k < len(hits) {
		hits = hits[:k]
	}
	for i := range hits {
		hits[i].Rank = i + 1
	}
	return hits, nil
}

// RecallAtK audits the quantized index against exact cosine search
// over the original vectors: fraction of the exact top-k that the
// index returns. This is the companion's recall audit, in-process.
func (t *TurboIndex) RecallAtK(query []float32, exactIDs []string, exactVecs [][]float32, k int) (float64, error) {
	if k <= 0 || len(exactIDs) == 0 {
		return 0, errors.New("semsearch: recall necesita k>0 y vectores exactos")
	}
	type scored struct {
		id string
		s  float64
	}
	var all []scored
	for i, id := range exactIDs {
		all = append(all, scored{id, Cosine(query, exactVecs[i])})
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].s > all[j].s })
	if k < len(all) {
		all = all[:k]
	}
	want := map[string]bool{}
	for _, a := range all {
		want[a.id] = true
	}
	hits, err := t.Search(query, k, nil)
	if err != nil {
		return 0, err
	}
	found := 0
	for _, h := range hits {
		if want[h.ID] {
			found++
		}
	}
	return float64(found) / float64(len(all)), nil
}

const turboMagic = "CHASETV1\n"

// MarshalBinary persists the packed index with a SHA-256 checksum.
// Local state only: private corpora indexes never leave the machine.
func (t *TurboIndex) MarshalBinary() ([]byte, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	var buf bytes.Buffer
	buf.WriteString(turboMagic)
	_ = binary.Write(&buf, binary.LittleEndian, int32(t.Dim))
	_ = binary.Write(&buf, binary.LittleEndian, int32(t.BitWidth))
	_ = binary.Write(&buf, binary.LittleEndian, int32(len(t.ids)))
	for _, id := range t.ids {
		_ = binary.Write(&buf, binary.LittleEndian, int32(len(id)))
		buf.WriteString(id)
	}
	for _, s := range t.scales {
		_ = binary.Write(&buf, binary.LittleEndian, math.Float32bits(s))
	}
	buf.Write(t.packed)
	sum := sha256.Sum256(buf.Bytes())
	buf.Write(sum[:])
	return buf.Bytes(), nil
}

// UnmarshalTurboIndex restores a marshaled index, fail closed on
// any corruption, truncation or parameter violation.
func UnmarshalTurboIndex(data []byte) (*TurboIndex, error) {
	if len(data) < len(turboMagic)+12+sha256.Size {
		return nil, errors.New("semsearch: indice turbovec truncado")
	}
	body, sum := data[:len(data)-sha256.Size], data[len(data)-sha256.Size:]
	if got := sha256.Sum256(body); !bytes.Equal(got[:], sum) {
		return nil, errors.New("semsearch: indice turbovec corrupto (checksum), fail closed")
	}
	r := bytes.NewReader(body)
	magic := make([]byte, len(turboMagic))
	if _, err := r.Read(magic); err != nil || string(magic) != turboMagic {
		return nil, errors.New("semsearch: indice turbovec ajeno")
	}
	var dim, bits, n int32
	for _, p := range []*int32{&dim, &bits, &n} {
		if err := binary.Read(r, binary.LittleEndian, p); err != nil {
			return nil, errors.New("semsearch: indice turbovec truncado")
		}
	}
	if n < 0 || n > 10_000_000 {
		return nil, errors.New("semsearch: indice turbovec con conteo invalido")
	}
	t, err := NewTurboIndex(int(dim), int(bits))
	if err != nil {
		return nil, err
	}
	for i := int32(0); i < n; i++ {
		var ln int32
		if err := binary.Read(r, binary.LittleEndian, &ln); err != nil || ln <= 0 || ln > 4096 {
			return nil, errors.New("semsearch: indice turbovec con id invalido")
		}
		id := make([]byte, ln)
		if _, err := r.Read(id); err != nil {
			return nil, errors.New("semsearch: indice turbovec truncado")
		}
		if _, dup := t.pos[string(id)]; dup {
			return nil, errors.New("semsearch: indice turbovec con id duplicado")
		}
		t.pos[string(id)] = len(t.ids)
		t.ids = append(t.ids, string(id))
	}
	for i := int32(0); i < n; i++ {
		var bits32 uint32
		if err := binary.Read(r, binary.LittleEndian, &bits32); err != nil {
			return nil, errors.New("semsearch: indice turbovec truncado")
		}
		t.scales = append(t.scales, math.Float32frombits(bits32))
	}
	t.packed = make([]byte, int(n)*t.rowBytes())
	if _, err := r.Read(t.packed); err != nil {
		return nil, errors.New("semsearch: indice turbovec truncado")
	}
	if r.Len() != 0 {
		return nil, errors.New("semsearch: indice turbovec con bytes de mas")
	}
	t.norms = make([]float64, n)
	for row := range t.ids {
		var norm float64
		for j := 0; j < t.Dim; j++ {
			dq := float64(t.codeAt(row, j)) * float64(t.scales[row])
			norm += dq * dq
		}
		t.norms[row] = math.Sqrt(norm)
	}
	return t, nil
}
