package modulos

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/red/sitemaps"
	"github.com/iglm/chase/internal/red/velocidad"
	"github.com/iglm/chase/internal/red/websocket"
	"github.com/iglm/chase/internal/regresion"
	"github.com/iglm/chase/internal/storage"
	"github.com/iglm/chase/internal/telemetry"
	"github.com/iglm/chase/internal/trading/mtbridge"
	"github.com/iglm/chase/internal/wasmplugin"
	"github.com/iglm/chase/internal/webladder"
)

const helpLote10 = "\n- chase modulos sitemap-leer <archivo.xml|archivo.xml.gz>\n" +
	"- chase modulos red-velocidad-lat <url> [n]\n" +
	"- chase modulos ws-eco <ws://|wss://url> <mensaje>\n" +
	"- chase modulos regresion-casos\n" +
	"- chase modulos storage-gc <directorio>\n" +
	"- chase modulos telemetria-ajuste <base> <falsosPositivos>\n" +
	"- chase modulos mtbridge-validar <token> [readOnly]\n" +
	"- chase modulos wasm-ejecutar <archivo.wasm> <funcion> [timeoutMs]\n" +
	"- chase modulos webladder-plan <esX> <necesitaJS>"

func runLote10(cmd string, rest []string) (string, bool, error) {
	switch cmd {
	case "sitemap-leer":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos sitemap-leer <archivo.xml|archivo.xml.gz>")
		}
		data, err := os.ReadFile(rest[0])
		if err != nil {
			return "", true, err
		}
		res, err := sitemaps.Analizar(bytes.NewReader(data))
		if err != nil {
			return "", true, err
		}
		var b strings.Builder
		fmt.Fprintf(&b, "urls=%d indices=%d", len(res.URLs), len(res.Indices))
		for _, u := range res.URLs {
			fmt.Fprintf(&b, "\n- %s", u.Loc)
		}
		for _, idx := range res.Indices {
			fmt.Fprintf(&b, "\n+ %s", idx.Loc)
		}
		return b.String(), true, nil

	case "red-velocidad-lat":
		if len(rest) < 1 || len(rest) > 2 {
			return "", true, fmt.Errorf("uso: chase modulos red-velocidad-lat <url> [n]")
		}
		rawURL := strings.TrimSpace(rest[0])
		if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
			return "", true, fmt.Errorf("url inválida %q (debe iniciar con http:// o https://)", rawURL)
		}
		n := 3
		if len(rest) == 2 {
			parsed, err := strconv.Atoi(rest[1])
			if err != nil || parsed < 1 || parsed > 20 {
				return "", true, fmt.Errorf("n inválido %q (debe ser un entero entre 1 y 20)", rest[1])
			}
			n = parsed
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		hc := &http.Client{Timeout: 10 * time.Second}
		minimo, promedio, err := velocidad.Latencia(ctx, hc, rawURL, n)
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("n=%d min=%s prom=%s", n, minimo, promedio), true, nil

	case "ws-eco":
		if len(rest) < 2 {
			return "", true, fmt.Errorf("uso: chase modulos ws-eco <ws://|wss://url> <mensaje>")
		}
		addr := strings.TrimSpace(rest[0])
		if !strings.HasPrefix(addr, "ws://") && !strings.HasPrefix(addr, "wss://") {
			return "", true, fmt.Errorf("url websocket inválida %q (debe iniciar con ws:// o wss://)", addr)
		}
		msg := strings.Join(rest[1:], " ")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		conn, err := websocket.Marcar(ctx, addr, nil)
		if err != nil {
			return "", true, err
		}
		defer func() { _ = conn.Cerrar() }()
		deadline := time.Now().Add(5 * time.Second)
		conn.PonerPlazoEscritura(deadline)
		conn.PonerPlazoLectura(deadline)
		if err := conn.EscribirTexto(msg); err != nil {
			return "", true, err
		}
		tipo, payload, err := conn.Leer()
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("tipo=%d respuesta=%s", tipo, string(payload)), true, nil

	case "regresion-casos":
		if len(rest) != 0 {
			return "", true, fmt.Errorf("uso: chase modulos regresion-casos")
		}
		casos := regresion.Casos()
		var b strings.Builder
		fmt.Fprintf(&b, "casos=%d", len(casos))
		for _, c := range casos {
			fmt.Fprintf(&b, "\n- %s: %s => %s", c.Nombre, c.Entrada, c.Esperado)
		}
		return b.String(), true, nil

	case "storage-gc":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos storage-gc <directorio>")
		}
		info, err := os.Stat(rest[0])
		if err != nil {
			return "", true, err
		}
		if !info.IsDir() {
			return "", true, fmt.Errorf("la ruta %q no es un directorio", rest[0])
		}
		report, err := storage.RunStorageGC(rest[0], storage.GCPolicy{})
		if err != nil {
			return "", true, err
		}
		return report.Summary(), true, nil

	case "telemetria-ajuste":
		if len(rest) != 2 {
			return "", true, fmt.Errorf("uso: chase modulos telemetria-ajuste <base> <falsosPositivos>")
		}
		base, err := strconv.Atoi(rest[0])
		if err != nil {
			return "", true, fmt.Errorf("base inválida %q: %w", rest[0], err)
		}
		fp, err := strconv.Atoi(rest[1])
		if err != nil {
			return "", true, fmt.Errorf("falsosPositivos inválido %q: %w", rest[1], err)
		}
		return fmt.Sprintf("umbral=%d", telemetry.AdjustedThreshold(base, fp)), true, nil

	case "mtbridge-validar":
		if len(rest) < 1 || len(rest) > 2 {
			return "", true, fmt.Errorf("uso: chase modulos mtbridge-validar <token> [readOnly]")
		}
		readOnly := true
		if len(rest) == 2 {
			v, err := strconv.ParseBool(rest[1])
			if err != nil {
				return "", true, fmt.Errorf("readOnly inválido %q: %w", rest[1], err)
			}
			readOnly = v
		}
		srv, err := mtbridge.New(rest[0], readOnly)
		if err != nil {
			return "", true, err
		}
		adapter := mtbridge.NewAdapter(srv, "mt5")
		return fmt.Sprintf("adapter=%s readOnly=%t pending=%d", adapter.Name(), srv.ReadOnly(), srv.PendingCount()), true, nil

	case "wasm-ejecutar":
		if len(rest) < 2 || len(rest) > 3 {
			return "", true, fmt.Errorf("uso: chase modulos wasm-ejecutar <archivo.wasm> <funcion> [timeoutMs]")
		}
		wasmBytes, err := os.ReadFile(rest[0])
		if err != nil {
			return "", true, err
		}
		timeout := 500 * time.Millisecond
		if len(rest) == 3 {
			ms, err := strconv.Atoi(rest[2])
			if err != nil || ms <= 0 {
				return "", true, fmt.Errorf("timeoutMs inválido %q (debe ser > 0)", rest[2])
			}
			timeout = time.Duration(ms) * time.Millisecond
		}
		ctx, cancel := context.WithTimeout(context.Background(), timeout+time.Second)
		defer cancel()
		val, err := wasmplugin.Ejecutar(ctx, wasmBytes, rest[1], timeout)
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("%d", val), true, nil

	case "webladder-plan":
		if len(rest) != 2 {
			return "", true, fmt.Errorf("uso: chase modulos webladder-plan <esX> <necesitaJS>")
		}
		isX, err := strconv.ParseBool(rest[0])
		if err != nil {
			return "", true, fmt.Errorf("esX inválido %q: %w", rest[0], err)
		}
		needsJS, err := strconv.ParseBool(rest[1])
		if err != nil {
			return "", true, fmt.Errorf("necesitaJS inválido %q: %w", rest[1], err)
		}
		steps := webladder.Plan(isX, needsJS)
		names := make([]string, len(steps))
		for i, s := range steps {
			names[i] = string(s)
		}
		return strings.Join(names, " -> "), true, nil

	default:
		return "", false, nil
	}
}
