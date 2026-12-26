package modulos

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/campo/balancehidrico"
	"github.com/iglm/chase/internal/campo/fenologia"
	"github.com/iglm/chase/internal/campo/fertilizacion"
	"github.com/iglm/chase/internal/campo/recurrencias"
	"github.com/iglm/chase/internal/utilidades/calendario"
	"github.com/iglm/chase/internal/utilidades/compresion"
	"github.com/iglm/chase/internal/utilidades/contactos"
	"github.com/iglm/chase/internal/utilidades/contrasenas"
	"github.com/iglm/chase/internal/utilidades/correo"
	"github.com/iglm/chase/internal/utilidades/cripto"
	"github.com/iglm/chase/internal/utilidades/formato"
)

const helpBatch2 = "\n- chase modulos lamina-bruta <netaMm> <eficiencia0a1>\n" +
	"- chase modulos fenologia <cultivo>\n" +
	"- chase modulos costo-nutriente <precioKg> <pctNutriente> <N|P2O5|K2O>\n" +
	"- chase modulos cron-next \"<expr>\"\n" +
	"- chase modulos ics-leer <archivo.ics>\n" +
	"- chase modulos zip-listar <archivo.zip>\n" +
	"- chase modulos vcf-leer <archivo.vcf>\n" +
	"- chase modulos totp-secreto\n" +
	"- chase modulos eml-leer <archivo.eml>\n" +
	"- chase modulos sha256 <texto>\n" +
	"- chase modulos tel-co <telefono>"

func runBatch2(cmd string, rest []string) (string, bool, error) {
	switch cmd {
	case "lamina-bruta":
		nums, err := parseFloats(rest, 2, "uso: chase modulos lamina-bruta <netaMm> <eficiencia0a1>")
		if err != nil {
			return "", true, err
		}
		v, err := balancehidrico.LaminaBruta(nums[0], nums[1])
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("%.2f mm", v), true, nil

	case "fenologia":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos fenologia <cultivo>")
		}
		etapas, err := fenologia.Etapas(rest[0])
		if err != nil {
			return "", true, err
		}
		var b strings.Builder
		for _, e := range etapas {
			fmt.Fprintf(&b, "%02d — %s\n", e.Codigo, e.Nombre)
		}
		return strings.TrimSpace(b.String()), true, nil

	case "costo-nutriente":
		if len(rest) != 3 {
			return "", true, fmt.Errorf("uso: chase modulos costo-nutriente <precioKg> <pctNutriente> <N|P2O5|K2O>")
		}
		precio, err := strconv.ParseFloat(rest[0], 64)
		if err != nil {
			return "", true, fmt.Errorf("precio inválido: %w", err)
		}
		pct, err := strconv.ParseFloat(rest[1], 64)
		if err != nil {
			return "", true, fmt.Errorf("porcentaje inválido: %w", err)
		}
		nut := strings.ToUpper(rest[2])
		f := fertilizacion.Fuente{Nombre: "fuente", PrecioKg: precio}
		switch nut {
		case "N":
			f.N = pct
		case "P", "P2O5":
			f.P2O5 = pct
			nut = "P2O5"
		case "K", "K2O":
			f.K2O = pct
			nut = "K2O"
		default:
			return "", true, fmt.Errorf("nutriente inválido %q (usa N, P2O5 o K2O)", rest[2])
		}
		c, err := fertilizacion.CostoPorKgNutriente(f, nut)
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("%.2f /kg %s", c, nut), true, nil

	case "cron-next":
		if len(rest) == 0 {
			return "", true, fmt.Errorf(`uso: chase modulos cron-next "<expr>"`)
		}
		c, err := recurrencias.ParseCron(strings.Join(rest, " "))
		if err != nil {
			return "", true, err
		}
		next, err := c.Siguiente(time.Now())
		if err != nil {
			return "", true, err
		}
		return next.Format(time.RFC3339), true, nil

	case "ics-leer":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos ics-leer <archivo.ics>")
		}
		b, err := os.ReadFile(rest[0])
		if err != nil {
			return "", true, err
		}
		evs, err := calendario.Parsear(string(b))
		if err != nil {
			return "", true, err
		}
		var out strings.Builder
		for _, e := range evs {
			fmt.Fprintf(&out, "- %s (%s)\n", e.Titulo, e.Inicio.Format("2006-01-02 15:04"))
		}
		return strings.TrimSpace(out.String()), true, nil

	case "zip-listar":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos zip-listar <archivo.zip>")
		}
		b, err := os.ReadFile(rest[0])
		if err != nil {
			return "", true, err
		}
		names, err := compresion.ListarZIP(b)
		if err != nil {
			return "", true, err
		}
		return strings.Join(names, "\n"), true, nil

	case "vcf-leer":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos vcf-leer <archivo.vcf>")
		}
		b, err := os.ReadFile(rest[0])
		if err != nil {
			return "", true, err
		}
		cs, err := contactos.Parsear(string(b))
		if err != nil {
			return "", true, err
		}
		var out strings.Builder
		for _, c := range cs {
			fmt.Fprintf(&out, "- %s\n", c.Nombre)
		}
		return strings.TrimSpace(out.String()), true, nil

	case "totp-secreto":
		sec, err := contrasenas.SecretoTOTP()
		if err != nil {
			return "", true, err
		}
		return sec, true, nil

	case "eml-leer":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos eml-leer <archivo.eml>")
		}
		b, err := os.ReadFile(rest[0])
		if err != nil {
			return "", true, err
		}
		msg, err := correo.Parsear(b)
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("De: %s\nAsunto: %s\n%s", msg.De, msg.Asunto, strings.TrimSpace(msg.Texto)), true, nil

	case "sha256":
		if len(rest) == 0 {
			return "", true, fmt.Errorf("uso: chase modulos sha256 <texto>")
		}
		return cripto.SHA256Hex([]byte(strings.Join(rest, " "))), true, nil

	case "tel-co":
		if len(rest) == 0 {
			return "", true, fmt.Errorf("uso: chase modulos tel-co <telefono>")
		}
		out, err := formato.FormatearTelefonoCO(strings.Join(rest, " "))
		if err != nil {
			return "", true, err
		}
		return out, true, nil

	default:
		return "", false, nil
	}
}
