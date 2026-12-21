// Package poscosecha modela fermentación y secado del café: ventana de
// fermentación según temperatura y curva de secado exponencial hacia la
// humedad de equilibrio, con tiempo estimado para llegar a humedad comercial.
// No estaba contemplado (la lista llega hasta cosecha/rendimiento #73; el
// beneficio húmedo no aparece). Caso de uso: con tarde fría en Sevilla la
// fermentación se alarga; Chase estima horas y avisa riesgo de sobrefermentar
// si el lavado se deja para mañana. Modelos calibrables por finca, no receta.
package poscosecha

import (
	"fmt"
	"math"
)

// VentanaFermentacion: horas base a 20°C escaladas por Q10=2 (cada +10°C la
// actividad microbiana aprox. se duplica). Devuelve rango prudente ±20%.
func VentanaFermentacion(tempC, horasBase20C float64) (minH, maxH float64, err error) {
	if horasBase20C <= 0 || tempC < 0 || tempC > 45 {
		return 0, 0, fmt.Errorf("temperatura/horas base inválidas")
	}
	centro := horasBase20C * math.Pow(2, (20-tempC)/10)
	return centro * 0.8, centro * 1.2, nil
}

// RiesgoSobrefermentacion clasifica horas reales frente a la ventana.
func RiesgoSobrefermentacion(horasReales, tempC, horasBase20C float64) (string, error) {
	minH, maxH, err := VentanaFermentacion(tempC, horasBase20C)
	if err != nil || horasReales < 0 {
		return "", fmt.Errorf("horas inválidas")
	}
	switch {
	case horasReales < minH:
		return "incompleta: mucílago aún adherido", nil
	case horasReales <= maxH:
		return "en ventana", nil
	case horasReales <= maxH*1.5:
		return "riesgo: lavar ya", nil
	default:
		return "sobrefermentado probable: defecto en taza", nil
	}
}

// HumedadSecado: H(t) = Heq + (H0-Heq)*e^(-k t), t en horas de secado efectivo.
func HumedadSecado(h0, hEquilibrio, k, horas float64) (float64, error) {
	if h0 <= hEquilibrio || hEquilibrio < 0 || k <= 0 || horas < 0 {
		return 0, fmt.Errorf("parámetros de secado inválidos")
	}
	return hEquilibrio + (h0-hEquilibrio)*math.Exp(-k*horas), nil
}

// HorasParaHumedad despeja t para la humedad objetivo (debe superar Heq).
func HorasParaHumedad(h0, hEquilibrio, k, objetivo float64) (float64, error) {
	if h0 <= objetivo || objetivo <= hEquilibrio || k <= 0 {
		return 0, fmt.Errorf("objetivo debe estar entre equilibrio y humedad inicial")
	}
	return -math.Log((objetivo-hEquilibrio)/(h0-hEquilibrio)) / k, nil
}

// CalibrarK estima k desde dos lecturas de humedad separadas en el tiempo,
// para que cada finca/seca­dor ajuste su propio modelo.
func CalibrarK(h0, h1, hEquilibrio, horas float64) (float64, error) {
	if horas <= 0 || h0 <= h1 || h1 <= hEquilibrio {
		return 0, fmt.Errorf("lecturas inválidas para calibrar")
	}
	return -math.Log((h1-hEquilibrio)/(h0-hEquilibrio)) / horas, nil
}

// MasaFinalSecado: kg al pasar de humedad inicial a objetivo (materia seca
// constante), p. ej. pergamino húmedo de marquesina a 11% comercial.
func MasaFinalSecado(masaKg, humedadInicialPct, humedadObjetivoPct float64) (float64, error) {
	if masaKg <= 0 || humedadInicialPct < 0 || humedadInicialPct >= 100 ||
		humedadObjetivoPct < 0 || humedadObjetivoPct >= 100 {
		return 0, fmt.Errorf("masa/humedades inválidas")
	}
	return masaKg * (100 - humedadInicialPct) / (100 - humedadObjetivoPct), nil
}
