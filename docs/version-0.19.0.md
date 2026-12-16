# Chase 0.19.0 — Conectores, MCP y CLI diversos

Pedido de Lucas (2026-12-15): lista de conectores, MCP y CLI adaptada a desktop, Android, Termux y Linux.

- Registro único `internal/connectors` compartido por terminal, desktop, Android, Termux y Linux: conectores, MCP HTTP/stdio con plantillas apagadas y CLI local detectado.
- Chat: `conectores`, `lista mcp`, `lista cli` a 0 tokens; `mcp <id> [herramienta {json}]` solo lectura por defecto y confirmación para actuar; `cli git status` con confirmación, sin shell.
- Terminal `chase connectors/mcp/cli`, desktop con botón y `/api/connectors`, Android con botón y configuración cifrada. En APK MCP HTTP sí, stdio/CLI del sistema no (sandbox); en Termux sí.
- Config propia `CHASE_CONNECTORS_JSON`/`CHASE_CONNECTORS_FILE`; secretos solo por variables nombradas.

Detalle: [conectores-mcp-cli.md](conectores-mcp-cli.md).
