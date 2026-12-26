package modulos

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/iglm/chase/internal/nucleo/respaldo"
	"github.com/iglm/chase/internal/nuevas/almacen"
	"github.com/iglm/chase/internal/nuevas/almacigo"
	"github.com/iglm/chase/internal/nuevas/cosecha"
	"github.com/iglm/chase/internal/nuevas/costos"
	"github.com/iglm/chase/internal/nuevas/diario"
	"github.com/iglm/chase/internal/nuevas/ficha"
	"github.com/iglm/chase/internal/nuevas/fitosanitario"
	"github.com/iglm/chase/internal/nuevas/insumos"
)

const helpLote07 = "\n- chase modulos respaldo-probar <archivo.tar.gz>\n" +
	"- chase modulos almacen-cobertura <stock> <consumoDiario>\n" +
	"- chase modulos almacigo-plan <plantas> <reservaPct> <volumenBolsaL> <fracTierra> <fracArena> <fracMO> <germinacion> <semillasPorKg>\n" +
	"- chase modulos cosecha-factor <cerezaKg> <pergaminoSecoKg>\n" +
	"- chase modulos costos-equilibrio <costoFijoHa> <costoVarHa> <produccionCargasHa> <precioCarga>\n" +
	"- chase modulos diario-parsear <fecha|lote|labor[|cantidad unidad|nota]>\n" +
	"- chase modulos ficha-orcid <orcid>\n" +
	"- chase modulos fitosanitario-evaluar <k> <n> <umbral>\n" +
	"- chase modulos insumos-bultos <dosisKgHa> <areaHa> <presentacionKg>"

func runLote07(cmd string, rest []string) (string, bool, error) {
	switch cmd {
	case "respaldo-probar":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos respaldo-probar <archivo.tar.gz>")
		}
		n, err := respaldo.ProbarRestauracion(rest[0])
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("OK: %d archivos verificados", n), true, nil

	case "almacen-cobertura":
		nums, err := parseFloats(rest, 2, "uso: chase modulos almacen-cobertura <stock> <consumoDiario>")
		if err != nil {
			return "", true, err
		}
		dias, err := almacen.DiasCobertura([]almacen.Lote{{Producto: "item", Cantidad: nums[0]}}, "item", nums[1])
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("%.2f días de cobertura", dias), true, nil

	case "almacigo-plan":
		const usage = "uso: chase modulos almacigo-plan <plantas> <reservaPct> <volumenBolsaL> <fracTierra> <fracArena> <fracMO> <germinacion> <semillasPorKg>"
		if len(rest) != 8 {
			return "", true, fmt.Errorf("%s", usage)
		}
		plantas, err := strconv.Atoi(rest[0])
		if err != nil {
			return "", true, fmt.Errorf("plantas inválidas %q (%s)", rest[0], usage)
		}
		nums, err := parseFloats(rest[1:], 7, usage)
		if err != nil {
			return "", true, err
		}
		p, err := almacigo.Planificar(plantas, nums[0], nums[1], nums[2], nums[3], nums[4], nums[5], nums[6])
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("bolsas=%d sustrato=%.3fm3 (tierra=%.3f arena=%.3f mo=%.3f) semillas=%d semilla=%.3fkg",
			p.Bolsas, p.SustratoTotalM3, p.TierraM3, p.ArenaM3, p.MateriaOrganicaM3, p.Semillas, p.SemillaKg), true, nil

	case "cosecha-factor":
		nums, err := parseFloats(rest, 2, "uso: chase modulos cosecha-factor <cerezaKg> <pergaminoSecoKg>")
		if err != nil {
			return "", true, err
		}
		f, err := cosecha.FactorReal(nums[0], nums[1])
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("factor %.3f kg cereza/kg pergamino seco", f), true, nil

	case "costos-equilibrio":
		nums, err := parseFloats(rest, 4, "uso: chase modulos costos-equilibrio <costoFijoHa> <costoVarHa> <produccionCargasHa> <precioCarga>")
		if err != nil {
			return "", true, err
		}
		acts := []costos.Actividad{
			{Nombre: "fijos", Cantidad: 1, Unidad: "ha", PrecioUnit: nums[0], EsVariable: false},
			{Nombre: "variables", Cantidad: 1, Unidad: "ha", PrecioUnit: nums[1], EsVariable: true},
		}
		a, err := costos.Analizar(acts, nums[2], nums[3])
		if err != nil {
			return "", true, err
		}
		eq := "nunca"
		if a.EquilibrioCargas >= 0 {
			eq = fmt.Sprintf("%.2f cargas/ha", a.EquilibrioCargas)
		}
		return fmt.Sprintf("total=%.2f/ha costoCarga=%.2f ingreso=%.2f/ha margen=%.2f/ha precioMin=%.2f equilibrio=%s",
			a.CostoTotalHa, a.CostoPorCarga, a.IngresoHa, a.MargenHa, a.PrecioMinimo, eq), true, nil

	case "diario-parsear":
		if len(rest) == 0 {
			return "", true, fmt.Errorf("uso: chase modulos diario-parsear <fecha|lote|labor[|cantidad unidad|nota]>")
		}
		e, err := diario.ParseLinea(strings.Join(rest, " "))
		if err != nil {
			return "", true, err
		}
		out := fmt.Sprintf("%s | %s | %s", e.Fecha.Format("2006-01-02"), e.Lote.String(), e.Labor)
		if e.Cantidad > 0 || e.Unidad != "" {
			out += fmt.Sprintf(" | %g %s", e.Cantidad, e.Unidad)
		}
		if e.Nota != "" {
			out += " | " + e.Nota
		}
		return out, true, nil

	case "ficha-orcid":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos ficha-orcid <orcid>")
		}
		orcid := strings.TrimSpace(rest[0])
		if ficha.ORCIDValido(orcid) {
			return fmt.Sprintf("%s: válido", orcid), true, nil
		}
		return fmt.Sprintf("%s: inválido", orcid), true, nil

	case "fitosanitario-evaluar":
		const usage = "uso: chase modulos fitosanitario-evaluar <k> <n> <umbral>"
		if len(rest) != 3 {
			return "", true, fmt.Errorf("%s", usage)
		}
		k, err := strconv.Atoi(rest[0])
		if err != nil {
			return "", true, fmt.Errorf("k inválido %q (%s)", rest[0], usage)
		}
		n, err := strconv.Atoi(rest[1])
		if err != nil {
			return "", true, fmt.Errorf("n inválido %q (%s)", rest[1], usage)
		}
		umbral, err := strconv.ParseFloat(rest[2], 64)
		if err != nil {
			return "", true, fmt.Errorf("umbral inválido %q (%s)", rest[2], usage)
		}
		r, err := fitosanitario.Evaluar(k, n, umbral)
		if err != nil {
			return "", true, err
		}
		out := fmt.Sprintf("decision=%s incidencia=%.2f%% ic95=[%.2f%%,%.2f%%] umbral=%.2f%%",
			r.Decision, r.Incidencia*100, r.ICInferior*100, r.ICSuperior*100, r.Umbral*100)
		if r.Faltan > 0 {
			out += fmt.Sprintf(" faltan=%d", r.Faltan)
		}
		return out, true, nil

	case "insumos-bultos":
		nums, err := parseFloats(rest, 3, "uso: chase modulos insumos-bultos <dosisKgHa> <areaHa> <presentacionKg>")
		if err != nil {
			return "", true, err
		}
		bultos, sobrante, err := insumos.BultosParaArea(nums[0], nums[1], nums[2])
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("%d bultos (sobrante %.2f kg)", bultos, sobrante), true, nil

	default:
		return "", false, nil
	}
}
