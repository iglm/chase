# Chase 0.12.0 — Universal tools

[Español](version-0.12.0.md)

Gemini package evaluated and applied: 15 deterministic universal Go tools (standard library only, 0 tokens): series statistics, finance, advanced math, SI/IEC units, time zones and epoch, deadlines and business days, readability, diff, pattern extraction, text normalization, format validation, table queries, crypto/JWT/ULID, safe file inspection inside an authorized root, and anti-SSRF network diagnostics.

Wired into `tools.TryIn` and the `herramientas` catalog; file inspection root = authorized cerebro, denied without a root. Package fixes: renamed colliding test, catalog aliases, `timestamp … a fecha en Bogotá` parsing, honest no-root inspection denial.

Verification: `go vet ./...` and `go test ./...` green on the server, binary `Chase 0.12.0`.
