// Package vectores: vectores + coseno e híbrido BM25/vectorial por RRF
// (Reciprocal Rank Fusion), sin dependencias. Sustituye a sqlite-vec junto
// al índice propio de almacen.
package vectores

import (
	"math"
	"sort"

	"github.com/iglm/chase/internal/nucleo/almacen"
)

// Normalizar devuelve copia L2-normalizada (cero si norma cero).
func Normalizar(v []float32) []float32 {
	var n float64
	for _, x := range v {
		n += float64(x) * float64(x)
	}
	out := make([]float32, len(v))
	if n == 0 {
		return out
	}
	n = math.Sqrt(n)
	for i, x := range v {
		out[i] = float32(float64(x) / n)
	}
	return out
}

// CuantizarInt8 comprime un vector a int8 con escala (memoria/RAM: 4x menos).
func CuantizarInt8(v []float32) ([]int8, float32) {
	var max float32
	for _, x := range v {
		if a := float32(math.Abs(float64(x))); a > max {
			max = a
		}
	}
	out := make([]int8, len(v))
	if max == 0 {
		return out, 0
	}
	escala := max / 127
	for i, x := range v {
		out[i] = int8(math.Round(float64(x / escala)))
	}
	return out, escala
}

// Descuantizar invierte CuantizarInt8.
func Descuantizar(q []int8, escala float32) []float32 {
	out := make([]float32, len(q))
	for i, x := range q {
		out[i] = float32(x) * escala
	}
	return out
}

// Hibrido fusiona dos rankings (léxico y vectorial) por RRF con k=60.
// Clave de identidad: colección+id. Conserva el documento del primer ranking.
func Hibrido(lexico, vectorial []almacen.Resultado, topK int) []almacen.Resultado {
	const k = 60.0
	puntaje := map[string]float64{}
	docs := map[string]almacen.Doc{}
	for _, ranking := range [][]almacen.Resultado{lexico, vectorial} {
		for i, r := range ranking {
			clave := r.Doc.Coleccion + "\x00" + r.Doc.ID
			puntaje[clave] += 1.0 / (k + float64(i+1))
			if _, ok := docs[clave]; !ok {
				docs[clave] = r.Doc
			}
		}
	}
	out := make([]almacen.Resultado, 0, len(puntaje))
	for clave, p := range puntaje {
		out = append(out, almacen.Resultado{Doc: docs[clave], Puntaje: p})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Puntaje != out[j].Puntaje {
			return out[i].Puntaje > out[j].Puntaje
		}
		return out[i].Doc.ID < out[j].Doc.ID
	})
	if topK > 0 && len(out) > topK {
		out = out[:topK]
	}
	return out
}

// TopKCoseno busca por fuerza bruta acotada (colecciones personales);
// para corpus grandes el integrador trocea por colección.
func TopKCoseno(consulta []float32, candidatos map[string][]float32, topK int) []string {
	type par struct {
		id string
		c  float64
	}
	var pares []par
	for id, v := range candidatos {
		if c, ok := almacen.Coseno(consulta, v); ok {
			pares = append(pares, par{id, c})
		}
	}
	sort.Slice(pares, func(i, j int) bool {
		if pares[i].c != pares[j].c {
			return pares[i].c > pares[j].c
		}
		return pares[i].id < pares[j].id
	})
	if topK > 0 && len(pares) > topK {
		pares = pares[:topK]
	}
	out := make([]string, len(pares))
	for i, p := range pares {
		out[i] = p.id
	}
	return out
}
