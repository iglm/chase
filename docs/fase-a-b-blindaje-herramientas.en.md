# Phase A (hardening) + Phase B (local tools) — 0 tokens

Everything in this guide is Go standard library, local and
deterministic: no tool calls a model or sends data off the
machine. Synthetic examples only ("Demo Project").

## Phase A — hardening and stability

| Piece | What it does | Status |
|---|---|---|
| Incremental index (`internal/memory/incremental.go`) | Persistent manifest with `mtime`+size fast path (no reads) and SHA-256 only when changed; detects deletions; never follows links escaping the folder | Tested library; startup wiring at consolidation |
| Small-model repair/cache (`internal/model/repair_cache.go`) | Per-family token estimator (Qwen/Llama/Gemma), deterministic JSON repair (fences, trailing commas, unclosed braces) and micro-task hash cache with TTL: repeating a query costs 0 tokens | Tested library |
| Secret vault (`SealSecrets`) | AES-256-GCM + PBKDF2-HMAC-SHA256 (210,000 iterations): protects keys equally on Windows, where `chmod 0600` is not enough | Tested library |
| Portable encrypted backup (`EncryptedBackup`) | `.tar.gz.enc` of memory/notes/strategies/config to move machines or upload anywhere without exposing anything; restore rejects escaping paths | Tested library |
| Doctor + schema drift | `DoctorReport`: folder, permissions, `strategies/*.json`, field config, process RAM, clock. `SchemaDrift`: added/removed/moved spreadsheet columns before crossing data | Tested library |
| Privacy firewall (`PrivacyScanText`) | Pre-commit/export scan: keys, tokens, local paths, emails and forbidden terms, always redacted | Tested library |
| Signed `/update` with rollback and trading OCO/WebSocket/reconciliation | Hash/signature verification, previous binary `.bak`, protected orders | In progress in the parallel critical batch; not claimed as done here |
| PC/Android/server sync | The encrypted backup package is the transport: LAN, private Git or shared folder, no central server, nothing in clear. No sync daemon yet | Partial, declared |

## Phase B — new local tools (`internal/localtools`)

| Tool | What it solves |
|---|---|
| `sheet_diff` (`SheetDiff`) | Compares two table versions by key: rows added, removed or changed |
| `data_lint` (`DataLint`) | Duplicates, mixed `dd/mm` vs `mm/dd` dates, mixed comma/dot decimals |
| `file_dedup` (`FileDedup`) | Exact duplicates by SHA-256 without following links outside the folder |
| `fmt_convert` (`ConvertTable`) | Local CSV/TSV/Markdown/JSON, no external scripts |
| `photo_geo` (`PhotoGeoJPEG`) | Date and GPS from field-photo EXIF headers, no libraries |
| `quick_capture` (`QuickCapture`) | Offline inbox tagged by project/farm, filed when indexing |
| `file_watch` (snapshot/diff) | Detects new/changed files by local polling to trigger 0-token validations |
| `ledger_local` (`LedgerSummary`) | Income/expenses/balance per month from plain-text CSV |
| `net_watch` (`NetWatchCheck`) | Health of own URLs/IoT and days until the TLS certificate expires |
| `doc_audit` (`DocAudit`) | Broken Markdown links and malformed DOIs before publishing |
| Preview + audit log | `DryRunPlan` lists what would be touched without executing; `AuditLog` stores every action in local JSONL |

## Honest limits

- Encrypted backup seals in memory with a declared 256 MB cap;
  larger brains are backed up per folder.
- `file_watch` is deterministic polling, not an OS daemon: the
  Chase scheduler triggers it.
- None of this replaces real-device testing (Android/Windows/
  MetaTrader), which remains its own front.
