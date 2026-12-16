# Chase architecture: powerful at almost 0 tokens

[Español](arquitectura.md) · [English](arquitectura.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Chase is a personal agent in Go (standard library only, a single
binary) designed against the real problem of heavy agents: **they
burn tokens on every turn** because they load history, skill/tool
catalogs, and call the model even to say hello. Chase reverses the
order: frequent asks cost **0 tokens**, memory enters only when
relevant, and the model is the last resort, always under a hard
budget.

"Almost 0" is honest: an open question does use the model. What
disappears is the silly spend — greetings, status, time, identity,
memory search and commands never reach the model.

## Flow of every message

```
message (CLI / Telegram / WhatsApp)
  │
  1. Deterministic router ─ greeting, identity, model, /status,
  │                          time, date, budget, help,
  │                          unknown commands               → 0 tokens
  2. Explicit GemBridge ─── only when the message starts with
  │                          "gembridge:", read-only        → 0 tokens
  3. Cerebro memory ─────── BM25 with stopwords and a relevance
  │                          gate; no weak snippets
  4. Packer ─────────────── persona + real identity + only the
  │                          relevant memory that fits
  5. Tiered model ───────── cheap (OpenRouter recommended); strong only
  │                          on request; hard output cap
  6. Ledger ─────────────── input/output tokens and route; never
                             the question text
```

## The pieces and why they save

| Piece | What it does | Saving / guarantee |
|---|---|---|
| Deterministic router (`internal/router`) | Natural time-aware greeting, real identity and configured model, real `/status`, time/date, budget, help, thanks/goodbye, unknown commands with a pointer to `/help` | 100% on frequent asks; never invents the model |
| Cerebro memory (`internal/memory`) | Plain Markdown: `MEMORY.md` index <10 KB, topics, dailies, handoff, letter. BM25 over paragraphs, byte cap, max 6 snippets | Nothing loads whole; memory lives in files, not in the prompt |
| Relevance gate | ES/EN stopwords out, terms deduped, snippets under 35% of the best (or under the absolute floor) are dropped | A greeting or unrelated question gets **zero** memory: no contamination |
| Packer (`internal/packer`) | Chase persona + real identity/model + only relevant memory that fits the budget; with no relevant memory the section does not exist | Minimal prompt; the model can say what model it is without hallucinating |
| Budget and ledger (`internal/budget`) | Per-turn cap (2000 in / 500 out) and per-day cap (50000), conservative estimate, fail-closed, 0600 JSONL ledger **without question text** | No surprise spend; accounting never contaminates memory or logs |
| Tiered model (`internal/model`) | OpenAI-compatible client; OpenRouter recommended (`openrouter/auto`), optional strong tier; key from environment only | Cost per task, not per conversation |
| Native Android (`android/`) | APK with the Go binary embedded as arm64 `libchase.so`, Java UI, Keystore-encrypted secrets, Telegram/cron foreground service; no Termux, no server | The phone is the host; same core and budget |
| On-demand skills | One-line index (~15 tokens); the body loads only on trigger match and if it fits | No giant catalog every turn |
| Optional GemBridge (`internal/gembridge`) | MCP on the owner's server, explicit (`gembridge:`), read-only by default, 5 s timeout, circuit breaker, truncated output, declared local fallback | Powerful hands without depending on the server or loading tools |
| Telegram (`internal/telegram`) | Long polling, private chats, fail-closed allowlist, owner-approved pairing (`/approve <code>`, like Hermes), codes stored as hashes, 0600 state | Strangers cost 0 tokens; nobody depends on Muse to grant access |
| WhatsApp (`internal/whatsapp`) | Official Cloud API or separate Evolution webhook, fail-closed allowlist, groups/status/own messages ignored, deduplication, localhost by default | The big door, without touching another agent's number |
| Assignments (`internal/delegate`) | Big tasks to the shared GemBridge workspace: Chase leaves the assignment, Gemini claims under an atomic lease and executes, Chase verifies with evidence | 0 Chase tokens; producer ≠ verifier |
| Installer (`internal/setup`) | `chase setup`: bilingual Hermes-style guided wizard | Install without knowing which variable goes where |

## Conversation that feels right (2026-12-15 fixes)

Lucas tried Chase and the experience was bad: the greeting,
`/status` and "what model are you?" fell through to the model with
irrelevant memory. Fixed, and pinned down with conversation tests:

- **Natural, deterministic greeting:** "¡Buenas tardes! Soy
  Chase 🐶…" by time of day, 0 tokens, no memory dump. "Hola, ¿qué
  hora es?" greets and answers the real question.
- **Truthful identity and model:** "what model are you?" answers
  the actually configured model and provider (e.g.
  `openrouter/auto` via OpenRouter), or admits there is no model and
  how to connect one. The same real identity is injected into the
  prompt.
- **Real `/status`:** model/provider, today's tokens against the
  daily cap, per-turn caps, memory size and GemBridge on/off. No
  secrets.
- **No hijacking:** "how do I save tokens?" is an open question for
  the model, not a budget readout; "how many tokens have I spent?"
  is deterministic.
- **Unknown commands** answer with help, not a dump.
- **Without a model** the answer is honest and friendly (what is
  missing and `chase setup`), with at most 2 relevant snippets,
  never the old raw memory dump.

## Guided installer (`chase setup`)

Hermes-style: it shows each step and asks for each value, in
Spanish or English. Full detail in [setup.en.md](setup.en.md).

1. **Model:** OpenRouter recommended, another official/local compatible API, or no model;
   base URL, cheap/strong models and the key **hidden** while
   typing (no-echo terminal on Linux).
2. **Telegram:** how to create your own bot with BotFather, hidden
   token, owner ID and extra approved IDs.
3. **WhatsApp:** official Cloud API or separate Evolution, allowed
   numbers and hidden credentials.
4. **Optional GemBridge:** URL, hidden token and tools.
5. **Memory and ledger:** cerebro folder and ledger file.

On-the-spot validation (https URL —http only on localhost—, token
format, IDs, numbers), optional connection test spending no model
tokens (`GET /models`, `getMe`), summary with **masked** secrets,
and atomic write of the environment file with **0600** permissions
plus a 0600 backup of the previous file. No secret is ever printed
to the screen, into errors, or into logs.

## Security

- Keys and tokens only from the environment or the installer's
  0600 file; never in the repo, chat, or logs.
- Fail-closed allowlist on both channels: a stranger costs
  0 tokens and can only request access through pairing.
- GemBridge read-only by default; write/execute verbs are rejected
  unless the owner lists tools explicitly.
- Fail-closed budget: once the day is exhausted, Chase answers
  deterministically or refuses — it never burns silently.
- One channel, one owner: its own bot and number; never reuse
  Hermes' or any other running agent's.

## Deployment

```bash
go build -o chase ./cmd/chase
./chase setup -setup-out /etc/chase/chase.env   # guided, 0600
./chase -telegram -cerebro /opt/chase/cerebro -ledger /var/lib/chase/ledger.jsonl
./chase -whatsapp -cerebro /opt/chase/cerebro -ledger /var/lib/chase/ledger.jsonl
```

Example systemd units in `deploy/`. Chase runs in parallel with
Hermes: spend (ledger) and quality are compared before moving any
main channel.

## Honest limits and roadmap

- Open question = model, under budget; "almost 0" is not 0.
- No conversation history by design (that is what burns tokens);
  continuity lives in the cerebro memory.
- Pending: write tools with scoped approval, session compaction,
  its own WhatsApp number in production.
