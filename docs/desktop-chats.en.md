# Chase Desktop — main chat, channels and parallel chats

[Español](desktop-chats.md)

`chase desktop` opens the local desktop chat (loopback only, no
Telegram, no WhatsApp, no server) with a real chat-app sidebar:

- **Search**: filters chats by title and message text,
  accent-insensitive. Deterministic, 0 tokens.
- **Main chat**: your usual desktop conversation. Existing desktop
  history stays as the main chat; nothing is lost.
- **Channels**: Terminal, Telegram and WhatsApp threads appear in
  the sidebar, **view-only**. Desktop never replies inside a
  channel, so it cannot impersonate that channel; talk in that
  channel or in a parallel chat.
- **Parallel chats**: "+ New parallel chat" button. Each one is an
  independent thread with its own context: one chat never pollutes
  another. The first message titles it (rename anytime) and it can
  be deleted; the main chat and channels cannot be deleted here.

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
- Channels show up only when that process (Telegram/WhatsApp/
  terminal) shares this machine's session file.
