# Third-party notices / Avisos de terceros

Chase/ChaseOS own code: MIT, Copyright (c) 2026 Lucas Mateo Tabares Franco.
Gate and verdicts: docs/licencias-monetizacion.md (ES) /
docs/licensing-monetization.en.md (EN). Reviewed 2026-12-16.

Redistributed or downloaded by Chase at the user's request:
- Qwen2.5-0.5B/1.5B-Instruct GGUF weights — Apache-2.0, Alibaba Cloud /
  Qwen team, via Hugging Face. Qwen2.5-3B is Qwen Research
  (non-commercial) and is NOT recommended or downloaded.
- Tesseract4Android + tessdata_fast spa (APK stable builds) — Apache-2.0.

Connected/used only, never bundled: llama.cpp, Ollama, GPT4All,
LocalAI (MIT); Jan, vLLM (Apache-2.0); LM Studio (proprietary, use
only); GemBridge (MIT, optional external hand); third-party APIs
under their own terms with the user's key.

ChaseOS Alpine route: Alpine Linux packages keep their own licenses
(Linux kernel/BusyBox/apk-tools GPL-2.0, musl MIT, others per package).
The user downloads Alpine from its official source today; any future
preloaded USB sale must ship licenses, notices and the GPL
corresponding-source offer with the medium.

Ideas studied and reimplemented in native Go (no code copied,
no binaries bundled), reviewed in their sources 2026-12-19:
ripgrep by BurntSushi (Unlicense or MIT), fd and hyperfine by
sharkdp (MIT or Apache-2.0), ast-grep (MIT) and tokei
(MIT or Apache-2.0). Credit in docs/version-0.15.md.

Pi agent (earendil-works/pi, MIT): concepts studied and
reimplemented in native Go in M-450 (tool selection by name,
project trust/quarantine, mid-run correction queue, structured
compaction sections, session branches). No Pi code copied, no
Node dependency, and Pi's no-permissions stance was NOT adopted.
