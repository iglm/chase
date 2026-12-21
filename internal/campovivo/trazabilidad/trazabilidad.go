// Package trazabilidad encadena lote -> cosecha -> beneficio -> calidad ->
// venta con hash encadenado (cada eslabón firma el anterior) y un payload
// de texto para QR de etiqueta. El QR impreso lo genera la impresora
// (ESC/POS nativo, paquete etiquetas) o un generador de matriz; aquí vive
// el contenido y su verificación.
package trazabilidad

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Etapa string

const (
	Lote      Etapa = "lote"
	Cosecha   Etapa = "cosecha"
	Beneficio Etapa = "beneficio"
	Calidad   Etapa = "calidad"
	Venta     Etapa = "venta"
)

var ordenEtapas = map[Etapa]int{Lote: 0, Cosecha: 1, Beneficio: 2, Calidad: 3, Venta: 4}

type Eslabon struct {
	Etapa      Etapa     `json:"etapa"`
	Fecha      time.Time `json:"fecha"`
	Detalle    string    `json:"detalle"`
	Kg         float64   `json:"kg,omitempty"`
	HumedadPct float64   `json:"humedad_pct,omitempty"` // solo beneficio/calidad, [0,100]
	Taza       float64   `json:"taza,omitempty"`        // puntaje dado, [0,100]
	MontoCOP   float64   `json:"monto_cop,omitempty"`
	Hash       string    `json:"hash"`
}

type Cadena struct {
	LoteID    string    `json:"lote_id"`
	Finca     string    `json:"finca"`
	Eslabones []Eslabon `json:"eslabones"`
}

func hashEslabon(prev string, e Eslabon) string {
	canon := strings.Join([]string{prev, string(e.Etapa),
		e.Fecha.UTC().Format(time.RFC3339), e.Detalle,
		strconv.FormatFloat(e.Kg, 'f', 3, 64),
		strconv.FormatFloat(e.HumedadPct, 'f', 2, 64),
		strconv.FormatFloat(e.Taza, 'f', 2, 64),
		strconv.FormatFloat(e.MontoCOP, 'f', 2, 64)}, "|")
	h := sha256.Sum256([]byte(canon))
	return hex.EncodeToString(h[:])
}

func Nueva(loteID, finca string) (*Cadena, error) {
	if loteID == "" || strings.ContainsAny(loteID, "|\n") {
		return nil, errors.New("trazabilidad: lote_id vacío o con separadores")
	}
	return &Cadena{LoteID: loteID, Finca: finca}, nil
}

// Agregar añade un eslabón en orden de etapa (no se puede volver atrás) y
// lo encadena por hash al anterior. Rangos físicos validados; el puntaje
// de taza y la humedad son datos dados, no calculados aquí.
func (c *Cadena) Agregar(e Eslabon) error {
	ord, ok := ordenEtapas[e.Etapa]
	if !ok {
		return fmt.Errorf("trazabilidad: etapa %q desconocida", e.Etapa)
	}
	if e.Fecha.IsZero() {
		return errors.New("trazabilidad: eslabón exige fecha")
	}
	if e.Kg < 0 || e.MontoCOP < 0 || e.HumedadPct < 0 || e.HumedadPct > 100 || e.Taza < 0 || e.Taza > 100 {
		return errors.New("trazabilidad: kg/monto >= 0, humedad y taza en [0,100]")
	}
	prev := "GENESIS:" + c.LoteID
	if n := len(c.Eslabones); n > 0 {
		ult := c.Eslabones[n-1]
		if ord < ordenEtapas[ult.Etapa] {
			return fmt.Errorf("trazabilidad: etapa %s después de %s rompe el orden lote→venta", e.Etapa, ult.Etapa)
		}
		if e.Fecha.Before(ult.Fecha) {
			return errors.New("trazabilidad: fecha anterior al eslabón previo")
		}
		prev = ult.Hash
	}
	e.Hash = hashEslabon(prev, e)
	c.Eslabones = append(c.Eslabones, e)
	return nil
}

// Verificar recalcula la cadena completa; devuelve el índice del primer
// eslabón alterado o -1 si íntegra.
func (c *Cadena) Verificar() int {
	prev := "GENESIS:" + c.LoteID
	for i, e := range c.Eslabones {
		if hashEslabon(prev, e) != e.Hash {
			return i
		}
		prev = e.Hash
	}
	return -1
}

// Huella: hash del último eslabón (resumen de toda la historia).
func (c *Cadena) Huella() string {
	if len(c.Eslabones) == 0 {
		return ""
	}
	return c.Eslabones[len(c.Eslabones)-1].Hash
}

// RendimientoBeneficio: kg de salida / kg de entrada entre cosecha y
// beneficio registrados; error si falta alguno (no se supone un factor).
func (c *Cadena) RendimientoBeneficio() (float64, error) {
	var entrada, salida float64
	for _, e := range c.Eslabones {
		if e.Etapa == Cosecha {
			entrada += e.Kg
		}
		if e.Etapa == Beneficio {
			salida += e.Kg
		}
	}
	if entrada <= 0 || salida <= 0 {
		return 0, errors.New("trazabilidad: falta kg de cosecha o de beneficio registrado")
	}
	return salida / entrada, nil
}

// PayloadQR es el texto que va en la etiqueta:
// CHASE1|lote|finca|etapa|fecha|huella-corta
func (c *Cadena) PayloadQR() (string, error) {
	if len(c.Eslabones) == 0 {
		return "", errors.New("trazabilidad: cadena vacía, nada que etiquetar")
	}
	ult := c.Eslabones[len(c.Eslabones)-1]
	finca := strings.ReplaceAll(c.Finca, "|", "/")
	return strings.Join([]string{"CHASE1", c.LoteID, finca, string(ult.Etapa),
		ult.Fecha.UTC().Format("2006-01-02"), c.Huella()[:16]}, "|"), nil
}

type Payload struct {
	LoteID, Finca, Etapa, Fecha, HuellaCorta string
}

// ParsearPayloadQR lee el texto escaneado de una etiqueta CHASE1 y valida
// su forma. No decodifica la imagen QR: eso lo hace el escáner/cámara.
func ParsearPayloadQR(s string) (Payload, error) {
	p := strings.Split(strings.TrimSpace(s), "|")
	if len(p) != 6 || p[0] != "CHASE1" {
		return Payload{}, errors.New("trazabilidad: payload no es CHASE1 de 6 campos")
	}
	if _, ok := ordenEtapas[Etapa(p[3])]; !ok {
		return Payload{}, fmt.Errorf("trazabilidad: etapa %q desconocida en payload", p[3])
	}
	if _, err := time.Parse("2006-01-02", p[4]); err != nil {
		return Payload{}, fmt.Errorf("trazabilidad: fecha %q inválida en payload", p[4])
	}
	if len(p[5]) != 16 {
		return Payload{}, errors.New("trazabilidad: huella corta debe tener 16 hex")
	}
	if _, err := hex.DecodeString(p[5]); err != nil {
		return Payload{}, errors.New("trazabilidad: huella corta no es hex")
	}
	return Payload{p[1], p[2], p[3], p[4], p[5]}, nil
}

// CoincideCon: el payload escaneado corresponde a esta cadena hoy.
func (p Payload) CoincideCon(c *Cadena) bool {
	return p.LoteID == c.LoteID && len(c.Huella()) >= 16 && p.HuellaCorta == c.Huella()[:16]
}
