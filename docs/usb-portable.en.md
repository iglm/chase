# Portable Chase on a USB drive

Yes: Chase can travel on a USB drive and be controlled through Telegram from your phone. The computer where you plug in the USB does the work; Telegram is the remote control. That computer must stay on, connected to the internet, and running Chase. If it sleeps, shuts down, or you remove the USB, the bot stops replying.

## Download and prepare

1. Download `chase-usb-portable.zip` from the latest Chase release.
2. Extract **everything** to the USB root or a `ChaseUSB` folder.
3. Do not move binaries out of that folder: `chase-portable.txt` tells Chase to keep config, memory, ledger, and Telegram access state on the USB instead of the host computer.

exFAT works across Windows, macOS, and Linux. A 1 GB drive is enough for Chase; leave more room for documents or local models.

## First run and Telegram control

- **Windows:** double-click `Chase-Telegram-Windows.bat`.
- **Linux:** run `Chase-Telegram-Linux.sh`.
- **macOS:** double-click `Chase-Telegram-macOS.command`. If Gatekeeper blocks the unsigned binary, right-click → Open once, only for the official package verified against `SHA256SUMS.txt`.

First run opens `chase setup`. Choose provider/model, enable Telegram with your own BotFather bot, and enroll your ID as owner. The launcher then starts `chase -telegram`; leave that window open and message the bot from your phone.

After that, plug in the USB and open the same launcher. Nothing is installed on the host computer.

## Desktop without Telegram

Use `Chase-Desktop-Windows.bat`, `Chase-Desktop-Linux.sh`, or `Chase-Desktop-macOS.command`. It opens the local interface on that computer using the same USB memory.

## Real limits

- **No auto-run on plug-in.** Windows, macOS, and Linux block USB program autorun for security. Open the launcher once on each computer.
- **One Chase per bot.** If the same bot already runs on your server or PC, Telegram polling will conflict. Stop the other instance or create a separate USB bot.
- **Not every device becomes a server.** The package includes Windows x64, Linux x64/ARM64, and macOS Intel/Apple Silicon. Android/iOS do not run programs from USB like a PC; use the APK there or control the host computer's Chase through Telegram.
- **Local hands with permission.** Chase can work with authorized host files under its confirmation rules; its memory and config stay on the USB.
- **Updates:** `/update` updates the current platform binary. To refresh every platform, download the new `chase-usb-portable.zip` and replace `bin/` and launchers while keeping `config/` and `cerebro/`.

## USB security

`config/chase.env` contains API keys and the bot token. exFAT does not provide real Unix `0600` permissions. Treat the USB like a key: do not share it, keep an encrypted backup of `config/` and `cerebro/`, and consider encrypting the whole drive. If it is lost, revoke the BotFather token and rotate API keys.

Stop Chase with `Ctrl+C` and eject the USB before removing it.

USB swap: see [swap-usb.en.md](swap-usb.en.md) — emergency cushion, not RAM; Chase alone does not need it.

Want the computer to boot from USB as a mini agent operating system? See [usb-mini-sistema-operativo.en.md](usb-mini-sistema-operativo.en.md).
