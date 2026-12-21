package plantillas

import "testing"

func TestRender(t *testing.T) {
	ctx := map[string]any{
		"nombre": "ana maría",
		"precio": 1250.756,
		"lotes":  []any{"norte", "sur"},
		"finca":  map[string]any{"nombre": "El Venado", "ha": int64(3)},
		"activo": true,
	}
	casos := []struct{ tmpl, want string }{
		{"Hola {{ nombre|title }}", "Hola Ana María"},
		{"{{ finca.nombre }} tiene {{ finca.ha * 2 }} ha", "El Venado tiene 6 ha"},
		{"{% if activo %}sí{% else %}no{% endif %}", "sí"},
		{"{% for l in lotes %}{{ loop.index }}:{{ l }};{% endfor %}", "1:norte;2:sur;"},
		{"{{ precio|round(2) }}", "1250.76"},
		{"{{ lotes|join(', ') }}", "norte, sur"},
		{"{{ lotes|length }}", "2"},
		{"{{ noexiste|default('sin dato') }}", "sin dato"},
		{"{% set total = finca.ha + 1 %}{{ total }}", "4"},
		{"{# comentario #}visible", "visible"},
		{"a  {{- 'b' -}}  c", "abc"},
		{"{{ 'norte' in lotes }}", "True"},
		{"{{ 7 // 2 }}-{{ 7 % 2 }}-{{ 7 / 2 }}", "3-1-3.5"},
		{"{% for l in vacio %}x{% else %}vacío{% endfor %}", "vacío"},
		{"{% if finca.ha > 5 %}grande{% elif finca.ha > 1 %}mediana{% else %}pequeña{% endif %}", "mediana"},
		{"{{ lotes[0]|upper }} {{ lotes[-1] }}", "NORTE sur"},
	}
	for _, c := range casos {
		got, err := Render(c.tmpl, ctx)
		if err != nil {
			t.Errorf("%q: %v", c.tmpl, err)
			continue
		}
		if got != c.want {
			t.Errorf("%q = %q, esperado %q", c.tmpl, got, c.want)
		}
	}
}

func TestEscapeYErrores(t *testing.T) {
	ctx := map[string]any{"x": "<script>"}
	got, err := RenderEscaped("{{ x }} {{ x|safe }}", ctx)
	if err != nil || got != "&lt;script&gt; <script>" {
		t.Fatalf("escape: %q %v", got, err)
	}
	if _, err := Render("{{ x|filtro_raro }}", ctx); err == nil {
		t.Fatal("filtro desconocido aceptado")
	}
	if _, err := Render("{% if true %}sin cierre", ctx); err == nil {
		t.Fatal("if sin endif aceptado")
	}
}
