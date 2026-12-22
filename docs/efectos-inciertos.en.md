# Uncertain effects: no SMS, message or order is blindly repeated

[Español](efectos-inciertos.md) · [English](efectos-inciertos.en.md)

When Chase acts outside itself —sends an SMS, places a call, sends
a Telegram or WhatsApp message, places an order— the network can
drop right after the effect happened and before confirmation
arrives. At that moment nobody knows whether the effect occurred.
Blindly retrying duplicates it: two SMS, two messages, two orders.
Since 0.44 every external effect is recorded before dispatch in a
durable registry (`internal/efectos`, append-only WAL next to the
brain) and its uncertain outcome is never resolved by retrying: it
is probed or quarantined in the owner's sight.

## States

`prepared → dispatched → confirmed | absent | unknown →
quarantine`, plus the terminal `compensated` when a linked explicit
compensation is confirmed.

- **prepared**: the stable idempotency key is already persisted, the
  effect has not left yet.
- **dispatched**: fsync record before the effect leaves. If the
  process dies here, on opening the registry it becomes `unknown`
  (with a probe) or `quarantine` (without). It never returns to
  `prepared`.
- **confirmed**: the destination accepted, or the read-only probe
  found it.
- **absent**: only on an authoritative negative from the probe after
  the consistency window, or a definitive rejection from the
  destination (a validation 4xx proves it did not happen). Timeout,
  dropped network or 5xx is **not** absence: it is uncertain.
- **unknown / quarantine**: uncertain outcome. It blocks dependent
  steps; independent branches advance. It is never pruned.

## Rules

- Irreversible effects without a probe do not run automatically:
  they require the owner's exact confirmation already obtained
  (exact SMS/call phrase, consumed approval, explicit allowlist,
  trading enabled) and, if the outcome is uncertain, they wait in
  quarantine.
- The probe is read-only and runs outside the lock; its verdict is
  only recorded if the effect is still uncertain.
- Secrets are redacted before touching disk; directory 0700, WAL
  0600; intermediate corruption fails closed (only the final torn
  tail, never confirmed, is ignored).
- Pruning only removes old terminal records (`confirmed`, `absent`,
  `compensated`).

## Covered routes

Termux:API SMS and calls (probe over sent/call log: confirms
positives, its negative does not prove absence), gated NFC/USB,
termuxbridge scriptlets with a stable key, Telegram and WhatsApp
sends and documents, MCP HTTP/stdio, catalogued CLI, Binance
(native `newClientOrderId`/`listClientOrderId` key persisted before
dispatch and an authoritative probe with a 30 s window), generic
broker and mtbridge, and any future tool declaring the
external-effect record in the registry. The field offline queue was
already content-idempotent and is not duplicated.

Declared out of scope: pure reads, model inference, atomic local
writes and browsing without receipt or probe.

## Owner surface

```
chase efectos list
chase efectos cuarentena
chase efectos resolver <id> confirmado --confirmo "RESOLVER <id> CONFIRMADO"
chase efectos resolver <id> ausente    --confirmo "RESOLVER <id> AUSENTE"
chase efectos poda
```

Quarantine lists the evidence and whom it blocks; resolving
requires the exact literal phrase. On startup, Telegram and
WhatsApp warn when quarantine is non-empty. Without a probe at the
destination (Telegram, WhatsApp, MCP, CLI, generic broker),
ambiguous outcomes wait for that phrase: there is no honest way to
close them automatically. Release notes:
[version-0.44.en.md](version-0.44.en.md).
