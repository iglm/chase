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
| Universal engine (`BrokerAdapter`, Binance + generic REST) | **Implemented and tested in the local tree, ships in the next stable** (`internal/trading/broker`) |
| Binance Spot OCO orders (`POST /api/v3/order/oco`) | **Implemented and mock-tested (`httptest`), not tested on real mainnet**: HMAC-signed limit+stop protective pair, live route only behind every guardrail; chat, paper and read-only never place a real OCO |
| Local technical analysis (indicators, structure, scanner) | **Implemented and tested**, 0-token pure Go (`internal/trading/ta`) |
| Own JSON strategies, backtesting and paper trading | **Implemented and tested** (`strategies/*.json`, example included); paper is the default mode |
| MetaTrader 4/5 bridge (`bridges/mt4`, `bridges/mt5`) | **Implemented and tested** in Go; EAs not yet compiled in MetaEditor; bridge on `127.0.0.1` only, local token |
| AI decision layer (copilot/auto) and technical snapshot | **Implemented and tested** (snapshot ~119 tokens in tests, strict JSON, veto); copilot by default, automatic off |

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

## Binance Spot OCO orders (SL/TP)

The native client places OCO (one-cancels-the-other) pairs
with HMAC-SHA256-signed `POST /api/v3/order/oco`, and the
Binance adapter exposes them as follows: a `LIMIT`
`OrderRequest` carrying both `StopLoss` **and** `TakeProfit`
places the standalone protective pair —limit leg at the
take-profit, stop-limit leg triggered at the stop-loss
(GTC)— and places no entry order, because Binance Spot
cannot attach protection to an entry. Invalid combinations
are refused locally with a clear error and no network call:
SL only or TP only, `MARKET` with protection, `Price`
differing from the take-profit, SELL with take-profit ≤
stop-loss or BUY with take-profit ≥ stop-loss. The full
response is mapped (`orderListId`, `orders`,
`orderReports`); the adapter returns the `orderListId` as
the ID with type `OCO`.

Guardrails are identical to a plain order: read-only or
dry-run refuse before any network call, and the live route
requires per-order and daily USDT caps plus the symbol
allowlist; withdrawals stay blocked unconditionally.
Binance offers no OCO test endpoint (`/api/v3/order/test`
covers single orders only), so `OrderTest` with SL/TP
validates the combination locally and says so, sending
nothing. Honest status: mock-tested with `httptest`
(signature, parameters, no-network refusals); **not tested
on real mainnet** and not exposed in chat.

## Safe Binance setup

1. Create the key on Binance **without withdrawals**, read-only/
   Spot only, with IP restriction.
2. Put `BINANCE_API_KEY` and `BINANCE_API_SECRET` only in your
   environment or a `0600` file outside the repo (see
   [.env.example](../.env.example)).
3. Try in chat: "precio binance BTCUSDT", "saldo binance", test
   order. The detailed step-by-step guide ships with the piece in the next stable.

## Connecting another platform

The `BrokerAdapter` interface (`Ping`, candles, ticker,
balances, open orders, place/cancel order, test order)
connects any exchange or broker with a REST API —Bybit,
Kraken, Coinbase, Alpaca, OANDA, etc.— through the generic
adapter (`GET /ping`, `GET /candles?symbol&tf&limit`,
`GET /ticker?symbol`, `GET /balances`, `GET /orders/open`,
`POST /orders`, `DELETE /orders/{id}`, `POST /orders/test`),
without rewriting the engine. MT4/MT5 sit behind the same
interface via the authenticated local bridge
(`MT_BRIDGE_TOKEN`, `127.0.0.1:8765` only; allow WebRequest
for that URL in MetaTrader). In chat, at 0 tokens:
"estado trading", "analiza BTCUSDT 1h",
"snapshot trading BTCUSDT 1h" and "backtest ejemplo".
Indicators: SMA/EMA/WMA, RSI, MACD, Bollinger, ATR, VWAP,
stochastic, ADX, relative volume, pivot support/resistance,
trend, divergences and candle patterns, 1m–1w. Your own
strategy: copy `strategies/ema-rsi-ejemplo.json` and adjust
rules, SL/TP and risk; stop-loss is mandatory.


## Paper analytics (M-316): correlation, windows, baseline and costs

All local, 0 tokens, analysis/paper/record only. **Zero real
money and zero profit promises:** trading markets can produce
losses, even beyond the initial capital in leveraged products.
No output is personalised investment advice.

- **New indicators** in `internal/trading/ta`: OBV, CCI,
  Williams %R, ROC, MFI, Donchian, Keltner, classic pivot
  points and Supertrend, with the same warmup-NaN conventions
  as the rest of the package.
- **Rolling correlation**, Pearson and Spearman, between assets
  (on returns, not prices). In chat: "correlación: 1 2 3 4 5 |
  2 4 6 8 10". Correlation is not causation; two highly
  correlated positions can be the same bet.
- **Economic calendar windows** trade / caution / no-trade:
  high impact blocks ±30 min, caution 2 h around high impact
  and ±30 min for medium. Events are **loaded by the user**
  (CSV `fecha_hora,nombre,moneda,impacto,activos`, assets split
  by `|`); Chase does not scrape sources or invent events. With
  no calendar loaded the window is declared caution, not a fake
  all-clear. In chat: "franja de trading XAUUSD" and paste your
  events below.
- **Honest AR(p) baseline:** autoregressive on log-returns by
  least squares, order 0–5 chosen by BIC, approximate 80/95%
  intervals and walk-forward error with no lookahead. **It is
  not full ARIMA** (no MA part, no automatic differencing) and
  every output says so. In chat: "línea base ar:" plus 21+
  prices.
- **Paper record and backtest with declared costs:** spread,
  commission and slippage subtract on each side, as they would
  for real; the existing risk engine vetoes the same way
  (mandatory stop-loss, limits and daily-loss kill switch).
  With no declared costs the conservative defaults apply
  (spread 0.10%, commission 0.05%/side, slippage 0.05%/side,
  ≈0.30% round trip; not any broker's tariff) and every output
  declares them; a strategy may declare its own under `costs`
  in its JSON. Equity is **compounded** per trade (Π(1+r)−1,
  not a sum of %) and **Sharpe is per trade** (mean/sample
  stdev of net returns after costs, risk-free rate 0, not
  annualized because trade frequency is unknown; under 2
  trades or with no dispersion it is declared as no data).
