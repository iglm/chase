# Real savings measurement: 14 days from the ledger

[Español](medicion-ahorro.md) · [English](medicion-ahorro.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Chase promises to spend few tokens; this piece **measures** it
instead of asserting it. Every answered turn and every model call
lands in the local ledger (JSONL, mode 600, **never your message
text**) and the 14-day report keeps three layers strictly apart:

| Layer | What it is | Measured or estimated? |
|---|---|---|
| Spend | Input/output tokens of every model call, including failed or truncated attempts that were billed anyway | Measured: provider-reported usage; when an API reports no usage, a local estimate marked `estimated` on the line |
| Denominator | Answered turns, split into 0-token turns (deterministic, tools, memory, notes, cron…) and model turns | Measured: one `kind:"turn"` line per turn, carrying no tokens so spend is never double-counted |
| Avoided spend | 0-token turns × baseline tokens per turn | **Estimated, always labeled**: by default the baseline is the observed average per model turn in the same window (same user, same days); an owner who measured another agent can set their own baseline, labeled as owner-supplied |

## How to ask for it

- In natural language, on any channel: "14-day savings report",
  "informe de ahorro de 14 días". Costs 0 tokens: computed from
  the local ledger.
- In the APK: the **Ahorro 14 días** button.
- On the CLI: `chase -usage-days 14` (text) or
  `chase -usage-days 14 -usage-json` (JSON to chart or archive);
  `-usage-lang en` for English. Any window works
  (`-usage-days 7`, `-usage-days 30`); 14 is the standard.

## What the report says (and does not)

- **Coverage first.** With only 3 days of data it says "Partial
  window: turn data on 3 of 14 days" plus the first data date. A
  3-day measurement never dresses up as 14. Complete = turn data
  on all 14 days.
- **Zero-token share** over real turns, measured spend split by
  provider/estimate, a per-day table (days with data only), and
  corrupt lines skipped (never counted). Totals are grouped the
  way the language writes them (Spanish 1.234.567, English
  1,234,567 tokens).
- **Delegated turns apart.** Work handed to another agent
  (delegate/GemBridge) spends that agent's tokens, which Chase
  cannot measure: it is counted on its own line and never enters
  as a 0-token turn or as avoided cost.
- **Estimated avoidance with its formula in plain sight**:
  zero-token turns × baseline, and which baseline was used. With
  no model turns in the window and no owner baseline, it says
  "not estimable yet" instead of inventing a zero.
- **Money only with owner prices.** Without configured prices it
  speaks in tokens. With `CHASE_PRICE_IN_PER_MTOK` and
  `CHASE_PRICE_OUT_PER_MTOK` (USD per million tokens, from your
  real provider/model) it reports measured cost and estimated
  avoided cost. Chase ships no built-in prices because you choose
  the provider and prices change.
- **Owner baseline (optional):**
  `CHASE_BASELINE_TOKENS_PER_TURN=20000` if you measured another
  agent spending that per turn in your real use. The report labels
  it "owner-supplied baseline"; otherwise it uses Chase's observed
  average, which is conservative next to giant-context agents.

## Days in your timezone

Lines are stored in UTC, but days are counted in your timezone
(`CHASE_TZ`, default America/Bogota): the daily budget and the
report cut at your midnight, not at 19:00 Bogotá time (UTC
midnight). A 21:00 Bogotá turn belongs to that day even though it
is already tomorrow in UTC.

## Compatibility and honest limits

- Old ledgers (before turn recording) stay valid: their spend
  counts as provider usage, but the report declares how many calls
  predate turn recording and derives no zero-token share from them.
- A turn line carrying tokens, an unknown `kind`, or negative
  counts are treated as corrupt: skipped and counted separately,
  never inflating or deflating totals.
- Prompt-cache usage (`cached_tokens`) is not separated yet: if
  your provider charges cache cheaper, reported cost is an upper
  bound, not a bill.
- Attempts that fail before the provider reports usage (network
  down, 401) leave no tokens to count; truncated ones do report
  usage and are recorded.
- API voice-note transcription (STT) is billed per audio minute,
  not per token, and is not in this report; native APK voice costs
  no tokens (see [voz-ocr-android.en.md](voz-ocr-android.en.md)).
- Avoided spend is an estimated counterfactual, not money that
  "came back" to your account: what is measured is spend and the
  zero-token share; the rest is declared an estimate with its
  formula.

## Verification

`go test ./internal/budget/ ./internal/model/ ./internal/agent/`
covers a complete 14-day window, partial windows, legacy ledgers,
owner baseline, prices, timezone bucketing, corrupt lines,
estimated usage when the provider is silent, failed-attempt usage,
and exactly-once turn recording.
