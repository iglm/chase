# Chase 0.20.1 — generic fieldwork and visible installers

[Español](version-0.20.1.md) · [English](version-0.20.1.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

- **Generic, local fieldwork at 0 tokens:** farm/lot/grower
  registries in spreadsheets/CSV, joins by code (the code wins,
  not the name), S/N visit programming, travel allowances with
  flagged km estimates, delivery follow-ups and pending items.
  Ask in natural language: "estado de campo", "programación de
  visitas", "viáticos", "pendientes de campo", "finca <code>",
  "busca finca <name>", with the authorized folder in the
  message or in `CHASE_FIELDWORK_DIR`. Data lives only on your
  machine; nothing is uploaded or sent to a model, and your
  original spreadsheet is never mutated.
- **Installers you cannot miss:** the README opens with the
  one-command installs (Windows PowerShell, Linux/macOS/Termux
  and the Android APK) plus a direct-download table per
  platform (Windows `.zip` with `chase.exe`, APK, Linux
  `.tar.gz`/`.deb`, macOS Intel/Apple Silicon, Termux and
  `SHA256SUMS.txt`). Already installed, `/update` upgrades
  itself.
- Capability-map statuses updated to what is actually available
  in the stable release.
