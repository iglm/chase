package tools

import (
	"strings"
	"testing"
)

func TestPineTemplates(t *testing.T) {
	kinds := []string{"bollinger", "macd", "donchian", "supertrend"}

	t.Run("GenerateAndValidateAllKinds", func(t *testing.T) {
		for _, kind := range kinds {
			t.Run(kind, func(t *testing.T) {
				src, err := GeneratePineTemplate(kind, "Test "+kind)
				if err != nil {
					t.Fatalf("GeneratePineTemplate(%q) failed: %v", kind, err)
				}
				if !strings.HasPrefix(src, "//@version=5\n") {
					t.Fatalf("expected //@version=5 header, got:\n%s", src)
				}
				if !strings.Contains(src, `strategy("Test `+kind+`"`) {
					t.Fatalf("expected strategy name in output, got:\n%s", src)
				}
				if !strings.Contains(src, `alert('{"action":"BUY"`) {
					t.Fatalf("expected BUY JSON alert payload, got:\n%s", src)
				}
				if !strings.Contains(src, `alert('{"action":"SELL"`) {
					t.Fatalf("expected SELL JSON alert payload, got:\n%s", src)
				}
				if issues := ValidatePineV5(src); len(issues) != 0 {
					t.Fatalf("ValidatePineV5(%q) returned unexpected issues: %v", kind, issues)
				}
			})
		}
	})

	t.Run("NormalizeKindAndSanitizeName", func(t *testing.T) {
		src, err := GeneratePineTemplate("  BoLLiNgEr  ", "My \"Quoted\"\nStrategy")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(src, `strategy("My 'Quoted' Strategy"`) {
			t.Fatalf("expected sanitized strategy name, got:\n%s", src)
		}
		if issues := ValidatePineV5(src); len(issues) != 0 {
			t.Fatalf("unexpected validation issues: %v", issues)
		}
	})

	t.Run("DefaultNameWhenEmpty", func(t *testing.T) {
		src, err := GeneratePineTemplate("macd", "   ")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(src, `strategy("Chase Macd Strategy"`) {
			t.Fatalf("expected default strategy name, got:\n%s", src)
		}
	})

	t.Run("UnsupportedKind", func(t *testing.T) {
		if _, err := GeneratePineTemplate("ichimoku", "Test"); err == nil {
			t.Fatal("expected error for unsupported template kind")
		}
	})

	t.Run("ValidatePineV5Errors", func(t *testing.T) {
		cases := []struct {
			name    string
			src     string
			wantSub string
		}{
			{
				name:    "missing version",
				src:     `indicator("No Version")`,
				wantSub: "missing //@version=5",
			},
			{
				name:    "wrong version",
				src:     "//@version=4\nindicator(\"Old\")",
				wantSub: "missing //@version=5",
			},
			{
				name:    "unclosed paren",
				src:     "//@version=5\nx = ta.ema(close, 14\n",
				wantSub: "unclosed '('",
			},
			{
				name:    "unexpected closing paren",
				src:     "//@version=5\nx = ta.ema(close, 14))\n",
				wantSub: "unexpected ')'",
			},
			{
				name:    "v4 study call",
				src:     "//@version=5\nstudy(\"Legacy\")\n",
				wantSub: "study(",
			},
			{
				name:    "v4 security and ema",
				src:     "//@version=5\na = security(syminfo.tickerid, \"D\", ema(close, 10))\n",
				wantSub: "security(",
			},
			{
				name:    "v4 tostring",
				src:     "//@version=5\ns = tostring(close)\n",
				wantSub: "tostring(",
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				issues := ValidatePineV5(tc.src)
				if len(issues) == 0 {
					t.Fatalf("expected validation issue containing %q, got none", tc.wantSub)
				}
				found := false
				for _, issue := range issues {
					if strings.Contains(issue, tc.wantSub) {
						found = true
						break
					}
				}
				if !found {
					t.Fatalf("expected issue containing %q, got %v", tc.wantSub, issues)
				}
			})
		}
	})

	t.Run("ValidatePineV5IgnoresCommentsAndStrings", func(t *testing.T) {
		src := `//@version=5
// study("legacy") ema(close, 10) (unbalanced
indicator("Demo (v5) ema(close, 5)")
x = str.tostring(ta.ema(close, 14))
`
		if issues := ValidatePineV5(src); len(issues) != 0 {
			t.Fatalf("expected no issues when v4 calls and parens are in comments/strings, got: %v", issues)
		}
	})
}
