# Chase commands

[Español](comandos.md) · [English](comandos.en.md)

One central registry (`internal/comandos`) feeds the help text, the
Telegram menu (`setMyCommands`), the WhatsApp list and the desktop
slash templates/cards. Every command also works in exact plain words
("restart yourself", "how is your health?", "new conversation"),
deterministic at 0 tokens before the model, without hijacking open
conversation.

`/help` `/commands` full list · `/status` probed real status (version,
provider/model and fallback, last real failure, local engine probed,
RAM, spend, sessions, channels) · `/doctor` active diagnostics with
real probes · `/restart` Chase restarts itself (exec, same PID on
Unix/Termux/systemd/Docker; spawn on Windows) and says "I'm back" in
the same chat · `/new` `/compact` `/sessions` `/memory` `/tools`
`/usage` `/stop` `/undo` `/export` `/logs` `/version` `/whoami`
`/model` `/provider` `/api` `/cli` `/update` `/goal` · `/potencia
[estado|desahogo|coloros]` phone boost: heavy work offloaded to your
own server, storage relief with preview and exact-phrase confirmation,
verified ColorOS speed guide · `/verificar [caso.json]` independent verifier: deterministic criteria with evidence, producer different from verifier.

Owner-only commands (`/restart`, `/sessions`, `/stop`, `/logs`,
`/provider`, `/api`, `/cli`, `/update`) answer only the owner on
channels with approved users, and stay silent in groups. From the
terminal: `chase status`, `chase restart`, `chase commands`,
`chase doctor`.
