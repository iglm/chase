// Package modulos exposes real, zero-token CLI entrypoints for pure-Go
// internal packages (campo agronomy, androidplan, agenteng token estimator).
package modulos

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/iglm/chase/internal/agenteng"
	"github.com/iglm/chase/internal/androidplan"
	"github.com/iglm/chase/internal/campo"
	"github.com/iglm/chase/internal/campo/aspersion"
	"github.com/iglm/chase/internal/campo/calidadagua"
	"github.com/iglm/chase/internal/campo/enmiendas"
	"github.com/iglm/chase/internal/campo/et0"
	"github.com/iglm/chase/internal/campo/gradosdia"
	"github.com/iglm/chase/internal/campo/poblacion"
	"github.com/iglm/chase/internal/campo/riego"
	"github.com/iglm/chase/internal/campo/suelo"
)

// Help returns the compact catalog of wired pure-Go modules.
func Help() string {
	return "Módulos Go puros cableados (0 tokens):\n" +
		"- chase modulos tokens <texto>\n" +
		"- chase modulos androidplan <totalGB> <ocupadoGB> <ramVirtualGB>\n" +
		"- chase modulos distancia <lat1> <lon1> <lat2> <lon2>\n" +
		"- chase modulos et0-es <tempC>\n" +
		"- chase modulos riego-vol <laminaMm> <areaHa>\n" +
		"- chase modulos gradosdia <tmax> <tmin> <base> <techo>\n" +
		"- chase modulos aspersion <tasaLHa> <velKmH> <espM>\n" +
		"- chase modulos agua-ras <na> <ca> <mg>\n" +
		"- chase modulos cal <alMeq100g> <factor>\n" +
		"- chase modulos poblacion <entreSurcosM> <entrePlantasM>\n" +
		"- chase modulos suelo-textura <arena> <limo> <arcilla>" +
		helpBatch2 + helpLote01 + helpLote02 + helpLote03 + helpLote04 +
		helpLote05 + helpLote06 + helpLote07 + helpLote08 + helpLote09 + helpLote10
}

// Run dispatches a pure-Go module command with real validation.
func Run(args []string) (string, error) {
	if len(args) == 0 || args[0] == "ayuda" || args[0] == "help" || args[0] == "lista" {
		return Help(), nil
	}
	cmd := strings.ToLower(strings.TrimSpace(args[0]))
	rest := args[1:]

	for _, fn := range []func(string, []string) (string, bool, error){
		runBatch2,
		runLote01, runLote02, runLote03, runLote04, runLote05,
		runLote06, runLote07, runLote08, runLote09, runLote10,
	} {
		if out, ok, err := fn(cmd, rest); ok {
			return out, err
		}
	}

	switch cmd {
	case "tokens":
		if len(rest) == 0 {
			return "", fmt.Errorf("uso: chase modulos tokens <texto>")
		}
		txt := strings.Join(rest, " ")
		return fmt.Sprintf("%d tokens estimados (%d bytes)", agenteng.EstimateTokens(txt), len(txt)), nil

	case "androidplan":
		nums, err := parseFloats(rest, 3, "uso: chase modulos androidplan <totalGB> <ocupadoGB> <ramVirtualGB>")
		if err != nil {
			return "", err
		}
		return androidplan.Diagnosticar(androidplan.Estado{
			TotalGB:      nums[0],
			OcupadoGB:    nums[1],
			RAMVirtualGB: nums[2],
		}), nil

	case "distancia":
		nums, err := parseFloats(rest, 4, "uso: chase modulos distancia <lat1> <lon1> <lat2> <lon2>")
		if err != nil {
			return "", err
		}
		d := campo.DistanciaM(campo.Punto{Lat: nums[0], Lon: nums[1]}, campo.Punto{Lat: nums[2], Lon: nums[3]})
		return fmt.Sprintf("%.2f m", d), nil

	case "et0-es":
		nums, err := parseFloats(rest, 1, "uso: chase modulos et0-es <tempC>")
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%.4f kPa", et0.PresionSaturacion(nums[0])), nil

	case "riego-vol":
		nums, err := parseFloats(rest, 2, "uso: chase modulos riego-vol <laminaMm> <areaHa>")
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%.2f m3", riego.VolumenM3(nums[0], nums[1])), nil

	case "gradosdia":
		nums, err := parseFloats(rest, 4, "uso: chase modulos gradosdia <tmax> <tmin> <base> <techo>")
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%.2f GDD", gradosdia.GradosDiaDia(nums[0], nums[1], nums[2], nums[3])), nil

	case "aspersion":
		nums, err := parseFloats(rest, 3, "uso: chase modulos aspersion <tasaLHa> <velKmH> <espM>")
		if err != nil {
			return "", err
		}
		q, err := aspersion.CaudalBoquilla(nums[0], nums[1], nums[2])
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%.4f L/min", q), nil

	case "agua-ras":
		nums, err := parseFloats(rest, 3, "uso: chase modulos agua-ras <na> <ca> <mg>")
		if err != nil {
			return "", err
		}
		v, err := calidadagua.RAS(nums[0], nums[1], nums[2])
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("RAS=%.3f", v), nil

	case "cal":
		nums, err := parseFloats(rest, 2, "uso: chase modulos cal <alMeq100g> <factor>")
		if err != nil {
			return "", err
		}
		v, err := enmiendas.CalPorAluminio(nums[0], nums[1])
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%.3f t/ha", v), nil

	case "poblacion":
		nums, err := parseFloats(rest, 2, "uso: chase modulos poblacion <entreSurcosM> <entrePlantasM>")
		if err != nil {
			return "", err
		}
		v, err := poblacion.PlantasHaMarco(nums[0], nums[1])
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%.0f plantas/ha", v), nil

	case "suelo-textura":
		nums, err := parseFloats(rest, 3, "uso: chase modulos suelo-textura <arena> <limo> <arcilla>")
		if err != nil {
			return "", err
		}
		cls, err := suelo.TexturaUSDA(nums[0], nums[1], nums[2])
		if err != nil {
			return "", err
		}
		return string(cls), nil

	default:
		return "", fmt.Errorf("módulo desconocido %q\n%s", cmd, Help())
	}
}

func parseFloats(args []string, need int, usage string) ([]float64, error) {
	if len(args) != need {
		return nil, fmt.Errorf("%s", usage)
	}
	out := make([]float64, need)
	for i, s := range args {
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return nil, fmt.Errorf("valor numérico inválido %q (%s)", s, usage)
		}
		out[i] = v
	}
	return out, nil
}
