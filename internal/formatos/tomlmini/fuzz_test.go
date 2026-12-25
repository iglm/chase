package tomlmini

import "testing"

func FuzzTOMLParse(f *testing.F) {
	f.Add([]byte("[app]\nname = \"chase\"\nport = 8765\n"))
	f.Add([]byte("a = [1, 2, 3]\n"))
	f.Add([]byte(""))
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 64*1024 {
			return
		}
		_, _ = Parse(data)
	})
}
