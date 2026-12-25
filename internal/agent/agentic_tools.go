package agent

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/iglm/chase/internal/compact"
	"github.com/iglm/chase/internal/patchedit"
	"github.com/iglm/chase/internal/repomap"
)

// mapaRepoTool builds a compact AST/symbol map (0 LLM tokens, read-only).
// Empty consulta defaults to the current working directory. Relative paths
// containing ".." are rejected so the model cannot probe outside the workspace.
func (a *Agent) mapaRepoTool(consulta string) (string, string) {
	dir := strings.TrimSpace(consulta)
	if dir == "" {
		dir = "."
	}
	if !filepath.IsAbs(dir) {
		clean := filepath.Clean(dir)
		if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
			return "", "PERMISSION_DENIED: mapa_repo no permite salir del directorio con .."
		}
		dir = clean
	}
	sums, err := repomap.Build(dir, repomap.Options{MaxTokens: 1200, MaxFiles: 60, MaxSyms: 20})
	if err != nil {
		return "", "ERROR: mapa_repo: " + err.Error()
	}
	return repomap.Render(sums, 1200), ""
}

// previsualizarParcheTool runs patchedit.Prepare in dry-run mode only:
// it validates exact search/replace edits inside the workspace root and
// returns a unified-style diff without touching disk.
// Input JSON: {"root":".","edits":[{"path":"...","old":"...","new":"..."}]}.
func (a *Agent) previsualizarParcheTool(consulta string) (string, string) {
	raw := strings.TrimSpace(consulta)
	if raw == "" {
		return "", "INVALID_ARGS: pasa JSON {\"root\":\".\",\"edits\":[{\"path\":\"...\",\"old\":\"...\",\"new\":\"...\"}]}"
	}
	var req struct {
		Root  string           `json:"root"`
		Edits []patchedit.Edit `json:"edits"`
	}
	if err := json.Unmarshal([]byte(raw), &req); err != nil {
		return "", "INVALID_ARGS: JSON inválido para previsualizar_parche: " + err.Error()
	}
	root := strings.TrimSpace(req.Root)
	if root == "" {
		if wd, err := os.Getwd(); err == nil {
			root = wd
		} else {
			root = "."
		}
	}
	plan, err := patchedit.Prepare(root, req.Edits)
	if err != nil {
		return "", "INVALID_ARGS: " + err.Error()
	}
	return plan.Preview + "\n(Vista previa solo lectura: el dueño aplica con `chase patch apply`.)", ""
}

// compactarContextoTool compacts a JSON array of {role,content} messages
// deterministically (0 LLM tokens) under a 4000-token target budget.
func (a *Agent) compactarContextoTool(consulta string) (string, string) {
	raw := strings.TrimSpace(consulta)
	if raw == "" {
		return "", "INVALID_ARGS: pasa un arreglo JSON de mensajes [{\"role\":\"user\",\"content\":\"...\"}]"
	}
	var msgs []compact.Message
	if err := json.Unmarshal([]byte(raw), &msgs); err != nil {
		return "", "INVALID_ARGS: JSON inválido para compactar_contexto: " + err.Error()
	}
	res := compact.Compact(msgs, compact.Options{MaxTokens: 4000, KeepLast: 6})
	b, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		return "", "ERROR: " + err.Error()
	}
	return string(b), ""
}

// buscarMemoriaBM25Tool runs the incremental BM25+trigram index over
// the owner's cerebro markdown notes (0 LLM tokens).
func (a *Agent) buscarMemoriaBM25Tool(consulta string) (string, string) {
	if a.Store == nil {
		return "", "NOT_FOUND: memoria no inicializada"
	}
	q := strings.TrimSpace(consulta)
	if q == "" {
		return "", "INVALID_ARGS: falta la consulta"
	}
	hits := a.Store.SearchBM25(q, 8)
	if len(hits) == 0 {
		return "Sin coincidencias BM25 en tu memoria para: " + q, ""
	}
	var b strings.Builder
	for _, h := range hits {
		fmt.Fprintf(&b, "- %s (score %.2f)\n", h.Path, h.Score)
	}
	return b.String(), ""
}
