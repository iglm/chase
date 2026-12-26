package biz

// Calculadora determinista de colas M/M/c (Erlang-C) para operaciones y BI en Go puro.
// Sin dependencias externas ni red; solo biblioteca estándar.

import (
	"fmt"
	"math"
)

// MMcResult contiene las métricas analíticas en estado estacionario de una cola M/M/c (Erlang-C).
type MMcResult struct {
	ArrivalRate float64 // λ: tasa de llegadas
	ServiceRate float64 // μ: tasa de servicio por servidor
	Servers     int     // c: número de servidores
	Rho         float64 // ρ = λ / (c * μ): utilización por servidor
	WaitProb    float64 // P(W > 0): probabilidad de espera en cola (Erlang-C)
	Lq          float64 // número medio de clientes en cola
	Ls          float64 // número medio de clientes en el sistema
	Wq          float64 // tiempo medio de espera en cola
	Ws          float64 // tiempo medio total en el sistema
}

// AnalyzeMMc calcula las métricas exactas en estado estacionario de una cola M/M/c
// usando la fórmula de Erlang-C.
//
// Usa la recurrencia numéricamente estable de Erlang-B para evitar desbordamientos
// de factorial cuando el número de servidores o el tráfico ofrecido es alto.
// Devuelve error si los parámetros no son finitos/válidos o si la cola es inestable (ρ >= 1).
func AnalyzeMMc(arrivalRate, serviceRate float64, servers int) (MMcResult, error) {
	if math.IsNaN(arrivalRate) || math.IsInf(arrivalRate, 0) || arrivalRate < 0 {
		return MMcResult{}, fmt.Errorf("simqueue: arrivalRate debe ser un número finito >= 0")
	}
	if math.IsNaN(serviceRate) || math.IsInf(serviceRate, 0) || serviceRate <= 0 {
		return MMcResult{}, fmt.Errorf("simqueue: serviceRate debe ser un número finito > 0")
	}
	if servers < 1 {
		return MMcResult{}, fmt.Errorf("simqueue: servers debe ser >= 1")
	}

	offeredLoad := arrivalRate / serviceRate // a = λ / μ (Erlangs)
	rho := offeredLoad / float64(servers)    // ρ = λ / (c * μ)

	if math.IsNaN(rho) || math.IsInf(rho, 0) || rho >= 1 {
		return MMcResult{}, fmt.Errorf("simqueue: cola inestable (rho=%.4f >= 1)", rho)
	}

	if arrivalRate == 0 {
		return MMcResult{
			ArrivalRate: 0,
			ServiceRate: serviceRate,
			Servers:     servers,
			Rho:         0,
			WaitProb:    0,
			Lq:          0,
			Ls:          0,
			Wq:          0,
			Ws:          1 / serviceRate,
		}, nil
	}

	// Recurrencia estable de Erlang-B:
	//   B(0, a) = 1
	//   B(k, a) = (a * B(k-1, a)) / (k + a * B(k-1, a))
	b := 1.0
	for k := 1; k <= servers; k++ {
		num := offeredLoad * b
		b = num / (float64(k) + num)
	}

	// Conversión exacta de Erlang-B a Erlang-C:
	//   C(c, a) = B(c, a) / (1 - ρ * (1 - B(c, a)))
	waitProb := b / (1 - rho*(1-b))

	lq := waitProb * rho / (1 - rho)
	ls := lq + offeredLoad
	wq := lq / arrivalRate
	ws := wq + 1/serviceRate

	return MMcResult{
		ArrivalRate: arrivalRate,
		ServiceRate: serviceRate,
		Servers:     servers,
		Rho:         rho,
		WaitProb:    waitProb,
		Lq:          lq,
		Ls:          ls,
		Wq:          wq,
		Ws:          ws,
	}, nil
}
