# Chase 0.47 — App button pruning

[Español](version-0.47.md) · [English](version-0.47.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

From Lucas's screenshot on 2026-12-22: the “Start now, no key”
welcome kept reappearing even though Gemini was already imported,
and the chat showed “Failed to fetch”. His verdict: the app was
full of useless buttons. The button-by-button audit confirmed the
core of it: almost none were dead, but the same action was offered
up to six times (139 static buttons plus 15 cards in the page the
APK serves).

The main screen now has six controls: ☰, New chat and Panel in the
header; Dictate, Photo/Attach and Send in the composer. Everything
else lives in a single list inside ☰ (Center, Notes and memory,
Termux, Hybrid field mode, Approvals, Configure, Settings, Help,
Dose, Accounts and the strong-model switch), with the Ctrl+K
palette on desktop. Static buttons: 139→84, and 76 served when a
provider is already configured.

Duplicates and misleading buttons are gone: 📊 Status (it opened
Budget), the CARDS showcase grid with unconfirmed Restart, quick
accesses, mobile Sections, the 8 inspector navigation buttons and,
in the native Termux panel, field capture (it sent the same thing
as Termux status) and the duplicated brake tray. Notes merged into
Memory; Graph and Connectors moved under Settings; Tools, Files
and Budget into the Center tabs. No capability is lost: everything
remains reachable in plain words, the palette, or the Center.

The two screenshot repairs: the welcome is no longer injected when
a provider is configured, and the “already seen” flag persists on
the server (`<brain>/.chase/primer-exito.json`), not in the inner
browser storage that was lost when the local port changed. And a
network failure no longer prints the raw English technical error
as if Chase had said it: it shows “Chase is restarting…”, retries
automatically only on idempotent reads, and offers a Retry button;
the chat list no longer swallows the error silently.

Honest: none of this is tested yet on Lucas's real Reno7, that
test remains the gate, and ChaseOS remains at 0.39.
