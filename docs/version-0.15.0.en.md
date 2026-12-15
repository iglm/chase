# Chase v0.15.0 — Advanced Excel/PDF/repo suite

[Español](version-0.15.0.md) · [English](version-0.15.0.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

14 new deterministic tools in `internal/tools`, at 0 tokens,
with no shell, no network and no new `go.mod` dependencies.
Dispatch only by explicit name «name: data»; «suite avanzada»
lists the catalog. Ordinary conversation is never hijacked.

## What ships

- **Excel/tables:** `auditor-hojas-calculo`,
  `diff-planillas`, `consolidador-tablas`,
  `costos-desde-tabla`. Colombian `1.234,56` and standard
  `1,234.56` number formats.
- **PDF:** `buscar-en-pdf` with page citations,
  `diagnostico-pdf` with declared scanned/encrypted state and
  declared-heuristic `tablas-pdf`.
- **Repos:** `mapa-repo`, `extraer-reglas-repo`,
  `idea-a-plan-repo`, `impacto-aplicacion`,
  `auditor-readme-secretos` (values never shown),
  `auditor-cerebros-sync` (metadata only) and
  `selector-stack-ubuntu`.

## Security and honest limits

Input capped at 8,000 runes. Paths only inside the authorized
root (`filepath.Clean` + `EvalSymlinks`); without a root, file
tools deny. Repo walks never follow symlinks and are bounded in
files/bytes. PDF table extraction is a heuristic over extracted
text, not guaranteed layout, and there is no OCR: a scanned PDF
is declared. Installers and the APK are rebuilt per stable
release when the owner orders it; clients receive the upgrade
through `/update`.
