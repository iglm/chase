# Safe local hands — Chase uses your device

[Español](manos-locales.md)

Chase lives where you install it — computer or phone — with safe
local hands, independent of Telegram, WhatsApp, any server or
GemBridge. Deterministic work costs 0 tokens.

## Permissions (three tiers)

- **Read, directly**: "list files in Downloads", "read the file
  notes.txt", "search files named invoice in Documents".
- **Act, with your yes first**: "create folder Projects", "write
  in notes.txt: …" (with `.bak-chase` backup), "copy/move …",
  "open the calculator", "run git status". Chase asks for
  "confirma: …" and only then acts.
- **Never**: real deletion ("trash X" moves to `.chase-trash`,
  recoverable), touching keys/credentials (`.ssh`, `.env`,
  `chase.env`…), leaving your authorized folders, arbitrary shell
  (one program at a time, no pipes, 30 s limit).

## Configuration

- Authorized folders: your home folder by default;
  `CHASE_LOCAL_ROOTS` (`;` separated) to widen them.
- Off switch: `CHASE_LOCAL_HANDS=off`.
- Tiers: `CHASE_PERMISSIONS=local-write:allow,local-exec:ask,local-open:deny`.
- On Android the hands see the folders the app can see (app files
  and granted shared folders); on Termux, the Termux home and
  shared storage if you granted it.
