# Licensing and monetization without lawsuits — permanent gate

[Español](licencias-monetizacion.md) · [English](licensing-monetization.en.md)

Author: Lucas Mateo Tabares Franco · MIT License · Reviewed 2026-12-16

> Lucas's rule (2026-12-16): everything we use must allow free
> future monetization, with no lawsuits or trouble with anyone.
> This is not legal advice; it is the technical gate checked before
> adopting, bundling or selling any piece.

## Audit verdict

| Piece | License | Monetizable? | Condition |
|---|---|---|---|
| Chase and ChaseOS (own code) | MIT | Yes | Keep copyright and license notice |
| lectura-web-universal (own Go dependency) | MIT | Yes | Same |
| GemBridge and gembridge-companion-go | MIT | Yes | Same; Chase never depends on GemBridge |
| ChaseOS Rust kernel | MIT, zero external crates | Yes | Same |
| Qwen2.5 0.5B / 1.5B (recommended models) | Apache-2.0 | Yes | Notices/NOTICE if weights are redistributed |
| **Qwen2.5 3B** | **Qwen Research (non-commercial)** | **No** | **Excluded from the catalog since v0.21.12** |
| llama.cpp, Ollama, GPT4All, LocalAI | MIT | Yes | Notices if redistributed |
| Jan, vLLM, Tesseract/tessdata | Apache-2.0 | Yes | Notices/NOTICE if redistributed |
| LM Studio | Proprietary | Use only, never redistribute | Chase only connects; never bundled |
| Alpine: Linux kernel, BusyBox, apk-tools | GPL-2.0 | Yes, selling allowed | If we distribute binaries/USB: corresponding source or written offer, plus notices |
| musl | MIT | Yes | Notice |
| Third-party APIs (OpenRouter, etc.) | Provider terms | Per their contract | The key is the user's; never resell access without permission |

Finding behind the fix: the Qwen2.5 family is not all Apache-2.0.
The 3B is research/evaluation only. It was the 8 GB+ recommendation
and left the catalog; at 8 GB+ the 1.5B is recommended, the largest
tested model with free commercial use, until a larger Apache-2.0/MIT
model is benched in Spanish.

## License gate (before adopting any piece)

1. Read the license of the exact artifact (weights, binary, data
   source), not the family's or a sibling repo's.
2. Friction-free: MIT, Apache-2.0, BSD, ISC, CC0.
3. Copyleft (GPL/LGPL/AGPL): only as a separate service/process or
   with full source and notice compliance; AGPL never embedded.
4. Banned from the default path: non-commercial, research-only,
   unlicensed, proprietary-to-redistribute, and licenses with user
   caps or prior approval.
5. Record in `THIRD_PARTY_NOTICES.md`: piece, version, license,
   origin, and whether it is redistributed or only used/connected.
6. If a preconfigured USB or installer with third parties inside is
   ever sold: include licenses, notices and the GPL source offer
   before charging, not after.
7. Trademarks: never use third-party logos/names as our own; naming
   for compatibility yes, endorsement no.
8. User content and field data are never sold nor mixed into the
   program's license.

## Compatible monetization

Donations, support, assisted installation, managed agents,
preconfigured USB, courses and books: all compatible with
MIT/Apache-2.0 and with GPL when its source duty is met. What is
charged is the work and the service, not locking up the code.
