package tools

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

type UniversalToolMeta struct {
	Name        string
	Description string
	Example     string
}

func UniversalCatalog() []UniversalToolMeta {
	return []UniversalToolMeta{
		{"estadistica-serie", "Media, mediana, moda, cuartiles, IQR, desviación estándar, CV, percentiles, ponderado y outliers", "estadística de: 12, 15, 18, 22, 14"},
		{"finanzas-suite", "Conversión de tasas EA/MV/TV, amortización francesa/alemana, VPN, TIR, Payback, margen vs markup y CAGR", "convierte 18% efectivo anual a mes vencido"},
		{"matematica-avanzada", "Ecuaciones cuadráticas (reales/complejas), sistemas lineales 2x2/3x3, factorial/combinaciones/MCD/MCM/primos big.Int", "resuelve 2x^2 - 5x - 3 = 0"},
		{"unidades-universal", "Unidades SI vs IEC (KB/KiB), tiempos de descarga, presión, energía, potencia, velocidad, área y temperatura", "cuánto tarda descargar 45 GiB a 120 Mbps"},
		{"zonas-horarias", "Zonas IANA/español con DST, comparador multi-ciudad y conversión de timestamps Unix (s/ms/µs/ns)", "timestamp 1735689600 a fecha en Bogotá"},
		{"plazos-calendario", "Suma/resta de días hábiles, aritmética de tiempos HH:MM:SS, semana ISO del año y años bisiestos", "suma 15 días hábiles al 2026-12-15"},
		{"legibilidad-texto", "Conteo estructural, TTR, tiempos de lectura/locución e índice Fernández Huerta en español", "analiza legibilidad: Tu texto aquí"},
		{"diff-texto", "Comparación línea por línea LCS con porcentaje de similitud sin gastar modelo", "diff:\nlinea 1\n---\nlinea 2"},
		{"extraer-patrones", "Extracción determinista de correos, URLs limpias (sin utm_*), IPv4, fechas y montos", "extrae correos y enlaces limpios: ..."},
		{"normalizar-texto", "Slugs SEO, camelCase/PascalCase/snake_case/kebab-case y deduplicación/ordenamiento de líneas", "convierte a slug: Informe Técnico 2026"},
		{"validar-formato", "Linter JSON (línea/columna exacta y claves duplicadas), CSV, XML, Luhn, ISBN-10/13, email y URL", "verifica si el ISBN 978-0-306-40615-7 es válido"},
		{"tabla-query", "Perfilado estadístico, agrupación con suma y análisis estadístico por columna sobre CSV/TSV", "perfilar tabla:\ncol1,col2\nA,10"},
		{"cripto-codec", "SHA-512, HMAC-SHA256, inspector local de JWT (exp/iat) y generador criptográfico ULID/tokens", "genera un ulid"},
		{"inspeccion-archivo", "Ficha técnica, SHA-256, conteo de líneas y resumen por extensión dentro de raíz autorizada", "inspecciona archivo datos.csv"},
		{"red-diagnostico", "Verificación HTTP/HTTPS y expiración de certificado SSL con bloqueo anti-SSRF", "verifica ssl de https://example.com"},
	}
}

// TryUniversal evalúa deterministamente las 15 herramientas universales a 0 tokens.
func TryUniversal(input string, allowedRoot string) (string, bool) {
	if utf8.RuneCountInString(input) > MaxUniversalInputRunes {
		return fmt.Sprintf("Entrada excede el límite seguro de %d caracteres.", MaxUniversalInputRunes), true
	}

	runners := []func(string) (string, bool){
		RunCryptoCodec,
		RunFormatValidator,
		RunTextDiff,
		RunTableQuery,
		RunTimezoneEngine,
		RunCalendarMath,
		RunUnitsUniversal,
		RunFinanceSuite,
		RunMathAdvanced,
		RunStatsSeries,
		RunTextReadability,
		RunPatternExtract,
		RunTextNormalize,
		RunNetCheck,
	}

	for _, fn := range runners {
		if out, ok := fn(input); ok {
			return out, true
		}
	}

	low := strings.ToLower(strings.TrimSpace(input))
	if (strings.HasPrefix(low, "inspecciona archivo ") || strings.HasPrefix(low, "inspecciona carpeta ")) && allowedRoot == "" {
		return "Inspección denegada: no hay carpeta autorizada configurada.", true
	}
	if allowedRoot != "" && (strings.HasPrefix(low, "inspecciona archivo ") || strings.HasPrefix(low, "inspecciona carpeta ")) {
		parts := strings.Fields(input)
		if len(parts) >= 3 {
			res, err := InspectSafeFile(allowedRoot, parts[2])
			if err != nil {
				return "Inspección denegada/fallida: " + err.Error(), true
			}
			return res, true
		}
	}

	return "", false
}
