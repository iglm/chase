// Command checkreach verifies in pure Go (using `go list`) that no new
// package under internal/ is unreachable from cmd/chase without being
// declared in scripts/paquetes-experimentales.txt.
package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

const (
	modulePrefix  = "github.com/iglm/chase/"
	allowlistPath = "scripts/paquetes-experimentales.txt"
)

func main() {
	if err := run("."); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(root string) error {
	reach, err := goListSet(root, "-f", "{{range .Deps}}{{.}}{{\"\\n\"}}{{end}}", "./cmd/chase")
	if err != nil {
		return fmt.Errorf("checkreach: go list deps: %w", err)
	}
	allInternal, err := goListSet(root, "./internal/...")
	if err != nil {
		return fmt.Errorf("checkreach: go list internal: %w", err)
	}

	unreach := map[string]bool{}
	for pkg := range allInternal {
		if !reach[pkg] {
			unreach[pkg] = true
		}
	}

	allow, err := loadAllowlist(filepath.Join(root, allowlistPath))
	if err != nil {
		return fmt.Errorf("checkreach: %w", err)
	}

	newOrphans, stale := diffSets(unreach, allow)
	if len(newOrphans) > 0 {
		var b strings.Builder
		b.WriteString("ERROR: nuevos paquetes internos inalcanzables desde cmd/chase:\n")
		for _, p := range newOrphans {
			fmt.Fprintf(&b, "  - %s\n", p)
		}
		fmt.Fprintf(&b, "Conéctalos desde cmd/chase o añádelos con justificación en %s.", allowlistPath)
		return fmt.Errorf("%s", b.String())
	}
	if len(stale) > 0 {
		fmt.Printf("AVISO: %d paquete(s) de %s ya son alcanzables o fueron eliminados:\n", len(stale), allowlistPath)
		for _, p := range stale {
			fmt.Printf("  - %s\n", p)
		}
	}
	fmt.Printf("OK: 0 huérfanos nuevos (%d declarados en %s)\n", len(unreach), allowlistPath)
	return nil
}

func goListSet(dir string, args ...string) (map[string]bool, error) {
	cmdArgs := append([]string{"list"}, args...)
	cmd := exec.Command("go", cmdArgs...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	set := map[string]bool{}
	for _, line := range strings.Split(string(out), "\n") {
		p := strings.TrimSpace(line)
		if strings.HasPrefix(p, modulePrefix+"internal/") {
			set[strings.TrimPrefix(p, modulePrefix)] = true
		}
	}
	return set, nil
}

func loadAllowlist(path string) (map[string]bool, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return map[string]bool{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := map[string]bool{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = line[:i]
		}
		if s := strings.TrimSpace(line); s != "" {
			out[s] = true
		}
	}
	return out, sc.Err()
}

func diffSets(unreach, allow map[string]bool) (newOrphans, stale []string) {
	for p := range unreach {
		if !allow[p] {
			newOrphans = append(newOrphans, p)
		}
	}
	for p := range allow {
		if !unreach[p] {
			stale = append(stale, p)
		}
	}
	sort.Strings(newOrphans)
	sort.Strings(stale)
	return newOrphans, stale
}
