package skills

import (
	"os"
	"strings"
	"testing"
)

func TestWriteRefina(t *testing.T) {
	d := t.TempDir()
	s, err := Write(d, "Riego Cesar", "diseno", "riego cesar", "paso uno")
	if err != nil {
		t.Fatal(err)
	}
	s, err = Write(d, "Riego Cesar", "diseno", "riego cesar", "paso dos")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(s.Path)
	if !strings.Contains(string(b), "paso uno") || !strings.Contains(string(b), "paso dos") {
		t.Fatal(string(b))
	}
}
