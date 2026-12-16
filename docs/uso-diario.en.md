# Chase in daily use (second opinion, round 2)

[Español](uso-diario.md)

Daily-adoption roadmap implemented without losing the essence:
frequent actions cost 0 tokens, natural language with no commands to
learn, autonomous with no server or GemBridge, hard budget, single Go
binary (standard library only, no new dependencies).

## The first three (in order)

1. **Full reminders with snooze and a morning summary.** Deterministic
   ES/EN time parser ("in 20 minutes", "tomorrow at 7", "Friday
   afternoon", "every Monday", "the 15th of each month", "weekdays")
   over the existing safe cron engine. When one fires it stays active
   in the chat: answer "in half an hour", "leave it for tomorrow" or
   "done" at 0 tokens. "Morning summary" / "what do I have today"
   assembles agenda, overdue (max 5), weather and tasks by template.
   `.ics` export lives in the `remind` package.
2. **Notes/facts vault and quick lists.** A physical lane separate from
   episodic memory: "note that the wifi key is…" saves with clean
   replacement per entity+topic (active/replaced/archived, never two
   truths), "what did I tell you about the wifi" answers citing the
   date, "forget the…" archives. Lists: "add coffee, milk and eggs to
   the market list", "what's on the market list", "I bought the
   coffee", "clear the bought ones". Flat tasks: "create task…", "my
   tasks", "I did…" (project/status/due/last progress, no Gantt).
3. **Cheap voice notes.** Telegram and WhatsApp: size/duration checked
   before downloading (max 5 MiB / 3 min), one OpenAI-compatible STT
   call (your configured provider key by default; `CHASE_STT_*` to change), an
   "Understood: …" echo, then the transcript runs the 0-token natural
   router. A spoken "remind me tomorrow at 8…" pays only seconds of
   transcription.

## Rest of the roadmap

- **First experience in 5 minutes:** useful with no model key
  (reminders, notes, lists, weather, reading), guided installer with
  smoke test, first message with three copyable phrases, plain-language
  errors, and "make a copy of my data" → readable zip (memory, notes,
  reminders; never secrets).
- **Safe messaging:** forwarded/quoted content is untrusted data, never
  instructions (only your own accompanying text commands); a photo with
  no text asks intent without burning tokens; PDF/office documents get
  card-first reading; groups off by default behind four locks
  (mention/reply, allowlist, separate memory, no cron/private
  notes/ledger from a group; `CHASE_TELEGRAM_GROUPS=on`).
- **Everyday files at 0 tokens:** CSV/TSV/XLSX/ODS/DOCX/ODT/TXT/MD/
  HTML/JSON read inside the binary (ZIP+XML), card with sheets,
  columns, rows and totals/averages, keyword search. OCR/vision and
  STT are the only declared model pass.
- **Cited daily information:** Open-Meteo weather with no key
  (`CHASE_CITY`, 45-min cache), deduplicated RSS/Atom headlines with
  source and time (`CHASE_RSS_FEEDS`), official USD/COP TRM from
  datos.gov.co. Everything shows source and time; failures are stated.
- **Safe automations:** morning summary, day close, change monitor and
  weekly health check over the shell-less cron. Blocked: LLM cron on
  every fire, third-party actions without confirmation,
  self-rescheduling, cookie scraping.

## What was NOT built (on purpose)

Plugin marketplace with shell, autonomous loop agents, mandatory
vector databases/embeddings, closed OAuth integrations
(Google/Notion/Jira…), internal multi-agent for everyday chat, and a
SaaS web dashboard. Universal in/out: `.ics`, `.csv`, `.md`, `.zip`.

Author: Lucas Mateo Tabares Franco. MIT license.
