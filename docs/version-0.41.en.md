# Chase 0.41 — The APK opens and shares the Termux configuration

[Español](version-0.41.md) · [English](version-0.41.en.md)

Lucas configured Chase in Termux (`chase setup`) and the APK kept
showing "Degraded mode: no model configured" without opening the
interface. Two chained causes:

- **The mode sat behind the flags.** The APK launches the embedded
  binary as `-cerebro <dir> -ledger <file> desktop`; mode detection
  only looked at the first argument, so "desktop" fell through as a
  chat message and the process answered the degraded text and exited
  without announcing the URL. Now a known subcommand after known
  flags (`-cerebro`, `-ledger`, `-strong`, `-dry`) is reordered to
  the front, with an exact regression of the APK arguments.
- **Different sandboxes.** The APK cannot read the `chase.env` that
  `chase setup` wrote inside Termux. Now, if the APK has no key of
  its own, it imports the Termux configuration by itself through the
  official bridge with a fixed command (`chase exportar-config-apk`,
  only callable from the APK's Java UI, never via the embedded Go
  loopback, under the command permission the owner grants) and
  stores it encrypted with the Android Keystore. The error screen
  also carries "Import Termux configuration" and "Configure Chase"
  buttons.

Honest limits: importing needs Termux with Chase installed, the
"Run commands in the Termux environment" permission granted to
Chase and `allow-external-apps=true`; without that the APK still
opens degraded and is configured from its own button. The local
model downloaded inside Termux is not shared (it lives in its
sandbox).
