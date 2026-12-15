package tools

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
)

type ReadabilityReport struct {
	CharsWithSpaces    int
	CharsWithoutSpaces int
	Words              int
	UniqueWords        int
	TypeTokenRatio     float64
	Sentences          int
	Paragraphs         int
	SilentReadSec      int
	AloudReadSec       int
	FernandezHuerta    float64
	LongSentences      int
	TopRepeated        []string
}

func countSpanishSyllables(word string) int {
	w := strings.ToLower(StripAccents(word))
	vowels := "aeiouy"
	count := 0
	prevVowel := false
	for _, r := range w {
		isV := strings.ContainsRune(vowels, r)
		if isV && !prevVowel {
			count++
		}
		prevVowel = isV
	}
	if count == 0 && len(w) > 0 {
		return 1
	}
	return count
}

func AnalyzeReadability(text string) ReadabilityReport {
	charsWith := len([]rune(text))
	charsNo := 0
	for _, r := range text {
		if !unicode.IsSpace(r) {
			charsNo++
		}
	}

	paras := 0
	for _, p := range strings.Split(text, "\n") {
		if strings.TrimSpace(p) != "" {
			paras++
		}
	}

	rawSentences := strings.FieldsFunc(text, func(r rune) bool {
		return r == '.' || r == '!' || r == '?' || r == '\n'
	})
	sentences := 0
	longSentences := 0
	for _, s := range rawSentences {
		w := strings.Fields(s)
		if len(w) > 0 {
			sentences++
			if len(w) > 35 {
				longSentences++
			}
		}
	}
	if sentences == 0 && charsNo > 0 {
		sentences = 1
	}

	var words []string
	freq := make(map[string]int)
	totalSyllables := 0
	for _, tok := range strings.Fields(text) {
		clean := strings.TrimFunc(strings.ToLower(tok), func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsNumber(r)
		})
		if clean == "" {
			continue
		}
		words = append(words, clean)
		freq[clean]++
		totalSyllables += countSpanishSyllables(clean)
	}

	wordCount := len(words)
	uniqueCount := len(freq)
	var ttr float64
	if wordCount > 0 {
		ttr = (float64(uniqueCount) / float64(wordCount)) * 100.0
	}

	var fh float64
	if wordCount > 0 && sentences > 0 {
		syllablesPer100 := (float64(totalSyllables) / float64(wordCount)) * 100.0
		wordsPerSentence := float64(wordCount) / float64(sentences)
		fh = 206.84 - 0.60*syllablesPer100 - 1.02*wordsPerSentence
	}

	type kv struct {
		k string
		v int
	}
	var pairs []kv
	for k, v := range freq {
		if len([]rune(k)) >= 4 && v > 1 {
			pairs = append(pairs, kv{k, v})
		}
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].v == pairs[j].v {
			return pairs[i].k < pairs[j].k
		}
		return pairs[i].v > pairs[j].v
	})
	var top []string
	for i := 0; i < len(pairs) && i < 5; i++ {
		top = append(top, fmt.Sprintf("%s (%d)", pairs[i].k, pairs[i].v))
	}

	return ReadabilityReport{
		CharsWithSpaces:    charsWith,
		CharsWithoutSpaces: charsNo,
		Words:              wordCount,
		UniqueWords:        uniqueCount,
		TypeTokenRatio:     ttr,
		Sentences:          sentences,
		Paragraphs:         paras,
		SilentReadSec:      int(float64(wordCount) / 220.0 * 60.0),
		AloudReadSec:       int(float64(wordCount) / 145.0 * 60.0),
		FernandezHuerta:    fh,
		LongSentences:      longSentences,
		TopRepeated:        top,
	}
}

func RunTextReadability(input string) (string, bool) {
	low := strings.ToLower(strings.TrimSpace(input))
	if !strings.Contains(low, "legibilidad") && !strings.Contains(low, "tiempo de lectura") &&
		!strings.Contains(low, "métricas del texto") && !strings.Contains(low, "metricas del texto") {
		return "", false
	}
	idx := strings.Index(input, ":")
	if idx == -1 || strings.TrimSpace(input[idx+1:]) == "" {
		return "Pega el texto después de dos puntos (ejemplo: analiza legibilidad: Tu texto aquí...).", true
	}
	rep := AnalyzeReadability(input[idx+1:])
	repStr := "ninguna destacada"
	if len(rep.TopRepeated) > 0 {
		repStr = strings.Join(rep.TopRepeated, ", ")
	}
	return fmt.Sprintf("Resultado — Índice Fernández Huerta: %s / 100 | Lectura silenciosa: ~%ds | En voz alta: ~%ds\n• Desglose: %d palabras (%d únicas, TTR %s%%) | %d caracteres (%d sin espacios) | %d oraciones | %d párrafos\n• Palabras repetidas (≥4 letras): %s\n• Advertencias: %d oraciones superan las 35 palabras.",
		FormatFloatClean(rep.FernandezHuerta, 1), rep.SilentReadSec, rep.AloudReadSec,
		rep.Words, rep.UniqueWords, FormatFloatClean(rep.TypeTokenRatio, 1),
		rep.CharsWithSpaces, rep.CharsWithoutSpaces,
		rep.Sentences, rep.Paragraphs, repStr, rep.LongSentences), true
}
