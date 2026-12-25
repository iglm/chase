package updater

import "testing"

func FuzzParseChecksums(f *testing.F) {
	f.Add("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa  chase-linux-amd64.tar.gz\n", "chase-linux-amd64.tar.gz")
	f.Add("zzzz  chase-linux-amd64.tar.gz", "chase-linux-amd64.tar.gz")
	f.Add("", "a")
	f.Fuzz(func(t *testing.T, raw, asset string) {
		_, _ = parseChecksums([]byte(raw), asset)
	})
}
