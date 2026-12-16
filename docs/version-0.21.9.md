# Chase 0.21.9 — USB mini sistema operativo agente

[English](version-0.21.9.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Nueva capa arrancable para USB: `chaseusb.apkovl.tar.gz` sobre Alpine
Linux diskless mínimo. El PC x86_64 arranca desde la USB, Chase
aparece en consola y la configuración/cerebro persisten en
`CHASEDATA` o `ChaseUSB/`, sin tocar el disco interno. En modo chat
Telegram queda en espera para no robar mensajes al servidor; solo el
modo `telegram` explícito escucha el bot. La USB portable de siempre
sigue intacta para Windows/Linux/macOS. Guía:
[usb-mini-sistema-operativo.md](usb-mini-sistema-operativo.md).
