# Chase 0.21.9 — Mini agent OS USB

[Español](version-0.21.9.md)

Author: Lucas Mateo Tabares Franco · MIT license

New bootable USB layer: `chaseusb.apkovl.tar.gz` on minimal Alpine
Linux diskless. The x86_64 PC boots from USB, Chase appears on the
console and configuration/cerebro persist in `CHASEDATA` or
`ChaseUSB/`, without touching the internal disk. In chat mode
Telegram stays on standby so it does not steal messages from the
server; only explicit `telegram` mode polls the bot. The existing
portable USB remains unchanged for Windows/Linux/macOS. Guide:
[usb-mini-sistema-operativo.en.md](usb-mini-sistema-operativo.en.md).
