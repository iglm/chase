// Package cerebro: modelo conversador, herramientas manos, reglas acelerador.
package cerebro

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
	"time"
)

var Manos = []string{"buscar", "leer-url", "excel-datos", "documentos-ocr", "memoria", "agenda", "archivos", "calculo", "doi-trm-clima", "android-termux", "codigo", "enviar"}

type Estado struct {
	ModeloFuerte, ModeloBarato, ModeloLocal bool
	Vueltas, PresupuestoTokens, Gastados    int
	UltimaLlamada                           string
}

func Ruta(e Estado) string {
	if e.ModeloFuerte {
		return "modelo-fuerte"
	}
	if e.ModeloBarato {
		return "modelo-barato"
	}
	if e.ModeloLocal {
		return "modelo-local"
	}
	return "reglas"
}
func PuedeSeguir(e Estado, llamada string) (bool, string) {
	if e.Vueltas >= 8 {
		return false, "límite 8 vueltas: entrega parcial declarada"
	}
	if e.PresupuestoTokens > 0 && e.Gastados >= e.PresupuestoTokens {
		return false, "presupuesto turno: entrega parcial"
	}
	if llamada != "" && llamada == e.UltimaLlamada {
		return false, "llamada repetida bloqueada"
	}
	return true, ""
}

type Llamada struct {
	Mano         string
	Args         map[string]string
	Riesgo       int
	Aprobada     bool
	Idempotencia string
}

func Validar(l Llamada) error {
	ok := false
	for _, m := range Manos {
		if m == l.Mano {
			ok = true
		}
	}
	if !ok {
		return fmt.Errorf("mano no catalogada")
	}
	if l.Riesgo >= 3 && !l.Aprobada {
		return fmt.Errorf("riesgo exige aprobación")
	}
	for k, v := range l.Args {
		if len(v) > 20000 {
			return fmt.Errorf("argumento %s demasiado grande", k)
		}
	}
	return nil
}
func ClaveIdempotencia(l Llamada) string {
	if l.Idempotencia != "" {
		return l.Idempotencia
	}
	h := sha256.Sum256([]byte(l.Mano + fmt.Sprint(l.Args)))
	return hex.EncodeToString(h[:16])
}
func Ejecutar(ctx context.Context, l Llamada, fn func(context.Context) (string, error), timeout time.Duration, hechas map[string]string) (string, error) {
	if e := Validar(l); e != nil {
		return "", e
	}
	k := ClaveIdempotencia(l)
	if v, ok := hechas[k]; ok {
		return v, nil
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	v, e := fn(ctx)
	if e == nil && hechas != nil {
		hechas[k] = v
	}
	return v, e
}

var cifraRe = regexp.MustCompile(`\d+(?:[.,]\d+)?`)

func VerificarCifras(respuesta, evidencia string) []string {
	var mal []string
	for _, c := range cifraRe.FindAllString(respuesta, -1) {
		if !strings.Contains(evidencia, c) {
			mal = append(mal, c)
		}
	}
	return mal
}

// Memoria 4 capas
type Hecho struct {
	Texto, Origen string
	Cuando        time.Time
}
type Memoria struct {
	Historial  []string
	Estado     map[string]string
	Resumen    map[string]string
	LargoPlazo []Hecho
}

func (m *Memoria) Compactar(max int) {
	if len(m.Historial) <= max {
		return
	}
	viejos := m.Historial[:len(m.Historial)-max]
	if m.Resumen == nil {
		m.Resumen = map[string]string{}
	}
	m.Resumen["turnos_compactados"] = fmt.Sprint(len(viejos))
	m.Resumen["ultimo_viejo"] = viejos[len(viejos)-1]
	m.Historial = m.Historial[len(m.Historial)-max:]
}
func (m Memoria) Contexto() string {
	var b strings.Builder
	b.WriteString("[estado]\n")
	for k, v := range m.Estado {
		b.WriteString(k + "=" + v + "\n")
	}
	b.WriteString("[resumen estructurado]\n")
	for k, v := range m.Resumen {
		b.WriteString(k + "=" + v + "\n")
	}
	b.WriteString("[historial reciente]\n" + strings.Join(m.Historial, "\n"))
	return b.String()
}
func NuncaSilencio(s string) string {
	if strings.TrimSpace(s) == "" {
		return "No pude completar eso; te digo qué me falta y sigo con lo que sí puedo."
	}
	return s
}
