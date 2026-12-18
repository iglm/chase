# Chase 0.44.0 — Wasm plasmids in the core

Author: Lucas Mateo Tabares Franco · MIT

WebAssembly enters the Chase core with wazero v1.10.1 (pure Go, no CGO, Apache-2.0; fork `iglm/wazero`). A plasmid is a `.wasm` module with a manifest: verified SHA-256, capability allowlist (`calculations`), sandbox with no filesystem/network/secrets, 16 MiB memory cap, 5 s timeout, local, 0 tokens. Say «plásmido wasm» to run the embedded demo add(19, 23) = 42. Measured in CI: 16,654,596-byte Linux amd64 binary with wazero inside. Detail: [plasmidos-wasm.en.md](plasmidos-wasm.en.md).
