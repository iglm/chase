package tools

import (
	"fmt"
	"strings"

	"github.com/iglm/chase/internal/biz"
	"github.com/iglm/chase/internal/estadistica"
	"github.com/iglm/chase/internal/graficos"
	"github.com/iglm/chase/internal/trading"
)

// Wave20SuiteCatalog exposes 7 deterministic 0-token tools wired from the
// 20-subagent pure-Go expansion (charts, non-parametric stats, SaaS BI,
// NPV/IRR, paper VaR/CVaR/bootstrap drawdown, and Pine Script v5 templates).
func Wave20SuiteCatalog() []Tool {
	return []Tool{
		{
			Name:        "sparkline-svg",
			Aliases:     []string{"sparkline", "minigrafico-svg"},
			Description: "Genera un sparkline SVG compacto e inline desde una serie numérica, a 0 tokens.",
			Examples:    []string{"sparkline-svg: 10, 12, 11, 14, 18, 16, 20"},
		},
		{
			Name:        "area-svg",
			Aliases:     []string{"grafico-area"},
			Description: "Genera un gráfico de área SVG desde una serie numérica usando internal/graficos, a 0 tokens.",
			Examples:    []string{"area-svg: titulo=Ingresos | 10, 15, 13, 22, 28"},
		},
		{
			Name:        "mann-whitney",
			Aliases:     []string{"wilcoxon-rank", "u-mann-whitney"},
			Description: "Prueba no paramétrica Mann-Whitney U (con corrección por empates) para comparar dos muestras, a 0 tokens.",
			Examples:    []string{"mann-whitney: 10, 12, 11, 13 || 14, 16, 15, 18"},
		},
		{
			Name:        "saas-nrr",
			Aliases:     []string{"retencion-saas", "nrr-grr"},
			Description: "Calcula NRR, GRR y churn rate SaaS desde start, expansion, contraction y churn MRR, a 0 tokens.",
			Examples:    []string{"saas-nrr: inicio=10000, expansion=1500, contraccion=300, churn=500"},
		},
		{
			Name:        "van-tir",
			Aliases:     []string{"npv-irr", "flujo-caja"},
			Description: "Calcula VAN (NPV) a una tasa dada y TIR (IRR) por bisección desde flujos de caja, a 0 tokens.",
			Examples:    []string{"van-tir: tasa=0.10 | -1000, 400, 400, 500"},
		},
		{
			Name:        "var-paper",
			Aliases:     []string{"cvar-paper", "riesgo-cola-paper"},
			Description: "Métricas de riesgo paper-only (0 tokens, sin órdenes reales): VaR histórico, CVaR, Sharpe anualizado (252/365) y drawdown bootstrap.",
			Examples:    []string{"var-paper: alfa=0.95, periodos=252 | -0.02, 0.01, 0.03, -0.01, 0.02, -0.04, 0.015"},
		},
		{
			Name:        "pine-plantilla",
			Aliases:     []string{"pine-v5", "estrategia-pine"},
			Description: "Genera y valida plantillas Pine Script v5 (bollinger, macd, donchian, supertrend) con alertas JSON, a 0 tokens.",
			Examples:    []string{"pine-plantilla: tipo=bollinger | nombre=BB Chase"},
		},
	}
}

var wave20Prefixes = []struct {
	name     string
	prefixes []string
}{
	{"sparkline-svg", []string{"sparkline-svg:", "sparkline:", "minigrafico-svg:"}},
	{"area-svg", []string{"area-svg:", "grafico-area:"}},
	{"mann-whitney", []string{"mann-whitney:", "wilcoxon-rank:", "u-mann-whitney:"}},
	{"saas-nrr", []string{"saas-nrr:", "retencion-saas:", "nrr-grr:"}},
	{"van-tir", []string{"van-tir:", "npv-irr:", "flujo-caja:"}},
	{"var-paper", []string{"var-paper:", "cvar-paper:", "riesgo-cola-paper:"}},
	{"pine-plantilla", []string{"pine-plantilla:", "pine-v5:", "estrategia-pine:"}},
}

func tryWave20Suite(payload, folded string) (string, bool) {
	for _, entry := range wave20Prefixes {
		for _, p := range entry.prefixes {
			if strings.HasPrefix(folded, p) {
				body := strings.TrimSpace(payloadAfterPrefix(payload, p))
				if body == "" {
					return fmt.Sprintf("Error en `%s`: faltan datos.", entry.name), true
				}
				switch entry.name {
				case "sparkline-svg":
					return runSparklineSVG(body), true
				case "area-svg":
					return runAreaSVG(body), true
				case "mann-whitney":
					return runMannWhitney(body), true
				case "saas-nrr":
					return runSaaSNRR(body), true
				case "van-tir":
					return runVANTIR(body), true
				case "var-paper":
					return runVaRPaper(body), true
				case "pine-plantilla":
					return runPinePlantilla(body), true
				}
			}
		}
	}
	return "", false
}

func runSparklineSVG(body string) string {
	vals := parseSeriesFloats(body)
	svg, err := graficos.SparklineSVG(vals, 160, 40, "")
	if err != nil {
		return fmt.Sprintf("Error en `sparkline-svg`: %v", err)
	}
	return svg
}

func runAreaSVG(body string) string {
	opts := graficos.Opciones{Titulo: "Área", Ancho: 560, Alto: 260}
	data := body
	if idx := strings.LastIndex(body, "|"); idx >= 0 {
		kv := mKV(body[:idx])
		if t, ok := kv["titulo"]; ok && strings.TrimSpace(t) != "" {
			opts.Titulo = strings.TrimSpace(t)
		}
		data = body[idx+1:]
	}
	vals := parseSeriesFloats(data)
	if len(vals) == 0 {
		return "Error en `area-svg`: faltan valores numéricos."
	}
	pts := make([]graficos.Punto, len(vals))
	for i, v := range vals {
		pts[i] = graficos.Punto{X: float64(i + 1), Y: v}
	}
	svg, err := graficos.AreaSVG([]graficos.SerieXY{{Nombre: opts.Titulo, Puntos: pts}}, opts)
	if err != nil {
		return fmt.Sprintf("Error en `area-svg`: %v", err)
	}
	return svg
}

func runMannWhitney(body string) string {
	parts := strings.SplitN(body, "||", 2)
	if len(parts) != 2 {
		return "Error en `mann-whitney`: separa las dos muestras con `||`."
	}
	a := parseSeriesFloats(parts[0])
	b := parseSeriesFloats(parts[1])
	u, z, p, err := estadistica.MannWhitneyU(a, b)
	if err != nil {
		return fmt.Sprintf("Error en `mann-whitney`: %v", err)
	}
	sig := "no significativa (p ≥ 0.05)"
	if p < 0.05 {
		sig = "significativa (p < 0.05)"
	}
	return fmt.Sprintf("Mann-Whitney U (0 tokens): U=%.2f | z=%.3f | p=%.4g (%s)", u, z, p, sig)
}

func runSaaSNRR(body string) string {
	kv := mKV(body)
	start, okS := mKVNum(kv, "inicio")
	exp, _ := mKVNum(kv, "expansion")
	con, _ := mKVNum(kv, "contraccion")
	ch, _ := mKVNum(kv, "churn")
	if !okS {
		return "Error en `saas-nrr`: falta `inicio=` (MRR inicial)."
	}
	res, err := biz.SaaSRetention(start, exp, con, ch)
	if err != nil {
		return fmt.Sprintf("Error en `saas-nrr`: %v", err)
	}
	return fmt.Sprintf("Retención SaaS (0 tokens): NRR=%.2f%% | GRR=%.2f%% | Churn=%.2f%%", res.NRR, res.GRR, res.ChurnRate)
}

func runVANTIR(body string) string {
	rate := 0.10
	data := body
	if idx := strings.Index(body, "|"); idx >= 0 {
		kv := mKV(body[:idx])
		if v, ok := mKVNum(kv, "tasa"); ok {
			rate = v
		}
		data = body[idx+1:]
	}
	cfs := parseSeriesFloats(data)
	if len(cfs) < 2 {
		return "Error en `van-tir`: se necesitan al menos 2 flujos de caja."
	}
	npv := biz.NPV(rate, cfs)
	irr, err := biz.IRR(cfs)
	if err != nil {
		return fmt.Sprintf("VAN/TIR (0 tokens): VAN(%.1f%%)=%.2f | TIR: %v", rate*100, npv, err)
	}
	return fmt.Sprintf("VAN/TIR (0 tokens): VAN(%.1f%%)=%.2f | TIR=%.2f%%", rate*100, npv, irr*100)
}

func runVaRPaper(body string) string {
	alpha := 0.95
	periods := 252
	data := body
	if idx := strings.Index(body, "|"); idx >= 0 {
		kv := mKV(body[:idx])
		if v, ok := mKVNum(kv, "alfa"); ok {
			alpha = v
		}
		if v, ok := mKVNum(kv, "periodos"); ok && v >= 1 {
			periods = int(v)
		}
		data = body[idx+1:]
	}
	rets := parseSeriesFloats(data)
	v, errV := trading.HistoricalVaR(rets, alpha)
	if errV != nil {
		return fmt.Sprintf("Error en `var-paper`: %v", errV)
	}
	cv, _ := trading.HistoricalCVaR(rets, alpha)
	sh := trading.SharpeAnnualized(rets, 0, periods)
	mc, errMC := trading.BootstrapDrawdown(rets, 200, 42)
	extra := ""
	if errMC == nil {
		extra = fmt.Sprintf(" | DD bootstrap (med=%.2f%%, P95=%.2f%%, peor=%.2f%%)", mc.MedianDD*100, mc.P95DD*100, mc.WorstDD*100)
	}
	return fmt.Sprintf("Riesgo PAPER (α=%.2f, %d periodos/año, 0 tokens): VaR=%.2f%% | CVaR=%.2f%% | Sharpe=%.2f%s", alpha, periods, v*100, cv*100, sh, extra)
}

func runPinePlantilla(body string) string {
	kv := mKV(body)
	kind := kv["tipo"]
	if kind == "" {
		kind = strings.TrimSpace(body)
	}
	name := kv["nombre"]
	if name == "" {
		name = "Chase Strategy"
	}
	code, err := GeneratePineTemplate(kind, name)
	if err != nil {
		return fmt.Sprintf("Error en `pine-plantilla`: %v", err)
	}
	if issues := ValidatePineV5(code); len(issues) > 0 {
		return fmt.Sprintf("Error en `pine-plantilla`: validación v5 reportó %s", strings.Join(issues, "; "))
	}
	return code
}
