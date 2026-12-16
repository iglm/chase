# Chase 0.21.0 — a real desktop, prices in plain sight, and Chase's photo

[Español](version-0.21.0.md) · [English](version-0.21.0.en.md)

Author: Lucas Mateo Tabares Franco · MIT license

Consolidated stable release: everything accumulated since 0.20.1
now arrives via `/update` and in the installers/APK on Releases.

- **`/model` shows prices:** every model in your API with its
  price exactly as the provider lists it (per 1M tokens, plus
  cache when published), and `/model baratos` sorts cheapest
  first so you choose with your wallet in sight. No published
  price means it says so plainly; it never invents figures.
- **A truly functional Chase Desktop:** live summary (notes,
  today's tokens against your daily limit, model readiness),
  inspector, brain-notes explorer with built-in reader, `Ctrl+K`
  command palette, drag-and-drop attachments, templates, rich
  Markdown messages, listen, edit/resend, regenerate, export
  chat to Markdown, pinned chats and settings. Real buttons and
  panels, all local on 127.0.0.1 with no external network.
- **Big, colorful photo of Chase** on desktop and in true-color
  terminals; the ASCII face is gone. **Nice Windows icon:**
  `chase.exe` carries the same paw print as the APK.
- **Local statistical charts at 0 tokens** in natural language:
  bars, lines, histogram, pie and scatter with trend line and
  correlation, from dictated data or CSV, saved as SVG with a
  statistical summary.
- **Hardening and local tools (Phase A/B) at 0 tokens:**
  incremental memory index, estimator/repair/cache for small
  models, AES-256-GCM encrypted vault and backup, `doctor`,
  Excel column-drift detector, privacy firewall, plus data
  tools, duplicates finder, ledger, docs audit, photo GPS and
  URL monitor. Say "herramientas locales" for the catalog.
- **Small models tested for real:** 6 real models (0.5B–3B) at
  2048 context with a RAM/results table in the offline guide;
  relevant-line extraction at 0 tokens so small context is not
  the limit.
- **More complete optional trading:** OCO orders on Binance Spot
  (protective SL/TP pair) with guardrails intact: read-only and
  paper by default, withdrawals always blocked.
- **Robust `/update`:** validates SHA-256 against the exact line
  in `SHA256SUMS.txt` and no longer dies when the install folder
  is read-only; it stages the verified binary and explains the
  fix in plain language.

Updated installers and APK on
[Releases](https://github.com/iglm/chase/releases); already
installed, type `/update` and Chase upgrades itself to 0.21.0
with this report.
