# Chase Telegram channel

[Español](telegram.md) · [English](telegram.en.md)

Chase answers on Telegram via long polling (Go standard library
only), private chats only, and an allowlist of user IDs that fails
closed: if your ID is not on the list, Chase spends zero tokens on
you.

## The essential part: its own bot

A bot token can be polled by exactly one process. If Chase reused
Hermes' token or any other running bot's, Telegram would answer
`409 Conflict` to both and both would break. That is why Chase needs
its own bot:

1. On Telegram, talk to **@BotFather** and send `/newbot`.
2. Display name: `Chase`. Username: whatever is free, for example
   `chase_lucasmateo_bot` (it must end in `bot`).
3. BotFather gives you a token. Never paste it in chat or repo
   files: it lives only in the server environment
   (`/etc/chase/chase.env`, mode 600).
4. Send `/start` to your new bot. Since you are not on the list yet,
   Chase replies only with your numeric Telegram ID.
5. Add that ID to `CHASE_TELEGRAM_ALLOWED_IDS` in the environment
   and restart the service. From then on it answers you.

## Environment variables

```bash
CHASE_TELEGRAM_BOT_TOKEN=<BotFather token, server only>
CHASE_TELEGRAM_ALLOWED_IDS=<your numeric ID, or several comma-separated>
SEVENAPI_API_KEY=<7API key, server only>
```

Without a token the channel refuses to start. With an empty
allowlist nobody gets in. Without a 7API key Chase answers only
deterministic intents and memory (0 tokens).

## Parallel deployment

Chase runs as its own service (`deploy/chase-telegram.service`) in
`/opt/chase`, ledger in `/var/lib/chase`. It does not touch Hermes
or any other bot: they coexist while spend and quality are compared
before moving the main channel.

```bash
go build -o chase ./cmd/chase
./chase -telegram -cerebro /opt/chase/cerebro -ledger /var/lib/chase/ledger.jsonl
```

## Security

- Private chats only; groups ignored.
- The allowlist is checked before any model call.
- A stranger's `/start` only reveals their own ID so the owner can
  enroll it. Everything else from strangers is ignored silently.
- The hard budget and ledger apply exactly as in the CLI.
