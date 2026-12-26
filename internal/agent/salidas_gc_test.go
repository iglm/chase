package agent

import (
	"os"
	"testing"
	"time"
)

func TestSalidasTTLFromEnv(t *testing.T) {
	tests := []struct {
		name  string
		set   bool
		value string
		want  time.Duration
	}{
		{
			name: "unset uses default",
			set:  false,
			want: defaultSalidasTTL,
		},
		{
			name:  "empty uses default",
			set:   true,
			value: "",
			want:  defaultSalidasTTL,
		},
		{
			name:  "whitespace uses default",
			set:   true,
			value: "   ",
			want:  defaultSalidasTTL,
		},
		{
			name:  "invalid string uses default",
			set:   true,
			value: "abc",
			want:  defaultSalidasTTL,
		},
		{
			name:  "float string uses default",
			set:   true,
			value: "3.5",
			want:  defaultSalidasTTL,
		},
		{
			name:  "valid value",
			set:   true,
			value: "14",
			want:  14 * 24 * time.Hour,
		},
		{
			name:  "valid value with whitespace",
			set:   true,
			value: " 30 ",
			want:  30 * 24 * time.Hour,
		},
		{
			name:  "min boundary",
			set:   true,
			value: "1",
			want:  1 * 24 * time.Hour,
		},
		{
			name:  "max boundary",
			set:   true,
			value: "365",
			want:  365 * 24 * time.Hour,
		},
		{
			name:  "zero clamped to min",
			set:   true,
			value: "0",
			want:  1 * 24 * time.Hour,
		},
		{
			name:  "negative clamped to min",
			set:   true,
			value: "-5",
			want:  1 * 24 * time.Hour,
		},
		{
			name:  "above max clamped to max",
			set:   true,
			value: "366",
			want:  365 * 24 * time.Hour,
		},
		{
			name:  "large value clamped to max",
			set:   true,
			value: "9999",
			want:  365 * 24 * time.Hour,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.set {
				t.Setenv("CHASE_OUTPUT_TTL_DAYS", tt.value)
			} else {
				t.Setenv("CHASE_OUTPUT_TTL_DAYS", "")
				if err := os.Unsetenv("CHASE_OUTPUT_TTL_DAYS"); err != nil {
					t.Fatalf("os.Unsetenv failed: %v", err)
				}
			}
			got := salidasTTLFromEnv()
			if got != tt.want {
				t.Fatalf("salidasTTLFromEnv() with %q = %v, want %v", tt.value, got, tt.want)
			}
		})
	}
}
