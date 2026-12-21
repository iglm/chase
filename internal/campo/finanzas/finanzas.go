// Package finanzas implementa la capacidad 62: finanzas de crédito y
// proyecto (equivalente cosechado de numpy-financial/pyxirr, solo stdlib).
//
// Convenciones declaradas: los flujos se indexan desde t=0 (flujos[0] no se
// descuenta); la TIR se busca por barrido + bisección en (-0,9999; 10] y se
// devuelve la primera raíz, porque con flujos no convencionales puede haber
// varias TIR y ninguna es «la» respuesta sin criterio adicional.
package finanzas

import (
	"errors"
	"math"
	"time"
)

// VPN es el valor presente neto: Σ flujos[t] / (1+tasa)^t.
func VPN(tasa float64, flujos []float64) (float64, error) {
	if tasa <= -1 {
		return 0, errors.New("la tasa debe ser mayor que -1")
	}
	if len(flujos) == 0 {
		return 0, errors.New("sin flujos")
	}
	suma := 0.0
	for t, f := range flujos {
		suma += f / math.Pow(1+tasa, float64(t))
	}
	return suma, nil
}

// TIR devuelve la primera tasa que anula el VPN en (-0,9999; 10].
func TIR(flujos []float64) (float64, error) {
	if len(flujos) < 2 {
		return 0, errors.New("se necesitan al menos dos flujos")
	}
	hayPos, hayNeg := false, false
	for _, f := range flujos {
		hayPos = hayPos || f > 0
		hayNeg = hayNeg || f < 0
	}
	if !hayPos || !hayNeg {
		return 0, errors.New("sin cambio de signo no hay TIR")
	}
	// Barrido logarítmico en (1+tasa) para no perder raíces cerca de -1.
	const pasos = 2000
	anteriorX := math.Log(0.0001)
	anteriorF, _ := VPN(math.Exp(anteriorX)-1, flujos)
	for i := 1; i <= pasos; i++ {
		x := math.Log(0.0001) + (math.Log(11)-math.Log(0.0001))*float64(i)/pasos
		r := math.Exp(x) - 1
		f, _ := VPN(r, flujos)
		if f == 0 {
			return r, nil
		}
		if (anteriorF < 0) != (f < 0) {
			lo, hi := math.Exp(anteriorX)-1, r
			flo := anteriorF
			for j := 0; j < 200; j++ {
				mid := (lo + hi) / 2
				fm, _ := VPN(mid, flujos)
				if math.Abs(fm) < 1e-12 || hi-lo < 1e-14 {
					return mid, nil
				}
				if (flo < 0) == (fm < 0) {
					lo, flo = mid, fm
				} else {
					hi = mid
				}
			}
			return (lo + hi) / 2, nil
		}
		anteriorX, anteriorF = x, f
	}
	return 0, errors.New("no se encontró TIR en (-0,9999; 10]")
}

// FlujoFechado es un flujo con fecha para XNPV/XIRR (año de 365 días).
type FlujoFechado struct {
	Fecha time.Time
	Monto float64
}

// XVPN descuenta flujos fechados a la fecha del primero: Σ M/(1+r)^(días/365).
func XVPN(tasa float64, flujos []FlujoFechado) (float64, error) {
	if tasa <= -1 || len(flujos) == 0 {
		return 0, errors.New("tasa mayor que -1 y al menos un flujo")
	}
	base := flujos[0].Fecha
	suma := 0.0
	for _, f := range flujos {
		anios := f.Fecha.Sub(base).Hours() / 24 / 365
		suma += f.Monto / math.Pow(1+tasa, anios)
	}
	return suma, nil
}

// XTIR busca la tasa que anula XVPN por bisección en (-0,9999; 10].
func XTIR(flujos []FlujoFechado) (float64, error) {
	if len(flujos) < 2 {
		return 0, errors.New("se necesitan al menos dos flujos")
	}
	lo, hi := -0.9999, 10.0
	flo, err := XVPN(lo, flujos)
	if err != nil {
		return 0, err
	}
	fhi, _ := XVPN(hi, flujos)
	if (flo < 0) == (fhi < 0) {
		return 0, errors.New("sin cambio de signo en (-0,9999; 10]: XTIR no acotada")
	}
	for i := 0; i < 200; i++ {
		mid := (lo + hi) / 2
		fm, _ := XVPN(mid, flujos)
		if math.Abs(fm) < 1e-10 || hi-lo < 1e-13 {
			return mid, nil
		}
		if (flo < 0) == (fm < 0) {
			lo, flo = mid, fm
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2, nil
}

// CuotaFrancesa: cuota fija de un préstamo amortizable (sistema francés).
// tasaPeriodo es la tasa por periodo de pago, no la anual.
func CuotaFrancesa(principal, tasaPeriodo float64, periodos int) (float64, error) {
	if principal < 0 || periodos <= 0 || tasaPeriodo <= -1 {
		return 0, errors.New("principal no negativo, periodos positivos, tasa > -1")
	}
	if tasaPeriodo == 0 {
		return principal / float64(periodos), nil
	}
	return principal * tasaPeriodo / (1 - math.Pow(1+tasaPeriodo, -float64(periodos))), nil
}

// FilaAmortizacion es una línea de la tabla de amortización francesa.
type FilaAmortizacion struct {
	Periodo int
	Cuota   float64
	Interes float64
	Capital float64
	Saldo   float64
}

// AmortizacionFrancesa genera la tabla completa; la última cuota ajusta el
// saldo a cero exacto (sin redondeo a pesos: eso es decisión de caja).
func AmortizacionFrancesa(principal, tasaPeriodo float64, periodos int) ([]FilaAmortizacion, error) {
	cuota, err := CuotaFrancesa(principal, tasaPeriodo, periodos)
	if err != nil {
		return nil, err
	}
	filas := make([]FilaAmortizacion, 0, periodos)
	saldo := principal
	for i := 1; i <= periodos; i++ {
		interes := saldo * tasaPeriodo
		capital := cuota - interes
		c := cuota
		if i == periodos {
			capital = saldo
			c = capital + interes
		}
		saldo -= capital
		filas = append(filas, FilaAmortizacion{i, c, interes, capital, saldo})
	}
	return filas, nil
}

// TasaEfectivaAnual convierte una tasa nominal anual capitalizable m veces.
func TasaEfectivaAnual(nominal float64, capitalizaciones int) (float64, error) {
	if capitalizaciones <= 0 {
		return 0, errors.New("capitalizaciones positivas")
	}
	return math.Pow(1+nominal/float64(capitalizaciones), float64(capitalizaciones)) - 1, nil
}

// TasaNominalAnual es la inversa de TasaEfectivaAnual.
func TasaNominalAnual(efectiva float64, capitalizaciones int) (float64, error) {
	if capitalizaciones <= 0 || efectiva <= -1 {
		return 0, errors.New("capitalizaciones positivas y efectiva > -1")
	}
	return float64(capitalizaciones) * (math.Pow(1+efectiva, 1/float64(capitalizaciones)) - 1), nil
}

// TasaPeriodoDesdeEfectivaAnual: (1+EA)^(1/m)-1.
func TasaPeriodoDesdeEfectivaAnual(efectiva float64, periodosAnio int) (float64, error) {
	if periodosAnio <= 0 || efectiva <= -1 {
		return 0, errors.New("periodos positivos y efectiva > -1")
	}
	return math.Pow(1+efectiva, 1/float64(periodosAnio)) - 1, nil
}

// ValorPresenteAnualidad: cuota constante pagada al final de cada periodo.
func ValorPresenteAnualidad(cuota, tasaPeriodo float64, periodos int) (float64, error) {
	if periodos < 0 || tasaPeriodo <= -1 {
		return 0, errors.New("periodos no negativos y tasa > -1")
	}
	if tasaPeriodo == 0 {
		return cuota * float64(periodos), nil
	}
	return cuota * (1 - math.Pow(1+tasaPeriodo, -float64(periodos))) / tasaPeriodo, nil
}

// ValorFuturoAnualidad: cuota constante al final de cada periodo.
func ValorFuturoAnualidad(cuota, tasaPeriodo float64, periodos int) (float64, error) {
	if periodos < 0 || tasaPeriodo <= -1 {
		return 0, errors.New("periodos no negativos y tasa > -1")
	}
	if tasaPeriodo == 0 {
		return cuota * float64(periodos), nil
	}
	return cuota * (math.Pow(1+tasaPeriodo, float64(periodos)) - 1) / tasaPeriodo, nil
}

// PaybackDescontado: periodos (con fracción interpolada) hasta recuperar la
// inversión con flujos descontados; -1 si no se recupera en el horizonte.
func PaybackDescontado(tasa float64, flujos []float64) (float64, error) {
	if tasa <= -1 || len(flujos) == 0 {
		return 0, errors.New("tasa > -1 y al menos un flujo")
	}
	acumulado := 0.0
	for t, f := range flujos {
		d := f / math.Pow(1+tasa, float64(t))
		if acumulado < 0 && acumulado+d >= 0 && d != 0 {
			return float64(t-1) + (-acumulado)/d, nil
		}
		acumulado += d
		if t == 0 && acumulado >= 0 {
			return 0, nil
		}
	}
	return -1, nil
}

// RelacionBeneficioCosto: VP de ingresos / VP de egresos (ambos listas desde t=0).
func RelacionBeneficioCosto(tasa float64, ingresos, egresos []float64) (float64, error) {
	vi, err := VPN(tasa, ingresos)
	if err != nil {
		return 0, err
	}
	ve, err := VPN(tasa, egresos)
	if err != nil {
		return 0, err
	}
	if ve == 0 {
		return 0, errors.New("valor presente de egresos cero")
	}
	return vi / ve, nil
}

// PuntoEquilibrioUnidades: costos fijos / (precio - costo variable unitario).
func PuntoEquilibrioUnidades(costosFijos, precio, costoVariable float64) (float64, error) {
	margen := precio - costoVariable
	if margen <= 0 {
		return 0, errors.New("margen de contribución no positivo: no hay equilibrio")
	}
	return costosFijos / margen, nil
}
