# Chase Desktop — main chat, channels and parallel chats

[Español](desktop-chats.md)

`chase desktop` opens the local desktop chat (loopback only, no
Telegram, no server) with a real chat-app sidebar:

- **Search**: filters chats by title and message text,
  accent-insensitive. Deterministic, 0 tokens.
- **Main chat**: your usual desktop conversation. Existing desktop
  history stays as the main chat; nothing is lost.
- **Channels**: Terminal and Telegram threads appear in
  the sidebar, **view-only**. Desktop never replies inside a
  channel, so it cannot impersonate that channel; talk in that
  channel or in a parallel chat.
- **Parallel chats**: "+ New parallel chat" button. Each one is an
  independent thread with its own context: one chat never pollutes
  another. The first message titles it (rename anytime) and it can
  be deleted; the main chat and channels cannot be deleted here.

## Full interface (buttons and panels)

Desktop is a complete app, not a bare chat box:

- **Top bar**: new chat, graph, tools, connectors, status and
  balance, light/dark theme, font size, help, and a local health
  indicator with the version.
- **Quick actions**: cards that tap and work at 0 tokens (tools,
  status, connectors, field work, trading, read-only Binance,
  bar/pie charts, conversions, graph, sample backtest).
- **Connectors panel**: MCP/CLI/mail/cloud catalog with a filter,
  served by the local API.
- **Parallel chats with buttons**: rename and delete from the
  sidebar, wired to the API.
- **Full composer**: voice dictation when the browser offers it,
  strong-model toggle, character counter, copy reply, and a
  session token meter.
- **Graph controls**: search, filter, zoom, center, reload.
- **Shortcuts**: `Ctrl+K` search, `Alt+N` new chat, `Alt+G` graph.
  On small screens the sidebar becomes a drawer behind the menu.

The Android APK shows this same interface adapted to a phone screen, with no parallel frontend.

Everything is embedded in the binary (no CDN, no external fonts):
it works offline, loopback only, with a session token.

## Truly parallel

Not decorative tabs: each chat answers through its own agent clone,
so several chats can be answering **at the same time** without
crossing threads or permission confirmations. Switch chats while
another is thinking; a green dot marks replies that arrived while
you were elsewhere, and a spinner marks chats still answering.

## Honest limits

- Each chat's stored thread is the usual short one: last turns plus
  a deterministic summary, expiring after 48 hours unused, max 50
  sessions across all channels. Working context, not a full archive.
- Channels show up only when that process (Telegram/
  terminal) shares this machine's session file.

## A truly functional desktop

Beyond chatting, the screen works like a full app:

- **Live summary and inspector 📌**: brain notes, today's tokens
  against your daily limit, daily/strong model (never the key),
  chats, skills and version, read from real state via
  `/api/status` at 0 tokens.
- **My notes 📓**: a local explorer for your brain folder with
  accent-insensitive search and a built-in reader; it only reads
  inside that folder (no path or symlink escapes) and you can ask
  Chase to analyze the open note.
- **Command palette ⌘ (`Ctrl+K`)**: find actions and chats from
  the keyboard (↑ ↓ Enter), no button hunting.
- **Attachments 📎**: drag a text file in (or use the button) and
  it travels with your message; templates via 💡 or typing `/`.
- **Message actions**: copy, listen 🔊, edit and resend,
  regenerate, an elapsed timer while it works, and cancel the
  wait. Markdown reads properly: headings, lists, tables, quotes
  and code.
- **Export ⬇**: download the open chat as Markdown.
- **Pin chats ⭐** to the top and **settings ⚙️** (theme, accent,
  compact view, Enter to send, summary/actions) stored only on
  your computer.
