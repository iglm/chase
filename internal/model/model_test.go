package model

import "testing"

func TestFromEnvDefaults7API(t *testing.T) {
	t.Setenv("SEVENAPI_API_KEY", "test-placeholder")
	t.Setenv("CHASE_API_BASE", "")
	t.Setenv("CHASE_MODEL_CHEAP", "")
	c := FromEnv()
	if c.BaseURL != "https://7api.st/v1" {
		t.Fatalf("base = %s", c.BaseURL)
	}
	if c.Cheap != "deepseek-v4.1-flash" {
		t.Fatalf("cheap = %s", c.Cheap)
	}
	if !c.Available() {
		t.Fatal("should be available with key in env")
	}
}

func TestFromEnvNoKeyDeterministicOnly(t *testing.T) {
	t.Setenv("SEVENAPI_API_KEY", "")
	t.Setenv("CHASE_API_KEY", "")
	if FromEnv().Available() {
		t.Fatal("no key must mean deterministic-only")
	}
}
