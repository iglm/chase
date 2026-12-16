# Chase on USB as a mini agent operating system

[Español](usb-mini-sistema-operativo.md) · [English](usb-mini-sistema-operativo.en.md)

Author: Lucas Mateo Tabares Franco · MIT license

There are two ways to carry Chase on a USB drive. They are not the same:

| Form | What it does | When to use it |
|---|---|---|
| **Portable USB** (`chase-usb-portable.zip`) | Runs inside an already-booted Windows, Linux or macOS. Double-click the launcher; config and cerebro stay on the USB. | Daily use on known computers. Guide: [usb-portable.en.md](usb-portable.en.md) |
| **Mini OS USB** (`chaseusb.apkovl.tar.gz`) | The computer boots from USB into minimal Alpine Linux diskless in RAM and Chase appears on the console as the agent. Nothing is installed on the internal disk. | A machine with no useful OS, rescue work, an agent kiosk, or carrying your Chase to an x86_64 machine and powering it on with him. |

Chase remains Chase: a single Go binary, your Markdown cerebro, local
tools first, a model only when needed, and gates for publishing,
spending, deleting or sending to third parties. Alpine is only the
minimal shell that brings up networking, console and persistence; it
does not turn Chase into a heavy distro or his own kernel.

## What the package contains

Each release includes `chaseusb.apkovl.tar.gz`, an Alpine diskless
overlay (apkovl) with:

- Chase Linux x86_64 at `/usr/local/bin/chase`.
- Console boot: tty1 opens Chase chat; tty2/tty3 remain rescue consoles.
- Wired DHCP networking (`eth0`) at boot.
- Persistence outside RAM: it first looks for a partition labelled
  `CHASEDATA`; otherwise it uses a `ChaseUSB/` folder on the mounted
  boot partition.
- Configuration and cerebro in that persistence:
  `config/chase.env` and `cerebro/`.
- Safe Telegram role by default: chat mode stays `standby`, so it does
  not steal messages from the server Chase. Only explicit `telegram`
  mode becomes the bot's single active poller.

## Prepare the bootable USB

You need a 2 GB or larger USB drive; 8 GB or more if you will store
documents. **Preparing it erases its contents.** Back up first.

1. Download the **standard x86_64** Alpine Linux image from its
   official site and verify its published checksum.
2. Create Alpine's customizable boot medium on a FAT32 partition of
   the USB. The official route is `setup-bootable` from Alpine; you
   can also write the ISO with a bootable-USB tool and then use a
   second persistent partition.
3. Copy `chaseusb.apkovl.tar.gz` from the Chase release to the root of
   the boot partition. The name matters: the mini system's hostname
   is `chaseusb`.
4. Create persistence, one of these two:
   - Recommended: a second partition labelled exactly `CHASEDATA`,
     ext4 if only this system will use it or exFAT if you also want
     to read it from Windows/macOS.
   - Simple: a `ChaseUSB/` folder on the boot partition, with
     `config/` and `cerebro/` subfolders if you want to prepare them.
5. Boot the computer from USB (UEFI/BIOS boot menu). If Secure Boot
   blocks the medium, use the manufacturer's boot menu or disable
   Secure Boot only if you understand the risk on that machine.
6. First boot: Chase opens `setup` on the console and stores config
   on the USB. Choose provider/model and, if you want, Telegram with
   your own bot. Never paste keys into chats or repos.

## Boot modes

The `chase-usb-mode.txt` file in persistence selects the mode. If it
does not exist, it is created with `chat`.

| Mode | Result |
|---|---|
| `chat` | Main console with Chase. Telegram on standby. |
| `telegram` | Chase polls the bot as the single active instance. Use it only if the server/PC is not polling the same bot. |
| `desktop` | Chase local interface. On a console without a browser it may not open a window; chat is the reliable mini-OS route. |
| `scheduler` | Safe task scheduler only. |
| `shell` | Rescue console for maintenance. |

To change it, edit that file from another computer or the rescue
console and reboot.

## Update without losing memory

Download the new `chaseusb.apkovl.tar.gz`, replace the previous one
on the boot partition and keep `CHASEDATA` or `ChaseUSB/`. Your
configuration, cerebro, ledger and mode remain intact. Always verify
the SHA-256 published in the release.

## Honest limits

- Today it is **x86_64** (Intel/AMD PC). ARM, Raspberry Pi and Apple
  Silicon booting from USB are outside this package.
- Wired networking is the reliable route. Wi-Fi depends on the chip,
  firmware and `wpa_supplicant` configuration; it is not promised on
  every laptop.
- There is no autorun on plug-in under Windows/macOS/Linux: operating
  systems block that for security. Portable form requires opening the
  launcher; mini-OS form requires booting from USB.
- The USB contains keys in `config/chase.env`. Treat it as a key:
  encrypted backup, do not share it and, if lost, revoke the Telegram
  token and rotate API keys. FAT32/exFAT do not provide real Unix permissions.
- The internal disk is not touched by default. Chase's local hands
  still ask for confirmation for consequential actions.

## Verification of this layer

The layer is tested without hardware by `portable-os/test-usb-os.sh`:
chat mode on `standby`, telegram mode on `active`, simulated
persistence and apkovl contents. The remaining test before promising
it on a specific machine is booting a real USB on that machine and
confirming networking, console and persistence after reboot.
