# Universal Chase: USB, Termux and server

Chase is the same agent everywhere: same Go binary, same cerebro (your
Markdown) and same configuration. What changes is **where it runs** and
**which copy listens to Telegram**.

## The Telegram golden rule

A Telegram bot can be polled by exactly **one** process at a time. If the
server, the USB and Termux all poll the same bot, Telegram answers conflict
(409) and they fight over messages. So every copy declares its role:

- `CHASE_TELEGRAM_ROLE=active` — the only one polling the bot (usually the always-on server).
- `CHASE_TELEGRAM_ROLE=standby` — waiting copy: shares the cerebro and works in terminal/desktop, but **never** steals updates.
- `CHASE_TELEGRAM_ROLE=off` — Telegram disabled on that copy.

To hand control to another copy: set the current one to `standby`, restart
it, then set the new one to `active`. Or create a separate bot per copy.

## See where your Chase runs

```bash
chase instancia
```

Shows name, kind (usb/termux/server/desktop), Telegram role, cerebro and
config paths, without printing any secret. Optional name:
`CHASE_INSTANCE_NAME=home-server`.

## The three routes

### 1. Server (recommended as the 24/7 active copy)

One-line installer, `chase setup`, and the systemd unit in
`deploy/chase-telegram.service` with role `active`. It answers on Telegram
even when your PC and phone are off.

### 2. Termux on Android

```bash
curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/install.sh | sh
chase setup
chase instancia
```

The installer detects Termux. If the server already polls your bot, keep
Termux on `standby`; Android may kill background processes, so for real
24/7 the server wins.

### 3. Portable USB

Download `chase-usb-portable.zip` from the latest release, unzip onto the
USB and open your system's launcher (see [usb-portable.en.md](usb-portable.en.md)).
Config, cerebro and Telegram access travel on the USB. The host computer
must stay on and online; there is no autorun on plug-in, by OS security.

## Same cerebro everywhere

Point every copy at the same synced cerebro (private Git, synced folder or
the USB itself) with `CHASE_CEREBRO=/path/to/cerebro`. Never commit
`config/chase.env`: it holds API keys and the bot token.
