# Optional GemBridge: hands on the server, no dependency

[Español](gembridge.md) · [English](gembridge.en.md)

Chase can use a **GemBridge** (MCP) server on the owner's machine as
powerful hands: check the queue, status and other read-only tools
without loading catalogs or history into the prompt. It is
**optional by design**: unconfigured, down or slow, Chase keeps
answering locally (deterministic router + cerebro memory + budgeted
model). It never fully depends on the server.

## Enable (environment only, never files)

```bash
export CHASE_GEMBRIDGE_URL=https://gembridge.example.com/mcp
export CHASE_GEMBRIDGE_TOKEN=<token>   # optional, per your GemBridge
# optional:
export CHASE_GEMBRIDGE_TIMEOUT_MS=5000
export CHASE_GEMBRIDGE_TOOLS=workflow_queue_list,workflow_status
```

Without `CHASE_GEMBRIDGE_URL`, the integration is off.

## Use (explicit, 0 model tokens)

```text
gembridge: status
gembridge: workflow_queue_list
gembridge: workflow_queue_list {"limit":5}
```

Ordinary questions **never** touch the server: the bridge is used
only when the message starts with `gembridge:`.

## Big assignments for Gemini

Beyond querying, Chase leaves big tasks in the shared workspace
(`CHASE_SHARED_DIR`): Gemini claims them under an atomic lease,
executes and delivers with evidence; Chase verifies. Full
protocol in [encargos.en.md](encargos.en.md).

## Safety and fallback

- **Read-only by default:** tools with read verbs (`list`, `get`,
  `read`, `search`, `status`, `brief`…) are callable; any name with
  write/execute verbs (`delete`, `write`, `exec`, `send`, `claim`…)
  is refused. An explicit `CHASE_GEMBRIDGE_TOOLS` list replaces the
  heuristic and is the owner's decision.
- **Short timeout** (5 s default) and a **circuit breaker**: after a
  failure, Chase stops dialing the server for 30 s.
- **Local fallback always:** if GemBridge is unconfigured,
  unreachable or the tool fails, Chase answers from its local
  cerebro memory and says so (`gembridge-fallback` route).
- **Output truncated** to 6000 bytes: a huge server reply cannot
  inflate context or the channel message.
- **Token from the environment only**, never in repo, files or chat.
- MCP streamable-HTTP client (JSON-RPC 2.0, JSON or SSE replies),
  Go standard library only, no new dependencies.
