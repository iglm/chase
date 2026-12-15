package tools

import (
	"context"
	"encoding/base64"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func almostEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestParseFlexibleNumber_ES_EN(t *testing.T) {
	cases := map[string]float64{
		"1234.56":   1234.56,
		"1,234.56":  1234.56,
		"1.234,56":  1234.56,
		"1.000.000": 1000000,
		"1,000,000": 1000000,
		"-45,75":    -45.75,
	}
	for in, want := range cases {
		got, err := ParseFlexibleNumber(in)
		if err != nil || !almostEqual(got, want, 1e-6) {
			t.Fatalf("ParseFlexibleNumber(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
}

func TestStatsSeriesAndWeighted(t *testing.T) {
	st, err := ComputeSeriesStats([]float64{10, 12, 12, 14, 15, 18, 100})
	if err != nil {
		t.Fatal(err)
	}
	if st.Count != 7 || !almostEqual(st.Median, 14, 1e-6) {
		t.Fatalf("mediana inesperada: %+v", st)
	}
	if len(st.Outliers) != 1 || st.Outliers[0] != 100 {
		t.Fatalf("debió detectar outlier 100, obtuvo %v", st.Outliers)
	}

	out, ok := TryUniversal("estadística de: 10, 20, 30, 40", "")
	if !ok || !strings.Contains(out, "Media: 25") {
		t.Fatalf("TryUniversal stats falló: %v, %s", ok, out)
	}

	outW, ok := TryUniversal("promedio ponderado: valores [4.0, 5.0] pesos [0.25, 0.75]", "")
	if !ok || !strings.Contains(outW, "4.75") {
		t.Fatalf("Promedio ponderado falló: %s", outW)
	}
}

func TestFinanceSuiteComplete(t *testing.T) {
	mv, err := ConvertRate(0.12, 1, 12)
	if err != nil || !almostEqual(mv, 0.00948879, 1e-6) {
		t.Fatalf("ConvertRate EA->MV = %v, %v", mv, err)
	}

	irr, err := SolveIRR([]float64{-100, 110})
	if err != nil || !almostEqual(irr, 0.10, 1e-7) {
		t.Fatalf("SolveIRR = %v, %v", irr, err)
	}

	if _, err := SolveIRR([]float64{100, 200}); err == nil {
		t.Fatal("SolveIRR debió rechazar flujos todos positivos")
	}

	rowsF, _, err := BuildAmortizationSchedule(12000, 0.01, 12, "frances")
	if err != nil || len(rowsF) != 12 || !almostEqual(rowsF[11].Balance, 0, 1e-5) {
		t.Fatalf("Amortización francesa falló: %v", err)
	}

	rowsA, _, err := BuildAmortizationSchedule(12000, 0.01, 12, "aleman")
	if err != nil || !almostEqual(rowsA[0].Principal, 1000, 1e-5) || !almostEqual(rowsA[11].Balance, 0, 1e-5) {
		t.Fatalf("Amortización alemana falló: %v", err)
	}

	out, ok := TryUniversal("costo 45000, precio 60000: dame margen y markup", "")
	if !ok || !strings.Contains(out, "Margen: 25%") || !strings.Contains(out, "Markup: 33.33%") {
		t.Fatalf("Margen/Markup falló: %s", out)
	}
}

func TestMathAdvancedComplete(t *testing.T) {
	out, ok := TryUniversal("resuelve 2x^2 - 5x - 3 = 0", "")
	if !ok || !strings.Contains(out, "x₁ = 3") || !strings.Contains(out, "x₂ = -0.5") {
		t.Fatalf("Cuadrática falló: %s", out)
	}

	// Sistema 3x3: x+y+z=6, 2x-y+z=3, x+2y-z=2 -> x=1, y=2, z=3
	sol, err := SolveLinearSystem([][]float64{{1, 1, 1}, {2, -1, 1}, {1, 2, -1}}, []float64{6, 3, 2})
	if err != nil || !almostEqual(sol[0], 1, 1e-6) || !almostEqual(sol[1], 2, 1e-6) || !almostEqual(sol[2], 3, 1e-6) {
		t.Fatalf("Sistema 3x3 falló: %v, %v", sol, err)
	}

	c, err := BigCombinations(52, 5)
	if err != nil || c.String() != "2598960" {
		t.Fatalf("Combinaciones falló: %v, %v", c, err)
	}

	factors, isPrime, err := PrimeFactorize(360)
	if err != nil || isPrime || strings.Join(factors, " × ") != "2^3 × 3^2 × 5" {
		t.Fatalf("PrimeFactorize(360) falló: %v, %v, %v", factors, isPrime, err)
	}
}

func TestUnitsUniversal(t *testing.T) {
	val, _, err := ConvertUniversalUnit(1, "GiB", "MB")
	if err != nil || !almostEqual(val, 1073.741824, 1e-4) {
		t.Fatalf("GiB -> MB falló: %v, %v", val, err)
	}

	secs, err := ComputeDownloadTime(1, "GB", 100, "Mbps")
	if err != nil || !almostEqual(secs, 80, 1e-6) {
		t.Fatalf("Tiempo descarga falló: %v, %v", secs, err)
	}

	f, _, err := ConvertUniversalUnit(100, "C", "F")
	if err != nil || !almostEqual(f, 212, 1e-6) {
		t.Fatalf("Temperatura 100C -> 212F falló: %v, %v", f, err)
	}
}

func TestTimezoneAndCalendar(t *testing.T) {
	out, ok := TryUniversal("timestamp 1735689600 a fecha en Bogotá", "")
	if !ok || !strings.Contains(out, "2024-12-31 19:00:00") {
		t.Fatalf("Epoch a Bogotá falló: %s", out)
	}

	outCal, ok := TryUniversal("suma 2 días hábiles al 2026-12-18", "")
	if !ok || !strings.Contains(outCal, "2026-12-22") {
		t.Fatalf("Días hábiles falló: %s", outCal)
	}

	outHMS, ok := TryUniversal("01:45:30 + 00:20:45", "")
	if !ok || !strings.Contains(outHMS, "02:06:15") {
		t.Fatalf("Suma HH:MM:SS falló: %s", outHMS)
	}
}

func TestUniversalTextTools(t *testing.T) {
	rep := AnalyzeReadability("El perro corre rápido en el parque verde. El gato duerme tranquilo.")
	if rep.Words != 12 || rep.Sentences != 2 {
		t.Fatalf("Readability conteo erróneo: %+v", rep)
	}

	diff := ComputeLineDiff("a\nb\nc", "a\nx\nc")
	if diff.Added != 1 || diff.Removed != 1 || diff.Unchanged != 2 {
		t.Fatalf("Diff erróneo: %+v", diff)
	}

	emails, urls, ips, dates, values := ExtractPatterns("Contacto admin@ejemplo.com en https://ejemplo.com/a?utm_source=x&id=9 desde 8.8.8.8 el 2026-12-15 por $150.000", true)
	if len(emails) != 1 || len(urls) != 1 || urls[0] != "https://ejemplo.com/a?id=9" ||
		len(ips) != 1 || len(dates) != 1 || len(values) != 1 {
		t.Fatalf("ExtractPatterns falló: %v %v %v %v %v", emails, urls, ips, dates, values)
	}

	if ToSlug("¡Informe Técnico #1!") != "informe-tecnico-1" {
		t.Fatalf("ToSlug falló: %s", ToSlug("¡Informe Técnico #1!"))
	}
	if ConvertCaseStyle("hola mundo cruel", "camelCase") != "holaMundoCruel" {
		t.Fatalf("camelCase falló")
	}
}

func TestValidatorsAndTableChaining(t *testing.T) {
	if err := ValidateJSONStrict(`{"a":1,"a":2}`); err == nil || !strings.Contains(err.Error(), "duplicada") {
		t.Fatalf("Debió detectar clave JSON duplicada: %v", err)
	}
	errSyn := ValidateJSONStrict("{\n  \"a\": 1,\n  \"b\": \n}")
	if errSyn == nil || !strings.Contains(errSyn.Error(), "línea 4") {
		t.Fatalf("Debió reportar línea 4 en JSON roto: %v", errSyn)
	}

	if ok, _ := ValidateISBN("978-0-306-40615-7"); !ok {
		t.Fatal("ISBN 978-0-306-40615-7 debería ser válido")
	}
	if !ValidateLuhn("79927398713") {
		t.Fatal("79927398713 debería pasar Luhn")
	}

	// Encadenamiento multi-paso: tabla -> estadística descriptiva de columna
	outChain, ok := TryUniversal("estadistica columna venta:\nciudad,venta\nBogota,10\nCali,20\nMedellin,30", "")
	if !ok || !strings.Contains(outChain, "Media: 20") {
		t.Fatalf("Encadenamiento tabla->estadística falló: %s", outChain)
	}
}

func TestCryptoAndULID(t *testing.T) {
	u1, err := GenerateULID(time.UnixMilli(1700000000000))
	u2, _ := GenerateULID(time.UnixMilli(1700000001000))
	if err != nil || len(u1) != 26 || u1 >= u2 {
		t.Fatalf("ULID inválido o no ordenable: %s vs %s (%v)", u1, u2, err)
	}

	tok, bits, err := GenerateSecureTokenWithEntropy(24)
	if err != nil || len(tok) != 24 || bits < 140 {
		t.Fatalf("GenerateSecureTokenWithEntropy falló: len=%d bits=%v err=%v", len(tok), bits, err)
	}

	hdr := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	pay := base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"lucas","exp":1600000000}`))
	jwt := hdr + "." + pay + ".firma"
	out, ok := TryUniversal("inspecciona jwt "+jwt, "")
	if !ok || !strings.Contains(out, "EXPIRADO") || !strings.Contains(out, "lucas") {
		t.Fatalf("InspectJWT falló: %s", out)
	}
}

func TestSecurityFileAndSSRF(t *testing.T) {
	tmp := t.TempDir()
	fPath := filepath.Join(tmp, "nota.txt")
	_ = os.WriteFile(fPath, []byte("linea 1\nlinea 2\n"), 0600)

	res, err := InspectSafeFile(tmp, "nota.txt")
	if err != nil || !strings.Contains(res, "Líneas: 3") {
		t.Fatalf("InspectSafeFile falló: %v, %s", err, res)
	}

	if _, err := InspectSafeFile(tmp, "../etc/passwd"); err == nil {
		t.Fatal("Path traversal debió ser bloqueado")
	}

	ctx := context.Background()
	blocked := []string{"localhost", "127.0.0.1", "10.0.0.5", "192.168.1.1", "169.254.169.254"}
	for _, host := range blocked {
		if err := IsPublicHostAllowed(ctx, host); err == nil {
			t.Fatalf("Anti-SSRF debió bloquear %s", host)
		}
	}
}
