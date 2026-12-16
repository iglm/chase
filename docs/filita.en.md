# Person-like little queue (filita)

[Español](filita.md) · [English](filita.en.md)

If you give Chase a task and, while it is working on it, give it
another one, Chase does not block or go silent. Like a person:

> 🐶 I'm finishing this mission: "…". Once it is done I'll continue
> with what you asked: it is in the little queue at position 1, it
> won't get lost and it doesn't block you.

## How it behaves

- **Immediate acknowledgement.** Every request that arrives while a
  mission is running is acknowledged at once, naming the current
  mission and its queue position. Telegram polling and the WhatsApp
  webhook never wait for a long mission to finish.
- **FIFO queue per chat.** Requests resolve in order, one at a
  time, without going crazy: one mission at a time per chat. Inside
  a mission, the [Swarm](swarm-subagentes.en.md) still parallelises
  when the task has independent parts.
- **Quick things resolve at once.** If the new request is a
  deterministic local tool (calculation, conversion, hash…), Chase
  resolves it on the spot, at 0 tokens, without stopping the
  running process.
- **Progress notice.** When each mission ends, Chase says which
  queued request it continues with.
- **Different chats in parallel.** Each chat has its own queue and
  clone; a busy chat never slows the others.
- **Honest cap.** At most 20 queued requests per chat; when full,
  Chase says so plainly instead of swallowing the request.

## In natural language

- `filita` or `¿qué estás haciendo?` — current mission and queue.
- `cancela la filita` — clears pending requests; the running
  mission finishes, it is not stopped halfway.

## Persistence and honest limits

- On Telegram, queued text persists next to the offset
  (`telegram-filita.json`, 0600, atomic write): after a restart
  Chase resumes the queue and announces it, losing none. On
  WhatsApp, with `CHASE_WHATSAPP_FILITA_PATH` configured.
- Voice notes and documents join the same queue but are ephemeral:
  if the process dies before handling them they are not resumed
  (text is).
- The mission already running at restart is not resumed: work
  continues from the first queued request.
- Terminal and desktop do not use the queue: the terminal serves
  its prompt and the desktop already has parallel chats.
