package modulos

import (
	"strings"
	"testing"
)

func TestLote02(t *testing.T) {
	cases := []struct {
		name    string
		cmd     string
		rest    []string
		want    string
		wantErr bool
	}{
		{
			name: "cerebro-verificar-cifras ok",
			cmd:  "cerebro-verificar-cifras",
			rest: []string{"Total 120 kg", "Registro: 120 kg entregados"},
			want: "OK:",
		},
		{
			name: "cerebro-verificar-cifras mismatch",
			cmd:  "cerebro-verificar-cifras",
			rest: []string{"Total 999 kg", "Registro: 120 kg entregados"},
			want: "999",
		},
		{
			name: "chainlog-digest",
			cmd:  "chainlog-digest",
			rest: []string{"hola", "mundo"},
			want: "",
		},
		{
			name: "concurrencia-map",
			cmd:  "concurrencia-map",
			rest: []string{"2", "alpha", "beta"},
			want: "huerfanos=0",
		},
		{
			name: "contextpack-tokens",
			cmd:  "contextpack-tokens",
			rest: []string{"texto", "de", "prueba"},
			want: "tokens estimados",
		},
		{
			name: "cosechap1-modelo",
			cmd:  "cosechap1-modelo",
			rest: []string{"16"},
			want: "",
		},
		{
			name: "costbasket-medir",
			cmd:  "costbasket-medir",
			rest: []string{"true:100:250", "false:50:400"},
			want: "tasks=2 successes=1",
		},
		{
			name: "costrouter-elegir",
			cmd:  "costrouter-elegir",
			rest: []string{"1000", "70", "barato:5000:10:80:true", "caro:5000:50:90:true"},
			want: "provider=barato",
		},
		{
			name: "datos-numero-co",
			cmd:  "datos-numero-co",
			rest: []string{"1.234,56"},
			want: "1234.56",
		},
		{
			name: "debloat-clasificar",
			cmd:  "debloat-clasificar",
			rest: []string{"com.example.desconocido"},
			want: "paquete=com.example.desconocido",
		},
		{
			name: "deploy-preview",
			cmd:  "deploy-preview",
			rest: []string{"sitio-prueba", "v1.0.0"},
			want: "sitio-prueba",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, ok, err := runLote02(tc.cmd, tc.rest)
			if !ok {
				t.Fatalf("runLote02(%q, %v) returned ok=false, want true", tc.cmd, tc.rest)
			}
			if tc.wantErr {
				if err == nil {
					t.Fatalf("runLote02(%q, %v) expected error, got nil (out=%q)", tc.cmd, tc.rest, out)
				}
				return
			}
			if err != nil {
				t.Fatalf("runLote02(%q, %v) unexpected error: %v", tc.cmd, tc.rest, err)
			}
			if strings.TrimSpace(out) == "" {
				t.Fatalf("runLote02(%q, %v) returned empty output", tc.cmd, tc.rest)
			}
			if tc.want != "" && !strings.Contains(out, tc.want) {
				t.Fatalf("runLote02(%q, %v) = %q, want substring %q", tc.cmd, tc.rest, out, tc.want)
			}
		})
	}

	t.Run("unknown command", func(t *testing.T) {
		out, ok, err := runLote02("no-existe-lote02", nil)
		if ok || err != nil || out != "" {
			t.Fatalf("expected (\"\", false, nil), got (%q, %v, %v)", out, ok, err)
		}
	})

	t.Run("help contains all commands", func(t *testing.T) {
		for _, cmd := range []string{
			"cerebro-verificar-cifras",
			"chainlog-digest",
			"concurrencia-map",
			"contextpack-tokens",
			"cosechap1-modelo",
			"costbasket-medir",
			"costrouter-elegir",
			"datos-numero-co",
			"debloat-clasificar",
			"deploy-preview",
		} {
			if !strings.Contains(helpLote02, "- chase modulos "+cmd) {
				t.Fatalf("helpLote02 missing command %q: %s", cmd, helpLote02)
			}
		}
	})
}
