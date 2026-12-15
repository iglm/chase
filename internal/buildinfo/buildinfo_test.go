package buildinfo

import "testing"

func TestVersionPresent(t *testing.T) {
	if Version == "" {
		t.Fatal("version vacia")
	}
}
