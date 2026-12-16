# Chase 0.19.6 — test marathon, 20 languages, no built-in content filters

[Español](version-0.19.6.md) · [English](version-0.19.6.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

- **Real-task test marathon:** 353 tasks across four fronts
  (router, local hands and security, CLI/setup/desktop and a
  final battery), at 0 tokens and without keys. Failures found
  were fixed with regression tests: typo-tolerant arithmetic
  and worded operations, units, market/notes/agenda no longer
  hijacking each other, reading Downloads and files by path,
  search without leaking sensitive files, never running scripts
  by path, "show me what is in Downloads" / "list files in
  Downloads", and a deterministic "what version are you".
- **Setup in 20 languages:** Spanish, English, Portuguese,
  French, German, Italian, Dutch, Russian, Chinese, Japanese,
  Khmer, Korean, Hindi, Arabic, Vietnamese, Thai, Indonesian,
  Turkish, Polish and Ukrainian, plus any other language
  declared by its ISO code. The choice is saved (`CHASE_LANG`)
  and applied to chat, main router messages and the model
  instruction. Spanish on Enter remains the untouched default.
- **No built-in content filters:** Chase does not block topics
  or lecture; only operational-safety and real-legality
  guardrails remain (secrets, confirmation for destructive
  actions, anti-SSRF, no covert shell). If the chosen provider
  or model refuses something, Chase declares it as that
  provider/model's decision and tries the next fallback model
  when one exists. Details in
  [sin-filtros-propios.en.md](sin-filtros-propios.en.md).
- **OpenRouter recommended first** in setup and Android, with
  official APIs and local models as suggested alternatives;
  compatibility with existing configurations keeps working
  silently, without recommending them.
- Full-tree consolidation (local tools, auxiliary models by
  category, desktop, long text, Windows update and bilingual
  docs) with full `go vet ./...` and `go test ./...` green
  before publishing. Linux, Windows, macOS and Termux
  installers, .deb packages and the Android APK with SHA-256
  checksums; an installed Chase updates with `/update`.
