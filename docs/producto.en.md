# Chase as a product: strategy, first run and data contract

Chase turns the device you already own —old phone, modest
computer or server— into an agent workstation: deterministic work
runs in Go at 0 tokens, small offline work on a tiny local model,
and heavy work scales to the cloud. It is tied to no provider:
the router uses the full live catalog of configured providers,
with automatic fallback, and the owner chooses with `/provider`
and `/model`.

## Commercial strategy (no published prices)

- **Value, not hardware:** the customer buys no new device; they
  squeeze the one they have. No-signal field work, tight-budget
  city use and modest office machines are the same product.
- **One simple door:** one icon, one panel (`chase webui` or the
  desktop), large cards and ordinary language. Technical depth
  stays behind the optional technical mode.
- **Trust as the differentiator:** local data first, human
  approvals for irreversible actions, secret-free audit and
  honest degradation when hardware or signal is missing.
- **Provider freedom:** no plan or profile locks the user into a
  single model provider; local, cloud or hybrid is chosen per
  task and can change at any time.
- **Prices:** none are published in the repo. Any price, bundle
  or commercial term is set by Lucas Mateo Tabares Franco per
  piece, outside this documentation.

## First run: 3-step onboarding

1. **Install and open.** One command (see README) or the APK.
   On Termux, the "Abrir Chase" shortcut starts the local panel.
   No mandatory account for deterministic tools.
2. **Choose your engine.** With signal, say "descárgalo" and the
   local model recommended for your RAM stays ready offline. Or
   paste a key from *any* provider in the live catalog with
   `/provider`; `/api` and `/cli` give copy-ready blocks. Use
   several at once: local first, cloud when needed, fallback if
   one falls.
3. **Do your first real task.** "modo campo híbrido" shows the
   traffic lights; capture a note, compare two documents with
   `chase diff-audit`, or check usage with `chase usage-summary`.
   If something does not fit your device, Chase says so and
   degrades cleanly; it never fakes it.

## Measuring on old phones (honest protocol)

No figure is published without measuring it on the real device:

- Before/after on the same phone: free RAM, battery per hour,
  temperature, first-turn latency and startup time, with and
  without a resident local model.
- `chase doctor` and `chase webui` give live state; telemetry
  (`usage-summary`, session/provider filters) measures tokens
  and latency per route without storing prompts.
- House rule: unmeasured improvement is declared [por verificar];
  the hardware tier recommends, never blocks the cloud or removes
  features.

## Data contract

- **Local first:** notes, queues, approvals, audit and config
  live on your device (0600/0700), in a folder you can back up
  and move to another device.
- **Secrets never travel:** frontier filtering, redaction before
  anything leaves to any provider, and NDJSON audit with hashes
  only, never credentials in clear.
- **Irreversible means approved:** SMS, calls and sends require
  single-use human approval, anti-replay, fully traced.
- **Minimum to the provider:** only the trimmed context the task
  needs; with no signal, nothing leaves and everything queues.
- **You are in charge:** exporting, deleting or switching
  providers needs nobody's permission; Chase retains nothing.
