# Chase 0.19.0 — Diverse connectors, MCP and CLI

Lucas asked (2026-12-15) for a connector, MCP and CLI list adapted to desktop, Android, Termux and Linux.

- One `internal/connectors` registry shared by terminal, desktop, Android, Termux and Linux: connectors, MCP HTTP/stdio with disabled templates, and detected local CLI.
- Chat: `conectores`, `lista mcp`, `lista cli` at 0 tokens; `mcp <id> [tool {json}]` read-only by default with confirmation to act; `cli git status` with confirmation, no shell.
- Terminal `chase connectors/mcp/cli`, desktop button and `/api/connectors`, Android button and encrypted settings. APK: MCP HTTP yes, system stdio/CLI no (sandbox); Termux: yes.
- Own config via `CHASE_CONNECTORS_JSON`/`CHASE_CONNECTORS_FILE`; secrets only through named env vars.

Details: [conectores-mcp-cli.en.md](conectores-mcp-cli.en.md).
