package modulos

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/memoryledger"
	"github.com/iglm/chase/internal/missionruntime"
	"github.com/iglm/chase/internal/ml"
	"github.com/iglm/chase/internal/nucleo/evaluacion"
	"github.com/iglm/chase/internal/nucleo/mcp"
	"github.com/iglm/chase/internal/nucleo/memoria"
	"github.com/iglm/chase/internal/nucleo/multiagente"
	"github.com/iglm/chase/internal/nucleo/observabilidad"
	"github.com/iglm/chase/internal/nucleo/proyectos"
)

const helpLote06 = "\n- chase modulos memoria-libreta-proponer <fuente> <texto...>\n" +
	"- chase modulos mision-tokens <texto...>\n" +
	"- chase modulos ml-atipicos-iqr <factor> <v1> <v2>...\n" +
	"- chase modulos eval-suite-correr <archivo.json>\n" +
	"- chase modulos mcp-catalogo-listar <archivo.json>\n" +
	"- chase modulos nucleo-memoria-recordar <usuario> <clave> <valor> [procedencia]\n" +
	"- chase modulos multiagente-verificar <piezaID> <productor> <revisor> <verificador> <arbitro>\n" +
	"- chase modulos observabilidad-traza <corrida> <detalle...>\n" +
	"- chase modulos proyecto-tablero <proyecto> <dueno> <titulo...>"

func runLote06(cmd string, rest []string) (string, bool, error) {
	switch cmd {
	case "memoria-libreta-proponer":
		if len(rest) < 2 {
			return "", true, fmt.Errorf("uso: chase modulos memoria-libreta-proponer <fuente> <texto...>")
		}
		fuente := strings.TrimSpace(rest[0])
		texto := strings.TrimSpace(strings.Join(rest[1:], " "))
		if fuente == "" || texto == "" {
			return "", true, fmt.Errorf("fuente y texto son obligatorios")
		}
		var l memoryledger.Ledger
		id := l.Propose(texto, fuente)
		return fmt.Sprintf("id=%s estado=pendiente fuente=%s activas=%d texto=%s", id, fuente, len(l.Active()), texto), true, nil

	case "mision-tokens":
		if len(rest) == 0 {
			return "", true, fmt.Errorf("uso: chase modulos mision-tokens <texto...>")
		}
		texto := strings.Join(rest, " ")
		tokens := missionruntime.EstimateTokens(texto)
		hash := missionruntime.HashText(texto)
		citas := missionruntime.ExtractCitations(texto)
		return fmt.Sprintf("tokens=%d sha256=%s citas=%d", tokens, hash, len(citas)), true, nil

	case "ml-atipicos-iqr":
		if len(rest) < 5 {
			return "", true, fmt.Errorf("uso: chase modulos ml-atipicos-iqr <factor> <v1> <v2> [vN]")
		}
		factor, err := strconv.ParseFloat(rest[0], 64)
		if err != nil {
			return "", true, fmt.Errorf("factor inválido: %w", err)
		}
		vals := make([]float64, 0, len(rest)-1)
		for _, s := range rest[1:] {
			v, err := strconv.ParseFloat(s, 64)
			if err != nil {
				return "", true, fmt.Errorf("valor inválido %q: %w", s, err)
			}
			vals = append(vals, v)
		}
		inf, sup, err := ml.CercasIQR(vals, factor)
		if err != nil {
			return "", true, err
		}
		mask, err := ml.AtipicosIQR(vals, factor)
		if err != nil {
			return "", true, err
		}
		var atipicos []string
		for i, es := range mask {
			if es {
				atipicos = append(atipicos, strconv.FormatFloat(vals[i], 'f', -1, 64))
			}
		}
		if len(atipicos) == 0 {
			return fmt.Sprintf("cercas=[%.2f, %.2f] atipicos=ninguno", inf, sup), true, nil
		}
		return fmt.Sprintf("cercas=[%.2f, %.2f] atipicos=%s", inf, sup, strings.Join(atipicos, ",")), true, nil

	case "eval-suite-correr":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos eval-suite-correr <archivo.json>")
		}
		suite, err := evaluacion.Cargar(rest[0])
		if err != nil {
			return "", true, err
		}
		inf := suite.Correr(func(entrada string) (string, error) {
			return entrada, nil
		}, nil)
		var b strings.Builder
		fmt.Fprintf(&b, "pasan=%d/%d", inf.Pasan, inf.Total)
		for _, r := range inf.Resultados {
			estado := "ok"
			if !r.Pasa {
				estado = "fallo: " + r.Fallo
			}
			fmt.Fprintf(&b, "\n- %s: %s", r.CasoID, estado)
		}
		return b.String(), true, nil

	case "mcp-catalogo-listar":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos mcp-catalogo-listar <archivo.json>")
		}
		datos, err := os.ReadFile(rest[0])
		if err != nil {
			return "", true, err
		}
		catalogo, err := mcp.ParsearCatalogo(datos)
		if err != nil {
			return "", true, err
		}
		allow := make([]string, 0, len(catalogo))
		desc := make(map[string]string, len(catalogo))
		for _, h := range catalogo {
			allow = append(allow, h.Nombre)
			desc[h.Nombre] = h.Descripcion
		}
		noop := func(herramienta string, argumentos json.RawMessage) (json.RawMessage, error) {
			return json.RawMessage(`{}`), nil
		}
		cli := mcp.NuevoCliente(noop, catalogo, allow)
		nombres := cli.Herramientas()
		var b strings.Builder
		for _, n := range nombres {
			fmt.Fprintf(&b, "- %s: %s\n", n, desc[n])
		}
		return strings.TrimSpace(b.String()), true, nil

	case "nucleo-memoria-recordar":
		if len(rest) < 3 || len(rest) > 4 {
			return "", true, fmt.Errorf("uso: chase modulos nucleo-memoria-recordar <usuario> <clave> <valor> [procedencia]")
		}
		usuario, clave, valor := rest[0], rest[1], rest[2]
		procedencia := "cli"
		if len(rest) == 4 {
			procedencia = rest[3]
		}
		mem := memoria.Nueva()
		hecho, err := mem.Recordar(memoria.Hecho{
			Usuario:     usuario,
			Clave:       clave,
			Valor:       valor,
			Procedencia: procedencia,
			Confianza:   1.0,
		})
		if err != nil {
			return "", true, err
		}
		v, ok := mem.Vigente(usuario, clave)
		if !ok {
			return "", true, fmt.Errorf("hecho %s no quedó vigente", hecho.ID)
		}
		return fmt.Sprintf("id=%s usuario=%s clave=%s valor=%s procedencia=%s", v.ID, v.Usuario, v.Clave, v.Valor, v.Procedencia), true, nil

	case "multiagente-verificar":
		if len(rest) != 5 {
			return "", true, fmt.Errorf("uso: chase modulos multiagente-verificar <piezaID> <productor> <revisor> <verificador> <arbitro>")
		}
		piezaID, productor, revisor, verificador, arbitro := rest[0], rest[1], rest[2], rest[3], rest[4]
		mesa := multiagente.NuevaMesa()
		if err := mesa.Asignar(piezaID, "pieza "+piezaID, productor); err != nil {
			return "", true, err
		}
		if err := mesa.Dictaminar(piezaID, revisor, multiagente.Revisor, true, "revisión ok"); err != nil {
			return "", true, err
		}
		if err := mesa.Dictaminar(piezaID, verificador, multiagente.Verificador, true, "verificación ok"); err != nil {
			return "", true, err
		}
		veredicto, err := mesa.Arbitrar(piezaID, arbitro)
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("pieza=%s veredicto=%s", piezaID, veredicto), true, nil

	case "observabilidad-traza":
		if len(rest) < 2 {
			return "", true, fmt.Errorf("uso: chase modulos observabilidad-traza <corrida> <detalle...>")
		}
		corrida := rest[0]
		detalle := strings.Join(rest[1:], " ")
		tr := observabilidad.Nuevo()
		tr.Registrar(corrida, observabilidad.Decision, detalle, nil)
		tr.RegistrarCosto(corrida, "paso-cli", len(detalle), 0.0)
		return strings.TrimSpace(tr.Explicar(corrida)), true, nil

	case "proyecto-tablero":
		if len(rest) < 3 {
			return "", true, fmt.Errorf("uso: chase modulos proyecto-tablero <proyecto> <dueno> <titulo...>")
		}
		proyecto, dueno := rest[0], rest[1]
		titulo := strings.Join(rest[2:], " ")
		g := proyectos.Nuevo()
		c := g.Crear(proyecto, titulo, dueno, time.Now().Add(24*time.Hour))
		if err := g.Iniciar(c.ID); err != nil {
			return "", true, err
		}
		tab := g.Tablero(proyecto)
		return fmt.Sprintf("proyecto=%s compromiso=%s en_curso=%d bloqueados=%d vencidos=%d", tab.Proyecto, c.ID, tab.PorEstado[proyectos.EnCurso], len(tab.Bloqueados), len(tab.Vencidos)), true, nil

	default:
		return "", false, nil
	}
}
