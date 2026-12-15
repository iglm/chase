# Chase guided installer (`chase setup`)

[Español](setup.md) · [English](setup.en.md)

Hermes-style: whoever installs Chase does not need to know which
variable goes where. The wizard shows each step and asks for each
value, in Spanish or English, and finally writes a single
environment file with 0600 permissions.

```bash
go build -o chase ./cmd/chase
./chase setup                      # asks language, guides everything
./chase setup -setup-lang en       # straight to English
./chase setup -setup-out /etc/chase/chase.env
```

## The 5 steps

1. **Model (API).** Provider: 7API (recommended, base URL and daily
   model pre-filled), another OpenAI-compatible API, or no model
   (deterministic + memory mode, 0 tokens). Asks for base URL, cheap
   model, optional strong model and the API key **hidden** (not
   shown while typing).
2. **Telegram.** Explains creating your own bot with @BotFather
   (`/newbot`, username ending in `bot`, never reuse the token of
   Hermes or any other running bot), asks for the hidden token, the
   owner ID (approves users with `/approve`, like Hermes) and
   optional extra approved IDs. If you do not know your ID, leave it
   empty and Chase will tell you when you send `/start`.
3. **WhatsApp.** Official Meta Cloud API with a dedicated number
   (verify token, app secret, hidden access token, phone number ID)
   or Evolution with a separate instance and number (URL, instance,
   hidden API key). Allowed numbers with country code; the
   allowlist fails closed.
4. **GemBridge (optional).** MCP URL, optional hidden token and
   optional tool list. Without GemBridge, Chase is 100% local; with
   it, Chase gains hands on the server without depending on it.
5. **Memory and ledger.** Cerebro folder and token ledger file
   (`CHASE_CEREBRO` / `CHASE_LEDGER`, honored by the binary as
   defaults).

Enter accepts the value in `[brackets]`. Every value is validated
on the spot (https URL —http only on localhost—, Telegram token
format, numeric IDs, numbers with country code); a bad value is
flagged and re-asked, never aborting the wizard.

## Connection test and summary

Before saving, the wizard offers to test the API (`GET /models`
with the key, spending no model tokens) and Telegram (`getMe`,
showing the bot username). If something fails, it warns and asks
whether to save anyway: fix it later by re-running the installer.

The final summary shows every variable with secrets **masked**
(character count only). No secret is ever printed to the screen,
into errors, or into logs.

## The file it writes

- Default path `chase.env` (change with `-setup-out`).
- **0600** permissions, atomic write (temp file + rename).
- If it already existed, it asks before reconfiguring and keeps a
  `chase.env.bak-YYYYMMDDHHMMSS` backup, also 0600 (`-setup-force`
  skips the question, not the backup).
- `KEY='value'` format, ready to source in the shell or use as a
  systemd `EnvironmentFile`:

```bash
set -a; . ./chase.env; set +a
./chase "what time is it?"  # deterministic, 0 tokens
./chase -telegram           # if you connected Telegram
./chase -whatsapp           # if you connected WhatsApp
```

On a server: `./chase setup -setup-out /etc/chase/chase.env`, then
restart the service. The file never goes into the repo:
`.env.example` lists variable names only.

**Automatic fallback:** step 1 also accepts fallback models on the
same API (`CHASE_FALLBACK_MODELS`) and other compatible APIs
(`CHASE_FALLBACKS`, `base|model|key` entries separated by `;`). If
the primary fails, Chase walks the chain in order, Hermes-style,
capped at 5 attempts.

**Google API (compatibility option):** the preset is **7API**. The
Google API (official free tier, AI Studio key) only joins if you
choose it in step 1 or add it as fallback (`GEMINI_API_KEY`, model
`CHASE_GEMINI_MODEL`, default `gemini-3.1-flash-lite`, official
OpenAI-compatible endpoint). Free-tier limits are respected: one
key/account, no rotation or quota evasion; a 429 trips the circuit
breaker.
