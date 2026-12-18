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
module cap, 5 s timeout, local, 0 tokens. On a phone (Termux
automatic, or `CHASE_WASM_PERFIL=celular`) the ceiling drops by
itself: 4 MiB, 2 s, 1 MiB input, 64 KiB output; a manifest may
ask for less, never above the ceiling. Say «plásmido wasm»
to run the embedded demo, add(19, 23) = 42. Code:
`internal/wasmplasmid/`.

## Phase 0 platform (0.45.0)

Optional ed25519-signed manifest (a present-but-invalid signature
is cut; the host may require one), per-plasmid declared limits
(memory, time, input, output — less than the host ceiling, never
more), bytes ABI `procesar(ptr,len) -> packed i64`, compiled
module cache, hash result cache with TTL, local JSONL audit with
declared avoided-token estimates, local registry with
`plasmids.json` index, `chase.lock` lockfile and revocation, and
natural-language discovery («plásmidos instalados», «instala el
plásmido de <folder>», «corre el plásmido <name> con <text>»).
No network and no secrets inside the box, ever.
