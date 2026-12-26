// Command checkversion verifies in pure Go that internal/buildinfo.Version
// matches docs/ESTADO.md, docs/ESTADO.en.md, CHANGELOG.md, and CHANGELOG.en.md.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var versionRe = regexp.MustCompile(`Version\s*=\s*"([0-9][0-9.]*)"`)

func main() {
	if err := run("."); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(root string) error {
	bi, err := os.ReadFile(filepath.Join(root, "internal/buildinfo/buildinfo.go"))
	if err != nil {
		return err
	}
	m := versionRe.FindStringSubmatch(string(bi))
	if len(m) < 2 {
		return fmt.Errorf("ERROR: no leí Version en internal/buildinfo/buildinfo.go")
	}
	ver := m[1]

	var errs []string
	check := func(rel, needle string) {
		b, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			errs = append(errs, fmt.Sprintf("ERROR: leyendo %s: %v", rel, err))
			return
		}
		if !strings.Contains(string(b), needle) {
			errs = append(errs, fmt.Sprintf("ERROR: %s no declara la versión %s (busqué: %s)", rel, ver, needle))
		}
	}
	check("docs/ESTADO.md", "Versión del código "+ver)
	check("docs/ESTADO.md", `Version = "`+ver+`"`)
	check("docs/ESTADO.en.md", "Code version "+ver)
	check("docs/ESTADO.en.md", `Version = "`+ver+`"`)

	for _, rel := range []string{"CHANGELOG.md", "CHANGELOG.en.md"} {
		b, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			errs = append(errs, fmt.Sprintf("ERROR: leyendo %s: %v", rel, err))
			continue
		}
		first := firstHeading(string(b))
		if !strings.HasPrefix(first, "## ["+ver+"]") {
			errs = append(errs, fmt.Sprintf("ERROR: la primera entrada de %s es %q, no [%s]", rel, first, ver))
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "\n"))
	}
	fmt.Printf("Versión coherente en buildinfo, ESTADO ES/EN y CHANGELOG ES/EN: %s\n", ver)
	return nil
}

func firstHeading(s string) string {
	for _, line := range strings.Split(s, "\n") {
		if strings.HasPrefix(line, "## [") {
			return strings.TrimSpace(line)
		}
	}
	return ""
}
