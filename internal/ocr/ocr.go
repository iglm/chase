package ocr

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
)

// Motor es el plásmido Tesseract-Wasm vía wazero; aquí vive el contrato y el preproceso.
type Motor interface {
	Leer(imagen []byte) (string, float64, error)
}
type Resultado struct {
	Texto     string
	Confianza float64
	Dudosas   []string
}

func Leer(m Motor, imagen []byte) (Resultado, error) {
	if m == nil {
		return Resultado{}, ErrSinMotor
	}
	if _, ok := m.(SinMotor); ok {
		return Resultado{}, ErrSinMotor
	}
	if _, _, err := image.DecodeConfig(bytes.NewReader(imagen)); err != nil {
		return Resultado{}, fmt.Errorf("imagen ilegible: %w", err)
	}
	txt, conf, err := m.Leer(imagen)
	if err != nil {
		return Resultado{}, err
	}
	r := Resultado{Texto: txt, Confianza: conf}
	if conf < 0.40 {
		return r, fmt.Errorf("confianza %.0f%%: pide una foto más nítida en vez de inventar cifras", conf*100)
	}
	return r, nil
}
