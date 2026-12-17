# Connect Chase to your platform (API or CLI)


> **The easy way:** tell Chase **`/api`** (Telegram or terminal, owner only) and he generates the token, starts the API and replies with the copy-ready block for the form. Tell him **`/cli`** for the ready command. Below is the manual path.
[Español](conectar-plataforma.md) · [English](conectar-plataforma.en.md)

Chase plugs into multi-agent platforms through the two doors those
platforms usually offer: an **OpenAI-compatible API** and a
**local CLI**. This guide walks through the typical platform form
—an "External API / Local CLI Agents" screen with "OpenAI API" and
"Local CLI" tabs. The API fields are *Display name*, *Base URL*,
*API key*, *Model name* and *Supports Vision*, with *Fetch
Models*, *Save agent* and *Done* buttons. The CLI fields are
separate: *Display name*, *Command*, *Arguments* and *Working
directory*, with a *Save agent* button. Below is what to type in
each field, step by step.

## Door 1: OpenAI API (recommended when Chase runs on a server)

### 1. Start Chase's API with a token

On the machine running Chase (your server, your PC, a Raspberry):

```bash
export CHASE_AGENT_API_TOKEN="$(openssl rand -hex 24)"
export CHASE_API_ADDR="0.0.0.0:18787"
chase api
```

- You generate the token yourself with `openssl rand -hex 24`
  (or any secret generator). Keep it in your password manager:
  it is the key the platform will use to talk to Chase.
- `CHASE_API_ADDR` is the address and port it listens on. The
  example uses port `18787`; any free port works.
- With no token, `chase api` answers loopback only (same machine)
  and refuses to listen beyond it. With a token, every call must
  carry `Authorization: Bearer <token>`.

To keep it running as a Linux systemd service:

```ini
# /etc/systemd/system/chase-api.service
[Unit]
Description=Chase OpenAI-compatible API
After=network.target

[Service]
EnvironmentFile=/etc/chase/chase.env
ExecStart=/opt/chase/chase api
Restart=always

[Install]
WantedBy=multi-user.target
```

with `CHASE_AGENT_API_TOKEN=...` and `CHASE_API_ADDR=...` inside
`/etc/chase/chase.env` (mode `600`), then
`systemctl enable --now chase-api`.

### 2. Fill in the platform form

In the platform, open **API / CLI agents**, keep the
**OpenAI API** tab active and type:

| Form field | What to type |
|---|---|
| Display name | `Chase` |
| Base URL | `http://YOUR-SERVER-IP:18787/v1` |
| API key | the `CHASE_AGENT_API_TOKEN` you generated |
| Model name | `chase` (only model; Chase escalates internally by difficulty) |
| Supports Vision | unchecked (Chase does not declare vision here) |

The **Base URL** is your server's address as seen from the device
running the platform. Examples:

- Same machine: `http://127.0.0.1:18787/v1`
- **On mobile, use the public HTTPS URL**:
  `https://chase.yourdomain.com/v1`. A private IP (Tailscale
  `100.x.x.x` or LAN `192.168.x.x`) **never arrives** from
  mobile data when the phone is not inside that private network:
  the platform reports "error sending request". Set
  `CHASE_PUBLIC_API_URL=https://chase.yourdomain.com/v1` in your
  `chase.env` and the `/api` command hands you that address from
  the start, before any private IP.
- Tailscale private network: `http://100.x.x.x:18787/v1` (only
  when the device running the platform is inside your
  Tailscale).
- Home LAN: `http://192.168.1.50:18787/v1`
- Domain with HTTPS (reverse proxy): `https://chase.yourdomain.com/v1`

Note the Base URL ends in `/v1`: the platform appends
`/chat/completions` and `/models` behind it, as with OpenAI.

### 3. Fetch Models and Save

1. Tap **Fetch Models**: the platform calls `GET /v1/models`
   with your token and should list `chase`.
   If it appears, the connection and token are right.
2. Pick `chase`, the only model: escalation to the strong
   tier is automatic by task difficulty.
3. Tap **Save agent**, then **Done**. Chase shows up as one more
   agent and you can add it to group chats with the others.

### What happens inside

The platform sends `POST /v1/chat/completions` in OpenAI format
(`model`, `messages`, optional `"stream": true` for SSE
streaming) and Chase answers in that same format, with real
`usage` from its own accounting. The session is kept via the
body's `user` field or the `X-Chase-Session` header, so the
thread with Chase keeps context across turns.

Equivalent manual test, no platform involved:

```bash
curl http://YOUR-SERVER-IP:18787/v1/chat/completions \
  -H "Authorization: Bearer $CHASE_AGENT_API_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"model":"chase","user":"my-platform","messages":[{"role":"user","content":"hi, what can you do?"}]}'
```

## Door 2: Local CLI (when the platform runs on the same machine)

If the platform can launch local commands (the form's
**Local CLI** tab), Chase's agent command is:

```bash
chase agent
```

It is a long-lived process speaking **JSON Lines**: one JSON line
in, one JSON line out, remembering the thread across turns.

```text
→ {"message":"hi","session":"my-platform"}
← {"reply":"...","route":"cheap","input":10,"output":5,"session":"cli:my-platform"}
→ {"message":"what else can you do?","session":"my-platform"}
← {"reply":"...","route":"cheap","input":20,"output":40,"session":"cli:my-platform"}
```

In the form, **Local CLI** tab, copy each field separately:

| Form field | What to type |
|---|---|
| Display name | `Chase` |
| Command | `chase` |
| Arguments | `agent` |
| Working directory | empty |

Careful: do not type `chase agent` together in *Command*; the
command and its argument go in separate fields. If the platform
cannot find `chase` on `PATH`, put the full binary path in
*Command*, e.g. `/opt/chase/chase`, and keep *Arguments* as
`agent`. Then tap **Save agent**.

And for simple one-question integrations, the classic one-shot:

```bash
chase "your message"
```

## Security (read before exposing anything)

- **The token never goes to GitHub** or any repo, screenshot or
  public chat. It lives in your server's environment file
  (mode `600`) and in your platform's API key field.
- **Never expose the API without a token.** With no token Chase
  listens on loopback only, on purpose.
- **Private network first**: Tailscale or another VPN, or your
  LAN. That is the recommended way to connect phone and server.
- If you need internet access, put an **HTTPS reverse proxy**
  (Caddy, nginx) in front and use the `https://.../v1` URL;
  never publish the plain port with the token travelling
  unencrypted.
- Whoever holds the token can talk to your Chase and spend your
  model tokens: treat it like a password and rotate it by
  generating a new one if it leaks.

## If something fails

- *Fetch Models* lists nothing: check `chase api` is running,
  the Base URL ends in `/v1`, the port matches `CHASE_API_ADDR`,
  and the device can reach that IP (same network, or Tailscale
  connected on both sides).
- 401 error: the form's API key does not match the server's
  `CHASE_AGENT_API_TOKEN`.
- Works on the same machine but not from the phone: the Base URL
  almost surely says `127.0.0.1`; use the server's Tailscale IP
  or LAN IP instead.

Back to the [README](../README.en.md).
