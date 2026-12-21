# Chase 0.32 — general management: accounting, notes and coffee growers

Owner's order (2026-12-20): Chase keeps the accounting of the farm or any business and manages notes and coffee growers. General for any person and business, with farm and growers as complete cases, not as a limit.

**What landed.** `internal/gestion` in native standard-library Go, no new dependencies: businesses/farms, exact-cent transactions by category and lot/cost center, receivables and payables with partial payments, accrual and cash balance, portfolio, net by category/lot, monthly flow, CSV/JSON export; contacts of any kind (coffee grower, client, supplier) with farms/lots, visits, history and commitments; management notes with tags, links and reminders; sha256-manifest zip backup with restore that validates hash and schema before touching live data.

**Wiring.** Ordinary words on every channel: «crea la finca El Venado», «vendí café por 2 millones en el lote 3», «me deben 500 mil…», «balance de este mes», «mis caficultores». Deterministic explicit-verb fallback (open chat and the «anota/recuérdame» notes vault are not hijacked), discoverable model tool `herramienta_gestion` denied in Plan mode as a write, `gestion` entry in catalog/registry/desktop (128 entries, 247 invocable names) and updated help. Local per-user data next to state: owner local channels share one accounting; Telegram and WhatsApp isolate by principal.

**Declared limits.** No delete/edit of transactions/businesses/contacts; no cross-process file lock, only atomic writes. Installers and ISO 0.32 await the owner's word; server deployed on 0.32.
