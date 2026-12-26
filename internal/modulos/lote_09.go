package modulos

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/parsers"
	"github.com/iglm/chase/internal/red/dns"
	"github.com/iglm/chase/internal/red/graphql"
	"github.com/iglm/chase/internal/red/httpreintentos"
	"github.com/iglm/chase/internal/red/mqtt"
	"github.com/iglm/chase/internal/red/pingtcp"
	"github.com/iglm/chase/internal/red/rdap"
	"github.com/iglm/chase/internal/red/rest"
	"github.com/iglm/chase/internal/red/robots"
)

const helpLote09 = "\n- chase modulos parsers-validar <estado> [cita texto...]\n" +
	"- chase modulos red-dns <tipo> <nombre> [servidor] [udp|tcp]\n" +
	"- chase modulos red-graphql <url> <consulta> [variablesJSON]\n" +
	"- chase modulos red-http-get <url> [maxIntentos]\n" +
	"- chase modulos red-mqtt-coincide <filtro> <tema>\n" +
	"- chase modulos red-ping-tcp <host:puerto> [intentos]\n" +
	"- chase modulos red-rdap-dominio <archivo.json>\n" +
	"- chase modulos red-rest-get <url>\n" +
	"- chase modulos red-robots-check <archivo> <userAgent> <ruta>"

func runLote09(cmd string, restArgs []string) (string, bool, error) {
	switch cmd {
	case "parsers-validar":
		if len(restArgs) < 1 || len(restArgs) == 2 {
			return "", true, fmt.Errorf("uso: chase modulos parsers-validar <estado> [cita texto...]")
		}
		s := parsers.Salida{Estado: restArgs[0]}
		if len(restArgs) >= 3 {
			s.Fragmentos = []parsers.Fragmento{
				{Cita: restArgs[1], Texto: strings.Join(restArgs[2:], " ")},
			}
		}
		if err := parsers.Validar(s); err != nil {
			return "", true, err
		}
		return fmt.Sprintf("OK: salida válida (%s)", s.Estado), true, nil

	case "red-dns":
		if len(restArgs) < 2 || len(restArgs) > 4 {
			return "", true, fmt.Errorf("uso: chase modulos red-dns <tipo> <nombre> [servidor] [udp|tcp]")
		}
		c := &dns.Consultor{Timeout: 5 * time.Second}
		if len(restArgs) >= 3 {
			c.Servidor = restArgs[2]
		}
		if len(restArgs) == 4 {
			t := strings.ToLower(restArgs[3])
			if t != "udp" && t != "tcp" {
				return "", true, fmt.Errorf("transporte inválido %q (usa udp o tcp)", restArgs[3])
			}
			c.Transporte = t
		}
		lineas, err := c.Consultar(context.Background(), restArgs[0], restArgs[1])
		if err != nil {
			return "", true, err
		}
		if len(lineas) == 0 {
			return "sin registros", true, nil
		}
		return strings.Join(lineas, "\n"), true, nil

	case "red-graphql":
		if len(restArgs) < 2 || len(restArgs) > 3 {
			return "", true, fmt.Errorf("uso: chase modulos red-graphql <url> <consulta> [variablesJSON]")
		}
		var vars map[string]any
		if len(restArgs) == 3 {
			if err := json.Unmarshal([]byte(restArgs[2]), &vars); err != nil {
				return "", true, fmt.Errorf("variablesJSON inválido: %w", err)
			}
		}
		c := &graphql.Cliente{URL: restArgs[0]}
		var out json.RawMessage
		if err := c.Ejecutar(context.Background(), restArgs[1], vars, &out); err != nil {
			return "", true, err
		}
		if len(out) == 0 {
			return "{}", true, nil
		}
		return string(out), true, nil

	case "red-http-get":
		if len(restArgs) < 1 || len(restArgs) > 2 {
			return "", true, fmt.Errorf("uso: chase modulos red-http-get <url> [maxIntentos]")
		}
		c := httpreintentos.Nuevo()
		if len(restArgs) == 2 {
			n, err := strconv.Atoi(restArgs[1])
			if err != nil || n < 1 {
				return "", true, fmt.Errorf("maxIntentos inválido %q (usa entero >= 1)", restArgs[1])
			}
			c.MaxIntentos = n
		}
		resp, err := c.Get(context.Background(), restArgs[0])
		if err != nil {
			return "", true, err
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("HTTP %d %s\n%s", resp.StatusCode, http.StatusText(resp.StatusCode), strings.TrimSpace(string(body))), true, nil

	case "red-mqtt-coincide":
		if len(restArgs) != 2 {
			return "", true, fmt.Errorf("uso: chase modulos red-mqtt-coincide <filtro> <tema>")
		}
		ok := mqtt.Coincide(restArgs[0], restArgs[1])
		return fmt.Sprintf("coincide=%t", ok), true, nil

	case "red-ping-tcp":
		if len(restArgs) < 1 || len(restArgs) > 2 {
			return "", true, fmt.Errorf("uso: chase modulos red-ping-tcp <host:puerto> [intentos]")
		}
		n := 1
		if len(restArgs) == 2 {
			parsed, err := strconv.Atoi(restArgs[1])
			if err != nil || parsed < 1 {
				return "", true, fmt.Errorf("intentos inválido %q (usa entero >= 1)", restArgs[1])
			}
			n = parsed
		}
		res, err := pingtcp.Serie(context.Background(), restArgs[0], n, 0, 3*time.Second)
		if err != nil {
			return "", true, err
		}
		out := fmt.Sprintf("%s: %d/%d exitos, perdidos=%d, min=%s avg=%s max=%s",
			res.Direccion, res.Exitos, res.Intentos, res.Perdidos, res.Minimo, res.Promedio, res.Maximo)
		if res.Exitos == 0 && len(res.Errores) > 0 {
			out += fmt.Sprintf(" (error: %v)", res.Errores[0])
		}
		return out, true, nil

	case "red-rdap-dominio":
		if len(restArgs) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos red-rdap-dominio <archivo.json>")
		}
		f, err := os.Open(restArgs[0])
		if err != nil {
			return "", true, err
		}
		defer f.Close()
		d, err := rdap.AnalizarDominio(f)
		if err != nil {
			return "", true, err
		}
		var b strings.Builder
		fmt.Fprintf(&b, "dominio=%s handle=%s dnssec=%t", d.Nombre, d.Handle, d.DNSSEC)
		if reg := d.Registrador(); reg != "" {
			fmt.Fprintf(&b, "\nregistrador=%s", reg)
		}
		if venc, ok := d.Vencimiento(); ok {
			fmt.Fprintf(&b, "\nvencimiento=%s", venc.Format(time.RFC3339))
		}
		if len(d.ServidoresNS) > 0 {
			fmt.Fprintf(&b, "\nns=%s", strings.Join(d.ServidoresNS, ","))
		}
		return b.String(), true, nil

	case "red-rest-get":
		if len(restArgs) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos red-rest-get <url>")
		}
		c := &rest.Cliente{}
		resp, err := c.Get(context.Background(), restArgs[0], nil, nil)
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("HTTP %d\n%s", resp.Estado, strings.TrimSpace(string(resp.Cuerpo))), true, nil

	case "red-robots-check":
		if len(restArgs) != 3 {
			return "", true, fmt.Errorf("uso: chase modulos red-robots-check <archivo> <userAgent> <ruta>")
		}
		f, err := os.Open(restArgs[0])
		if err != nil {
			return "", true, err
		}
		defer f.Close()
		reglas, err := robots.Analizar(f)
		if err != nil {
			return "", true, err
		}
		permitido := reglas.Permitido(restArgs[1], restArgs[2])
		espera := reglas.Espera(restArgs[1])
		return fmt.Sprintf("permitido=%t espera=%s", permitido, espera), true, nil

	default:
		return "", false, nil
	}
}
