package nlp

import (
	"encoding/json"
	"math"
	"os"
	"reflect"
	"testing"
)

type fixtures struct {
	TFIDF struct {
		Docs  []string  `json:"docs"`
		Query string    `json:"query"`
		Vocab []string  `json:"vocab"`
		IDF   []float64 `json:"idf"`
		Hits  []struct {
			Doc   int     `json:"doc"`
			Score float64 `json:"score"`
		} `json:"hits"`
	} `json:"tfidf"`
	TFIDFMinDF struct {
		Docs  []string `json:"docs"`
		Query string   `json:"query"`
		Vocab []string `json:"vocab"`
		Hits  []struct {
			Doc   int     `json:"doc"`
			Score float64 `json:"score"`
		} `json:"hits"`
	} `json:"tfidf_min_df"`
	Segmentacion []struct {
		Text      string   `json:"text"`
		Sentences []string `json:"sentences"`
	} `json:"segmentacion"`
	TextRank struct {
		Text    string    `json:"text"`
		N       int       `json:"n"`
		Scores  []float64 `json:"scores"`
		Resumen []string  `json:"resumen"`
	} `json:"textrank"`
	Entidades []struct {
		Text     string `json:"text"`
		Entities []struct {
			Type     string  `json:"type"`
			Text     string  `json:"text"`
			Value    float64 `json:"value"`
			ValueMax float64 `json:"value_max"`
			Unit     string  `json:"unit"`
		} `json:"entities"`
	} `json:"entidades"`
	Difusa []struct {
		A           string  `json:"a"`
		B           string  `json:"b"`
		Levenshtein int     `json:"levenshtein"`
		Ratio       float64 `json:"ratio"`
		Jaro        float64 `json:"jaro"`
		JaroWinkler float64 `json:"jaro_winkler"`
	} `json:"difusa"`
	Silabas []struct {
		Word      string `json:"word"`
		Syllables int    `json:"syllables"`
	} `json:"silabas"`
	Legibilidad []struct {
		Text      string  `json:"text"`
		Words     int     `json:"words"`
		Syllables int     `json:"syllables"`
		Sentences int     `json:"sentences"`
		FH        float64 `json:"fh"`
	} `json:"legibilidad"`
}

func cargar(t *testing.T) fixtures {
	t.Helper()
	data, err := os.ReadFile("testdata/fixtures.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx fixtures
	if err := json.Unmarshal(data, &fx); err != nil {
		t.Fatal(err)
	}
	return fx
}

func cerca(t *testing.T, nombre string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("%s: got %v, want %v", nombre, got, want)
	}
}

func TestTFIDFParidad(t *testing.T) {
	fx := cargar(t)
	ix := BuildTFIDF(fx.TFIDF.Docs, TFIDFOptions{Stopwords: true})
	if !reflect.DeepEqual(ix.Vocab, fx.TFIDF.Vocab) {
		t.Errorf("vocab: got %v, want %v", ix.Vocab, fx.TFIDF.Vocab)
	}
	for i := range ix.IDF {
		cerca(t, "idf", ix.IDF[i], fx.TFIDF.IDF[i])
	}
	hits := ix.Search(fx.TFIDF.Query, 0)
	if len(hits) != len(fx.TFIDF.Hits) {
		t.Fatalf("hits: got %v, want %v", hits, fx.TFIDF.Hits)
	}
	for i, h := range hits {
		if h.Doc != fx.TFIDF.Hits[i].Doc {
			t.Errorf("hit %d doc: got %d, want %d", i, h.Doc, fx.TFIDF.Hits[i].Doc)
		}
		cerca(t, "hit score", h.Score, fx.TFIDF.Hits[i].Score)
	}
	ix2 := BuildTFIDF(fx.TFIDFMinDF.Docs, TFIDFOptions{Stopwords: true, MinDF: 2})
	if !reflect.DeepEqual(ix2.Vocab, fx.TFIDFMinDF.Vocab) {
		t.Errorf("vocab min_df: got %v, want %v", ix2.Vocab, fx.TFIDFMinDF.Vocab)
	}
	hits2 := ix2.Search(fx.TFIDFMinDF.Query, 2)
	if len(hits2) != 2 || hits2[0].Doc != fx.TFIDFMinDF.Hits[0].Doc {
		t.Errorf("hits min_df: got %v", hits2)
	}
}

func TestSegmentacionParidad(t *testing.T) {
	fx := cargar(t)
	for _, c := range fx.Segmentacion {
		got := SplitSentences(c.Text)
		if !reflect.DeepEqual(got, c.Sentences) {
			t.Errorf("SplitSentences(%q): got %q, want %q", c.Text, got, c.Sentences)
		}
	}
}

func TestParrafosYChunk(t *testing.T) {
	parrafos := SplitParagraphs("Uno.\nSigue uno.\n\nDos.\n\n\nTres.")
	if want := []string{"Uno. Sigue uno.", "Dos.", "Tres."}; !reflect.DeepEqual(parrafos, want) {
		t.Errorf("párrafos: got %q, want %q", parrafos, want)
	}
	texto := "Primera oración del texto. Segunda oración del texto. Tercera oración final."
	chunks := Chunk(texto, 55, 1)
	if len(chunks) < 2 {
		t.Fatalf("chunks: %q", chunks)
	}
	for _, c := range chunks {
		if len([]rune(c)) > 55 {
			t.Errorf("chunk excede límite: %q (%d)", c, len([]rune(c)))
		}
	}
	largo := Chunk("palabra "+string(make([]byte, 0))+"larga muy larga que no cabe en el límite fijado aquí", 20, 0)
	for _, c := range largo {
		if len([]rune(c)) > 20 {
			t.Errorf("chunk por palabras excede: %q", c)
		}
	}
}

func TestTextRankParidad(t *testing.T) {
	fx := cargar(t)
	oraciones, scores := TextRankScores(fx.TextRank.Text)
	if len(scores) != len(fx.TextRank.Scores) {
		t.Fatalf("oraciones: %d, want %d", len(scores), len(fx.TextRank.Scores))
	}
	_ = oraciones
	for i := range scores {
		cerca(t, "textrank score", scores[i], fx.TextRank.Scores[i])
	}
	if got := Summarize(fx.TextRank.Text, fx.TextRank.N); !reflect.DeepEqual(got, fx.TextRank.Resumen) {
		t.Errorf("resumen: got %q, want %q", got, fx.TextRank.Resumen)
	}
	if got := Summarize("Solo una oración.", 5); len(got) != 1 {
		t.Errorf("resumen corto: %q", got)
	}
}

func TestEntidadesParidad(t *testing.T) {
	fx := cargar(t)
	total := 0
	for _, c := range fx.Entidades {
		got := ExtractEntities(c.Text)
		if len(got) != len(c.Entities) {
			t.Errorf("entidades de %q: got %v, want %v", c.Text, got, c.Entities)
			continue
		}
		for i, e := range got {
			w := c.Entities[i]
			total++
			if e.Type != w.Type || e.Text != w.Text || e.Unit != w.Unit ||
				e.Value != w.Value || e.ValueMax != w.ValueMax {
				t.Errorf("entidad %d de %q: got %+v, want %+v", i, c.Text, e, w)
			}
			if c.Text[e.Start:e.End] != e.Text {
				t.Errorf("offsets de %q: [%d:%d]=%q", e.Text, e.Start, e.End, c.Text[e.Start:e.End])
			}
		}
	}
	if total != 21 {
		t.Errorf("total entidades paridad: %d, want 21", total)
	}
}

func TestDifusaParidad(t *testing.T) {
	fx := cargar(t)
	for _, c := range fx.Difusa {
		if got := Levenshtein(c.A, c.B); got != c.Levenshtein {
			t.Errorf("Levenshtein(%q,%q): got %d, want %d", c.A, c.B, got, c.Levenshtein)
		}
		cerca(t, "ratio", Ratio(c.A, c.B), c.Ratio)
		cerca(t, "jaro", Jaro(c.A, c.B), c.Jaro)
		cerca(t, "jaro-winkler", JaroWinkler(c.A, c.B), c.JaroWinkler)
	}
	idx, score := BestMatch("cafe", []string{"cacao", "café", "aguacate"})
	if idx != 1 || score != 1 {
		t.Errorf("BestMatch: got %d %v", idx, score)
	}
}

func TestSilabasYLegibilidadParidad(t *testing.T) {
	fx := cargar(t)
	for _, c := range fx.Silabas {
		if got := CountSyllables(c.Word); got != c.Syllables {
			t.Errorf("CountSyllables(%q): got %d, want %d", c.Word, got, c.Syllables)
		}
	}
	for _, c := range fx.Legibilidad {
		st := Stats(c.Text)
		if st.Words != c.Words || st.Syllables != c.Syllables || st.Sentences != c.Sentences {
			t.Errorf("Stats(%q): got %+v, want %d/%d/%d", c.Text, st, c.Words, c.Syllables, c.Sentences)
		}
		cerca(t, "fernandez-huerta", FernandezHuerta(c.Text), c.FH)
	}
}
