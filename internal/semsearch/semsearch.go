// Package semsearch harvests, in pure Go (standard library only), the
// ideas proven in Lucas Mateo Tabares Franco's own MIT companions
// (iglm/turbovec-companion, iglm/muse-xkit-companion,
// iglm/facebook-companion, iglm/gembridge-companion-go,
// iglm/lectura-web-universal and the public cerebro-muse method) for
// Chase's local NotebookLM / data work:
//
//   - turbovec-companion: deterministic ES/EN hashing embeddings
//     (unigrams+bigrams, accent folding, stopwords; no model, no
//     service, 0 tokens), one index per corpus never mixed, privacy
//     as a property of the corpus (a private corpus refuses a
//     non-local embedder, fail closed), secret-looking chunks
//     rejected at ingest, PII columns never embedded, and hybrid
//     reciprocal-rank fusion (RRF) of two rankings — measured there
//     at P@10 0.5043 vs 0.3814/0.3643 for either side alone.
//   - xkit/facebook/lectura companions: already fused via
//     internal/web (lectura-web-universal) and internal/social
//     (official APIs only); nothing cookie-based is copied here.
//   - gembridge-companion-go / cerebro: producer != verifier,
//     evidence before "done", bounded quotas, fail closed. Those are
//     process rules, applied by tests + docs, not by new code here.
//
// Deliberately NOT copied: turbovec itself (Rust/Python, MIT, but a
// native dependency that would break Chase's single static binary),
// fastembed/ONNX model downloads (size, supply chain), and any
// logged-in scraping. A real local embedder can later implement
// Embedder behind the same privacy guard.
package semsearch

import (
	"errors"
	"hash/fnv"
	"math"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// Embedder turns texts into L2-normalized vectors. Local reports
// whether inference stays on this machine; private corpora refuse
// non-local embedders.
type Embedder interface {
	Name() string
	Local() bool
	Dim() int
	Embed(texts []string) ([][]float32, error)
}

var stop = map[string]bool{}

func init() {
	for _, w := range strings.Fields("de la el en y a los del las un una unos unas con por para que es se su al lo como mas pero sus le ya o este si porque esta entre cuando muy sin sobre tambien me hasta hay donde quien desde todo nos durante uno les ni contra otros ese eso ante ellos esto mi antes algunos algo nosotros the of and in to is for on with as by an be are from or at this that it its into using use used based between under over after before during") {
		stop[w] = true
	}
}

// Fold lowercases and strips accents (á->a, ñ->n) for ES/EN matching.
func Fold(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch r {
		case 'á', 'à', 'ä', 'â':
			r = 'a'
		case 'é', 'è', 'ë', 'ê':
			r = 'e'
		case 'í', 'ì', 'ï', 'î':
			r = 'i'
		case 'ó', 'ò', 'ö', 'ô':
			r = 'o'
		case 'ú', 'ù', 'ü', 'û':
			r = 'u'
		case 'ñ':
			r = 'n'
		case 'ç':
			r = 'c'
		}
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// Tokens returns folded alphanumeric tokens minus ES/EN stopwords.
func Tokens(s string) []string {
	var out []string
	for _, t := range strings.FieldsFunc(Fold(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		if len(t) >= 2 && !stop[t] {
			out = append(out, t)
		}
	}
	return out
}

// Hashing is the deterministic baseline embedder: signed feature
// hashing of unigrams+bigrams. Lexical, not semantic — it rewards
// entity/proper-name matches, which is exactly why it pairs with a
// semantic side (or BM25) under RRF instead of replacing it.
type Hashing struct{ Dimension int }

func (h Hashing) Name() string { return "hashing-es-en-v2-conceptos" }
func (h Hashing) Local() bool  { return true }
func (h Hashing) Dim() int {
	if h.Dimension <= 0 {
		return 384
	}
	return h.Dimension
}
func (h Hashing) Embed(texts []string) ([][]float32, error) {
	dim := h.Dim()
	if dim%8 != 0 {
		return nil, errors.New("semsearch: dim must be a positive multiple of 8")
	}
	out := make([][]float32, len(texts))
	for i, text := range texts {
		v := make([]float64, dim)
		toks := Tokens(text)
		feats := append([]string{}, toks...)
		for j := 0; j+1 < len(toks); j++ {
			feats = append(feats, toks[j]+"_"+toks[j+1])
		}
		// Concept + light-stem features: the semantic side. A query
		// for "abonado" must find a chapter that only says
		// "fertilización", and "fertilizantes" must meet
		// "fertilización" — BM25 alone misses both. Concepts weigh
		// double (appended twice); stems are a 6-rune prefix, only
		// a hashing-side hint, never a citation or a claim.
		seenConcept := map[string]bool{}
		for _, t := range toks {
			if c, ok := conceptOf[t]; ok && !seenConcept[c] {
				seenConcept[c] = true
				feats = append(feats, "concept:"+c, "concept:"+c)
			}
			if r := []rune(t); len(r) >= 7 {
				feats = append(feats, "stem:"+string(r[:6]))
			}
		}
		for _, f := range feats {
			hh := fnv.New64a()
			_, _ = hh.Write([]byte(f))
			sum := hh.Sum64()
			sign := 1.0
			if sum>>32&1 == 1 {
				sign = -1
			}
			v[sum%uint64(dim)] += sign
		}
		var norm float64
		for _, x := range v {
			norm += x * x
		}
		norm = math.Sqrt(norm)
		row := make([]float32, dim)
		if norm > 0 {
			for j, x := range v {
				row[j] = float32(x / norm)
			}
		}
		out[i] = row
	}
	return out, nil
}

// Cosine of two same-length vectors; 0 on mismatch/zero (fail soft
// for ranking, never NaN into a sort).
func Cosine(a, b []float32) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
		na += float64(a[i]) * float64(a[i])
		nb += float64(b[i]) * float64(b[i])
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}

var secretRe = regexp.MustCompile(`(?i)(ghp_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}|sk-[A-Za-z0-9]{20,}|AKIA[0-9A-Z]{16}|AIza[0-9A-Za-z_-]{35}|xox[baprs]-[0-9A-Za-z-]{10,}|-----BEGIN [A-Z ]*PRIVATE KEY-----|bearer\s+[A-Za-z0-9._-]{16,}|://[^/\s:@]+:[^/\s:@]+@|(?:api[_-]?key|token|password|contrasena|secret)\s*[:=]\s*\S{8,})`)

// LooksSecret reports whether a chunk must be rejected at ingest.
func LooksSecret(s string) bool { return secretRe.MatchString(Fold(s)) }

var piiColRe = regexp.MustCompile(`(?i)nombre|apellido|caficultor|propietario|titular|representante|documento|cedula|nit|rut|telefono|celular|whatsapp|correo|email|direccion`)

// IsPIIColumn reports whether a tabular column is never embedded.
func IsPIIColumn(name string) bool { return piiColRe.MatchString(Fold(name)) }

// Doc is one chunk with its citation metadata (sidecar idea).
type Doc struct {
	ID     string // stable, caller-owned (e.g. corpus|source|chunk hash)
	Source string
	Title  string
	Text   string
}

// Corpus is one index, never mixed with another. Privacy is a
// property of the corpus: "privado" refuses non-local embedders and
// must never be packaged for publication by callers.
type Corpus struct {
	Name     string
	Privacy  string // "publico" | "privado"
	Docs     []Doc
	vecs     [][]float32
	emb      Embedder
	Rejected int // secret-looking chunks refused at ingest
}

// NewCorpus validates privacy, dedupes IDs (fail closed), rejects
// secret-looking chunks (counted, not fatal) and embeds the rest.
func NewCorpus(name, privacy string, docs []Doc, emb Embedder) (*Corpus, error) {
	if privacy != "publico" && privacy != "privado" {
		return nil, errors.New("semsearch: privacy must be publico|privado")
	}
	if emb == nil {
		emb = Hashing{}
	}
	if privacy == "privado" && !emb.Local() {
		return nil, errors.New("semsearch: corpus privado: embedder externo prohibido, fail closed")
	}
	c := &Corpus{Name: name, Privacy: privacy, emb: emb}
	seen := map[string]bool{}
	var texts []string
	for _, d := range docs {
		if d.ID == "" || seen[d.ID] {
			return nil, errors.New("semsearch: duplicate or empty doc id, fail closed")
		}
		seen[d.ID] = true
		if LooksSecret(d.Text) {
			c.Rejected++
			continue
		}
		c.Docs = append(c.Docs, d)
		texts = append(texts, d.Title+" "+d.Text)
	}
	if len(c.Docs) == 0 {
		return nil, errors.New("semsearch: corpus sin documentos")
	}
	vecs, err := emb.Embed(texts)
	if err != nil {
		return nil, err
	}
	if len(vecs) != len(c.Docs) {
		return nil, errors.New("semsearch: embedder devolvio otro conteo")
	}
	for _, v := range vecs {
		if len(v) != emb.Dim() {
			return nil, errors.New("semsearch: vector con dim distinta")
		}
		for _, x := range v {
			if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) {
				return nil, errors.New("semsearch: vector no finito, fail closed")
			}
		}
	}
	c.vecs = vecs
	return c, nil
}

// Hit is one ranked result with its citation metadata.
type Hit struct {
	Doc   Doc
	Score float64
	Rank  int // 1-based within this ranking
}

// Search returns the top-k by cosine (exact; corpora here are
// personal-scale, so no quantization error to rerank away).
func (c *Corpus) Search(query string, k int) ([]Hit, error) {
	if k <= 0 {
		return nil, nil
	}
	q, err := c.emb.Embed([]string{query})
	if err != nil || len(q) != 1 {
		return nil, err
	}
	hits := make([]Hit, len(c.Docs))
	for i, d := range c.Docs {
		hits[i] = Hit{Doc: d, Score: Cosine(q[0], c.vecs[i])}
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

// RRFFuse merges rankings (lists of doc IDs, best first) by weighted
// reciprocal-rank fusion, k=60 default. A system votes once per doc;
// ties keep first-seen order. This is the hybrid fix measured in
// turbovec-companion: fuse BM25/hashing with a semantic ranking
// instead of trusting either alone.
func RRFFuse(rankings [][]string, weights []float64, k int) ([]string, error) {
	if len(rankings) == 0 {
		return nil, errors.New("semsearch: sin rankings")
	}
	if k <= 0 {
		k = 60
	}
	if weights == nil {
		weights = make([]float64, len(rankings))
		for i := range weights {
			weights[i] = 1
		}
	}
	if len(weights) != len(rankings) {
		return nil, errors.New("semsearch: un peso por sistema")
	}
	scores := map[string]float64{}
	var order []string
	for s, ranking := range rankings {
		w := weights[s]
		if w <= 0 || math.IsNaN(w) || math.IsInf(w, 0) {
			return nil, errors.New("semsearch: peso debe ser positivo y finito")
		}
		seen := map[string]bool{}
		for rank, id := range ranking {
			if seen[id] {
				continue
			}
			seen[id] = true
			if _, ok := scores[id]; !ok {
				order = append(order, id)
			}
			scores[id] += w / float64(k+rank+1)
		}
	}
	sort.SliceStable(order, func(i, j int) bool { return scores[order[i]] > scores[order[j]] })
	return order, nil
}

// conceptOf maps ES/EN surface words to one concept feature. It is a
// small curated table (agro + daily life, Chase's actual corpora),
// not a thesaurus and not a neural embedding: deterministic, local,
// 0 tokens, and honest about its limits in the docs.
var conceptOf = func() map[string]string {
	groups := map[string][]string{
		"fertilizacion": {"fertilizacion", "fertilizante", "fertilizantes", "abonado", "abono", "abonos", "nutricion", "nutriente", "nutrientes", "urea", "nitrogeno", "fosforo", "potasio", "fertilization", "fertilizer", "fertilizers", "nutrition", "nutrient", "nutrients", "nitrogen", "phosphorus", "potassium"},
		"plaga":         {"plaga", "plagas", "insecto", "insectos", "broca", "acaro", "acaros", "gusano", "larva", "pest", "pests", "insect", "insects"},
		"enfermedad":    {"enfermedad", "enfermedades", "hongo", "hongos", "roya", "sigatoka", "antracnosis", "patogeno", "infeccion", "disease", "diseases", "fungus", "fungi", "rust", "infection"},
		"riego":         {"riego", "regar", "agua", "humedad", "goteo", "aspersion", "irrigation", "water", "humidity", "drip"},
		"cosecha":       {"cosecha", "cosechar", "recoleccion", "recolectar", "recoger", "harvest", "harvesting", "picking"},
		"suelo":         {"suelo", "suelos", "tierra", "sustrato", "acidez", "soil", "soils", "substrate", "acidity"},
		"cafe":          {"cafe", "cafeto", "cafetos", "cafetal", "cafetero", "cafetera", "coffee"},
		"platano":       {"platano", "platanos", "banano", "bananos", "musacea", "musaceas", "plantain", "banana", "bananas"},
		"precio":        {"precio", "precios", "costo", "costos", "vale", "valor", "tarifa", "price", "prices", "cost", "costs", "value"},
		"venta":         {"venta", "ventas", "vender", "mercado", "comercializacion", "sale", "sales", "sell", "market"},
		"credito":       {"credito", "prestamo", "deuda", "financiacion", "loan", "credit", "debt", "financing"},
		"clima":         {"clima", "lluvia", "lluvias", "temperatura", "sequia", "precipitacion", "weather", "rain", "temperature", "drought", "rainfall"},
		"siembra":       {"semilla", "semillas", "siembra", "sembrar", "plantula", "vivero", "seed", "seeds", "sowing", "seedling", "nursery"},
		"poda":          {"poda", "podar", "zoca", "zoqueo", "renovacion", "pruning", "prune", "renewal"},
		"documento":     {"libro", "libros", "documento", "documentos", "archivo", "archivos", "carpeta", "book", "books", "document", "documents", "file", "files", "folder"},
		"salud":         {"salud", "medico", "medica", "eps", "clinica", "health", "doctor", "clinic"},
		"dinero":        {"dinero", "plata", "pago", "pagos", "factura", "money", "payment", "payments", "invoice"},
	}
	out := map[string]string{}
	for concept, words := range groups {
		for _, w := range words {
			out[w] = concept
		}
	}
	return out
}()

// ConceptOf returns the concept feature for a folded token, "" if
// none. Exported so callers/tests can explain a semantic match.
func ConceptOf(token string) string { return conceptOf[Fold(token)] }

// Quantize packs a normalized vector into int8 (x127, clamped):
// 128 dims = 128 bytes per chunk instead of 512 as float32, which
// is what makes a persistent semantic sidecar for a heavy folder
// cheap enough to keep next to the library index.
func Quantize(v []float32) []int8 {
	out := make([]int8, len(v))
	for i, x := range v {
		q := math.Round(float64(x) * 127)
		if q > 127 {
			q = 127
		} else if q < -127 {
			q = -127
		}
		out[i] = int8(q)
	}
	return out
}

// DotQuantized is cosine(query, dequantized row) for a normalized
// query; a zero row (skipped/secret chunk) scores 0, never NaN.
func DotQuantized(query []float32, row []int8) float64 {
	if len(query) != len(row) || len(row) == 0 {
		return 0
	}
	var dot, norm float64
	for i := range row {
		x := float64(row[i]) / 127
		dot += float64(query[i]) * x
		norm += x * x
	}
	if norm == 0 {
		return 0
	}
	return dot / math.Sqrt(norm)
}
