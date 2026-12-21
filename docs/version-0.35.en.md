# Chase 0.35 — /model accepts the bare number

Live failure on 2026-12-20: /model listed 44 API models and Lucas replied just "42" (kimi-k3.1-pro); Chase had told him "/model <number>" and the bare number went unclaimed. Root cause: the pending choice that claims a bare number was only saved by the phrase "cambia de modelo" and the provider list, not by /model itself.

Fix: every model list (full, filtered, by price and per-class auxiliary) saves the pending choice of the session that asked, valid for 10 minutes. The next turn accepts the bare number as the daily model, "fuerte 42" as the strong model and the bare exact ID, applying live and persisting to chase.env without restarting, with confirmation. With no pending list a loose number stays conversation, another session cannot claim someone else's choice, and an out-of-range number states the range and changes nothing. The list footer now says replying with just the number works. Exact regression /model → 42, plus strong, exact ID, out-of-range, no-hijack and session isolation.

Installers and ISO untouched: still awaiting Lucas's word ("no lo hagas aun").
