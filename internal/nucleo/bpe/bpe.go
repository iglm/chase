// Package bpe: tokenizador BPE propio (entrenar fusiones, codificar,
// decodificar, contar) para trocear/contar libros como el modelo destino.
// Byte-level: trabaja sobre bytes UTF-8, vocabulario base 256, sin
// dependencias. No es el vocabulario de ningún modelo concreto: el
// integrador carga las fusiones del modelo destino con CargarFusiones.
package bpe

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Fusion es un par fusionado en orden de aprendizaje.
type Fusion struct{ A, B int }

// Tokenizador BPE byte-level.
type Tokenizador struct {
	fusiones []Fusion
	rango    map[Fusion]int
	// vocab id -> bytes
	vocab map[int][]byte
}

func nuevo() *Tokenizador {
	t := &Tokenizador{rango: map[Fusion]int{}, vocab: map[int][]byte{}}
	for i := 0; i < 256; i++ {
		t.vocab[i] = []byte{byte(i)}
	}
	return t
}

// Entrenar aprende nFusiones desde un corpus (determinista: desempate
// por par menor). Corpus grande: el integrador muestrea.
func Entrenar(corpus string, nFusiones int) *Tokenizador {
	t := nuevo()
	ids := make([]int, len(corpus))
	for i := 0; i < len(corpus); i++ {
		ids[i] = int(corpus[i])
	}
	for f := 0; f < nFusiones; f++ {
		conteo := map[Fusion]int{}
		for i := 0; i+1 < len(ids); i++ {
			conteo[Fusion{ids[i], ids[i+1]}]++
		}
		var mejor Fusion
		mejorN := 1 // exige al menos 2 ocurrencias
		for par, n := range conteo {
			if n > mejorN || (n == mejorN && n > 1 &&
				(par.A < mejor.A || (par.A == mejor.A && par.B < mejor.B))) {
				mejor, mejorN = par, n
			}
		}
		if mejorN < 2 {
			break
		}
		nuevoID := 256 + len(t.fusiones)
		t.fusiones = append(t.fusiones, mejor)
		t.rango[mejor] = len(t.fusiones) - 1
		t.vocab[nuevoID] = append(append([]byte(nil), t.vocab[mejor.A]...), t.vocab[mejor.B]...)
		ids = aplicar(ids, mejor, nuevoID)
	}
	return t
}

func aplicar(ids []int, par Fusion, nuevoID int) []int {
	out := ids[:0]
	// cuidado: reutilizar el arreglo es seguro porque out crece <= ids
	res := make([]int, 0, len(ids))
	for i := 0; i < len(ids); i++ {
		if i+1 < len(ids) && ids[i] == par.A && ids[i+1] == par.B {
			res = append(res, nuevoID)
			i++
		} else {
			res = append(res, ids[i])
		}
	}
	_ = out
	return res
}

// CargarFusiones construye el tokenizador desde fusiones externas
// (formato "a b" por línea, ids byte-level como GPT-2/tiktoken simplificado).
func CargarFusiones(lineas []string) (*Tokenizador, error) {
	t := nuevo()
	for _, linea := range lineas {
		linea = strings.TrimSpace(linea)
		if linea == "" || strings.HasPrefix(linea, "#") {
			continue
		}
		partes := strings.Fields(linea)
		if len(partes) != 2 {
			return nil, fmt.Errorf("bpe: fusión inválida %q", linea)
		}
		a, err1 := strconv.Atoi(partes[0])
		b, err2 := strconv.Atoi(partes[1])
		if err1 != nil || err2 != nil {
			return nil, fmt.Errorf("bpe: fusión inválida %q", linea)
		}
		if _, ok := t.vocab[a]; !ok {
			return nil, errors.New("bpe: id desconocido en fusión")
		}
		if _, ok := t.vocab[b]; !ok {
			return nil, errors.New("bpe: id desconocido en fusión")
		}
		nuevoID := 256 + len(t.fusiones)
		t.fusiones = append(t.fusiones, Fusion{a, b})
		t.rango[Fusion{a, b}] = len(t.fusiones) - 1
		t.vocab[nuevoID] = append(append([]byte(nil), t.vocab[a]...), t.vocab[b]...)
	}
	return t, nil
}

// Fusiones exporta las fusiones aprendidas ("a b" por línea).
func (t *Tokenizador) Fusiones() []string {
	out := make([]string, len(t.fusiones))
	for i, f := range t.fusiones {
		out[i] = fmt.Sprintf("%d %d", f.A, f.B)
	}
	return out
}

// Codificar texto a ids aplicando fusiones por rango (menor primero).
func (t *Tokenizador) Codificar(texto string) []int {
	ids := make([]int, len(texto))
	for i := 0; i < len(texto); i++ {
		ids[i] = int(texto[i])
	}
	for len(ids) >= 2 {
		mejorRango := -1
		var mejor Fusion
		for i := 0; i+1 < len(ids); i++ {
			if r, ok := t.rango[Fusion{ids[i], ids[i+1]}]; ok &&
				(mejorRango < 0 || r < mejorRango) {
				mejorRango, mejor = r, Fusion{ids[i], ids[i+1]}
			}
		}
		if mejorRango < 0 {
			break
		}
		ids = aplicar(ids, mejor, 256+mejorRango)
	}
	return ids
}

// Decodificar ids a texto (inverso exacto de Codificar).
func (t *Tokenizador) Decodificar(ids []int) string {
	var b []byte
	for _, id := range ids {
		b = append(b, t.vocab[id]...)
	}
	return string(b)
}

// Contar tokens sin materializar la lista completa de salida.
func (t *Tokenizador) Contar(texto string) int { return len(t.Codificar(texto)) }

// TamanoVocabulario.
func (t *Tokenizador) TamanoVocabulario() int { return len(t.vocab) }

// TrocearPorTokens parte texto en trozos de <= maxTokens (para RAG/modelo).
func (t *Tokenizador) TrocearPorTokens(texto string, maxTokens int) []string {
	ids := t.Codificar(texto)
	var out []string
	for i := 0; i < len(ids); i += maxTokens {
		fin := i + maxTokens
		if fin > len(ids) {
			fin = len(ids)
		}
		out = append(out, t.Decodificar(ids[i:fin]))
	}
	return out
}
