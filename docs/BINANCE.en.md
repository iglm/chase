# Binance in Chase (Spot, read-only by default)

Chase ships a native Binance client in Go (standard library only,
no external SDKs, no shell, 0 model tokens): `internal/binance`.
It checks prices, balances and orders, and validates test orders.
**It is not a trading bot**: chat never places real orders and
never withdraws funds.

## Tools (chat, 0 tokens)

| Tool | Example | What it does |
|---|---|---|
| `binance_ping` | “estado de binance” | Connectivity, latency, clock offset |
| `binance_price` | “precio binance BTCUSDT ETHUSDT” | Price and 24h change (public, no key) |
| `binance_balance` | “saldo binance” | Nonzero Spot balances with USDT estimate |
| `binance_orders` | “órdenes binance BTCUSDT” | Open orders and recent history |
| `binance_order_test` | `binance_order_test BTCUSDT BUY MARKET 0.001` | Validates via `/api/v3/order/test`; executes nothing |

## Guardrails in code (not in prompts)

- **Testnet by default**: `BINANCE_ENV=testnet`
  (`https://testnet.binance.vision`). Mainnet only with
  `BINANCE_ENV=mainnet` (`https://api.binance.com`).
- **Read-only by default**: `BINANCE_READ_ONLY=true` blocks every
  trading POST/DELETE. The only exception is
  `/api/v3/order/test`, which validates without executing.
- **Withdrawals always blocked**: any withdrawal endpoint
  (`/sapi/v1/capital/withdraw/*`) is refused in the client even
  if your key had that permission. Withdraw by hand.
- **Real trading** (outside chat) requires all of:
  `BINANCE_READ_ONLY=false`, `BINANCE_DRY_RUN=false` (dry-run is
  the default), `BINANCE_MAX_ORDER_USDT`,
  `BINANCE_DAILY_LIMIT_USDT` and `BINANCE_ALLOWED_SYMBOLS`.
  Missing any of them, no order leaves.
- **Secrets redacted**: key, secret and signature never appear in
  errors, logs or replies; anything sensitive reflected by
  Binance in an error is replaced with `[redactado]`.
- **Rate limits**: on 429/418 Chase backs off safely (honors
  `Retry-After`, capped) for reads and the test order only; a
  real order is never blindly retried.
- **Clock sync**: offset against server time is measured and
  applied to `timestamp`/`recvWindow` when signing (HMAC-SHA256).

## Creating a safe Binance key

1. Binance → Profile → API Management → Create API.
2. Permissions: **read-only** (Enable Reading). If you ever enable
   Spot, keep withdrawals off: **never** enable “Enable
   Withdrawals” for the Chase key.
3. IP restriction: limit the key to your machine/server IP
   whenever you can.
4. Store key and secret only in your environment or in a local
   file **outside the repo** with `0600` permissions. Never paste
   them in chat, GitHub, or a repo `.env`.

## Configuration (Ubuntu)

Option A, environment variables:

```sh
export BINANCE_ENV=testnet
export BINANCE_READ_ONLY=true
export BINANCE_API_KEY="your-key"
export BINANCE_API_SECRET="your-secret"
```

Option B, local `0600` file outside the repo:

```sh
install -m 600 /dev/null ~/.config/chase/binance.env
# edit the file with BINANCE_API_KEY=... and BINANCE_API_SECRET=...
export BINANCE_ENV_FILE="$HOME/.config/chase/binance.env"
```

Chase refuses the file if its permissions are looser than `0600`.
Real environment variables win over the file.

| Variable | Default | Use |
|---|---|---|
| `BINANCE_ENV` | `testnet` | `testnet` or `mainnet` |
| `BINANCE_API_KEY` / `BINANCE_API_SECRET` | — | Credentials (never in the repo) |
| `BINANCE_ENV_FILE` | — | Local `0600` file with the variables |
| `BINANCE_READ_ONLY` | `true` | Blocks trading writes |
| `BINANCE_DRY_RUN` | `true` | Blocks real orders |
| `BINANCE_MAX_ORDER_USDT` | — | Per-order cap (real trading) |
| `BINANCE_DAILY_LIMIT_USDT` | — | Daily cap (real trading) |
| `BINANCE_ALLOWED_SYMBOLS` | — | Allowlist, e.g. `BTCUSDT,ETHUSDT` |
| `BINANCE_RECV_WINDOW_MS` | `5000` | Signature validity window |
| `BINANCE_BASE_URL` | per env | Binance HTTPS hosts only |

## Tests

`go test ./internal/binance/` covers HMAC signing against the
official Binance vector, prices/balances/orders against a mock
server, 429 backoff, secret redaction, blocked withdrawals,
read-only, dry-run, caps and env-file permissions.
