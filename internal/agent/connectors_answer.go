package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/iglm/chase/internal/connectors"
)

// Connectors/MCP/CLI surface in chat (0 tokens to list): the same
// registry on terminal, desktop, Android, Termux and Linux.
//
//	conectores | /connectors | lista mcp | lista cli
//	mcp <id>                          -> tools of that MCP server
//	mcp <id> <tool> {json}            -> call (read-only; write asks)
//	cli <id> <args...>                -> run catalog CLI (asks first)
var (
	connListRe = regexp.MustCompile(`(?i)^/?(conectores|connectors|lista (de )?(conectores|mcp|cli)|que conectores( tienes)?|qué conectores( tienes)?|mcp|cli)$`)
	mcpCallRe  = regexp.MustCompile(`(?is)^mcp\s+([a-z0-9_-]+)(?:\s+([a-z0-9_.-]+))?(?:\s+(\{.*\}))?$`)
	cliRunRe   = regexp.MustCompile(`(?is)^cli\s+([a-z0-9_-]+)(?:\s+(.+))?$`)
)

func (a *Agent) connectorsAnswer(msg string) (Reply, bool) {
	trimmed := strings.TrimSpace(msg)
	low := normLow(trimmed)
	if connListRe.MatchString(trimmed) {
		filter := ""
		if strings.Contains(low, "mcp") && !strings.Contains(low, "conectores") {
			filter = "mcp"
		} else if strings.HasSuffix(low, "cli") {
			filter = "cli"
		}
		return Reply{Text: connectors.List(filter), Route: "tool"}, true
	}
	if m := mcpCallRe.FindStringSubmatch(trimmed); m != nil && !strings.HasPrefix(low, "mcp lista") {
		id, tool, argText := m[1], m[2], strings.TrimSpace(m[3])
		entry, ok := connectors.Find(id)
		if !ok || entry.Kind != connectors.KindMCP {
			return Reply{Text: "Ese MCP no está en mi lista 🐶. Mira «lista mcp» y configúralo en CHASE_CONNECTORS_JSON si es tuyo.", Route: "tool"}, true
		}
		allowExtra := ""
		if tool != "" {
			probe, err := connectors.MCP(entry, "")
			if err != nil {
				return Reply{Text: "🐶 No pude: " + err.Error(), Route: "tool"}, true
			}
			if !probe.AllowedTool(tool) {
				if rep, stop := a.askFirst("mcp-write", trimmed); stop {
					return rep, true
				}
				allowExtra = tool
			}
		}
		client, err := connectors.MCP(entry, allowExtra)
		if err != nil {
			return Reply{Text: "🐶 No pude: " + err.Error(), Route: "tool"}, true
		}
		ctx := context.Background()
		if tool == "" {
			tools, err := client.ListTools(ctx)
			if err != nil {
				return Reply{Text: "🐶 " + entry.Name + " no respondió: " + shortErr(err) + ". Sigo en local, sin depender de él.", Route: "tool"}, true
			}
			var b strings.Builder
			fmt.Fprintf(&b, "🔌 %s OK · %d herramientas (invocables sin tu sí las de solo lectura):", entry.Name, len(tools))
			for _, t := range tools {
				mark := "solo lectura"
				if !client.AllowedTool(t) {
					mark = "actúa: pide tu sí"
				}
				fmt.Fprintf(&b, "\n- %s (%s)", t, mark)
			}
			return Reply{Text: b.String(), Route: "tool"}, true
		}
		args := map[string]any{}
		if argText != "" {
			if err := json.Unmarshal([]byte(argText), &args); err != nil {
				return Reply{Text: "Argumentos inválidos: usa JSON, ej. mcp " + id + " " + tool + ` {"limit":5}`, Route: "tool"}, true
			}
		}
		out, err := client.CallTool(ctx, tool, args)
		if err != nil {
			return Reply{Text: "🐶 No pude: " + shortErr(err), Route: "tool"}, true
		}
		if strings.TrimSpace(out) == "" {
			out = "(sin salida)"
		}
		return Reply{Text: out, Route: "tool"}, true
	}
	if m := cliRunRe.FindStringSubmatch(trimmed); m != nil {
		if rep, stop := a.askFirst("local-exec", trimmed); stop {
			return rep, true
		}
		args := splitCLIArgs(strings.TrimSpace(m[2]))
		out, err := connectors.RunCLI(m[1], args)
		if err != nil {
			return Reply{Text: "🐶 No pude: " + err.Error(), Route: "tool"}, true
		}
		return Reply{Text: out, Route: "tool"}, true
	}
	return Reply{}, false
}

func splitCLIArgs(s string) []string {
	var args []string
	var cur strings.Builder
	var quote rune
	for _, r := range s {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
		case r == '"' || r == '\'':
			quote = r
		case r == ' ' || r == '\t':
			if cur.Len() > 0 {
				args = append(args, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		args = append(args, cur.String())
	}
	return args
}
