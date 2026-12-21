# Chase 0.42 — The APK grabs Termux by itself and works with and without Termux

[Español](version-0.42.md) · [English](version-0.42.en.md)

Lucas tested 0.41 on his Reno7: the APK still did not grab Termux,
and without Termux it stayed trapped on the degraded screen. The
chain had three broken links:

1. The Termux installer never wrote `allow-external-apps=true` to
   `~/.termux/termux.properties`, so Termux ignored the official
   RUN_COMMAND intent and the import died silently.
2. The APK never requested the "Run commands in Termux
   environment" permission by itself: only from a hidden panel
   button.
3. The import only accepted `OPENROUTER_API_KEY`, `CHASE_API_KEY`
   and `SEVENAPI_API_KEY`. Lucas had configured Gemini
   (`GEMINI_API_KEY`) and the APK discarded it, staying degraded
   even though Termux worked.

## Fix

- `scripts/termux.sh` and Chase running on Termux enable
  `allow-external-apps=true` idempotently and reversibly; after
  `/update` the bridge is live with no manual steps.
- The APK requests the permission automatically on open when
  Termux is installed, the permission is missing and it has no
  configuration of its own; once granted it imports and opens.
- `chase exportar-config-apk` exports every provider-catalog key
  (25) plus provider, models and fallback chain; the APK stores
  them encrypted in the Keystore without overwriting its own
  configuration.
- The imported provider (e.g. Gemini) is no longer overwritten
  with OpenRouter defaults.
- Without Termux and without a key the interface still opens:
  deterministic tools work at 0 tokens and setup happens inside;
  the error screen scrolls with always-visible buttons.
- "/uodate", bare "update" and "uodate" are recognized as
  `/update` (Lucas's exact Termux case, in regression).

## Activation

Install the 0.42 APK over the old one (data kept), run `/update`
once in Termux and restart Termux; open the APK, grant the command
permission if asked, and it enters with your Termux configuration.
Without Termux, configure inside with "Configure Chase".
