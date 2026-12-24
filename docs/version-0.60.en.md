# Chase 0.60 — Closing the audit delta (M-398)

Author: Lucas Mateo Tabares Franco · MIT License

On top of 0.59 (M-393), this release closes the delta the
independent audit left open in patches B1–B4, with a regression
per finding and no new dependencies.

## What is closed

- **B2, CSRF in the local web panel.** Listening on loopback was
  not enough: any page open in the browser could POST to
  `127.0.0.1:8080/profile`, `/chat` or `/maintenance`. New
  reusable `httpx.LoopbackCSRFGuard`: loopback Host and remote,
  cross-site/same-site `Sec-Fetch-Site` and non-local `Origin`
  rejected on state-changing methods, and bodies capped at
  20 MiB via `http.MaxBytesReader` (413 beyond it; handlers no
  longer ignore `ParseForm` errors).
- **B4, clean environment for llama.cpp.** The local engine
  inherited the whole `os.Environ()`, cloud API keys included,
  into the external binary. Now only an allowlist passes (paths,
  temp dirs, visible GPU, and the engine's own libraries).
- **B4, strict Bearer and no leaks in the desktop API.** A token
  without the exact `Bearer ` prefix no longer authenticates even
  if it matches; if `StartAgentAPI` cannot probe the API it
  started, it closes the listener and unregisters instead of
  leaving an orphan goroutine and port; the SSE stream stops
  when the client disconnects instead of writing to a dead
  socket.
- **Mandatory checksum for Hugging Face models.** Without a
  valid SHA-256 declared by the source, the GGUF is neither
  downloaded nor used (fail-closed); before, verification passed
  when the checksum was empty. The license text declares this
  before downloading.
- **B1, Go scripts never download a toolchain.** `ejecutarGo`
  runs with `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOWORK=off` and
  `GOENV=off`. Output was already bounded during execution since
  0.59.
- **B3, Ed25519 release signing: design and verifier.**
  `internal/updater/firma.go` ships the tested verifier and the
  activation plan in
  [diseno-firma-ed25519-updater.md](diseno-firma-ed25519-updater.md).
  No private key in the repo and no enforcement yet: requiring
  the signature before a public key is embedded and a `.sig` is
  published would break legitimate updates.

## Honest limits

The OS sandbox for `ejecutarGo` remains out of scope (it runs
with the owner's explicit approval as their own user), and
Ed25519 enforcement activates once the owner generates the pair
outside the repo and embeds the public key.
