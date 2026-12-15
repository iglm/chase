package tools

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"
)

type unitSpec struct {
	category string
	toBase   float64
	label    string
}

var universalUnits = map[string]unitSpec{
	// Datos digitales (Base: Bytes)
	"b":   {"data", 1, "Bytes"},
	"kb":  {"data", 1e3, "Kilobytes (SI)"},
	"mb":  {"data", 1e6, "Megabytes (SI)"},
	"gb":  {"data", 1e9, "Gigabytes (SI)"},
	"tb":  {"data", 1e12, "Terabytes (SI)"},
	"pb":  {"data", 1e15, "Petabytes (SI)"},
	"kib": {"data", 1024, "Kibibytes (IEC)"},
	"mib": {"data", 1024 * 1024, "Mebibytes (IEC)"},
	"gib": {"data", 1024 * 1024 * 1024, "Gibibytes (IEC)"},
	"tib": {"data", 1024 * 1024 * 1024 * 1024, "Tebibytes (IEC)"},

	// Ancho de banda (Base: bps)
	"bps":  {"bandwidth", 1, "bps"},
	"kbps": {"bandwidth", 1e3, "Kbps"},
	"mbps": {"bandwidth", 1e6, "Mbps"},
	"gbps": {"bandwidth", 1e9, "Gbps"},
	"mb/s": {"bandwidth", 8e6, "MB/s"},
	"gb/s": {"bandwidth", 8e9, "GB/s"},

	// Presión (Base: Pa)
	"pa":   {"pressure", 1, "Pascales (Pa)"},
	"kpa":  {"pressure", 1000, "Kilopascales (kPa)"},
	"bar":  {"pressure", 100000, "Bar"},
	"psi":  {"pressure", 6894.757293168, "PSI"},
	"atm":  {"pressure", 101325, "Atmósferas (atm)"},
	"mmhg": {"pressure", 133.322387415, "mmHg"},

	// Energía (Base: Joule J)
	"j":    {"energy", 1, "Joules (J)"},
	"kj":   {"energy", 1000, "Kilojoules (kJ)"},
	"cal":  {"energy", 4.184, "Calorías (cal)"},
	"kcal": {"energy", 4184, "Kilocalorías (kcal)"},
	"wh":   {"energy", 3600, "Vatios-hora (Wh)"},
	"kwh":  {"energy", 3.6e6, "Kilovatios-hora (kWh)"},
	"btu":  {"energy", 1055.05585262, "BTU"},

	// Velocidad lineal (Base: m/s)
	"m/s":   {"speed", 1, "m/s"},
	"km/h":  {"speed", 1.0 / 3.6, "km/h"},
	"mph":   {"speed", 0.44704, "mph"},
	"nudos": {"speed", 0.5144444444, "nudos"},
	"knots": {"speed", 0.5144444444, "nudos"},

	// Potencia (Base: Watt W)
	"w":  {"power", 1, "Watts (W)"},
	"kw": {"power", 1000, "Kilowatts (kW)"},
	"hp": {"power", 745.699872, "Caballos de fuerza (HP)"},
	"cv": {"power", 735.49875, "Caballos de vapor (CV)"},

	// Ángulo (Base: grados)
	"deg":       {"angle", 1, "Grados (°)"},
	"grados":    {"angle", 1, "Grados (°)"},
	"rad":       {"angle", 180.0 / math.Pi, "Radianes (rad)"},
	"radianes":  {"angle", 180.0 / math.Pi, "Radianes (rad)"},
	"gradianes": {"angle", 0.9, "Gradianes (gon)"},

	// Área (Base: m²)
	"m2":        {"area", 1, "m²"},
	"ha":        {"area", 10000, "Hectáreas (ha)"},
	"hectareas": {"area", 10000, "Hectáreas (ha)"},
	"acre":      {"area", 4046.8564224, "Acres"},
	"acres":     {"area", 4046.8564224, "Acres"},
	"fanegada":  {"area", 6400, "Fanegadas (6.400 m²)"},
	"fanegadas": {"area", 6400, "Fanegadas (6.400 m²)"},
	"ft2":       {"area", 0.09290304, "ft²"},
}

func ConvertUniversalUnit(val float64, fromUnit, toUnit string) (float64, string, error) {
	fKey := strings.ToLower(strings.TrimSpace(fromUnit))
	tKey := strings.ToLower(strings.TrimSpace(toUnit))

	// Temperatura (conversión afín)
	if (fKey == "c" || fKey == "f" || fKey == "k") && (tKey == "c" || tKey == "f" || tKey == "k") {
		var celsius float64
		switch fKey {
		case "c":
			celsius = val
		case "f":
			celsius = (val - 32) * 5.0 / 9.0
		case "k":
			celsius = val - 273.15
		}
		var res float64
		switch tKey {
		case "c":
			res = celsius
		case "f":
			res = celsius*9.0/5.0 + 32
		case "k":
			res = celsius + 273.15
		}
		return res, fmt.Sprintf("Conversión afín vía °C (%s °C)", FormatFloatClean(celsius, 4)), nil
	}

	uFrom, ok1 := universalUnits[fKey]
	uTo, ok2 := universalUnits[tKey]
	if !ok1 || !ok2 {
		return 0, "", errors.New("unidad no reconocida en el motor universal")
	}
	if uFrom.category != uTo.category {
		return 0, "", fmt.Errorf("unidades incompatibles: %s (%s) vs %s (%s)", uFrom.label, uFrom.category, uTo.label, uTo.category)
	}
	baseVal := val * uFrom.toBase
	res := baseVal / uTo.toBase
	formula := fmt.Sprintf("%s %s × (%g / %g)", FormatFloatClean(val, 4), uFrom.label, uFrom.toBase, uTo.toBase)
	return res, formula, nil
}

func ComputeDownloadTime(size float64, dataUnit string, speed float64, bwUnit string) (float64, error) {
	if size < 0 || speed <= 0 {
		return 0, errors.New("tamaño debe ser >= 0 y velocidad > 0")
	}
	dSpec, ok1 := universalUnits[strings.ToLower(dataUnit)]
	bSpec, ok2 := universalUnits[strings.ToLower(bwUnit)]
	if !ok1 || dSpec.category != "data" {
		return 0, fmt.Errorf("unidad de tamaño inválida: %s", dataUnit)
	}
	if !ok2 || bSpec.category != "bandwidth" {
		return 0, fmt.Errorf("unidad de velocidad inválida: %s", bwUnit)
	}
	totalBits := size * dSpec.toBase * 8.0
	bitsPerSec := speed * bSpec.toBase
	return totalBits / bitsPerSec, nil
}

var (
	reDownload = regexp.MustCompile(`(?i)descargar\s+(\d+(?:[.,]\d+)?)\s*([a-zA-Z]+)\s+a\s+(\d+(?:[.,]\d+)?)\s*([a-zA-Z/]+)`)
	reUnitConv = regexp.MustCompile(`(?i)convierte\s+(\d+(?:[.,]\d+)?)\s*([a-zA-Z0-9/]+)\s+a\s+([a-zA-Z0-9/]+)`)
)

func RunUnitsUniversal(input string) (string, bool) {
	if m := reDownload.FindStringSubmatch(input); len(m) == 5 {
		sz, err1 := ParseFlexibleNumber(m[1])
		sp, err2 := ParseFlexibleNumber(m[3])
		if err1 == nil && err2 == nil {
			secs, err := ComputeDownloadTime(sz, m[2], sp, m[4])
			if err != nil {
				return "Error: " + err.Error(), true
			}
			h := int(secs) / 3600
			min := (int(secs) % 3600) / 60
			s := secs - float64(h*3600+min*60)
			return fmt.Sprintf("Resultado — Tiempo de descarga: %dh %dm %ss (%s s totales)\n• Desglose: %s %s a %s %s\n• Advertencia: cálculo teórico al 100%% de eficiencia sin sobrecarga TCP/IP.",
				h, min, FormatFloatClean(s, 1), FormatFloatClean(secs, 2),
				FormatFloatClean(sz, 2), m[2], FormatFloatClean(sp, 2), m[4]), true
		}
	}

	if m := reUnitConv.FindStringSubmatch(input); len(m) == 4 {
		val, err := ParseFlexibleNumber(m[1])
		if err == nil {
			res, formula, errConv := ConvertUniversalUnit(val, m[2], m[3])
			if errConv == nil {
				return fmt.Sprintf("Resultado — %s %s = %s %s\n• Fórmula: %s",
					FormatFloatClean(val, 4), m[2], FormatFloatClean(res, 6), m[3], formula), true
			}
			if strings.Contains(errConv.Error(), "incompatibles") {
				return "Error: " + errConv.Error(), true
			}
		}
	}
	return "", false
}
