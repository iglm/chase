package connectors

import (
	"bufio"
	"context"
	"os"
	"strings"
	"testing"
)

func TestCatalogDiverseAndPlatforms(t *testing.T) {
	kinds := map[Kind]int{}
	for _, e := range Catalog() {
		kinds[e.Kind]++
		if e.ID == "" || len(e.Platforms) == 0 {
			t.Fatalf("bad entry %+v", e)
		}
	}
	if kinds[KindConnector] < 8 || kinds[KindMCP] < 6 || kinds[KindCLI] < 10 {
		t.Fatalf("catalog not diverse: %v", kinds)
	}
	list := List("")
	for _, want := range []string{"Conectores", "MCP", "CLI local", "gembridge", "git"} {
		if !strings.Contains(list, want) {
			t.Fatalf("list missing %q:\n%s", want, list)
		}
	}
	if !strings.Contains(List("mcp"), "GemBridge") || strings.Contains(List("mcp"), "CLI local:") {
		t.Fatal("mcp filter wrong")
	}
}

func TestConfiguredJSONAndMCPHTTP(t *testing.T) {
	t.Setenv("CHASE_CONNECTORS_JSON", `[{"id":"mi-mcp","name":"Mi MCP","kind":"mcp","transport":"mcp-http","url":"https://example.com/mcp","token_env":"MI_MCP_TOKEN"}]`+"\n")
	e, ok := Find("mi-mcp")
	if !ok || e.URL == "" || e.status(Platform()) != "configurado" {
		t.Fatalf("configured entry: %+v ok=%v", e, ok)
	}
	if _, err := MCP(e, ""); err != nil {
		t.Fatal(err)
	}
}

func TestStdioMCPWithHelper(t *testing.T) {
	if os.Getenv("CHASE_TEST_MCP_HELPER") == "1" {
		runHelper()
		return
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("CHASE_CONNECTORS_JSON", `[{"id":"helper","kind":"mcp","transport":"mcp-stdio","command":"`+exe+`","args":["-test.run=TestStdioMCPWithHelper"],"env_from":["CHASE_TEST_MCP_HELPER"]}]`+"\n")
	t.Setenv("CHASE_TEST_MCP_HELPER", "1")
	e, _ := Find("helper")
	c, err := MCP(e, "")
	if err != nil {
		t.Fatal(err)
	}
	tools, err := c.ListTools(context.Background())
	if err != nil || len(tools) != 1 || tools[0] != "list_things" {
		t.Fatalf("tools=%v err=%v", tools, err)
	}
	out, err := c.CallTool(context.Background(), "list_things", nil)
	if err != nil || !strings.Contains(out, "hola mcp") {
		t.Fatalf("out=%q err=%v", out, err)
	}
	if _, err := c.CallTool(context.Background(), "delete_thing", nil); err == nil {
		t.Fatal("write tool must be denied without confirmation")
	}
}

func runHelper() {
	// Minimal MCP stdio server for the test above.
	dec := bufio.NewScanner(os.Stdin)
	for dec.Scan() {
		line := dec.Text()
		switch {
		case strings.Contains(line, `"initialize"`):
			os.Stdout.WriteString(`{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2024-11-05"}}` + "\n")
		case strings.Contains(line, `"tools/list"`):
			os.Stdout.WriteString(`{"jsonrpc":"2.0","id":2,"result":{"tools":[{"name":"list_things"}]}}` + "\n")
		case strings.Contains(line, `"tools/call"`):
			os.Stdout.WriteString(`{"jsonrpc":"2.0","id":2,"result":{"content":[{"type":"text","text":"hola mcp"}]}}` + "\n")
		}
	}
	os.Exit(0)
}

func TestRunCLIAndDenials(t *testing.T) {
	out, err := RunCLI("git", []string{"--version"})
	if err != nil || !strings.Contains(strings.ToLower(out), "git") {
		t.Fatalf("git cli: %q %v", out, err)
	}
	if _, err := RunCLI("no-existe", nil); err == nil {
		t.Fatal("unknown CLI must fail")
	}
	if _, err := RunCLI("git", []string{"status", "|", "cat"}); err == nil {
		t.Fatal("pipe must fail")
	}
}
