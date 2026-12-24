# Chase 0.59 — Hardening after the Gemini audit (M-393)

Author: Lucas Mateo Tabares Franco · MIT License

The independent Gemini technical audit of 2026-12-23 raised five
findings in Chase (C5, A3, A4, M1 and M2). Each was verified in the
0.58 code before touching anything, and all five were real. This
version closes them with new regressions, no new dependencies and
no change to how Chase is used.

## What is closed

- **C5, symlink escape in the allowlisted shell.** `ejecutarShell`
  only cleaned paths with `filepath.Clean`, so a link inside the
  authorized folder pointing outside let `cat`, `head` or `tail`
  read external files, and a flag with an embedded path
  (`--files0-from=/path`) skipped validation. Every path now goes
  through `seguridad.RutaEnAlcance`, which resolves symlinks, and
  flags containing `=`, `/` or `..` are blocked, as is the stdin `-`.
- **A4, output bounded during execution.** Shell and Go scripts read
  all output with `cmd.Output()` and trimmed afterwards: a script
  printing hundreds of megabytes killed the process by RAM before
  the deadline. A limited buffer now discards the excess on the fly,
  with a hard 1 MiB cap per stream, and declares the trim.
- **A3, WASM plugins that die with the timeout.**
  `WithCloseOnContextDone(true)` was missing: an infinite-loop plugin
  exhausted the deadline but its goroutine kept burning a core
  forever. Wazero now interrupts execution on context cancellation
  and the runtime closes with a fresh context, not the expired one.
- **M2, Hugging Face without losing case.** The chat phrase was
  matched against lowercased text, so a repo or GGUF file with
  capitals arrived altered and the exact comparison in `ConsultarHF`
  rejected it. Matching now runs on the original text with a
  case-insensitive keyword, file comparison ignores case and the URL
  uses the canonical published name.
- **M1, CI coherent with `go.mod`.** Workflows pinned Go 1.23 while
  `go.mod` declares 1.25; all of them now use
  `go-version-file: go.mod`, and the `-race` gate in CI and in the
  release adds `agentico`, `desktop`, `fuentemodelo`, `localmodel`,
  `wasmplugin`, `budget` and `cmd/chase`.

## Honest

Out of this pass, noted for their own front: an OS sandbox for
`ejecutarGo` (A2: today it runs with the owner's express approval
under the same user account) and the background HF download race
(A5). Path validation still happens before execution, so a link
swapped exactly between the check and command start is a declared
residual risk, not a closed one.
