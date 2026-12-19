# Chase guided installer (`chase setup`)

[Español](setup.md) · [English](setup.en.md)

Hermes-style: whoever installs Chase does not need to know which
variable goes where. The wizard shows each step and asks for each
value, in 20 languages —Spanish (Enter, default), English, Portuguese,
French, German, Italian, Dutch, Russian, Chinese, Japanese, Cambodian
(Khmer), Korean, Hindi, Arabic, Vietnamese, Thai, Indonesian, Turkish,
Polish and Ukrainian— or any other by typing its ISO code (saved as
`CHASE_LANG`, Chase answers in that language and the wizard continues in
English, declared on screen). The chosen language is saved in `CHASE_LANG`
and applied later in chat: greeting, help, thanks, time and the other
deterministic main messages in that language (0 tokens) and model replies
in that language by default; detailed status stays Spanish/English
(English when the chosen language is not Spanish). Finally it writes a single
environment file with 0600 permissions.

```bash
go build -o chase ./cmd/chase
./chase setup                      # asks language, guides everything
./chase setup -setup-lang en       # straight to English
./chase setup -setup-lang km       # straight to Cambodian (ru, zh, ja… same)
./chase setup -setup-out /etc/chase/chase.env
```

## The 4 steps

1. **Model.** Short screen: recommended OpenRouter, the
   **local model recommended by Chase** for your RAM, preconfigured
   7API, guided Custom, every provider behind "see all", or no model
   for now. If you choose the local model, before the large download
   Chase offers **auxiliary models** in plain language: auxiliary
   text, decisions, and meaning-based memory with the same local
   engine and no extra download, plus reranking only when RAM
   allows. API routes also offer auxiliaries: real specialists from
   the provider catalog when they exist, or the daily model as
   auxiliary text and decisions, without inventing embeddings or
   reranking blindly. Local downloads on Termux/Android fall back to
   public DNS if the system resolver points to a nonexistent local
   server, retry, resume what already downloaded, and verify size
   and SHA-256. Table: [proveedores.en.md](proveedores.en.md).
2. **Telegram.** Explains creating your own bot with @BotFather
   (`/newbot`, username ending in `bot`, never reuse the token of
   Hermes or any other running bot), asks for the hidden token, the
   owner ID (approves users with `/approve`, like Hermes) and
   optional extra approved IDs. If you do not know your ID, leave it
   empty and Chase will tell you when you send `/start`.
3. **GemBridge (optional).** MCP URL, optional hidden token and
   optional tool list. Without GemBridge, Chase is 100% local; with
   it, Chase gains hands on the server without depending on it.
4. **Memory and ledger.** Cerebro folder and token ledger file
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
```

On a server: `./chase setup -setup-out /etc/chase/chase.env`, then
restart the service. The file never goes into the repo:
`.env.example` lists variable names only.

**Automatic fallback:** step 1 also accepts fallback models on the
same API (`CHASE_FALLBACK_MODELS`) and other compatible APIs
(`CHASE_FALLBACKS`, `base|model|key` entries separated by `;`). If
the primary fails, Chase walks the chain in order, Hermes-style,
capped at 5 attempts.

**Google API (compatibility option):** the recommended preset is **OpenRouter** (or an official/local API). The
Google API (official free tier, AI Studio key) only joins if you
choose it in step 1 or add it as fallback (`GEMINI_API_KEY`, model
`CHASE_GEMINI_MODEL`, default `gemini-3.1-flash-lite`, official
OpenAI-compatible endpoint). Free-tier limits are respected: one
key/account, no rotation or quota evasion; a 429 trips the circuit
breaker.

With OpenRouter, the installer shows a model selector (daily and optional strong); Enter accepts the automatic choice and the last option lets you type any exact ID.
