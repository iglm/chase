# Chase 0.45 — Front D: boost the phone by taking load off it

[Español](version-0.45.md) · [English](version-0.45.en.md)

Lucas Mateo Tabares Franco's correction on 2026-12-21, after
0.44: "I don't need a diagnosis, I need to use Chase's
infrastructure and AI to boost my phone… my phone should use AI
to be faster." AI does not speed up any phone's processor; what
Chase can do is take the work that chokes the device and move it
to the owner's server, so the phone only captures, sends and
shows. That feels high-end on the same hardware. Full guide:
[potencia-celular.en.md](potencia-celular.en.md).

## What landed

- **Automatic offload of heavy work to your own server**
  (`internal/potencia`): transcription, OCR, video, compression,
  long PDFs, long summaries, price Excel/search and large-model
  work are classified heavy by kind, size (≥8 MiB) or long text,
  and with signal plus a configured server they run on the
  owner's server through its compatible API (`CHASE_SERVIDOR_URL`
  or `CHASE_PUBLIC_API_URL`, token `CHASE_SERVIDOR_TOKEN` or
  `CHASE_AGENT_API_TOKEN`, model `chase`), with an idempotency
  key, deadline and bounded response, never leaking the token in
  errors. With no signal or no server, heavy work does **not** run
  on the phone: it goes to the idempotent offline queue. Low
  battery while unplugged reinforces offloading. Phrase: "manda
  al servidor: …" and CLI `chase potencia servidor <text>`.
- **Ultralight local Chase that sleeps alone**: exact work is
  solved locally at 0 tokens, the local model only enters with no
  signal, and idle hibernation (0.38) drops caches and returns
  memory to the system after 15 minutes without turns; the
  "potencia estado" board declares it with real traffic lights
  (signal, server, battery, storage) instead of promising it.
- **Storage relief with preview and confirmation**: "desahoga mi
  celular" scans read-only (time/entry limits, no symlink
  following, `Android/data` and `obb` excluded) and shows what
  weighs most —large videos, large downloads, exact duplicates by
  hash, installers, temporaries— with recoverable total and goal
  (under 90 GB used on 128 GB devices, or 15% free). Nothing moves
  without the exact phrase `CONFIRMO MOVER A PAPELERA <ids>`, and
  confirmed items are **moved to Chase's trash**, never permanently
  deleted; a file changed since the scan aborts that item.
- **Verified ColorOS guide**: "guía coloros" walks step by step
  through 0.5× animations, fixed 90 Hz, virtual RAM based on real
  free space, unrestricted battery and autostart for Termux/Chase,
  and closes by verifying with "potencia estado" and "diagnostica
  mi celular" comparing numbers. Protected settings are touched by
  the owner in Settings; Chase guides and verifies, it does not
  pretend to have changed them.
- **Surfaces**: `/potencia [estado|desahogo|coloros]` in the
  central registry (help, Telegram, WhatsApp and desktop cards
  come from there), closed owner phrases in plain words, CLI
  `chase potencia …`, and the diagnosis closing ("mejor mi
  celular") now offers the boost instead of the daily care that
  never existed as a scheduler.

## Honest limits

- Without a special permission, Android does not let Chase sleep
  other apps or clean their internal cache; that is not promised.
  The Shizuku/wireless-debugging route is a separate decision,
  reversible and per piece.
- Server offload requires the owner to configure URL and token
  (on the server, `/api` gives the copy-ready block); without it,
  heavy work queues and declares so, no destination is invented.
- None of this is validated yet on Lucas's real Reno7: his field
  session with no signal and the storage-relief test on his real
  storage are still owed. ChaseOS remains at 0.39, declared.
- Heavy-work classification applies today through the phrase
  "manda al servidor: …" and the CLI; internal heavy tools
  (transcription, OCR, PDF) do not yet route through it on their
  own, and a task queued with no signal does not dispatch itself:
  it stays noted and is asked again when signal returns. Relief
  space is freed when the trash is emptied, not when moving.
