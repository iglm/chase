# Chase v0.9.1 — stable patch

[Español](version-0.9.1.md) · [English](version-0.9.1.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Patch over the [v0.9.0](version-0.9.0.en.md) consolidation
(multi-step chaining 25/25, semantic memory/onboarding, 14-day
measurement, voice and bundled OCR). It fixes what the verifier
found in real use:

- **Spanish totals without float noise**: a total like
  23.038.519,10 no longer prints as "23.038.519,1000000015".
  Spanish formatting uses the exact short form, dot-grouped
  thousands and comma decimals, including the savings report
  (1.234.567 tokens; English 1,234,567).
- **Loan insurance never ignored**: "seguro de vida de 15000 COP
  mensual" (fixed) or "seguro de 0.05% mensual sobre el saldo"
  (declining) enter the chain with total insurance, payment with
  insurance and total paid with insurance.
- **Delegated turns in the measurement**: turns handed to another
  agent (delegate/GemBridge) are counted apart in the 14-day
  report; never as 0-token turns or avoided cost.
- **Secret-safe `.gitignore`**: `.env`, `.env.*` and `*.env` are
  ignored; only the `.env.example` template is committed.

Verified with `go vet ./...` and `go test ./...` (33 packages,
32 with green tests and `cmd/chase` without test files),
including new tests for insurance, Spanish totals, delegated
turns and report formatting.

Download: [Releases](https://github.com/iglm/chase/releases/tag/v0.9.1).
