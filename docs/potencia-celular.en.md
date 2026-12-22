# Boosting your phone with Chase (Front D)

[Español](potencia-celular.md) · [English](potencia-celular.en.md)

Your phone gets fast not by asking more of it, but less: Chase is
the heavy brain on your server and the light hand in your pocket.
No program speeds up the processor; what can be done is taking
away the work that chokes the device.

## Phrases that activate it (owner only, 0-token routing)

- "potencia mi celular" or "potencia estado" — board with real
  traffic lights: signal, configured server, battery and storage,
  and which route heavy work would take right now.
- "manda al servidor: <heavy task>" — transcribe, summarize a long
  document, think with a large model: it runs on your server and
  the phone only shows the result. With no signal or no server it
  queues in the offline queue, without duplicating.
- "desahoga mi celular" — preview of what weighs most (videos,
  downloads, exact duplicates, installers, temporaries) with
  recoverable total. Nothing moves until you confirm with the
  exact phrase the preview gives you, and confirmed items go to
  Chase's trash, never to permanent deletion.
- "guía coloros" — 0.5× animations, fixed 90 Hz, virtual RAM based
  on your free space, unrestricted battery and autostart for
  Termux and Chase, with final verification comparing "potencia
  estado" before and after.

Also: `/potencia [estado|desahogo|coloros]` on any channel and
`chase potencia [estado|desahogo|coloros|servidor <text>]` in a
terminal or Termux.

## Configure your server (once)

On the server, tell Chase `/api` and copy the block. On the phone
(Termux or APK) store in your configuration:

- `CHASE_SERVIDOR_URL` — your server's public Base URL
  (`CHASE_PUBLIC_API_URL` also works).
- `CHASE_SERVIDOR_TOKEN` — that block's API key
  (`CHASE_AGENT_API_TOKEN` also works). Never upload it to GitHub
  or paste it into other people's chats.
- `CHASE_SERVIDOR_MODELO` — optional, defaults to `chase`.

Without that configuration Chase declares it on the board and
queues heavy work; it does not invent a destination or run heavy
work on the phone.

## Ultralight local Chase

Exact work is solved on the device at 0 tokens, the local model
only enters with no signal, and after 15 minutes without turns
Chase drops its caches and returns memory to the system (idle
hibernation). An assistant that eats memory to help you makes the
phone slower, not faster.

## Honest limits

Without a special permission, Android does not let Chase sleep
other apps or clean their internal cache; that is not promised as
if it existed. If you ever want that level, there is the
single-permission route such as Shizuku or wireless debugging,
always reversible and with your per-piece confirmation, decided
separately and calmly.

Heavy-work classification applies today through the phrase "manda
al servidor: …" and the CLI `chase potencia servidor <texto>`;
internal heavy tools (transcription, OCR, PDF) do not yet route
through it on their own, and a task queued with no signal does not
dispatch itself: it stays noted and is asked again when signal
returns. Relief space is freed when Chase's trash is emptied, not
when files are moved into it.
