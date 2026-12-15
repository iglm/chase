# Harvesting ideas: Hermes, OpenClaw, OpenCode, Claude, lightweights

[Español](cosecha.md) · [English](cosecha.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Reviewed 2026-12-15 (stars/license via the GitHub API that day).
Chase harvests **ideas**, not code: everything is reimplemented small
in Go, standard library only, and only lands if it saves tokens or
adds capability without burning. Token-burning design stays out,
however famous.

| Project | License | What it is | Idea harvested for Chase | What we do NOT take, and why |
|---|---|---|---|---|
| Hermes Agent (`NousResearch/hermes-agent`, ~272k★) | MIT (Google OAuth notice for forks) | Python personal agent, channels, skills, memory | Guided installer, owner-approved pairing, skills, heartbeat | Loading history + 87 skills + tools every turn: the token burn Chase exists to avoid |
| OpenClaw (`openclaw/openclaw`, ~396k★) | MIT | TypeScript multi-channel gateway, Markdown memory, cron, heartbeat | Plain-file memory, built-in cron, deterministic heartbeat, per-channel allowlist | Heavy Node gateway; shell/browser as the default route |
| OpenCode (`anomalyco/opencode`) | MIT | Coding agent, allow/ask/deny permissions, subagents, compaction, MCP | **Allow/ask/deny permissions at one choke point** (`CHASE_PERMISSIONS`), cost-tiered agents, optional MCP (GemBridge) | Huge TUI/monorepo; model-based compaction (Chase carries no history) |
| Claude Code (`anthropics/claude-code`, ~159k★) | No open license in repo (proprietary) | Anthropic's coding agent | Public ideas only: SKILL.md progressive disclosure, index memory, subagents returning summaries, deterministic hooks | No code or text copied: no open license, no copying |
| jcode (`1jehuang/jcode`, ~23k★) | MIT | Lightweight Rust harness | Light process, optional semantic memory, cheap sessions | Rust: Go is already the house language and ships one binary |
| PicoClaw (`sipeed/picoclaw`, ~30k★) / ZeroClaw (`zeroclaw-labs/zeroclaw`, Apache-2.0) | MIT / Apache-2.0 | Minimal Go/Rust personal agents | Single binary, cheap hardware, allowlisted channels | Replacing our own cerebro with theirs |
| Agent Reach (`Panniantong/Agent-Reach`, ~120k★) | MIT | Python layer routing web/social tools | The "eyes for the internet" idea with channels and fallbacks | Session cookies and logged-in accounts: ban risk; Chase uses official APIs |
| browser-use (~124k★) | MIT | Real browser driven by a model | Optional hands via server/GemBridge for forms | Browsing-to-read with the model: very token-expensive |
| SearXNG / Firecrawl | AGPL-3.0 | Self-hosted search/extraction | Optional own service over HTTP | Embedding them: AGPL license and weight |

## Implemented in this harvest

1. **Progressive-disclosure skills**: `cerebro/skills/<name>/SKILL.md`
   with `name/description/trigger`; one-line index, body only on
   match, capped to budget. Command `skills`.
2. **Allow/ask/deny permissions**: `CHASE_PERMISSIONS=web:allow,x:ask,...`;
   `ask` requires repeating with `confirm: <command>`, `deny` is absolute.
3. **Deterministic heartbeat**: `heartbeat` command and cron action:
   `HEARTBEAT.md` checklist + budget + crons, 0 tokens.
4. **Doctor**: `doctor` command, full health at zero spend.
5. Already live from earlier harvests: guided installer, pairing,
   BM25 cerebro memory, optional GemBridge with Gemini leases, native
   web/fetch, official X/Facebook, safe shell-free cron.

## Pending, with criteria

- Session compaction: only if Chase ever carries history; today it
  does not, and that is its biggest advantage.
- Real browser: only as optional server hands, never by default.
- More channels (Discord/Slack/Signal): one at a time, allowlisted
  with pairing, when the owner asks.
