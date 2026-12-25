package localhands

import "testing"

func FuzzSplitArgs(f *testing.F) {
	f.Add("echo hola mundo")
	f.Add(`git status "con espacios"`)
	f.Add(`'sin cerrar`)
	f.Add("")
	f.Fuzz(func(t *testing.T, input string) {
		_, _ = splitArgs(input)
	})
}
