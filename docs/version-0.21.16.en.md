# Chase 0.21.16 — Complete frontend: add connectors and MCP from the interface

[Español](version-0.21.16.md)

Author: Lucas Mateo Tabares Franco · MIT license

- Lucas asked (2026-12-16) whether the frontend was already
  perfect, with every button wired and a way to include
  connectors and MCP. Honest audit: the main buttons were wired,
  but **Connectors only listed text**: you could not add,
  activate, test or remove an MCP from the interface, and the
  search box promised "correo" while the filter rejected it.
  That was not complete; now it is.
- Desktop **Connectors** button: cards with each connector/MCP/
  CLI's real status on this device and buttons that do real
  things: **▶ Test** (MCP lists its tools, CLI checks it is
  installed, nothing is executed), **💬 Use in chat**,
  **＋ Include / activate**, **⏸ Disable / ▶ Enable** and
  **🗑 Delete** (only your own; the catalog only disables).
- **＋ Include connector / MCP**: a plain-language form (MCP
  HTTP, local MCP, local CLI or API connector) saved to
  `connectors.json` (0600) next to your config; chat, terminal,
  Telegram and Android read the same registry. You never paste a
  key: only the **name** of the token variable. Server-side
  validation: no shell, no credentialed URLs, no replacing
  built-in connectors.
- Connector search is real free text now: `correo`, `nube`,
  `git`, `gembridge`… plus `mcp` and `cli`.
- Permanent mechanical guard against dead buttons: every static
  desktop button must have its handler, or the test fails.
- Android already added MCP HTTP from Settings (encrypted JSON)
  with its Connectors/MCP button wired; unchanged there.
