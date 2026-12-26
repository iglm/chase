package tools

import (
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTextPolishGoFormatMarkdownTableRuneSafe(t *testing.T) {
	in := "| Nombre | Ciudad | Valor |\n|:---|:---:|---:|\n| café | niño | 10 |\n| roya | ávila | 300 |"
	got := FormatMarkdownTableRuneSafe(in)

	want := strings.Join([]string{
		"| Nombre | Ciudad | Valor |",
		"| :----- | :----: | ----: |",
		"| café   |  niño  |    10 |",
		"| roya   | ávila  |   300 |",
	}, "\n")

	if got != want {
		t.Fatalf("FormatMarkdownTableRuneSafe mismatch:\nGOT:\n%s\nWANT:\n%s", got, want)
	}

	// Verify every formatted row has identical rune width (not just byte length).
	lines := strings.Split(got, "\n")
	expectedRunes := utf8.RuneCountInString(lines[0])
	for i, line := range lines {
		if rc := utf8.RuneCountInString(line); rc != expectedRunes {
			t.Errorf("line %d rune width = %d, want %d (%q)", i, rc, expectedRunes, line)
		}
	}
}

func TestTextPolishGoFormatMarkdownTableEdgeCases(t *testing.T) {
	if got := FormatMarkdownTableRuneSafe("   "); got != "" {
		t.Fatalf("expected empty string, got %q", got)
	}
	if got := FormatMarkdownTableRuneSafe("sin tabla"); got != "sin tabla" {
		t.Fatalf("expected passthrough, got %q", got)
	}

	// Ragged row and CRLF endings with centered alignment and short cells (<3 runes).
	in := "| A | B |\r\n|:---:|---|\r\n| é |"
	got := FormatMarkdownTableRuneSafe(in)
	want := strings.Join([]string{
		"|  A  | B   |",
		"| :-: | --- |",
		"|  é  |     |",
	}, "\n")
	if got != want {
		t.Fatalf("ragged/CRLF mismatch:\nGOT:\n%s\nWANT:\n%s", got, want)
	}
}

func TestTextPolishGoExtractBodyCitations(t *testing.T) {
	cases := []struct {
		name string
		doc  string
		want []int
	}{
		{
			name: "ignores_after_referencias",
			doc:  "Según [2] y [10], además de [2] el café responde.\nReferencias:\n[1] Otro estudio.\n[99] No debe contarse.",
			want: []int{2, 10},
		},
		{
			name: "case_insensitive_header",
			doc:  "Resultado principal [3].\nreferencias:\n[4] Ignorar.",
			want: []int{3},
		},
		{
			name: "no_referencias_section",
			doc:  "Cita [5], luego [1] y otra vez [5].",
			want: []int{1, 5},
		},
		{
			name: "no_citations",
			doc:  "Texto sin citas.\nReferencias:\n[1] Fuente.",
			want: nil,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ExtractBodyCitations(tc.doc)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("ExtractBodyCitations(%q) = %v, want %v", tc.doc, got, tc.want)
			}
		})
	}
}

func TestTextPolishGoCleanURLTrailingJunk(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"https://example.com/?utm_source=x", "https://example.com/"},
		{"https://example.com/?utm_source=x&", "https://example.com/"},
		{"https://example.com/?utm_source=x&id=1", "https://example.com/?id=1"},
		{"https://example.com/?id=1&utm_source=x", "https://example.com/?id=1"},
		{"https://example.com/?a=1&utm_medium=email&utm_campaign=fall&b=2", "https://example.com/?a=1&b=2"},
		{"https://example.com/?UTM_SOURCE=caps&", "https://example.com/"},
		{"https://example.com/?id=1&", "https://example.com/?id=1"},
		{"https://example.com/?", "https://example.com/"},
		{"https://example.com/page&", "https://example.com/page"},
		{"https://example.com/page?utm_source=a#sec", "https://example.com/page#sec"},
		{"https://example.com/page?id=1&utm_source=a#sec", "https://example.com/page?id=1#sec"},
		{"https://example.com/page?id=1&foo=bar", "https://example.com/page?id=1&foo=bar"},
		{"https://example.com/page", "https://example.com/page"},
		{"", ""},
	}

	for _, tc := range cases {
		if got := CleanURLTrailingJunk(tc.in); got != tc.want {
			t.Errorf("CleanURLTrailingJunk(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
