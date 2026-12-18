package wasmplasmid

import (
	"context"
	"strings"
	"testing"
)

func TestDemoPlasmidRunsInWazero(t *testing.T) {
	out, err := RunExport(context.Background(), DemoManifest(), DemoModule, "add", 19, 23)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 || out[0] != 42 {
		t.Fatalf("add(19,23) = %v, want [42]", out)
	}
}

func TestRestrictionCutsBadPlasmids(t *testing.T) {
	m := DemoManifest()
	m.SHA256 = strings.Repeat("0", 64)
	if _, err := RunExport(context.Background(), m, DemoModule, "add", 1, 2); err == nil {
		t.Fatal("hash mismatch must be cut")
	}
	m = DemoManifest()
	m.Capabilities = []string{"shell"}
	if _, err := RunExport(context.Background(), m, DemoModule, "add", 1, 2); err == nil {
		t.Fatal("shell capability must be cut")
	}
	if _, err := RunExport(context.Background(), DemoManifest(), DemoModule, "nope"); err == nil {
		t.Fatal("missing export must error")
	}
}
