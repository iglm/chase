# Wasm plasmids in the Chase core

Author: Lucas Mateo Tabares Franco · MIT (Chase) · wazero Apache-2.0

Chase embeds WebAssembly in its core with
[wazero](https://github.com/wazero/wazero) (pure Go, no CGO,
Apache-2.0; fork at `iglm/wazero`). It does not replace server
containers: it is for small, isolated, portable skills inside
Chase. A plasmid is a `.wasm` module plus a manifest (name,
version, SHA-256, requested capabilities); hash mismatch or a
capability outside the host allowlist (`calculations` today)
cuts it whole. Sandbox: no filesystem, network, environment or
secrets; numbers in, numbers out, 16 MiB memory cap, 5 MiB
module cap, 5 s timeout, local, 0 tokens. Say «plásmido wasm»
to run the embedded demo, add(19, 23) = 42. Code:
`internal/wasmplasmid/`.
