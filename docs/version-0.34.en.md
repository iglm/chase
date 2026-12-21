# Chase 0.34 — Real /status and /restart, full command set

One central registry (`internal/comandos`, Hermes pattern) with 23 commands generating help, the Telegram menu (`setMyCommands`), the WhatsApp list and desktop slash templates/cards. All also work in exact plain words, deterministic at 0 tokens before the model, without hijacking open conversation.

`/restart` truly restarts itself on any mount (exec, same PID on Unix/Termux/systemd/Docker; spawn on Windows), with a marker, thread/queue persistence and an "I'm back" notice in the same chat; owner-only, silent in groups. `/status` shows probed health: last real model failure, local engine probed live, RAM, uptime, measured spend, live sessions, configured channels. `/doctor` runs bounded real probes with proposed fixes. New: `/new /compact /sessions /memory /tools /usage /stop /undo /export /logs /version /whoami /commands`; unified: `/help /model /provider /api /cli /update /goal`.

Installers and ISO await the owner's word; server deployed on 0.34.
