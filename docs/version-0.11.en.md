# Chase 0.11 — Permanent rule: every platform, always

Author: Lucas Mateo Tabares Franco · MIT License

[Español](version-0.11.md) · [English](version-0.11.en.md)

Lucas's order of 2026-12-18: every new release updates and verifies
every platform — Windows, Linux, macOS, Termux Android, and the
Android APK — plus the server, with regenerated, verified installers
on each. None is left behind or declared ready without its proof; if
one cannot be verified, that is declared with the reason, without
selling the release as complete.

The rule is written in [plataformas.en.md](plataformas.en.md) and the
contribution guide, and as a mechanical gate in the release workflow:
publishing requires the Android job to have passed and the Windows,
Linux, macOS (Intel and Apple Silicon), Termux, and APK installers to
exist; without any of them, the release is not published as complete.
