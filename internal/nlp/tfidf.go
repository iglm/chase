package nlp

import (
	"math"
	"sort"
)

// TFIDFOptions controla la construcción del índice.
type TFIDFOptions struct {
	Stopwords bool // quitar palabras vacías del español
	MinDF     int  // frecuencia documental mínima (defecto 1)
}

// TFIDFIndex es un índice TF-IDF al estilo scikit-learn:
// idf = ln((1+N)/(1+df)) + 1, tf = conteo crudo, vectores con norma L2.
type TFIDFIndex struct {
	Vocab []string       // vocabulario ordenado
	IDF   []float64      // idf alineado con Vocab
	Docs  [][]float64    // vectores normalizados por documento
	index map[string]int // término -> posición
	opts  TFIDFOptions
}

// BuildTFIDF construye el índice sobre los documentos dados.
func BuildTFIDF(docs []string, opts TFIDFOptions) *TFIDFIndex {
	if opts.MinDF < 1 {
		opts.MinDF = 1
	}
	df := map[string]int{}
	docToks := make([][]string, len(docs))
	for i, d := range docs {
		docToks[i] = TokensFiltrados(d, opts.Stopwords)
		seen := map[string]bool{}
		for _, t := range docToks[i] {
			if !seen[t] {
				seen[t] = true
				df[t]++
			}
		}
	}
	ix := &TFIDFIndex{index: map[string]int{}, opts: opts}
	for t, c := range df {
		if c >= opts.MinDF {
			ix.Vocab = append(ix.Vocab, t)
		}
	}
	sort.Strings(ix.Vocab)
	n := float64(len(docs))
	ix.IDF = make([]float64, len(ix.Vocab))
	for i, t := range ix.Vocab {
		ix.index[t] = i
		ix.IDF[i] = math.Log((1+n)/(1+float64(df[t]))) + 1
	}
	ix.Docs = make([][]float64, len(docs))
	for i := range docs {
		ix.Docs[i] = ix.vectorTokens(docToks[i])
	}
	return ix
}

func (ix *TFIDFIndex) vectorTokens(toks []string) []float64 {
	v := make([]float64, len(ix.Vocab))
	for _, t := range toks {
		if j, ok := ix.index[t]; ok {
			v[j] += ix.IDF[j]
		}
	}
	norm := 0.0
	for _, x := range v {
		norm += x * x
	}
	if norm > 0 {
		norm = math.Sqrt(norm)
		for i := range v {
			v[i] /= norm
		}
	}
	return v
}

// Vector devuelve el vector TF-IDF normalizado de un texto nuevo,
// alineado con Vocab. Términos fuera del vocabulario se ignoran.
func (ix *TFIDFIndex) Vector(text string) []float64 {
	return ix.vectorTokens(TokensFiltrados(text, ix.opts.Stopwords))
}

// Hit es un resultado de búsqueda: documento y similitud coseno.
type Hit struct {
	Doc   int
	Score float64
}

// Search devuelve los k documentos más parecidos a la consulta por
// similitud coseno, de mayor a menor; empates por índice de documento.
// Solo incluye puntajes > 0. Si k <= 0 devuelve todos los positivos.
func (ix *TFIDFIndex) Search(query string, k int) []Hit {
	q := ix.Vector(query)
	var hits []Hit
	for i, d := range ix.Docs {
		s := 0.0
		for j := range q {
			s += q[j] * d[j]
		}
		if s > 0 {
			hits = append(hits, Hit{Doc: i, Score: s})
		}
	}
	sort.Slice(hits, func(a, b int) bool {
		if hits[a].Score != hits[b].Score {
			return hits[a].Score > hits[b].Score
		}
		return hits[a].Doc < hits[b].Doc
	})
	if k > 0 && len(hits) > k {
		hits = hits[:k]
	}
	return hits
}

// Cosine es la similitud coseno entre dos vectores de igual longitud.
func Cosine(a, b []float64) float64 {
	var dot, na, nb float64
	for i := range a {
		dot += a[i] * b[i]
		na += a[i] * a[i]
		nb += b[i] * b[i]
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}
