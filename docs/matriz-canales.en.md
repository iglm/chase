# Channel matrix and parity

[Español](matriz-canales.md) · [English](matriz-canales.en.md)

Every channel talks to the same agent (`AnswerInSession`): what
changes is the door, not the brain. The promised parity is tested
with **the same battery** (`internal/canal.Bateria`, 6 cases:
greeting, local calculation, per-session thread, isolation
between sessions, memory "I don't know", and 0-token help)
running against three surfaces in CI:

| Surface | Test | How the battery enters |
|---|---|---|
| OpenAI-compatible API | `TestParidadAPI` (`internal/desktop`) | `POST /v1/chat/completions` with Bearer and session by `user` |
| Agent CLI | `TestParidadCLI` (`cmd/chase`) | JSON Lines from `chase agent`, session per line |
| Simulated channel | `TestParidadCanalSimulado` (`internal/canal`) | In process, with allowlist, dedup, fenced forwards and chunking |

Real Telegram and WhatsApp do not run in CI (accounts and network
involved): their channel semantics —allowlist before spending
tokens, dedup/replay, forwards as untrusted data, session per
sender, chunking— are what the simulated channel reproduces and
tests. Live testing of each channel still happens with the real
account; this matrix does not fake it.

## Matrix

| Channel | Input | Session | Who gets in | Voice/attachments | Output | Deliberate differences |
|---|---|---|---|---|---|---|
| Terminal (`chase`) | Interactive text or prompt via stdin/args | `terminal:local` | Whoever owns the terminal | — | Text + route/tokens on stderr | `salir` exits; a stdin prompt enters whole, never cut by line |
| Agent CLI (`chase agent`) | JSON Lines on stdin (or a plain line) | `cli:<session>` per line | Whoever launches the process | — | One JSON line per turn (`reply/route/input/output/session` or `error`) | A bad line never kills the loop; stdout is JSON only |
| API (`chase api`) | `POST /v1/chat/completions`, `GET /v1/models` | `api:<user/session/X-Chase-Session>` | Bearer `CHASE_AGENT_API_TOKEN`; without a token, loopback only | — | OpenAI shape (`choices/usage`) + `chase_route/chase_session`; SSE when `stream` | Strict model ids (`chase`, `chase-strong`); streaming is transport, the answer is verified whole before sending |
| Desktop (`chase desktop`) | Loopback web UI with token | Main chat + parallel chats | UI token, loopback only | Photo in chat | JSON `text/route/input/output` | Channels (Telegram/WhatsApp/API) are view-only in desktop: nobody impersonates another channel |
| Telegram | Bot (polling) | `telegram:<chat>`; groups get a separate scope | Allowlist + pairing; owner commands are owner-only | Voice, audio, document, photo with caption | Messages chunked to Telegram's limit, via filita | Groups off by default behind four locks; `/api` never in groups or to non-owners; forwards fenced as data |
| WhatsApp | Webhook (Cloud API or Evolution) | `whatsapp:<number>` | Number allowlist + webhook signature (fails closed without a secret) | Voice note | Chunked messages, via filita | Anti-replay window and dedup before spending tokens; forwards fenced as data |
| Simulated (`internal/canal`) | In process (`Recibir`) | `simulado:<sender>` | In-memory allowlist (empty = nobody) | — | Chunks at the configured limit (4096 by default) | For parity and guard tests only; not a user channel |

## Common contract (what the battery guarantees)

- The same deterministic message answers the same on API, CLI
  and simulated channel: greeting, 0-token local calculation
  and help.
- The thread is per session everywhere: "what did we talk
  about?" remembers within the session and never leaks to
  another.
- A personal fact with no first-hand memory answers "I don't
  know" everywhere; no channel searches the web for it or
  invents it.
- Format errors belong to the channel (invalid JSON, invalid
  model, broken line) and never take down the agent or other
  sessions.

## Memory and provenance (front 4)

- `Search` returns first-hand memory only (owner's cerebro and
  notes), each snippet carrying its provenance (`cerebro`,
  `nota-del-dueno`, `skill-del-dueno`) into the cited prompt.
- An externally marked fact (`[externo]`, `procedencia: externo…`,
  a `cuarentena/` or `importado/` folder, a forward) stays in
  quarantine: it enters neither `Search` nor the semantic index.
  If it is all there is, Chase declares it external and
  unconfirmed instead of citing it as fact.
- The `TestBancoRecall5` bench measures recall@5 over 24 facts
  with distractors (gate ≥ 0.92); the real number prints on
  every run.
