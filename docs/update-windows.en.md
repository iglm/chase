# Updating on Windows without Access denied

[Español](update-windows.md)

On Windows, `/update` cannot rename over an existing `.exe`, and
the running executable does not always let itself be moved: if a
locked `chase.exe.prev` already existed or the antivirus holds
the binary, the rename fails with **Access is denied** (this hit
Lucas on 2026-12-15).

How Chase handles it:

1. The current executable is moved aside to a unique name
   (`chase.exe.prev-<pid>-<stamp>`), never to the fixed `.prev`
   that may already exist. Every rename is retried a few times
   and clears the read-only attribute, against transient
   antivirus locks.
2. The new version (SHA-256 verified) takes its place and the
   moved-aside binary becomes the `chase.exe.prev` backup.
3. If Windows still refuses to move the in-use `.exe`, the new
   version is staged as `chase.exe.new` and a detached helper —
   the new binary itself, no shell — waits for you to exit Chase
   and performs the replacement then, keeping the old one as
   `.prev`. Chase tells you exactly that: exit, wait a few
   seconds, and reopen it.

If your current version still has the old `/update` that dies
with Access denied, rerun the installer once with Chase closed;
from then on `/update` carries this fix.
