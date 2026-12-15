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
4. Enroll the owner once, either way:
   `CHASE_TELEGRAM_OWNER_IDS=<your ID>` in the environment, or on
   the server `chase -telegram-owner <your ID> -ledger /var/lib/chase/ledger.jsonl`.
   Chase tells you your ID when you send it `/start`.

## Environment variables

```bash
CHASE_TELEGRAM_BOT_TOKEN=<BotFather token, server only>
CHASE_TELEGRAM_OWNER_IDS=<owner ID, or several comma-separated>
CHASE_TELEGRAM_ALLOWED_IDS=<optional seed of approved IDs>
SEVENAPI_API_KEY=<7API key, server only>
```

Without a token the channel refuses to start. With no owner and no
approved IDs nobody gets in (pairing flow only). Without a 7API key
Chase answers only deterministic intents and memory (0 tokens).

## Granting access: owner-approved pairing (like Hermes)

Nobody depends on Muse or on editing the environment to get in:

1. The person sends `/start` to the bot. Chase replies with their ID
   and an 8-character **pairing code** valid for 30 minutes, and
   notifies the owner on Telegram.
2. The owner approves from their own Telegram: `/approve <code>`
   (`/approve <ID>` also works if they know the ID). The person is
   approved instantly, no restart, and Chase notifies them.
3. Owner commands: `/pending`, `/deny <code or ID>`,
   `/revoke <ID>`, `/users` (owners and approved).
4. The same from the server shell: `chase -telegram-approve
   <code or ID>`, `-telegram-deny`, `-telegram-revoke <ID>`,
   `-telegram-owner <ID>`, `-telegram-users` (with the service's
   `-ledger` so it finds the access file).

State lives in `telegram-access.json` next to the ledger (mode 600,
codes stored only as hashes). Env IDs always count and cannot be
revoked from chat. A stranger repeating `/start` creates no new
codes or owner notices while their request is live, and pending
requests are capped at 20.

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
- A stranger's `/start` only opens pairing (their ID + a short-lived
  code). Everything else from strangers is ignored silently, and
  pairing never reaches the model: 0 tokens.
- The hard budget and ledger apply exactly as in the CLI.
