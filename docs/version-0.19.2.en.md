# Chase 0.19.2 — deep error audit

Three-front audit (natural language, Windows/installers, tools and
security) after the real failures on Lucas's PC: "lista los
arhivos en descargas" and "en mi carpeta dedescarags".

## Fixed

- **Shopping list**: one canonical name; items added "al mercado"
  are read back with "lista del mercado"; "anota leche en la lista
  del mercado" goes to the list, not a loose note.
- **Route hijacks**: a PDF with an action verb (delete, copy, move,
  open) goes to local hands, not the PDF card; "quiero empezar a
  cultivar café" no longer lands in onboarding; fertilizer spending
  no longer lands in the token budget; "una tarea grande en
  gestión" without a verb no longer creates a Gemini task;
  "borra la nota" no longer trashes files.
- **Local hands**: "muéstrame / dime qué hay / qué archivos hay /
  abre descargas / en mi carpeta" list the right folder at 0 tokens.
- **Local-hands security**: `Run` denies interpreters
  (python/node/pwsh…), `printenv`/`env`, sensitive or out-of-root
  arguments, and the child runs without keys in its environment.
  Symlinks: a linked ancestor with a missing tail can no longer
  write outside; `Search` does not follow links. Trash uses unique
  names and cross-volume copy; copy/move never silently overwrite;
  writes use a safe temp file; opening an `.exe` is rejected as
  disguised execution.
- **Config**: the per-user `chase.env` wins over a stale one in the
  current folder; `CHASE_UPDATE_*` is never taken from a file;
  setup and memory live in per-user data on Linux/macOS/Windows.
- **Installers**: verify SHA-256 against `SHA256SUMS.txt` before
  expanding (Windows and Linux/macOS/Termux), current-session PATH
  always, exact segments, unique temp dir, TLS 1.2 and a 64-bit
  check on Windows.
- **Memory**: a nil store no longer crashes an open question.

## Tests

End-to-end route contract with Lucas's real phrases
(`internal/agent/auditoria_test.go`) and local-hands security
(`internal/localhands/auditoria_test.go`): `go vet ./...` and
`go test ./...` green on the server before publishing.

## Declared pending

Per-chat action confirmation, Chase-signed task verification,
atomic budget reservation and an authenticated key probe in setup
remain for the next batch; they are not claimed done.
