package agent

import (
	"strings"
	"testing"
)

func TestNaturalIntentTriggers(t *testing.T) {
	a := &Agent{Cerebro: t.TempDir()}

	// Hardware natural
	if rep, ok := a.sinIAToolsAnswer("¿cuánta RAM tengo en este equipo?"); !ok || !strings.Contains(rep.Text, "Nivel:") {
		t.Fatalf("expected hardware trigger, got ok=%v rep=%+v", ok, rep)
	}
	// Limpiar URL natural
	if rep, ok := a.sinIAToolsAnswer("limpia este link https://example.com/nota?utm_source=ig&id=7"); !ok ||
		strings.Contains(rep.Text, "utm_source") || !strings.Contains(rep.Text, "id=7") {
		t.Fatalf("expected natural URL clean, got ok=%v rep=%+v", ok, rep)
	}
	// Revisar secretos natural (sin filtrar el secreto)
	if rep, ok := a.sinIAToolsAnswer("revísame si aquí hay alguna clave filtrada: sk-123456789012345678901234"); !ok ||
		strings.Contains(rep.Text, "sk-123456789012345678901234") || !strings.Contains(rep.Text, "openai_key") {
		t.Fatalf("expected natural secret redaction, got ok=%v rep=%+v", ok, rep)
	}
	// Redactar PII natural
	if rep, ok := a.sinIAToolsAnswer("ocúltame el correo y ruta: ana@ejemplo.com en /home/ana/nota.md"); !ok ||
		strings.Contains(rep.Text, "ana@ejemplo.com") || strings.Contains(rep.Text, "/home/ana") {
		t.Fatalf("expected natural PII redaction, got ok=%v rep=%+v", ok, rep)
	}
	// Cálculos de campo naturales via modulos.RunSafe
	if rep, ok := a.sinIAToolsAnswer("¿cuántas plantas por hectárea caben a 2 por 1?"); !ok || !strings.Contains(rep.Text, "5000 plantas/ha") {
		t.Fatalf("expected natural poblacion calc, got ok=%v rep=%+v", ok, rep)
	}
	if rep, ok := a.sinIAToolsAnswer("calcula el volumen de riego de 15 mm en 3 hectáreas"); !ok || !strings.Contains(rep.Text, "450.00 m3") {
		t.Fatalf("expected natural riego-vol calc, got ok=%v rep=%+v", ok, rep)
	}
	if rep, ok := a.sinIAToolsAnswer("lamina bruta 20 mm con eficiencia 0,8"); !ok || !strings.Contains(rep.Text, "25.00 mm") {
		t.Fatalf("expected natural lamina-bruta calc, got ok=%v rep=%+v", ok, rep)
	}
	// Media natural (sin modelo configurado -> aviso honesto)
	if rep, ok := a.mediaGenAnswer("hazme una imagen de un café humeante en la montaña"); !ok || !strings.Contains(rep.Text, "CHASE_MODEL_IMAGE") {
		t.Fatalf("expected natural image trigger, got ok=%v rep=%+v", ok, rep)
	}
	if rep, ok := a.mediaGenAnswer("créame un video de un amanecer sobre el bosque"); !ok || !strings.Contains(rep.Text, "CHASE_MODEL_VIDEO_GENERATION") {
		t.Fatalf("expected natural video trigger, got ok=%v rep=%+v", ok, rep)
	}
	// Conversación abierta NO debe secuestrarse
	for _, open := range []string{
		"¿qué opinas de la economía de Colombia?",
		"cuéntame una historia corta de un perro",
		"¿por qué el cielo es azul?",
	} {
		if rep, ok := a.sinIAToolsAnswer(open); ok {
			t.Fatalf("open chat %q hijacked by sinIAToolsAnswer: %+v", open, rep)
		}
		if rep, ok := a.mediaGenAnswer(open); ok {
			t.Fatalf("open chat %q hijacked by mediaGenAnswer: %+v", open, rep)
		}
	}
}

func TestNaturalIntentLocalPowerSuite(t *testing.T) {
	a := &Agent{Cerebro: t.TempDir()}

	positives := []struct {
		name      string
		input     string
		wantRoute string
		wantSub   string
	}{
		{
			name:      "lote-paralelo",
			input:     "ejecuta en paralelo: 2+2 || sha256 de hola || 15% de 200",
			wantRoute: "sinia-lote-paralelo",
			wantSub:   "3/3 OK",
		},
		{
			name:      "perfil-datos json",
			input:     `perfila estos datos json: [{"x":1,"n":"a"},{"x":3,"n":null}]`,
			wantRoute: "sinia-perfil-datos",
			wantSub:   "Perfil JSON (2 filas, 2 columnas",
		},
		{
			name:      "perfil-datos csv",
			input:     "perfila este csv:\nfinca,kg\nA,120\nB,150\nA,",
			wantRoute: "sinia-perfil-datos",
			wantSub:   "Perfil CSV (3 filas, 2 columnas",
		},
		{
			name:      "probar-regex",
			input:     `prueba esta regex: (\d{4})-(\d{2})-(\d{2}) || entrega 2026-12-26 y cierre 2027-01-10`,
			wantRoute: "sinia-probar-regex",
			wantSub:   "2 coincidencia(s)",
		},
		{
			name:      "indicadores-paper",
			input:     "calcula indicadores técnicos para estos precios: 100, 102, 101, 103, 105, 104, 106, 108, 107, 109, 111, 110, 112, 114, 115",
			wantRoute: "sinia-indicadores-paper",
			wantSub:   "RSI(",
		},
		{
			name:      "backtest-paper",
			input:     "haz un backtest SMA rapida=3, lenta=6 con 100, 99, 98, 100, 103, 106, 108, 105, 102, 104, 107, 110",
			wantRoute: "sinia-backtest-paper",
			wantSub:   "Backtest PAPER SMA(3/6)",
		},
		{
			name:      "grafico-svg barras",
			input:     "hazme un gráfico de barras con titulo=Ventas | Ene=10, Feb=25, Mar=18",
			wantRoute: "sinia-grafico-svg",
			wantSub:   "<rect ",
		},
		{
			name:      "grafico-svg linea",
			input:     "genera un gráfico de línea con D1=10, D2=12, D3=11, D4=15",
			wantRoute: "sinia-grafico-svg",
			wantSub:   "<polyline ",
		},
		{
			name:      "analitica-negocio",
			input:     "calcula LTV y runway con arpu=50, margen=0.8, churn=0.05, cac=300, caja=60000, burn=10000, embudo=1000/200/50",
			wantRoute: "sinia-analitica-negocio",
			wantSub:   "LTV estimado: 800.00",
		},
		{
			name:      "rag-local-bm25",
			input:     "busca con bm25: k=2 | fertilización café || La fertilización del café requiere análisis de suelo. | El clima frío afecta la cosecha. | El café arábica responde bien al compost.",
			wantRoute: "sinia-rag-bm25",
			wantSub:   "[1]",
		},
	}

	for _, tc := range positives {
		t.Run(tc.name, func(t *testing.T) {
			rep, ok := a.sinIAToolsAnswer(tc.input)
			if !ok {
				t.Fatalf("expected trigger for %q, got ok=false", tc.input)
			}
			if rep.Route != tc.wantRoute {
				t.Fatalf("route=%q, want %q (text=%q)", rep.Route, tc.wantRoute, rep.Text)
			}
			if !strings.Contains(rep.Text, tc.wantSub) {
				t.Fatalf("expected substring %q in %q", tc.wantSub, rep.Text)
			}
		})
	}

	negatives := []string{
		"qué es un backtest SMA?",
		"¿qué es un backtest SMA?",
		"explícame BM25",
		"hazme un gráfico de ejemplo",
		"cómo funciona una expresión regular en Go?",
		"qué es RAG local con BM25 y cómo sirve?",
		"para qué sirve el perfilado de datos CSV?",
		"explícame qué indicadores técnicos como RSI y MACD existen",
		"calcula mi LTV si tengo un buen negocio SaaS",
		"ejecuta en paralelo dos ideas para mejorar mi café",
		"prueba esta regex sin separador",
		"busca con bm25 sin documentos",
		"indicadores técnicos para 100, 102, 103",
		"backtest SMA con 100, 101, 102",
	}

	for _, neg := range negatives {
		t.Run("no_hijack_"+neg, func(t *testing.T) {
			if rep, ok := a.sinIAToolsAnswer(neg); ok {
				t.Fatalf("conceptual/incomplete input %q hijacked: route=%q text=%q", neg, rep.Route, rep.Text)
			}
		})
	}
}
