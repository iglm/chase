# Chase 0.41.0 — Local model for your PC and easy model/provider switching (M-346)

[Español](version-0.41.0.md) · [English](version-0.41.0.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

## The right local model for your PC

Chase detects the machine's real RAM on Linux (`/proc/meminfo`),
Windows (`GlobalMemoryStatusEx`) and macOS (`sysctl hw.memsize`),
using only the standard library with no new dependencies, and
recommends the local model that fits that PC. On an unknown
system it says so honestly instead of inventing a figure;
`CHASE_RAM_GB` still wins when set.

## Easy model/provider switching

- Open natural-language phrases (Spanish first): "cámbiame el
  modelo", "ponme otro proveedor", "quiero otro modelo",
  "se cayó la API", "muéstrame los modelos/proveedores", and
  naming any public provider as the destination.
- Desktop: a visible provider/model button in the header and
  one-step switching when you pick in the selector, no extra
  button.
- Telegram: inline provider/model buttons with owner-only
  callbacks in private chat; full text stays durable.
- Clear fallback: automatic, temporary backup without changing
  your configuration, retrying after cool-down.

The version lives in `internal/buildinfo` (`Version = "0.41.0"`)
and matches `docs/ESTADO.md`, `docs/ESTADO.en.md` and the first
entry of both CHANGELOGs, enforced by
`scripts/verificar-version.sh` in CI.
