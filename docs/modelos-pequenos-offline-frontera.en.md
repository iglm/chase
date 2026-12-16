# Tiny offline models and frontier without fear

[Español](modelos-pequenos-offline-frontera.md)

Because Chase spends so few tokens, two doors open at once
(Lucas, 2026-12-15):

1. **A tiny local model can carry Chase offline**, even with no
   agentic skills (no tool calling, short context, weak
   instruction following).
2. **A frontier model can be used without fear**, because it is
   called rarely, with minimal context and a hard output cap:
   frontier quality is paid for by token scarcity.

## The idea: Chase is the agent, the model only writes

A heavy agent asks the model to plan, call tools, remember and
verify; that is why it needs a big model and burns tokens.
Chase inverts the load:

- **Local tools first, always (0 tokens):** calculator,
  conversions, agro math, dates, notes, agenda, local hands,
  the interconnection graph and BM25 + local semantic memory
  (turbovec-companion) solve the frequent work with no model
  and no internet.
- **Planning and verification are deterministic Go code**
  (DAG plan, citation gate, confirmation for consequential
  actions), not talents demanded from the model.
- **The model only receives one micro-task:** the question with
  evidence already gathered and trimmed under budget. Never the
  tool catalog, never the full history.

## `tiny` profile: how Chase manages a non-agentic model

Implemented in `internal/model/managed.go`
(`ManagedAskMessages`, used by chat, web, PDF and long text):

- **Auto-detection:** a local runtime (Ollama, LM Studio,
  llama.cpp, LocalAI, vLLM, Jan, GPT4All) or a small-size model
  name on loopback (`0.5b`, `1b`, `3b`, `mini`, `nano`…) →
  `tiny` profile. Force it with `CHASE_MODEL_PROFILE=tiny`.
- **Micro-task contract:** the system line says, briefly, that
  Chase is the agent and the model only writes the short final
  answer: no visible reasoning, no JSON, no tool calls, no
  inventing that it searched/read/executed anything.
- **Shrunk context:** system and evidence are trimmed
  (head+tail, the trailing question is preserved) to fit the
  2k–8k contexts of 0.5B–4B models.
- **400-token output cap** per call in the tiny profile.
- **Local cleaning and validation:** `<think>…</think>` blocks
  and tool-call/JSON leakage a non-agentic model tends to emit
  are removed; substance is never edited.
- **One short repair:** if the answer breaks the contract,
  Chase re-asks once, shorter, instead of delivering leakage or
  giving up. Tokens from every attempt land in the ledger and
  in `status`.

Real suite proof (`internal/model/managed_test.go`): a fake
non-agentic model that first leaks reasoning plus an invented
tool call ends up delivering the clean answer after repair,
with shrunk context and the cap respected. That is a harness
proof, not a claim about any concrete model: final quality
depends on the model you load.

## Real test with a 1.5B model (2026-12-15)

This is not a simulation: it ran on the home server (4 vCPU,
15 GB RAM, no GPU, heavy load from other services) with Chase
0.19.6 built from source and **no native tool calling** — the
model never received a tool catalog; Chase did the agentic work
and the model only wrote.

- **Runtime and model downloaded for the test** (no local
  runtime or model remained on that server): llama.cpp `b13358`
  (official ubuntu-x64 binary, 24 MB) +
  **Qwen2.5-1.5B-Instruct GGUF Q4_K_M** (1.1 GB, Apache-2.0),
  served by `llama-server` on `127.0.0.1:8080` with a 4096
  context. Config: `CHASE_PROVIDER=llamacpp`,
  `CHASE_MODEL_CHEAP=qwen2.5-1.5b-instruct`, web off
  (`CHASE_WEB_DEFAULT_SEARCH=off`); the `tiny` profile was
  auto-detected from the local runtime.
- **Multi-step task** (fertilization plan): (1) local agro chain
  dose→source→bags→cost for 3.5 ha at 92 kg N/ha with 46%
  urea: 200.00 kg/ha, 700.00 kg total, 14 bags, 2,590,000 COP
  — **0 tokens, 0.05 s**; (2) local conversion 14 bags × 50 kg
  = 700 kg — **0 tokens**; (3) the model wrote the message to
  the coffee grower from the already-computed data ("Compra
  catorce bultos de urea por un total de dos millones
  quinientos noventa mil pesos…") — **584 input + 53 output
  tokens, 22 s**; (4) the model summarized the plan in exactly
  3 bullets without inventing data — **587 + 81 tokens, 58 s**.
  Real tokens as reported by llama.cpp and stored in Chase's
  ledger (`source: provider`): **1,171 input + 134 output**
  total for both writing calls; the rest of the task cost 0.
- **Minimum hardware observed:** the `llama-server` process used
  ~1.9 GB RAM (RSS) at a 4096 context and the model takes
  1.1 GB on disk; with 2 GB of free RAM and any modern x86_64
  CPU it runs, slower with fewer cores. Mind the speed: on that
  saturated server (load ~6 on 4 cores) it generated at
  1.8–3.9 tokens/s; on an idle machine a Q4 1.5B is usually
  several times faster, but this test did not measure that and
  does not claim it.
- **Honest limit found in the same test:** tool-first routing
  can hijack a writing request when the text contains a tool
  trigger — the Spanish "partir la aplicación" contains the
  substring "tir", so the IRR/NPV finance tool answered instead
  of the model (0 tokens, wrong answer). Rephrased without that
  word, the model wrote correctly. Recorded as a router defect
  to fix, not hidden.
- **Quality:** the 1.5B kept every figure Chase gave it and
  invented nothing, but writes short and simple (2 bullets when
  up to 5 sentences were asked, dropped the plot size). For
  writing from already-computed data it is enough; knowledge
  and arithmetic come from Chase.

Offline guide with this same recipe (llama.cpp instead of
Ollama):

```ini
# chase.env — no key, no internet
CHASE_PROVIDER=llamacpp
CHASE_MODEL_CHEAP=qwen2.5-1.5b-instruct
```

```bash
llama-server -m qwen2.5-1.5b-instruct-q4_k_m.gguf \
  --host 127.0.0.1 --port 8080 -c 4096
chase "how many kilos are 14 bags of 50 kilos"  # local, 0 tokens
chase "write a short message for…"              # the 1.5B writes
```

## Truly offline: recipe

```ini
# chase.env — no key, no internet, no Chase server
CHASE_PROVIDER=ollama
CHASE_MODEL_CHEAP=qwen2.5:0.5b
# CHASE_MODEL_PROFILE=tiny   # optional: auto-detected
```

With Ollama (or llama.cpp/LM Studio/Jan/GPT4All) running on
your machine and the model downloaded once, `chase` answers in
terminal and desktop with no network: deterministic work at
0 tokens, open questions with your tiny model managed by
Chase. On Android, `127.0.0.1` is the phone: the local model
must run on the phone (Termux + llama.cpp, for example) or on
your PC over your network/Tailscale.

## `frontier` profile: maximum quality, minimal spend

The strong tier enters the `frontier` profile: the same scarce
context already gathered by local tools, an evidence-citing
contract and a hard output cap. Because a typical Chase task
measures hundreds of tokens, not tens of thousands (see
[chase-vs-hermes.en.md](chase-vs-hermes.en.md)), even frontier
prices come out to cents per task. Force it with
`CHASE_MODEL_PROFILE=frontier`; `normal` disables management.

## Honest limits

- A 0.5B model writes worse and knows less: Chase removes the
  agentic work, it does not invent knowledge for it. With no
  local evidence and no web, it must say so.
- Repair is a single retry: if the model keeps leaking format,
  whatever clean text exists — or the declared error — is
  delivered.
- Long text is still chunked; in the tiny profile each chunk
  respects the 400-token output cap.
