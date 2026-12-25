package packer

import (
	"strings"
	"testing"
)

// CHASE_LANG reaches the model system line; Spanish default leaves
// the historic prompt untouched.
func TestConfiguredLanguageInSystemPrompt(t *testing.T) {
	t.Setenv("CHASE_LANG", "")
	system, _, _ := PackMessagesAsContext("hola", nil, 2000, "", "")
	if strings.Contains(system, "Configured default language") {
		t.Fatalf("Spanish default changed the prompt: %s", system)
	}
	t.Setenv("CHASE_LANG", "ja")
	system, _, _ = PackMessagesAsContext("こんにちは", nil, 2000, "", "")
	if !strings.Contains(system, "日本語") || !strings.Contains(system, "Reply by default in that language") {
		t.Fatalf("Japanese instruction missing: %s", system)
	}
}
