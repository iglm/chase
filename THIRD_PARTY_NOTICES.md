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

free-home-line (Jonnyhlkw/free-home-line, MIT) and the seven
candidates reviewed 2026-12-25 (muse-active-learning, muse-xkit,
vercel-labs/skills, muse-video-prompt-skill, Agent Reach: MIT;
Lieflat Less AI Tone: CC BY-NC 4.0, idea only; Remotion: special
license, idea only): concepts studied and reimplemented in native
Go in internal/redsegura (M-545). No code copied, nothing installed
or executed, no third-party proxy or accounts.

Ten guardian projects reviewed 2026-12-25 (muse-active-learning,
no-bluff-muse-skills, Alex ACT ONE, myths-labs/muse,
muse-agent-operations-kit, sparkguard: MIT; metacog: Apache-2.0;
muse-guardian and MuseBridge: no license, rejected; usage:
AGPL-3.0, idea only): concepts studied and reimplemented in native
Go in internal/guardianes (M-556/M-560). No code copied, nothing
installed or executed, no auto-approval adopted.
