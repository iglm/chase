package tools

import (
	"context"
	"strings"
	"testing"
)

func TestTrimURLPunctuation(t *testing.T) {
	cases := map[string]string{
		"(https://chase.lucasmateo.cloud/v1)": "https://chase.lucasmateo.cloud/v1",
		"chase.lucasmateo.cloud)":              "chase.lucasmateo.cloud",
		"https://chase.lucasmateo.cloud/v1,":   "https://chase.lucasmateo.cloud/v1",
		"https://x.co/a];":                     "https://x.co/a",
		"https://x.co/a}":                      "https://x.co/a",
		"https://x.co/wiki/A_(b)":              "https://x.co/wiki/A_(b)",
	}
	for in, want := range cases {
		got := TrimURLPunctuation(strings.TrimPrefix(in, "("))
		if got != want {
			t.Errorf("TrimURLPunctuation(%q)=%q, want %q", in, got, want)
		}
	}
	_, urls, _, _, _ := ExtractPatterns("mira (https://chase.lucasmateo.cloud/v1) y chase.lucasmateo.cloud),", false)
	if len(urls) != 1 || urls[0] != "https://chase.lucasmateo.cloud/v1" {
		t.Errorf("ExtractPatterns urls=%v", urls)
	}
	// El host con paréntesis pegado ya no llega así al DNS.
	err := IsPublicHostAllowed(context.Background(), "chase.lucasmateo.cloud)")
	if err != nil && strings.Contains(err.Error(), "cloud)") {
		t.Errorf("host sin recortar llegó al DNS: %v", err)
	}
}
