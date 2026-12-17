# Licenses: what belongs to whom

[Español](licencias.md) · [English](licencias.en.md)

Author: Lucas Mateo Tabares Franco. Reviewed 2026-12-16.
Detail and adoption gate: [licensing-monetization.en.md](licensing-monetization.en.md).

| Piece | License | Redistributed with Chase? |
|---|---|---|
| Chase (this repo, code and docs) | MIT | Yes, it is the product |
| `github.com/iglm/lectura-web-universal` (sole Go dependency) | MIT, same author | Yes, as the dependency declared in `go.mod` |
| Qwen2.5-0.5B and Qwen2.5-1.5B Instruct (GGUF weights) | Apache-2.0 (Alibaba Cloud / Qwen team) | Not in the repo: Chase downloads them from Hugging Face only when the owner asks |
| Qwen2.5-3B | Qwen Research, research only, no commercial use | No: neither recommended nor downloaded |
| Tesseract4Android and tessdata_fast (Spanish) in the APK | Apache-2.0 | Yes, in stable APK builds, with its notice |
| llama.cpp, Ollama, GPT4All, LocalAI | MIT | No: connected if the owner already runs them, never bundled |
| Jan, vLLM | Apache-2.0 | No: optional owner connection |
| LM Studio | Proprietary | No: owner use only, never bundled or recommended as a base |
| GemBridge (optional external hand) | MIT | No: Chase is complete without it |
| Third-party APIs (OpenRouter, Gemini, OpenAI, DeepSeek and others) | Each provider's terms, with the owner's key | No: Chase resells nothing and ships no keys or balance |
| Alpine Linux on the ChaseOS route | Each package under its own license (kernel/BusyBox/apk-tools GPL-2.0, musl MIT, rest per package) | Today the owner downloads Alpine from its official source; any future preloaded USB must ship licenses, notices and the GPL source offer with the medium |

House rule: a tool is adopted only with a verified permissive license
(MIT, Apache-2.0, BSD or equivalent) before integration; whatever does
not pass the gate is connected as the owner's service or does not enter.
