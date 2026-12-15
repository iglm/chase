package tools

import (
	"fmt"
	"strings"
)

type DiffResult struct {
	Added      int
	Removed    int
	Unchanged  int
	Similarity float64
	Unified    string
}

func ComputeLineDiff(textA, textB string) DiffResult {
	a := strings.Split(strings.ReplaceAll(textA, "\r\n", "\n"), "\n")
	b := strings.Split(strings.ReplaceAll(textB, "\r\n", "\n"), "\n")
	m, n := len(a), len(b)

	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}
	for i := m - 1; i >= 0; i-- {
		for j := n - 1; j >= 0; j-- {
			if a[i] == b[j] {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}

	var out strings.Builder
	i, j := 0, 0
	added, removed, unchanged := 0, 0, 0
	for i < m && j < n {
		if a[i] == b[j] {
			fmt.Fprintf(&out, "  %s\n", a[i])
			unchanged++
			i++
			j++
		} else if dp[i+1][j] >= dp[i][j+1] {
			fmt.Fprintf(&out, "- %s\n", a[i])
			removed++
			i++
		} else {
			fmt.Fprintf(&out, "+ %s\n", b[j])
			added++
			j++
		}
	}
	for i < m {
		fmt.Fprintf(&out, "- %s\n", a[i])
		removed++
		i++
	}
	for j < n {
		fmt.Fprintf(&out, "+ %s\n", b[j])
		added++
		j++
	}

	total := m + n
	sim := 100.0
	if total > 0 {
		sim = (2.0 * float64(unchanged) / float64(total)) * 100.0
	}

	return DiffResult{
		Added:      added,
		Removed:    removed,
		Unchanged:  unchanged,
		Similarity: sim,
		Unified:    strings.TrimRight(out.String(), "\n"),
	}
}

func RunTextDiff(input string) (string, bool) {
	low := strings.ToLower(strings.TrimSpace(input))
	if !strings.HasPrefix(low, "diff") && !strings.Contains(low, "compara texto") {
		return "", false
	}
	parts := strings.SplitN(input, "---", 2)
	if len(parts) < 2 {
		return "Para comparar dos textos sepáralos con '---' (ejemplo:\ndiff:\nlinea 1\n---\nlinea 1 modificada).", true
	}
	left := parts[0]
	if idx := strings.Index(left, ":"); idx != -1 {
		left = left[idx+1:]
	}
	res := ComputeLineDiff(strings.TrimSpace(left), strings.TrimSpace(parts[1]))
	return fmt.Sprintf("Resultado — Similitud: %s%% (+%d añadidas | -%d eliminadas | =%d iguales)\n%s",
		FormatFloatClean(res.Similarity, 1), res.Added, res.Removed, res.Unchanged, res.Unified), true
}
