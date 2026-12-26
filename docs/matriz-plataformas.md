# Matriz de plataformas

[Español](matriz-plataformas.md) · [English](matriz-plataformas.en.md)

Ritmo 70/20/10: estabilizar, adopción, kernel máximo 10 %.

| Plataforma | Versión | Fecha | SHA-256 | Hardware probado | Limitaciones |
|---|---|---|---|---|---|
| Linux amd64/arm64/armv7/armv6/386/riscv64/ppc64le/s390x | 0.70 | 2026-12-26 | en SHA256SUMS.txt de la release | CI + vet + race verificados | hardware real del dueño pendiente |
| Windows amd64 / macOS amd64 y arm64 | 0.70 | 2026-12-26 | en SHA256SUMS.txt de la release | compilación cruzada en CI | hardware real pendiente |
| Android APK + Termux arm64 | 0.70 | 2026-12-26 | Chase.apk.sha256 y SHA256SUMS.txt | APK↔Termux probado en v0.43 (Reno7) | prueba real v0.70 pendiente |
| USB portable / overlay Alpine | 0.70 | 2026-12-26 | en SHA256SUMS.txt de la release | empaquetado en CI | prueba física USB pendiente |
| ChaseOS ISO (`iglm/chase-os`) | v0.67-debian (repo separado) | 2026-12-25 | release de `iglm/chase-os` | QEMU | hardware real pendiente; actualizar coordinado |
