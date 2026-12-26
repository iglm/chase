package modulos

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/iglm/chase/internal/cerebro"
	"github.com/iglm/chase/internal/chainlog"
	"github.com/iglm/chase/internal/concurrencia"
	"github.com/iglm/chase/internal/contextpack"
	"github.com/iglm/chase/internal/cosechap1"
	"github.com/iglm/chase/internal/costbasket"
	"github.com/iglm/chase/internal/costrouter"
	"github.com/iglm/chase/internal/datos"
	"github.com/iglm/chase/internal/debloat"
	"github.com/iglm/chase/internal/deploy"
)

const helpLote02 = "\n- chase modulos cerebro-verificar-cifras <respuesta> <evidencia>\n" +
	"- chase modulos chainlog-digest <texto>\n" +
	"- chase modulos concurrencia-map <trabajadores> <item1> [item2...]\n" +
	"- chase modulos contextpack-tokens <texto>\n" +
	"- chase modulos cosechap1-modelo <ramGB>\n" +
	"- chase modulos costbasket-medir <ok:tokens:ms> [...]\n" +
	"- chase modulos costrouter-elegir <estTokens> <minQuality> <nombre:cuota:costo1k:calidad:disponible> [...]\n" +
	"- chase modulos datos-numero-co <valor>\n" +
	"- chase modulos debloat-clasificar <paquete>\n" +
	"- chase modulos deploy-preview <servicio> <version>"

func runLote02(cmd string, rest []string) (string, bool, error) {
	switch cmd {
	case "cerebro-verificar-cifras":
		if len(rest) != 2 {
			return "", true, fmt.Errorf("uso: chase modulos cerebro-verificar-cifras <respuesta> <evidencia>")
		}
		mal := cerebro.VerificarCifras(rest[0], rest[1])
		if len(mal) == 0 {
			return "OK: todas las cifras están en la evidencia", true, nil
		}
		return fmt.Sprintf("sin respaldo: %s", strings.Join(mal, ", ")), true, nil

	case "chainlog-digest":
		if len(rest) == 0 {
			return "", true, fmt.Errorf("uso: chase modulos chainlog-digest <texto>")
		}
		return chainlog.ContentDigest([]byte(strings.Join(rest, " "))), true, nil

	case "concurrencia-map":
		if len(rest) < 2 {
			return "", true, fmt.Errorf("uso: chase modulos concurrencia-map <trabajadores> <item1> [item2...]")
		}
		trab, err := strconv.Atoi(rest[0])
		if err != nil || trab <= 0 {
			return "", true, fmt.Errorf("trabajadores inválido %q (debe ser entero > 0)", rest[0])
		}
		items := rest[1:]
		res := concurrencia.Map(context.Background(), items, concurrencia.Opciones{Trabajadores: trab}, func(_ context.Context, s string) (string, error) {
			return fmt.Sprintf("%s(%d)", s, len(s)), nil
		})
		var b strings.Builder
		for _, r := range res {
			if r.Err != nil {
				fmt.Fprintf(&b, "%d: ERROR %v\n", r.Indice, r.Err)
			} else {
				fmt.Fprintf(&b, "%d: %s\n", r.Indice, r.Valor)
			}
		}
		fmt.Fprintf(&b, "huerfanos=%d", concurrencia.Huerfanos())
		return b.String(), true, nil

	case "contextpack-tokens":
		if len(rest) == 0 {
			return "", true, fmt.Errorf("uso: chase modulos contextpack-tokens <texto>")
		}
		txt := strings.Join(rest, " ")
		return fmt.Sprintf("%d tokens estimados (%d bytes)", contextpack.EstimateTokens(txt), len(txt)), true, nil

	case "cosechap1-modelo":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos cosechap1-modelo <ramGB>")
		}
		ram, err := strconv.Atoi(rest[0])
		if err != nil || ram < 0 {
			return "", true, fmt.Errorf("ramGB inválido %q (debe ser entero >= 0)", rest[0])
		}
		return cosechap1.ModeloLocal(ram), true, nil

	case "costbasket-medir":
		if len(rest) == 0 {
			return "", true, fmt.Errorf("uso: chase modulos costbasket-medir <ok:tokens:ms> [...]")
		}
		results := make([]costbasket.Result, 0, len(rest))
		for i, raw := range rest {
			parts := strings.Split(raw, ":")
			if len(parts) != 3 {
				return "", true, fmt.Errorf("entrada inválida %q (esperado ok:tokens:ms)", raw)
			}
			okVal, err := strconv.ParseBool(parts[0])
			if err != nil {
				return "", true, fmt.Errorf("booleano inválido %q en %q", parts[0], raw)
			}
			tokens, err := strconv.Atoi(parts[1])
			if err != nil || tokens < 0 {
				return "", true, fmt.Errorf("tokens inválido %q en %q", parts[1], raw)
			}
			ms, err := strconv.ParseInt(parts[2], 10, 64)
			if err != nil || ms < 0 {
				return "", true, fmt.Errorf("ms inválido %q en %q", parts[2], raw)
			}
			results = append(results, costbasket.Result{
				Task:    fmt.Sprintf("t%d", i+1),
				Success: okVal,
				Tokens:  tokens,
				Millis:  ms,
			})
		}
		rep := costbasket.Measure(results)
		return fmt.Sprintf("tasks=%d successes=%d failureRate=%.2f costPerSuccess=%.2f p50=%dms p95=%dms",
			rep.Tasks, rep.Successes, rep.FailureRate, rep.CostPerSuccess, rep.P50Millis, rep.P95Millis), true, nil

	case "costrouter-elegir":
		if len(rest) < 3 {
			return "", true, fmt.Errorf("uso: chase modulos costrouter-elegir <estTokens> <minQuality> <nombre:cuota:costo1k:calidad:disponible> [...]")
		}
		estTokens, err := strconv.Atoi(rest[0])
		if err != nil || estTokens < 0 {
			return "", true, fmt.Errorf("estTokens inválido %q", rest[0])
		}
		minQuality, err := strconv.Atoi(rest[1])
		if err != nil {
			return "", true, fmt.Errorf("minQuality inválido %q", rest[1])
		}
		ps := make([]costrouter.Provider, 0, len(rest)-2)
		for _, raw := range rest[2:] {
			parts := strings.Split(raw, ":")
			if len(parts) != 5 {
				return "", true, fmt.Errorf("proveedor inválido %q (esperado nombre:cuota:costo1k:calidad:disponible)", raw)
			}
			quota, err := strconv.Atoi(parts[1])
			if err != nil {
				return "", true, fmt.Errorf("cuota inválida %q en %q", parts[1], raw)
			}
			cost1k, err := strconv.ParseFloat(parts[2], 64)
			if err != nil {
				return "", true, fmt.Errorf("costo1k inválido %q en %q", parts[2], raw)
			}
			quality, err := strconv.Atoi(parts[3])
			if err != nil {
				return "", true, fmt.Errorf("calidad inválida %q en %q", parts[3], raw)
			}
			avail, err := strconv.ParseBool(parts[4])
			if err != nil {
				return "", true, fmt.Errorf("disponible inválido %q en %q", parts[4], raw)
			}
			ps = append(ps, costrouter.Provider{
				Name:         parts[0],
				QuotaLeft:    quota,
				CostPer1kCOP: cost1k,
				Quality:      quality,
				Available:    avail,
			})
		}
		dec, ok := costrouter.Choose(ps, estTokens, minQuality)
		if !ok {
			return "sin proveedor elegible", true, nil
		}
		return fmt.Sprintf("provider=%s estCOP=%.2f reason=%s", dec.Provider, dec.EstCOP, dec.Reason), true, nil

	case "datos-numero-co":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos datos-numero-co <valor>")
		}
		v, err := datos.NumeroCO(rest[0])
		if err != nil {
			return "", true, err
		}
		return strconv.FormatFloat(v, 'f', -1, 64), true, nil

	case "debloat-clasificar":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos debloat-clasificar <paquete>")
		}
		zona, e := debloat.Clasificar(rest[0])
		pkg := e.Paquete
		if pkg == "" {
			pkg = rest[0]
		}
		return fmt.Sprintf("paquete=%s zona=%s nombre=%s motivo=%s", pkg, zona, e.Nombre, e.Motivo), true, nil

	case "deploy-preview":
		if len(rest) != 2 {
			return "", true, fmt.Errorf("uso: chase modulos deploy-preview <servicio> <version>")
		}
		svc, ok := deploy.Find(rest[0])
		if !ok {
			cat := deploy.Catalog()
			names := make([]string, 0, len(cat))
			for _, s := range cat {
				names = append(names, s.Name)
			}
			return "", true, fmt.Errorf("servicio desconocido %q (disponibles: %s)", rest[0], strings.Join(names, ", "))
		}
		return deploy.Preview(svc, rest[1]), true, nil

	default:
		return "", false, nil
	}
}
