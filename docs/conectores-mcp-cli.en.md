# Diverse connectors, MCP and CLI

Chase ships one registry of connectors, MCP servers and local
CLIs (`internal/connectors`), the same on terminal, desktop,
Android, Termux and Linux. Nothing is mandatory: with none
configured Chase stays complete locally and frequent work costs
0 tokens. Listing never spends tokens.

## See the list

- Chat (terminal, desktop, Android, Telegram): `conectores`,
  `lista mcp`, `lista cli`.
- Terminal: `chase connectors`, `chase connectors mcp`,
  `chase connectors cli`.
- Desktop: **Connectors** button with cards and real status per
  entry; **Test**, **Use in chat**, **Include/activate**,
  **Disable/enable** and **Delete** (your own only) buttons,
  free-text search, and a **＋ Include connector / MCP** form.
  Local `/api/connectors` endpoints (+ `/save`, `/delete`,
  `/test`), 127.0.0.1 only with session token.
- Android: **Conectores/MCP** button plus Settings fields for
  GemBridge MCP and connectors JSON (stored encrypted).

The list states, per device, what is active, configured,
installed, unconfigured, a disabled template, or not applicable.

## What ships

- **Connectors**: local hands/files, cerebro memory, web,
  documents/agenda/notes/local mail, Telegram, WhatsApp, GitHub
  API, Zenodo, X and Facebook via official APIs, RSS, and
  voice/OCR on Android.
- **MCP**: GemBridge HTTP, generic MCP HTTP, generic MCP stdio,
  and disabled Filesystem, GitHub, Memory, Fetch and SQLite
  templates. Chase never installs or starts a template the owner
  did not enable in their own config.
- **Detected local CLI**: git, gh, go, python3, node, npm,
  ffmpeg, pandoc, LibreOffice, sqlite3, jq, docker, adb,
  Termux:API, winget and brew, per platform.

## Configure your own MCP

The easy way is the desktop: **Connectors → ＋ Include connector /
MCP**, fill in name, id and URL or command, and it is saved to
`connectors.json` (0600) next to your config; chat, terminal,
Telegram and Android read the same registry. Never paste the key
into the form: only its variable name (`MY_MCP_TOKEN`). Disabled
templates are included the same way, with **＋ Include /
activate** on their card.

By hand also works, in `chase.env` (0600) or Android Settings:

```text
CHASE_CONNECTORS_JSON=[{"id":"my-mcp","name":"My MCP","kind":"mcp","transport":"mcp-http","url":"https://example.com/mcp","token_env":"MY_MCP_TOKEN"}]
CHASE_CONNECTORS_FILE=/path/connectors.json
```

The file takes a JSON array or `{"connectors":[...]}`. Stdio MCP
uses `command` + `args` (no shell) and `env_from` naming the
variables to inherit; secrets live in the environment, never in
the list. `tools` pins an exact allowlist; without it, only
read-only tools run without confirmation.

## Use

- `mcp gembridge` lists tools; `mcp <id> <tool> {"limit":5}`
  calls one. Acting tools (write, send, delete…) ask first.
- `cli git status` runs a catalog CLI with your confirmation:
  one program at a time, no shell or pipes, timeout, capped
  output. Shells and destructive programs are denied.
- Explicit terminal forms: `chase mcp <id> [tool {json}]` and
  `chase cli <id> <args...>`.

## Per platform

| Platform | Connectors | MCP HTTP | MCP stdio | CLI |
|---|---|---|---|---|
| Desktop Windows/macOS/Linux | yes | yes | yes | yes, installed ones |
| Linux/server | yes | yes | yes | yes, installed ones |
| Termux | yes | yes | yes, inside Termux | yes, via `pkg` |
| Android APK | yes | yes | no (sandbox) | no system CLI; app voice/OCR and hands yes |

On Android `127.0.0.1` is the phone: an MCP on your computer is
reached by its reachable URL (for example GemBridge), not by the
PC's localhost.
