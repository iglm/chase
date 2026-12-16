# Trading and technical analysis in Chase

[Español](TRADING.md) · [English](TRADING.en.md)

Author: Lucas Mateo Tabares Franco · MIT license

> **Legal notice:** Chase is open-source technical, experimental
> software. It is not financial advice, it does not promise
> profitability, and trading markets carries risk of loss.
> The default mode is safe: testnet, read-only and paper.

## Truthful status per piece

| Piece | Status |
|---|---|
| Native Binance Spot client (`internal/binance`) | **Implemented and tested in the local tree, ships in the next stable**: HMAC-SHA256 signing in Go stdlib, testnet by default, read-only by default, withdrawals blocked in code |
| Binance chat tools (ping, price, balance, orders, test order) | **Implemented** at 0 tokens, ship with the same stable |
| Universal engine (`BrokerAdapter`, generic REST adapter) | **In progress** in `internal/trading`: not announced as available until it closes with tests and ships in a stable release via `/update` |
| Local technical analysis (indicators, structure, scanner) | **In progress**, 0-token pure Go design |
| Own JSON strategies, backtesting and paper trading | **In progress**; paper will be the default mode before real money |
| MetaTrader 4/5 bridge (`bridges/mt4`, `bridges/mt5`) | **In progress**; local bridge on `127.0.0.1` only, with a local token |
| AI decision layer (copilot/auto) and technical snapshot | **In progress**; copilot by default, automatic off by default |

This table is updated when each piece compiles, passes
`go test ./...` and ships in a stable release. Nothing is
documented as available ahead of time.

## Philosophy: 0 tokens to compute, minimal to decide

- Computation, indicators, risk, backtesting and paper
  trading: local deterministic Go, **0 tokens**.
- Model decision (once the AI layer exists): compressed
  technical snapshot of ~150–300 tokens, compatible with tiny
  offline local models and frontier models; strict JSON output
  (`BUY`/`SELL`/`HOLD`, entry, SL, TP, confidence, short
  justification).
- Local tools first, always.

## Hard guardrails in code (not in prompts)

- `BINANCE_ENV=testnet` and `BINANCE_READ_ONLY=true` by
  default; `BINANCE_DRY_RUN=true` for test orders that do not
  execute.
- Withdrawal endpoints blocked in the client even if the key
  has permissions: Chase never withdraws funds.
- Secrets only via environment or an external `0600` file;
  automatic redaction in logs, errors and context sent to
  models. No credentials in the repo.
- Real trading, if enabled in the future, will require limits
  (`BINANCE_MAX_ORDER_USDT`, `BINANCE_DAILY_LIMIT_USDT`), a
  symbol allowlist and a Go risk engine with veto: no stop-loss,
  no order, and the veto is never delegated to the model.

## Safe Binance setup

1. Create the key on Binance **without withdrawals**, read-only/
   Spot only, with IP restriction.
2. Put `BINANCE_API_KEY` and `BINANCE_API_SECRET` only in your
   environment or a `0600` file outside the repo (see
   [.env.example](../.env.example)).
3. Try in chat: "precio binance BTCUSDT", "saldo binance", test
   order. The detailed step-by-step guide ships with the piece in the next stable.

## Connecting another platform (design in progress)

The `BrokerAdapter` interface (`Ping`, candles, ticker,
balances, open orders, place/cancel order, test order) will
allow connecting any exchange or broker with a REST API
—Bybit, Kraken, Coinbase, Alpaca, OANDA, etc.— without
rewriting the engine, and MT4/MT5 behind the same interface
through an authenticated local bridge. Until it closes with
tests, this is design in progress, not an available feature.
